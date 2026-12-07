package scheduled_messages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/webhook"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"golang.org/x/sync/errgroup"
	"gopkg.in/guregu/null.v4"
)

// How long a due message keeps being retried on transient failures before
// it moves on to the next run, or is disabled after its last date.
const sendRetryWindow = 30 * time.Minute

// How long recording a run may take, on top of the time the run had.
const recordTimeout = 5 * time.Second

// How many due messages are sent at the same time. Messages that all come due at once, like every
// cron set for the top of the hour, shouldn't wait for each other, but sending them all at once
// would just pile up on the database and Discord's rate limits.
const maxConcurrentSends = 16

type ScheduledMessageManager struct {
	scheduledMessageStore store.ScheduledMessageStore
	savedMessageStore     store.SavedMessageStore
	kvEntryStore          store.KVEntryStore
	actionParser          *parser.ActionParser
	webhookManager        *webhook.WebhookManager
	guildState            *guildstate.Provider
	rest                  rest.Rest
	planStore             store.PlanStore
	shards                common.Shards
	auditLog              *audit.Logger
}

func NewScheduledMessageManager(
	scheduledMessageStore store.ScheduledMessageStore,
	savedMessageStore store.SavedMessageStore,
	kvEntryStore store.KVEntryStore,
	actionParser *parser.ActionParser,
	webhookManager *webhook.WebhookManager,
	guildState *guildstate.Provider,
	rest rest.Rest,
	planStore store.PlanStore,
	shards common.Shards,
	auditLog *audit.Logger,
) *ScheduledMessageManager {
	m := &ScheduledMessageManager{
		scheduledMessageStore: scheduledMessageStore,
		savedMessageStore:     savedMessageStore,
		kvEntryStore:          kvEntryStore,
		actionParser:          actionParser,
		webhookManager:        webhookManager,
		guildState:            guildState,
		rest:                  rest,
		planStore:             planStore,
		shards:                shards,
		auditLog:              auditLog,
	}

	return m
}

func (m *ScheduledMessageManager) Run(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.processDueScheduledMessages(ctx)
		}
	}
}

// processDueScheduledMessages sends the messages that are due on our shards and returns once all
// of them are done. The next tick only starts after that, otherwise a message that is still
// sending would be due again and sent twice.
func (m *ScheduledMessageManager) processDueScheduledMessages(ctx context.Context) {
	scheduledMessages, err := m.scheduledMessageStore.GetDueScheduledMessages(ctx, time.Now().UTC())
	if err != nil {
		slog.Error(
			"Failed to retrieve scheduled messages",
			slog.Any("error", err),
		)
		return
	}

	var g errgroup.Group
	g.SetLimit(maxConcurrentSends)
	for _, scheduledMessage := range scheduledMessages {
		// Shutting down only stops new sends. Canceling one Discord already got would
		// leave it due, and it would go out again after the restart.
		if ctx.Err() != nil {
			break
		}
		// Another instance owns the shard this guild is on and will send it.
		if !m.shards.Owns(scheduledMessage.GuildID) {
			continue
		}

		g.Go(func() error {
			err := m.processScheduledMessage(context.WithoutCancel(ctx), scheduledMessage)
			if err != nil {
				slog.Error(
					"Failed to process scheduled message",
					slog.Any("error", err),
					slog.String("scheduled_message_id", scheduledMessage.ID),
				)
			}
			return nil
		})
	}
	g.Wait()
}

