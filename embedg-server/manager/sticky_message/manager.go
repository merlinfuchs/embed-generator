// Package sticky_messages keeps sticky messages at the bottom of their channels.
//
// A message sent in the channel of a sticky message checks the channel, which posts it again if it
// isn't the last message anymore. It's also checked when it's loaded or saved, so one buried while
// no instance was looking after it moves too.
package sticky_messages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	scheduled_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/scheduled_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const (
	tickInterval = time.Second
	// How often the list of sticky messages is read again. They're saved through whichever
	// instance serves the request, so this is how long the one posting them takes to notice.
	refreshInterval = 5 * time.Second

	// How long after a temporary failure it's tried again.
	retryInterval = time.Minute

	// How many channels are worked on at the same time.
	maxConcurrentChecks = 8
	// How many checks start per second. Each one reads the channel with the main bot's token,
	// which shares Discord's global limit of 50 requests a second with everything else the bot
	// does. Past this, checks wait their turn and sticky messages take longer to move.
	maxChecksPerSecond = 10
	checkTimeout       = 30 * time.Second
	recordTimeout      = 5 * time.Second
)

type channelClient interface {
	GetChannel(channelID common.ID, opts ...rest.RequestOpt) (discord.Channel, error)
}

type deliverer interface {
	DeliverMessage(ctx context.Context, msg model.ScheduledMessage) (*discord.Message, error)
	CheckScheduledMessage(ctx context.Context, msg model.ScheduledMessage, features model.PlanFeatures) error
}

type deleter interface {
	DeleteMessage(ctx context.Context, channelID common.ID, messageID common.ID, webhookID common.NullID) error
}

type actionDeleter interface {
	DeleteActionsForMessage(ctx context.Context, messageID common.ID) error
}

type planProvider interface {
	GetPlanFeaturesForGuild(ctx context.Context, guildID common.ID) (model.PlanFeatures, error)
}

// state is what this instance remembers about a sticky message between checks.
type state struct {
	id        string
	guildID   common.ID
	updatedAt time.Time

	// nextCheck is zero while it waits for a message in its channel.
	nextCheck time.Time
	busy      bool
	// notified is set by a message event that arrived while a check was running, which may have
	// read the channel before the message was in it.
	notified bool
	// saved is set by a save while a check was running, which may have read it before the save.
	saved bool
}

type StickyMessageManager struct {
	stickyStore       store.StickyMessageStore
	savedMessageStore store.SavedMessageStore
	messages          deliverer
	webhooks          deleter
	actions           actionDeleter
	rest              channelClient
	planStore         planProvider
	shards            common.Shards
	// channels is told which channels have a sticky message, so their message events get through.
	channels *ChannelFilter

	mu sync.Mutex
	// states is keyed by channel, a channel has at most one sticky message.
	states map[common.ID]*state
	wake   chan struct{}
}

func NewStickyMessageManager(
	stickyStore store.StickyMessageStore,
	savedMessageStore store.SavedMessageStore,
	messages deliverer,
	webhooks deleter,
	actions actionDeleter,
	rest channelClient,
	planStore planProvider,
	shards common.Shards,
	channels *ChannelFilter,
) *StickyMessageManager {
	return &StickyMessageManager{
		stickyStore:       stickyStore,
		savedMessageStore: savedMessageStore,
		messages:          messages,
		webhooks:          webhooks,
		actions:           actions,
		rest:              rest,
		planStore:         planStore,
		shards:            shards,
		channels:          channels,
		states:            make(map[common.ID]*state),
		wake:              make(chan struct{}, 1),
	}
}

// Run checks the sticky messages of our shards until ctx is done, and returns once the checks
// that are running are done too.
func (m *StickyMessageManager) Run(ctx context.Context) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	var wg sync.WaitGroup
	defer wg.Wait()

	slots := make(chan struct{}, maxConcurrentChecks)
	var refreshedAt time.Time
	// The checks left to start until the next tick, a second away.
	budget := maxChecksPerSecond

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			budget = maxChecksPerSecond
		case <-m.wake:
		}

		now := time.Now()
		if now.Sub(refreshedAt) >= refreshInterval {
			if err := m.refresh(ctx, now); err != nil {
				slog.Error("Failed to retrieve sticky messages", slog.Any("error", err))
			}
			refreshedAt = now
		}

		taken := m.takeDue(now, slots, budget)
		budget -= len(taken)

		for _, due := range taken {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-slots }()

				// Shutting down only stops new checks. A message Discord already got has to be
				// recorded, or it's posted again after the restart.
				m.run(context.WithoutCancel(ctx), due)
			}()
		}
	}
}

