package webhook

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"golang.org/x/sync/errgroup"
)

const (
	// WEBHOOKS_UPDATE only says which channel changed, so the guild's webhooks are fetched. Tools
	// like Discohook create and edit several webhooks in a row, which this folds into one fetch:
	// the first change starts the wait, the ones during it join the same fetch.
	trackerDebounce = 5 * time.Second
	trackerInterval = time.Second
	// At most this many fetches a second per instance, so a burst of webhook changes can't take
	// much of the bot's global rate limit from sending messages.
	trackerFetchesPerTick = 10
	trackerConcurrency    = 5
	// Guilds waiting past this are dropped, the next change in them fetches them again.
	trackerMaxPending = 100_000
	trackerTimeout    = 15 * time.Second

	// Deleted webhooks are kept this long so who created them can still be looked up.
	deletedWebhookRetention = 365 * 24 * time.Hour
	deletedWebhookSweep     = 6 * time.Hour
)

type pendingFetch struct {
	due time.Time
	// channels changed during the wait. Their webhooks are listed one by one when the bot can't
	// list the guild's.
	channels map[common.ID]struct{}
}

type observedChannel struct {
	guildID  common.ID
	webhooks []discord.Webhook
}

// WebhookTracker keeps the guild_webhooks table in sync with Discord. WEBHOOKS_UPDATE only reaches
// the instance with the guild's shard, so each change is fetched once.
type WebhookTracker struct {
	rest   rest.Rest
	store  store.GuildWebhookStore
	shards common.Shards

	mutex sync.Mutex
	// pending is keyed by guild, observed by channel.
	pending  map[common.ID]pendingFetch
	observed map[common.ID]observedChannel
	dropped  int
}

func NewWebhookTracker(rest rest.Rest, store store.GuildWebhookStore, shards common.Shards) *WebhookTracker {
	return &WebhookTracker{
		rest:     rest,
		store:    store,
		shards:   shards,
		pending:  make(map[common.ID]pendingFetch),
		observed: make(map[common.ID]observedChannel),
	}
}

func (t *WebhookTracker) OnEvent(event bot.Event) {
	switch e := event.(type) {
	case *events.WebhooksUpdate:
		t.schedule(e.GuildId, e.ChannelID, time.Now())
	case *events.GuildChannelDelete:
		// Discord doesn't send WEBHOOKS_UPDATE when a channel and its webhooks are deleted.
		t.mutex.Lock()
		delete(t.observed, e.ChannelID)
		t.mutex.Unlock()
		t.markChannelDeleted(e.ChannelID)
	}
}

// Observe saves a channel's webhooks that were listed for something else, like sending a message,
// so channels that never had a WEBHOOKS_UPDATE since the tracker started are known too.
func (t *WebhookTracker) Observe(guildID common.ID, channelID common.ID, webhooks []discord.Webhook) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.observed[channelID] = observedChannel{guildID: guildID, webhooks: webhooks}
}

func (t *WebhookTracker) schedule(guildID common.ID, channelID common.ID, now time.Time) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if fetch, ok := t.pending[guildID]; ok {
		fetch.channels[channelID] = struct{}{}
		return
	}
	if len(t.pending) >= trackerMaxPending {
		t.dropped++
		return
	}
	t.pending[guildID] = pendingFetch{
		due:      now.Add(trackerDebounce),
		channels: map[common.ID]struct{}{channelID: {}},
	}
}

// takeDue removes and returns up to limit guilds whose wait is over, keyed by guild.
func (t *WebhookTracker) takeDue(now time.Time, limit int) map[common.ID]pendingFetch {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	due := make(map[common.ID]pendingFetch)
	for guildID, fetch := range t.pending {
		if len(due) == limit {
			break
		}
		if !fetch.due.After(now) {
			due[guildID] = fetch
			delete(t.pending, guildID)
		}
	}
	return due
}

func (t *WebhookTracker) takeObserved() (map[common.ID]observedChannel, int) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	observed, dropped := t.observed, t.dropped
	t.observed = make(map[common.ID]observedChannel)
	t.dropped = 0
	return observed, dropped
}

// Run fetches the channels whose webhooks changed and saves what was observed. The leader also
// deletes webhooks that were deleted long enough ago.
func (t *WebhookTracker) Run(ctx context.Context) {
	if t.shards.IsLeader() {
		go t.sweepDeleted(ctx)
	}

	ticker := time.NewTicker(trackerInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.tick(ctx)
		}
	}
}