func (m *ScheduledMessageManager) processScheduledMessage(ctx context.Context, scheduledMessage model.ScheduledMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	now := time.Now().UTC()

	// The due query doesn't filter on end_at, so rows past it end up here and get
	// disabled instead of staying enabled without ever sending again.
	if scheduledMessage.EndAt.Valid && scheduledMessage.NextAt.After(scheduledMessage.EndAt.Time) {
		return m.record(ctx, scheduledMessage, model.ScheduledMessageRun{
			NextAt:             scheduledMessage.NextAt,
			LastError:          scheduledMessage.LastError,
			LastErrorAt:        scheduledMessage.LastErrorAt,
			LastCrosspostError: scheduledMessage.LastCrosspostError,
			UpdatedAt:          now,
		})
	}

	var failure null.String
	messageID, sendErr := m.SendScheduledMessage(ctx, scheduledMessage)
	if sendErr != nil {
		outcome, reason := classifyFailure(sendErr)
		if outcome == outcomeRetry && now.Sub(scheduledMessage.NextAt) < sendRetryWindow {
			slog.Warn(
				"Failed to send scheduled message, retrying on next tick",
				slog.Any("error", sendErr),
				slog.String("scheduled_message_id", scheduledMessage.ID),
			)
			return nil
		}

		slog.Error(
			"Failed to send scheduled message",
			slog.Any("error", sendErr),
			slog.String("scheduled_message_id", scheduledMessage.ID),
		)
		if outcome == outcomeStop {
			return m.stop(ctx, scheduledMessage, reason, now)
		}
		failure = null.StringFrom(reason)
	}

	run := model.ScheduledMessageRun{UpdatedAt: now}
	if failure.Valid {
		run.LastError = failure
		run.LastErrorAt = null.TimeFrom(now)
	} else {
		run.LastSentAt = null.TimeFrom(now)
		if scheduledMessage.Crosspost {
			run.LastCrosspostError = m.crosspost(ctx, scheduledMessage, messageID)
		}
	}

	if scheduledMessage.OnDates() {
		// After the last date there is nothing left to send.
		run.NextAt = scheduledMessage.NextAt
		if next, ok := NextDate(scheduledMessage.RunTimes, now); ok {
			run.NextAt, run.Enabled = next, true
		}
		return m.record(ctx, scheduledMessage, run)
	}

	nextAt, err := ScheduleOf(scheduledMessage).Next(now)
	if err != nil {
		// Leaving next_at in the past would send it again on every tick.
		slog.Error(
			"Failed to compute next run of scheduled message",
			slog.Any("error", err),
			slog.String("scheduled_message_id", scheduledMessage.ID),
		)
		return m.stop(ctx, scheduledMessage, "The schedule is invalid.", now)
	}

	run.NextAt = nextAt
	// A next run past the end date never comes, so the schedule is over.
	run.Enabled = !scheduledMessage.EndAt.Valid || !nextAt.After(scheduledMessage.EndAt.Time)
	return m.record(ctx, scheduledMessage, run)
}

func (m *ScheduledMessageManager) record(ctx context.Context, scheduledMessage model.ScheduledMessage, run model.ScheduledMessageRun) error {
	// A run that used up its time sending still has to be recorded, or it's sent again.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	err := m.scheduledMessageStore.RecordScheduledMessageRun(ctx, scheduledMessage.GuildID, scheduledMessage.ID, run)
	if err != nil {
		return fmt.Errorf("failed to record run of scheduled message: %w", err)
	}
	return nil
}

// stop disables a scheduled message that can't run anymore and keeps the reason for the user.
func (m *ScheduledMessageManager) stop(ctx context.Context, scheduledMessage model.ScheduledMessage, reason string, now time.Time) error {
	slog.Info(
		"Stopping scheduled message",
		slog.String("reason", reason),
		slog.String("scheduled_message_id", scheduledMessage.ID),
	)
	return m.record(ctx, scheduledMessage, model.ScheduledMessageRun{
		NextAt:      scheduledMessage.NextAt,
		LastError:   null.StringFrom(reason),
		LastErrorAt: null.TimeFrom(now),
		UpdatedAt:   now,
	})
}

// channelGone checks against the Discord API whether the channel really doesn't exist
// or is inaccessible. A cache miss alone is not proof: the cache lookup fails on timeouts too.
func (m *ScheduledMessageManager) channelGone(ctx context.Context, channelID common.ID) bool {
	_, err := m.rest.GetChannel(channelID, rest.WithCtx(ctx))
	return common.IsDiscordRestErrorCode(
		err,
		rest.JSONErrorCodeUnknownChannel,
		rest.JSONErrorCodeUnknownGuild,
		rest.JSONErrorCodeMissingAccess,
	)
}

// loadedMessage is the saved message of a scheduled message, with what its last editor may do.
type loadedMessage struct {
	*actions.MessageWithActions
	editorPermissions *actions.ActionDerivedPermissions
}

