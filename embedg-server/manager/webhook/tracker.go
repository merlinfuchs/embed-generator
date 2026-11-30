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
	// WEBHOOKS_UPDATE only says which channel changed, so the channel's webhooks are fetched. Tools
	// like Discohook create and edit several webhooks in a row, which this folds into one fetch.
	trackerDebounce = 5 * time.Second
	trackerInterval = time.Second
	// At most this many fetches a second per instance, so a burst of webhook changes can't take
	// much of the bot's global rate limit from sending messages.
	trackerFetchesPerTick = 10
	trackerConcurrency    = 5
	// Channels waiting past this are dropped, the next change in them fetches them again.
	trackerMaxPending = 100_000
	trackerTimeout    = 15 * time.Second

	// Deleted webhooks are kept this long so who created them can still be looked up.
	deletedWebhookRetention = 365 * 24 * time.Hour
	deletedWebhookSweep     = 6 * time.Hour
)

type pendingFetch struct {
	guildID common.ID
	due     time.Time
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

	mutex    sync.Mutex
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
		delete(t.pending, e.ChannelID)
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

	if _, ok := t.pending[channelID]; ok {
		return
	}
	if len(t.pending) >= trackerMaxPending {
		t.dropped++
		return
	}
	t.pending[channelID] = pendingFetch{guildID: guildID, due: now.Add(trackerDebounce)}
}

// takeDue removes and returns up to limit channels whose debounce is over, keyed by channel.
func (t *WebhookTracker) takeDue(now time.Time, limit int) map[common.ID]pendingFetch {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	due := make(map[common.ID]pendingFetch)
	for channelID, fetch := range t.pending {
		if len(due) == limit {
			break
		}
		if !fetch.due.After(now) {
			due[channelID] = fetch
			delete(t.pending, channelID)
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
		t.sync(ctx, observed.guildID, channelID, observed.webhooks, now)
	}

	var group errgroup.Group
	group.SetLimit(trackerConcurrency)
	for channelID, fetch := range t.takeDue(now, trackerFetchesPerTick) {
		group.Go(func() error {
			t.fetch(ctx, fetch.guildID, channelID)
			return nil
		})
	}
	_ = group.Wait()
}

func (t *WebhookTracker) fetch(ctx context.Context, guildID common.ID, channelID common.ID) {
	ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
	defer cancel()

	webhooks, err := t.rest.GetWebhooks(channelID, rest.WithCtx(ctx))
	if err != nil {
		switch {
		case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownChannel):
			t.markChannelDeleted(channelID)
		case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeMissingAccess, rest.JSONErrorCodeLackPermissionsToPerformAction):
			// Listing webhooks takes Manage Webhooks, which the bot doesn't have in every channel.
		default:
			slog.Error(
				"Failed to fetch channel webhooks",
				slog.String("channel_id", channelID.String()),
				slog.Any("error", err),
			)
		}
		return
	}

	t.sync(ctx, guildID, channelID, webhooks, time.Now().UTC())
}

func (t *WebhookTracker) sync(ctx context.Context, guildID common.ID, channelID common.ID, webhooks []discord.Webhook, now time.Time) {
	ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
	defer cancel()

	rows := make([]model.GuildWebhook, len(webhooks))
	for i, webhook := range webhooks {
		rows[i] = model.GuildWebhookFromDiscord(guildID, channelID, webhook)
	}

	if err := t.store.SyncChannelWebhooks(ctx, channelID, rows, now); err != nil {
		slog.Error(
			"Failed to save channel webhooks",
			slog.String("channel_id", channelID.String()),
			slog.Any("error", err),
		)
	}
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