// refresh reads which sticky messages this instance looks after.
func (m *StickyMessageManager) refresh(ctx context.Context, now time.Time) error {
	messages, err := m.stickyStore.GetEnabledStickyMessages(ctx)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	states := make(map[common.ID]*state, len(messages))
	for _, msg := range messages {
		if !m.shards.Owns(msg.GuildID) {
			continue
		}

		s, ok := m.states[msg.ChannelID]
		if !ok || s.id != msg.ID {
			s = &state{id: msg.ID, guildID: msg.GuildID, nextCheck: now}
		}
		// New or saved again, so it's looked at right away. A check that's running may have read
		// it before the save, so it's looked at again once that's done.
		if !s.updatedAt.Equal(msg.UpdatedAt) {
			s.updatedAt = msg.UpdatedAt
			s.nextCheck = now
			s.saved = s.saved || s.busy
		}
		states[msg.ChannelID] = s
	}
	m.states = states

	channels := make(map[common.ID]struct{}, len(states))
	for id := range states {
		channels[id] = struct{}{}
	}
	m.channels.set(channels)
	return nil
}

type dueCheck struct {
	state   *state
	guildID common.ID
	id      string
}

// takeDue marks the sticky messages that are due as busy and returns them, as many as there are
// free slots and at most limit. The longest waiting come first, so a busy deployment doesn't
// starve any.
func (m *StickyMessageManager) takeDue(now time.Time, slots chan struct{}, limit int) []dueCheck {
	m.mu.Lock()
	defer m.mu.Unlock()

	var waiting []*state
	for _, s := range m.states {
		if !s.busy && !s.nextCheck.IsZero() && !s.nextCheck.After(now) {
			waiting = append(waiting, s)
		}
	}
	slices.SortFunc(waiting, func(a, b *state) int { return a.nextCheck.Compare(b.nextCheck) })

	var due []dueCheck
	for _, s := range waiting {
		if len(due) >= limit {
			return due
		}
		select {
		case slots <- struct{}{}:
		default:
			return due
		}
		s.busy = true
		s.notified = false
		due = append(due, dueCheck{state: s, guildID: s.guildID, id: s.id})
	}
	return due
}

func (m *StickyMessageManager) run(ctx context.Context, due dueCheck) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	result, err := m.check(ctx, due.guildID, due.id, time.Now().UTC())
	if err != nil {
		slog.Error(
			"Failed to keep sticky message at the bottom",
			slog.Any("error", err),
			slog.String("sticky_message_id", due.id),
		)
	}
	m.finish(due.state, result, err, time.Now())
}

// finish schedules the next check of a sticky message.
func (m *StickyMessageManager) finish(s *state, result checkResult, err error, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s.busy = false
	switch {
	case s.saved:
		// A save posts it right away, even during the wait between posts.
		s.saved = false
		s.nextCheck = now.Add(tickInterval)
	case err != nil:
		s.nextCheck = now.Add(retryInterval)
	case result.wait > 0:
		s.nextCheck = now.Add(result.wait)
	case s.notified:
		// The check may have read the channel before the message that came in during it.
		s.nextCheck = now.Add(tickInterval)
	default:
		s.nextCheck = time.Time{}
	}
}

// OnEvent checks a channel right away when something is sent in it.
func (m *StickyMessageManager) OnEvent(event bot.Event) {
	e, ok := event.(*events.GuildMessageCreate)
	if !ok {
		return
	}
	m.notify(e.ChannelID, time.Now())
}

func (m *StickyMessageManager) notify(channelID common.ID, now time.Time) {
	m.mu.Lock()
	s, ok := m.states[channelID]
	if ok {
		s.notified = true
		// A check that's waiting out a cooldown or a failure is already scheduled for the
		// right time, it only gets pulled forward when it was waiting for a message.
		if s.nextCheck.IsZero() {
			s.nextCheck = now
		}
	}
	m.mu.Unlock()

	if ok {
		select {
		case m.wake <- struct{}{}:
		default:
		}
	}
}

// checkResult is what a check found, for deciding when to look again.
type checkResult struct {
	// wait is how long is left of the cooldown before it can be posted again.
	wait time.Duration
}

// check posts a sticky message again if something was sent after it.
func (m *StickyMessageManager) check(ctx context.Context, guildID common.ID, id string, now time.Time) (checkResult, error) {
	// Read fresh, the list this instance works from may be a few seconds old.
	sticky, err := m.stickyStore.GetStickyMessage(ctx, guildID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return checkResult{}, nil
		}
		return checkResult{}, fmt.Errorf("failed to get sticky message: %w", err)
	}
	if !sticky.Enabled {
		return checkResult{}, nil
	}

	posted := sticky.MessageID.Valid && sticky.MessageChannelID.Valid && sticky.MessageChannelID.ID == sticky.ChannelID
	if posted && !sticky.RepostPending {
		behind, err := m.buried(ctx, *sticky)
		if err != nil {
			if channelGone(err) {
				return checkResult{}, m.stop(ctx, *sticky, "The channel was deleted or Embed Generator can't see it anymore.", now)
			}
			return checkResult{}, fmt.Errorf("failed to get channel: %w", err)
		}
		if !behind {
			return checkResult{}, nil
		}
		if sticky.LastPostedAt.Valid {
			if wait := sticky.LastPostedAt.Time.Add(sticky.Cooldown).Sub(now); wait > 0 {
				return checkResult{wait: wait}, nil
			}
		}
	}

	return m.post(ctx, *sticky, now)
}