func (t *WebhookTracker) tick(ctx context.Context) {
	now := time.Now().UTC()

	observed, dropped := t.takeObserved()
	if dropped != 0 {
		slog.Warn("Too many webhook changes waiting to be fetched, dropped some", slog.Int("count", dropped))
	}
	for channelID, observed := range observed {
		t.syncChannel(ctx, observed.guildID, channelID, observed.webhooks, now)
	}

	var group errgroup.Group
	group.SetLimit(trackerConcurrency)
	for guildID, fetch := range t.takeDue(now, trackerFetchesPerTick) {
		group.Go(func() error {
			t.fetchGuild(ctx, guildID, fetch.channels)
			return nil
		})
	}
	_ = group.Wait()
}

// fetchGuild lists all of the guild's webhooks. That takes Manage Webhooks in the guild, so
// without it only the channels that changed are listed, where the bot may still have it.
func (t *WebhookTracker) fetchGuild(ctx context.Context, guildID common.ID, channels map[common.ID]struct{}) {
	ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
	defer cancel()

	webhooks, err := t.rest.GetAllWebhooks(guildID, rest.WithCtx(ctx))
	if err != nil {
		switch {
		case isMissingPermissions(err):
			for channelID := range channels {
				t.fetchChannel(ctx, guildID, channelID)
			}
		case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownGuild):
			// The bot left the guild since.
		default:
			slog.Error(
				"Failed to fetch guild webhooks",
				slog.String("guild_id", guildID.String()),
				slog.Any("error", err),
			)
		}
		return
	}

	if err := t.store.SyncGuildWebhooks(ctx, guildID, webhookRows(guildID, webhooks), time.Now().UTC()); err != nil {
		slog.Error(
			"Failed to save guild webhooks",
			slog.String("guild_id", guildID.String()),
			slog.Any("error", err),
		)
	}
}

func (t *WebhookTracker) fetchChannel(ctx context.Context, guildID common.ID, channelID common.ID) {
	webhooks, err := t.rest.GetWebhooks(channelID, rest.WithCtx(ctx))
	if err != nil {
		switch {
		case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownChannel):
			t.markChannelDeleted(channelID)
		case isMissingPermissions(err):
		default:
			slog.Error(
				"Failed to fetch channel webhooks",
				slog.String("channel_id", channelID.String()),
				slog.Any("error", err),
			)
		}
		return
	}

	t.syncChannel(ctx, guildID, channelID, webhooks, time.Now().UTC())
}

func (t *WebhookTracker) syncChannel(ctx context.Context, guildID common.ID, channelID common.ID, webhooks []discord.Webhook, now time.Time) {
	ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
	defer cancel()

	if err := t.store.SyncChannelWebhooks(ctx, channelID, webhookRows(guildID, webhooks), now); err != nil {
		slog.Error(
			"Failed to save channel webhooks",
			slog.String("channel_id", channelID.String()),
			slog.Any("error", err),
		)
	}
}

func webhookRows(guildID common.ID, webhooks []discord.Webhook) []model.GuildWebhook {
	rows := make([]model.GuildWebhook, len(webhooks))
	for i, webhook := range webhooks {
		rows[i] = model.GuildWebhookFromDiscord(guildID, webhook)
	}
	return rows
}

func isMissingPermissions(err error) bool {
	return common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeMissingAccess, rest.JSONErrorCodeLackPermissionsToPerformAction)
}

func (t *WebhookTracker) markChannelDeleted(channelID common.ID) {
	ctx, cancel := context.WithTimeout(context.Background(), trackerTimeout)
	defer cancel()

	if err := t.store.MarkChannelWebhooksDeleted(ctx, channelID, time.Now().UTC()); err != nil {
		slog.Error(
			"Failed to mark channel webhooks as deleted",
			slog.String("channel_id", channelID.String()),
			slog.Any("error", err),
		)
	}
}

func (t *WebhookTracker) sweepDeleted(ctx context.Context) {
	ticker := time.NewTicker(deletedWebhookSweep)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			deleted, err := t.store.DeleteGuildWebhooksDeletedBefore(ctx, time.Now().UTC().Add(-deletedWebhookRetention))
			if err != nil {
				slog.Error("Failed to delete old webhooks", slog.Any("error", err))
			} else if deleted != 0 {
				slog.Info("Deleted old webhooks", slog.Int64("count", deleted))
			}
		}
	}
}
