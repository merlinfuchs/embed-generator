package webhook

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/jellydator/ttlcache/v3"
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
	// At most this many requests a second per instance, so a burst of webhook changes can't take
	// much of the bot's global rate limit from sending messages.
	trackerRequestsPerTick = 10
	trackerConcurrency     = 5
	// Guilds waiting past this are dropped, the next change in them fetches them again.
	trackerMaxPending = 100_000
	trackerTimeout    = 15 * time.Second

	// Listing webhooks takes Manage Webhooks. Guilds and channels that don't give the bot that
	// are remembered for a while, so their changes don't send a request that fails again. Failed
	// requests count towards Discord's invalid request limit.
	noAccessTTL      = time.Hour
	noAccessCapacity = 100_000

	// Deleted webhooks are kept this long so who created them can still be looked up.
	deletedWebhookRetention = 365 * 24 * time.Hour
	deletedWebhookSweep     = 6 * time.Hour
)

type pendingFetch struct {
	due time.Time
	// channels changed during the wait. Their webhooks are listed one by one when the bot can't
	// list the guild's.
	channels []common.ID
}

type dueFetch struct {
	guildID  common.ID
	channels []common.ID
}

type observedChannel struct {
	guildID  common.ID
	webhooks []discord.Webhook
	seen     time.Time
}

// WebhookTracker keeps the guild_webhooks table in sync with Discord. WEBHOOKS_UPDATE only reaches
// the instance with the guild's shard, so each change is fetched once.
type WebhookTracker struct {
	rest   rest.Rest
	store  store.GuildWebhookStore
	shards common.Shards

	noGuildAccess   *ttlcache.Cache[common.ID, struct{}]
	noChannelAccess *ttlcache.Cache[common.ID, struct{}]

	mutex   sync.Mutex
	pending map[common.ID]*pendingFetch
	// queue holds the pending guilds in the order they're due. Every wait is equally long, so
	// that's the order they were scheduled in.
	queue    []common.ID
	observed map[common.ID]observedChannel
	dropped  int
}

func NewWebhookTracker(rest rest.Rest, store store.GuildWebhookStore, shards common.Shards) *WebhookTracker {
	return &WebhookTracker{
		rest:            rest,
		store:           store,
		shards:          shards,
		noGuildAccess:   newNoAccessCache(),
		noChannelAccess: newNoAccessCache(),
		pending:         make(map[common.ID]*pendingFetch),
		observed:        make(map[common.ID]observedChannel),
	}
}

func newNoAccessCache() *ttlcache.Cache[common.ID, struct{}] {
	cache := ttlcache.New(
		ttlcache.WithTTL[common.ID, struct{}](noAccessTTL),
		ttlcache.WithCapacity[common.ID, struct{}](noAccessCapacity),
		// Changes in the guild would otherwise keep the entry alive, and the bot would never
		// notice it was given the permission.
		ttlcache.WithDisableTouchOnHit[common.ID, struct{}](),
	)
	go cache.Start()
	return cache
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
	case *events.GuildLeave:
		t.markGuildDeleted(e.GuildID)
	}
}

// Observe saves a channel's webhooks that were listed for something else, like sending a message,
// so channels that never had a WEBHOOKS_UPDATE since the tracker started are known too.
func (t *WebhookTracker) Observe(guildID common.ID, channelID common.ID, webhooks []discord.Webhook) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.observed[channelID] = observedChannel{guildID: guildID, webhooks: webhooks, seen: time.Now().UTC()}
}

func (t *WebhookTracker) schedule(guildID common.ID, channelID common.ID, now time.Time) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if fetch, ok := t.pending[guildID]; ok {
		if !slices.Contains(fetch.channels, channelID) {
			fetch.channels = append(fetch.channels, channelID)
		}
		return
	}
	if len(t.pending) >= trackerMaxPending {
		t.dropped++
		return
	}
	t.pending[guildID] = &pendingFetch{due: now.Add(trackerDebounce), channels: []common.ID{channelID}}
	t.queue = append(t.queue, guildID)
}

// requeue schedules the channels of a guild found to deny listing its webhooks, so they go
// through the request budget instead of all at once. They're due right away, but wait for the
// guilds queued before them.
func (t *WebhookTracker) requeue(guildID common.ID, channels []common.ID, now time.Time) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if fetch, ok := t.pending[guildID]; ok {
		for _, channelID := range channels {
			if !slices.Contains(fetch.channels, channelID) {
				fetch.channels = append(fetch.channels, channelID)
			}
		}
		return
	}
	t.pending[guildID] = &pendingFetch{due: now, channels: channels}
	t.queue = append(t.queue, guildID)
}