// loadMessage reads the saved message of a scheduled message and the templates it can use, whose
// lookups report failures on our side to templateSource.
func (m *ScheduledMessageManager) loadMessage(ctx context.Context, scheduledMessage model.ScheduledMessage, features model.PlanFeatures, templateSource template.Source) (*loadedMessage, *template.TemplateContext, error) {
	savedMsg, err := m.savedMessageStore.GetSavedMessageForGuild(ctx, scheduledMessage.GuildID, scheduledMessage.SavedMessageID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil, stopWith("The saved message was deleted.")
		}
		return nil, nil, fmt.Errorf("failed to get saved message from scheduled message: %w", err)
	}

	templates := template.NewContext(
		"SCHEDULED_MESSAGE", features.MaxTemplateOps,
		template.NewGuildProvider(templateSource, scheduledMessage.GuildID, nil),
		template.NewChannelProvider(templateSource, scheduledMessage.ChannelID, nil),
		template.NewKVProvider(templateSource, scheduledMessage.GuildID, m.kvEntryStore, features.MaxKVKeys),
	)

	data := &actions.MessageWithActions{}
	err = json.Unmarshal([]byte(savedMsg.Data), data)
	if err != nil {
		return nil, nil, skipWith("The saved message is invalid: "+err.Error(), err)
	}

	// The plan may have shrunk since the message was saved.
	for _, actionSet := range data.Actions {
		if len(actionSet.Actions) > features.MaxActionsPerComponent {
			return nil, nil, skipWith(fmt.Sprintf("Your plan allows up to %d actions per component.", features.MaxActionsPerComponent), nil)
		}
	}
	return &loadedMessage{MessageWithActions: data, editorPermissions: savedMsg.EditorPermissions}, templates, nil
}

// CheckScheduledMessage checks that the saved message of a scheduled message can be sent, as far
// as that works without sending it. Its templates are only parsed, running them can change KV
// entries.
func (m *ScheduledMessageManager) CheckScheduledMessage(ctx context.Context, scheduledMessage model.ScheduledMessage, features model.PlanFeatures) error {
	loaded, templates, err := m.loadMessage(ctx, scheduledMessage, features, template.NewSource(ctx, m.guildState))
	if err != nil {
		return err
	}
	data := loaded.MessageWithActions
	if err := templates.CheckMessage(data); err != nil {
		return skipWith("Template error: "+err.Error(), err)
	}
	if _, err := m.actionParser.ParseMessageComponents(data.Components, true); err != nil {
		return skipWith("Invalid components: "+err.Error(), err)
	}
	return nil
}