// buried reports whether something was sent in the channel after the sticky message.
func (m *StickyMessageManager) buried(ctx context.Context, sticky model.StickyMessage) (bool, error) {
	channel, err := m.rest.GetChannel(sticky.ChannelID, rest.WithCtx(ctx))
	if err != nil {
		return false, err
	}

	messageChannel, ok := channel.(discord.MessageChannel)
	if !ok {
		return false, nil
	}
	// IDs grow over time. The last message ID stays when that message is deleted, so it can be
	// older than the sticky message but never wrongly newer.
	last := messageChannel.LastMessageID()
	return last != nil && *last > sticky.MessageID.ID, nil
}

func (m *StickyMessageManager) post(ctx context.Context, sticky model.StickyMessage, now time.Time) (checkResult, error) {
	allowed, features, err := m.withinPlan(ctx, sticky)
	if err != nil {
		return checkResult{}, err
	}
	if !allowed {
		return checkResult{}, m.stop(ctx, sticky, PlanLimitReason(features.MaxStickyMessages), now)
	}

	// The saved message may have gained a poll since the sticky message was saved.
	if err := m.checkNoPoll(ctx, sticky); err != nil {
		return m.failed(ctx, sticky, err, now)
	}

	msg, err := m.messages.DeliverMessage(ctx, asScheduledMessage(sticky))
	if err != nil {
		return m.failed(ctx, sticky, err, now)
	}

	var webhookID common.NullID
	if msg.WebhookID != nil {
		webhookID = common.NullID{ID: *msg.WebhookID, Valid: true}
	}

	// The message is out, so recording it gets its own time.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	recorded, err := m.stickyStore.RecordStickyMessagePost(ctx, sticky, msg.ID, webhookID, time.Now().UTC())
	if err != nil {
		// The update may have gone through with only its reply lost, and then the new message is
		// the one to keep.
		recorded = m.recordedPost(ctx, sticky, msg.ID)
		if !recorded {
			m.remove(ctx, sticky.ID, sticky.ChannelID, msg.ID, webhookID)
			return checkResult{}, fmt.Errorf("failed to record posted sticky message: %w", err)
		}
	}
	if !recorded {
		// Nothing would ever remove a message nobody remembers. The sticky message was changed or
		// deleted while posting.
		m.remove(ctx, sticky.ID, sticky.ChannelID, msg.ID, webhookID)
		return checkResult{}, nil
	}

	// Only after the new one is out, a failed send leaves the old one in place.
	m.RemovePosted(ctx, sticky)
	return checkResult{}, nil
}

// recordedPost reports whether the sticky message has messageID as its posted message.
func (m *StickyMessageManager) recordedPost(ctx context.Context, sticky model.StickyMessage, messageID common.ID) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	current, err := m.stickyStore.GetStickyMessage(ctx, sticky.GuildID, sticky.ID)
	return err == nil && current.MessageID.Valid && current.MessageID.ID == messageID
}

// failed stops a sticky message that can't be posted until someone fixes it, and has the others
// tried again later.
func (m *StickyMessageManager) failed(ctx context.Context, sticky model.StickyMessage, err error, now time.Time) (checkResult, error) {
	if errors.Is(err, ErrPoll) {
		return checkResult{}, m.stop(ctx, sticky, ErrPoll.Message, now)
	}
	if reason, ok := scheduled_messages.UserFailure(err); ok {
		// Its actions use the permissions of whoever saved it last, not of whoever created it.
		if reason == scheduled_messages.CreatorLeftReason {
			reason = "The member who last saved it left the server."
		}
		return checkResult{}, m.stop(ctx, sticky, reason, now)
	}
	return checkResult{}, fmt.Errorf("failed to post sticky message: %w", err)
}

func (m *StickyMessageManager) stop(ctx context.Context, sticky model.StickyMessage, reason string, now time.Time) error {
	slog.Info(
		"Stopping sticky message",
		slog.String("reason", reason),
		slog.String("sticky_message_id", sticky.ID),
	)

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	if err := m.stickyStore.StopStickyMessage(ctx, sticky, reason, now); err != nil {
		return fmt.Errorf("failed to stop sticky message: %w", err)
	}
	return nil
}