// takeDue removes and returns the guilds whose wait is over, as long as their requests fit in
// budget. A guild that costs more than the whole budget is still taken on its own, so it can't
// hold up the ones behind it.
func (t *WebhookTracker) takeDue(now time.Time, budget int) []dueFetch {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	var due []dueFetch
	for len(t.queue) != 0 {
		guildID := t.queue[0]
		fetch := t.pending[guildID]
		if fetch.due.After(now) {
			break
		}
		cost := t.requestCost(guildID, fetch.channels)
		if cost > budget && len(due) != 0 {
			break
		}
		budget -= cost

		t.queue = t.queue[1:]
		delete(t.pending, guildID)
		due = append(due, dueFetch{guildID: guildID, channels: fetch.channels})
	}

	// Maps don't shrink, so a burst would otherwise keep its memory for good.
	if len(t.pending) == 0 {
		t.pending = make(map[common.ID]*pendingFetch)
		t.queue = nil
	}
	return due
}

// requestCost is how many requests fetching the guild takes: one guild list, or one list per
// changed channel for guilds that don't let the bot list theirs.
func (t *WebhookTracker) requestCost(guildID common.ID, channels []common.ID) int {
	if !t.noGuildAccess.Has(guildID) {
		return 1
	}
	cost := 0
	for _, channelID := range channels {
		if !t.noChannelAccess.Has(channelID) {
			cost++
		}
	}
	return cost
}

func (t *WebhookTracker) takeObserved() map[common.ID]observedChannel {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	observed := t.observed
	t.observed = make(map[common.ID]observedChannel)
	return observed
}

func (t *WebhookTracker) takeDropped() int {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	dropped := t.dropped
	t.dropped = 0
	return dropped
}

// Run fetches the guilds whose webhooks changed and saves what was observed. The leader also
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

	if dropped := t.takeDropped(); dropped != 0 {
		slog.Warn("Too many webhook changes waiting to be fetched, dropped some", slog.Int("count", dropped))
	}

	// Observed lists are older than anything fetched below, so they're saved first.
	var observedGroup errgroup.Group
	observedGroup.SetLimit(trackerConcurrency)
	for channelID, observed := range t.takeObserved() {
		observedGroup.Go(func() error {
			ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
			defer cancel()

			t.syncChannel(ctx, observed.guildID, channelID, observed.webhooks, observed.seen)
			return nil
		})
	}
	_ = observedGroup.Wait()

	var fetchGroup errgroup.Group
	fetchGroup.SetLimit(trackerConcurrency)
	for _, fetch := range t.takeDue(now, trackerRequestsPerTick) {
		fetchGroup.Go(func() error {
			t.fetchGuild(ctx, fetch.guildID, fetch.channels)
			return nil
		})
	}
	_ = fetchGroup.Wait()
}

// fetchGuild lists all of the guild's webhooks. That takes Manage Webhooks in the guild, so
// without it only the channels that changed are listed, where the bot may still have it.
func (t *WebhookTracker) fetchGuild(ctx context.Context, guildID common.ID, channels []common.ID) {
	if t.noGuildAccess.Has(guildID) {
		t.fetchChannels(ctx, guildID, channels)
		return
	}

	ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
	defer cancel()

	webhooks, err := t.rest.GetAllWebhooks(guildID, rest.WithCtx(ctx))
	if err != nil {
		switch {
		case isMissingPermissions(err):
			t.noGuildAccess.Set(guildID, struct{}{}, ttlcache.DefaultTTL)
			t.requeue(guildID, channels, time.Now())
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

func (t *WebhookTracker) fetchChannels(ctx context.Context, guildID common.ID, channels []common.ID) {
	for _, channelID := range channels {
		if !t.noChannelAccess.Has(channelID) {
			t.fetchChannel(ctx, guildID, channelID)
		}
	}
}

func (t *WebhookTracker) fetchChannel(ctx context.Context, guildID common.ID, channelID common.ID) {
	ctx, cancel := context.WithTimeout(ctx, trackerTimeout)
	defer cancel()

	webhooks, err := t.rest.GetWebhooks(channelID, rest.WithCtx(ctx))
	if err != nil {
		switch {
		case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownChannel):
			t.markChannelDeleted(channelID)
		case isMissingPermissions(err):
			t.noChannelAccess.Set(channelID, struct{}{}, ttlcache.DefaultTTL)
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
	if err := t.store.SyncChannelWebhooks(ctx, channelID, webhookRows(guildID, webhooks), now); err != nil {
		slog.Error(
			"Failed to save channel webhooks",
			slog.String("channel_id", channelID.String()),
			slog.Any("error", err),
		)
	}
}

// markChannelDeleted marks all of the channel's webhooks as deleted, which is what syncing an
// empty list does.
func (t *WebhookTracker) markChannelDeleted(channelID common.ID) {
	ctx, cancel := context.WithTimeout(context.Background(), trackerTimeout)
	defer cancel()

	t.syncChannel(ctx, 0, channelID, nil, time.Now().UTC())
}

// markGuildDeleted marks all of the guild's webhooks as deleted when the bot leaves it, so they're
// deleted a year later like any other.
func (t *WebhookTracker) markGuildDeleted(guildID common.ID) {
	ctx, cancel := context.WithTimeout(context.Background(), trackerTimeout)
	defer cancel()

	if err := t.store.SyncGuildWebhooks(ctx, guildID, nil, time.Now().UTC()); err != nil {
		slog.Error(
			"Failed to mark guild webhooks as deleted",
			slog.String("guild_id", guildID.String()),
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