func (m *ScheduledMessageManager) SendScheduledMessage(ctx context.Context, scheduledMessage model.ScheduledMessage) (common.ID, error) {
	features, err := m.planStore.GetPlanFeaturesForGuild(ctx, scheduledMessage.GuildID)
	if err != nil {
		return 0, fmt.Errorf("could not get plan features: %w", err)
	}

	templateSource := template.NewSource(ctx, m.guildState)
	loaded, templates, err := m.loadMessage(ctx, scheduledMessage, features, templateSource)
	if err != nil {
		return 0, err
	}
	data := loaded.MessageWithActions

	if err := templates.ParseAndExecuteMessage(data); err != nil {
		// Unless a lookup behind the template failed, it fails the same way on the next try.
		if internalErr := templateSource.Err(); internalErr != nil {
			return 0, fmt.Errorf("failed to parse and execute message template: %w", internalErr)
		}
		return 0, skipWith("Template error: "+err.Error(), err)
	}

	params := discord.WebhookMessageCreate{
		Username:        data.Username,
		AvatarURL:       data.AvatarURL,
		AllowedMentions: data.AllowedMentions,
		ThreadName:      scheduledMessage.ThreadName.String,
		Flags:           data.Flags,
	}
	// Discord rejects content and embeds on a components v2 message.
	if !data.ComponentsV2Enabled() {
		params.Content = data.Content
		params.Embeds = data.DiscordEmbeds(actions.SendTime(scheduledMessage.MessageID))
		params.TTS = data.TTS
	}

	params.Components, err = m.actionParser.ParseMessageComponents(data.Components, true)
	if err != nil {
		return 0, skipWith("Invalid components: "+err.Error(), err)
	}

	params.Poll, err = data.PollForSend(scheduledMessage.MessageID.Valid)
	if err != nil {
		return 0, skipWith("Invalid poll: "+err.Error(), err)
	}

	// Actions carry the authority of the creator and the last editor, so resolve both before sending.
	// Without the members the message would go out with empty permissions attached to its actions.
	hasActions := len(data.Actions) != 0

	var creator, editor *discord.Member
	if hasActions {
		creator, err = m.author(ctx, scheduledMessage.GuildID, scheduledMessage.CreatorID, "The member who created it left the server.")
		if err != nil {
			return 0, err
		}

		// Without a recorded editor the actions get no permissions.
		switch editorID := scheduledMessage.EditorID; {
		case editorID.Valid && editorID.ID == scheduledMessage.CreatorID:
			editor = creator
		case editorID.Valid:
			editor, err = m.author(ctx, scheduledMessage.GuildID, editorID.ID, "The member who last saved it left the server. Save it again to resume it.")
			if err != nil {
				return 0, err
			}
		}
	}

	var msg *discord.Message
	if scheduledMessage.MessageID.Valid {
		update := discord.WebhookMessageUpdate{
			Content:         &params.Content,
			Embeds:          &params.Embeds,
			Components:      &params.Components,
			AllowedMentions: params.AllowedMentions,
			Flags:           data.EditFlags(),
		}
		msg, err = m.webhookManager.UpdateMessageAsSender(ctx, scheduledMessage.ChannelID, scheduledMessage.MessageID.ID, scheduledMessage.MessageWebhookID, update)
	} else {
		msg, err = m.webhookManager.SendMessageToChannel(ctx, scheduledMessage.ChannelID, params)
	}
	if err != nil {
		if errors.Is(err, webhook.ErrChannelNotFound) {
			if m.channelGone(ctx, scheduledMessage.ChannelID) {
				return 0, stopWith("The channel was deleted.")
			}
			return 0, fmt.Errorf("channel not in cache: %w", err)
		}

		// Another user's message is one the custom bot sent before it was replaced by another bot.
		if errors.Is(err, webhook.ErrMessageNotEditable) || common.IsDiscordRestErrorCode(
			err,
			rest.JSONErrorCodeUnknownMessage,
			rest.JSONErrorCodeCannotEditMessageAuthoredByAnotherUser,
		) {
			return 0, stopWith("The message it edits was deleted or can't be edited anymore.")
		}

		if common.IsDiscordRestErrorCode(
			err,
			rest.JSONErrorCodeUnknownChannel,
			rest.JSONErrorCodeUnknownGuild,
			rest.JSONErrorCodeMissingAccess,
			rest.JSONErrorCodeLackPermissionsToPerformAction,
		) {
			return 0, stopWith("Embed Generator can't access the channel anymore.")
		}

		return 0, fmt.Errorf("failed to send or edit message: %w", err)
	}

	// The message is out at this point, failures below must not trigger a resend.
	// Test sends from the editor have no scheduled message yet.
	source := model.MessageSourceScheduledTest
	if scheduledMessage.ID != "" {
		source = model.MessageSourceScheduledMessage
	}
	entry := audit.MessageEntry(scheduledMessage.GuildID, scheduledMessage.CreatorID, scheduledMessage.MessageID.Valid, msg, source)
	entry.TargetID = null.NewString(scheduledMessage.ID, scheduledMessage.ID != "")
	m.auditLog.Log(ctx, entry)

	if !hasActions {
		// An edited message may still have the action sets of what it was before.
		if scheduledMessage.MessageID.Valid {
			if err := m.actionParser.DeleteActionsForMessage(ctx, msg.ID); err != nil {
				slog.Error(
					"Failed to delete actions of edited scheduled message",
					slog.Any("error", err),
					slog.String("scheduled_message_id", scheduledMessage.ID),
				)
			}
		}
		return msg.ID, nil
	}

	permContext, err := m.actionPermissions(ctx, scheduledMessage, creator, editor, loaded.editorPermissions)
	if err != nil {
		slog.Error(
			"Failed to create permission context for scheduled message actions",
			slog.Any("error", err),
			slog.String("scheduled_message_id", scheduledMessage.ID),
		)
		return msg.ID, nil
	}

	err = m.actionParser.CreateActionsForMessage(ctx, data.Actions, permContext, msg.ID, false)
	if err != nil {
		slog.Error(
			"Failed to create actions for scheduled message",
			slog.Any("error", err),
			slog.String("scheduled_message_id", scheduledMessage.ID),
		)
	}

	return msg.ID, nil
}