// withinPlan reports whether the guild's plan still covers a sticky message. After a downgrade
// the oldest ones keep running.
func (m *StickyMessageManager) withinPlan(ctx context.Context, sticky model.StickyMessage) (bool, model.PlanFeatures, error) {
	features, err := m.planStore.GetPlanFeaturesForGuild(ctx, sticky.GuildID)
	if err != nil {
		return false, features, fmt.Errorf("could not get plan features: %w", err)
	}

	all, err := m.stickyStore.GetStickyMessages(ctx, sticky.GuildID)
	if err != nil {
		return false, features, fmt.Errorf("failed to get sticky messages: %w", err)
	}

	return WithinPlan(all, sticky.ID, features.MaxStickyMessages), features, nil
}

// PlanLimitReason tells the user how many sticky messages their plan allows.
func PlanLimitReason(max int) string {
	if max == 1 {
		return "Your plan allows 1 sticky message."
	}
	return fmt.Sprintf("Your plan allows %d sticky messages.", max)
}

// CanEnable reports whether the sticky message with id can be turned on without going past a
// plan that allows max, counting every other one that's on.
func CanEnable(all []model.StickyMessage, id string, max int) bool {
	enabled := 0
	for _, other := range all {
		if other.ID != id && other.Enabled {
			enabled++
		}
	}
	return enabled < max
}

// WithinPlan reports whether a plan that allows max sticky messages covers the one with id, among
// all of its guild's, oldest first. After a downgrade the oldest enabled ones keep running.
func WithinPlan(all []model.StickyMessage, id string, max int) bool {
	older := 0
	for _, other := range all {
		if other.ID == id {
			break
		}
		if other.Enabled {
			older++
		}
	}
	return older < max
}

// RemovePosted deletes the message a sticky message currently has in a channel, if it has one.
// Failing to is only logged, there is nothing the sticky message could do about it.
func (m *StickyMessageManager) RemovePosted(ctx context.Context, sticky model.StickyMessage) {
	if !sticky.MessageID.Valid || !sticky.MessageChannelID.Valid {
		return
	}
	m.remove(ctx, sticky.ID, sticky.MessageChannelID.ID, sticky.MessageID.ID, sticky.MessageWebhookID)
}

func (m *StickyMessageManager) remove(ctx context.Context, stickyID string, channelID common.ID, messageID common.ID, webhookID common.NullID) {
	if err := m.webhooks.DeleteMessage(ctx, channelID, messageID, webhookID); err != nil {
		slog.Warn(
			"Failed to delete sticky message from channel",
			slog.Any("error", err),
			slog.String("sticky_message_id", stickyID),
		)
		return
	}
	// Every post has its own action sets, which would pile up otherwise.
	if err := m.actions.DeleteActionsForMessage(ctx, messageID); err != nil {
		slog.Error(
			"Failed to delete actions of sticky message",
			slog.Any("error", err),
			slog.String("sticky_message_id", stickyID),
		)
	}
}

// Check checks that the saved message of a sticky message can be posted, as far as that works
// without posting it. UserFailure of the scheduled messages says whether the user can fix an
// error.
func (m *StickyMessageManager) Check(ctx context.Context, sticky model.StickyMessage, features model.PlanFeatures) error {
	if err := m.messages.CheckScheduledMessage(ctx, asScheduledMessage(sticky), features); err != nil {
		return err
	}
	return m.checkNoPoll(ctx, sticky)
}

// ErrPoll rejects saved messages with a poll, posting one again would start it over without its
// votes.
var ErrPoll = common.NewUserError("A message with a poll can't be sticky, posting it again would lose the votes.")

func (m *StickyMessageManager) checkNoPoll(ctx context.Context, sticky model.StickyMessage) error {
	saved, err := m.savedMessageStore.GetSavedMessageForGuild(ctx, sticky.GuildID, sticky.SavedMessageID)
	if err != nil {
		// A deleted saved message is reported by the send, with a better reason.
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("failed to get saved message: %w", err)
	}

	data := actions.MessageWithActions{}
	// An invalid saved message is reported by the send too.
	if err := json.Unmarshal([]byte(saved.Data), &data); err != nil {
		return nil
	}
	if data.Poll != nil {
		return ErrPoll
	}
	return nil
}

// asScheduledMessage is a sticky message the way the scheduled messages send it.
func asScheduledMessage(sticky model.StickyMessage) model.ScheduledMessage {
	return model.ScheduledMessage{
		ID:             sticky.ID,
		CreatorID:      sticky.CreatorID,
		GuildID:        sticky.GuildID,
		ChannelID:      sticky.ChannelID,
		SavedMessageID: sticky.SavedMessageID,
	}
}

func channelGone(err error) bool {
	return common.IsDiscordRestErrorCode(
		err,
		rest.JSONErrorCodeUnknownChannel,
		rest.JSONErrorCodeUnknownGuild,
		rest.JSONErrorCodeMissingAccess,
	)
}