// author resolves a member whose authority the actions of a scheduled message need, and stops the
// scheduled message with leftReason when they're gone.
func (m *ScheduledMessageManager) author(ctx context.Context, guildID common.ID, userID common.ID, leftReason string) (*discord.Member, error) {
	member, err := m.rest.GetMember(guildID, userID, rest.WithCtx(ctx))
	if err != nil {
		if common.IsDiscordRestErrorCode(
			err,
			rest.JSONErrorCodeUnknownMember,
			rest.JSONErrorCodeUnknownGuild,
			rest.JSONErrorCodeMissingAccess,
		) {
			return nil, stopWith(leftReason)
		}
		return nil, fmt.Errorf("failed to get member of scheduled message: %w", err)
	}
	return member, nil
}

// actionPermissions is what the actions of a sent scheduled message may do: only what its creator,
// whoever last saved it and whoever last saved the actions of its saved message all may. editor is
// nil when the scheduled message has none recorded.
func (m *ScheduledMessageManager) actionPermissions(
	ctx context.Context,
	scheduledMessage model.ScheduledMessage,
	creator *discord.Member,
	editor *discord.Member,
	savedMessageEditor *actions.ActionDerivedPermissions,
) (actions.ActionDerivedPermissions, error) {
	perms, err := m.actionParser.DerivePermissionsForActions(ctx, *creator, scheduledMessage.GuildID, scheduledMessage.ChannelID)
	if err != nil {
		return actions.ActionDerivedPermissions{}, err
	}

	var editorPerms *actions.ActionDerivedPermissions
	switch {
	case editor == creator:
		editorPerms = &perms
	case editor != nil:
		derived, err := m.actionParser.DerivePermissionsForActions(ctx, *editor, scheduledMessage.GuildID, scheduledMessage.ChannelID)
		if err != nil {
			return actions.ActionDerivedPermissions{}, err
		}
		editorPerms = &derived
	}

	return perms.LimitedBy(editorPerms).LimitedBy(savedMessageEditor), nil
}

// How long publishing a sent message may take. Past Discord's limit of 10 per hour in a channel the
// rate limiter waits for much longer, which must not hold up the other due messages.
const crosspostTimeout = 5 * time.Second

// crosspost publishes a sent message to the servers following its channel and returns why it
// couldn't, if it couldn't.
func (m *ScheduledMessageManager) crosspost(ctx context.Context, scheduledMessage model.ScheduledMessage, messageID common.ID) null.String {
	ctx, cancel := context.WithTimeout(ctx, crosspostTimeout)
	defer cancel()

	err := m.webhookManager.CrosspostMessage(ctx, scheduledMessage.GuildID, scheduledMessage.ChannelID, messageID)
	reason := crosspostFailure(err)
	if reason.Valid {
		slog.Warn(
			"Failed to publish scheduled message",
			slog.Any("error", err),
			slog.String("scheduled_message_id", scheduledMessage.ID),
		)
	}
	return reason
}

// crosspostFailure explains to the user why publishing failed, invalid when it didn't.
func crosspostFailure(err error) null.String {
	switch {
	case err == nil || common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeMessageAlreadyCrossposted):
		return null.String{}
	case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeCannotExecuteActionOnThisChannelType):
		return null.StringFrom("The channel isn't an announcement channel anymore.")
	case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeMissingAccess, rest.JSONErrorCodeLackPermissionsToPerformAction):
		return null.StringFrom("Embed Generator needs the Manage Messages permission in the channel to publish it.")
	// Past the limit the rate limiter waits until the timeout instead of failing.
	case errors.Is(err, context.DeadlineExceeded) || common.IsDiscordRestStatusCode(err, http.StatusTooManyRequests):
		return null.StringFrom("Discord didn't publish it in time, it only allows publishing 10 messages per hour in a channel.")
	default:
		return null.StringFrom("Publishing failed because of a temporary error.")
	}
}

func (m *ScheduledMessageManager) OnEvent(event bot.Event) {
	_, ok := event.(*events.GuildChannelDelete)
	if !ok {
		return
	}

	// TODO: Disable scheduled messages for the channel
}
