// Package event_triggers sends the saved messages of event triggers when their event happens, like
// a member joining the server.
//
// The custom bot of the server receives the events, see custom_bot.CustomBotManager.ListenForMembers.
// The main bot doesn't have the privileged members intent and never will.
package event_triggers

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	scheduled_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/scheduled_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const (
	// How many events wait to be handled. A raid can bring in far more members than messages can
	// be sent for, the rest are dropped.
	queueSize = 256
	// How many events are handled at the same time.
	workers     = 4
	sendTimeout = 30 * time.Second
	// How long recording what happened may take, on top of the send.
	recordTimeout = 5 * time.Second
)

type deliverer interface {
	DeliverMessageWith(ctx context.Context, msg model.ScheduledMessage, extra ...scheduled_messages.ExtraTemplateData) (*discord.Message, error)
	CheckScheduledMessage(ctx context.Context, msg model.ScheduledMessage, features model.PlanFeatures) error
}

type planProvider interface {
	GetPlanFeaturesForGuild(ctx context.Context, guildID common.ID) (model.PlanFeatures, error)
}

// event is a member joining or leaving, member is only set when they joined.
type event struct {
	guildID common.ID
	kind    model.EventTriggerEvent
	user    discord.User
	member  *discord.Member
}

type EventTriggerManager struct {
	triggerStore store.EventTriggerStore
	messages     deliverer
	planStore    planProvider

	events chan event
	wg     sync.WaitGroup
}

func NewEventTriggerManager(triggerStore store.EventTriggerStore, messages deliverer, planStore planProvider) *EventTriggerManager {
	return &EventTriggerManager{
		triggerStore: triggerStore,
		messages:     messages,
		planStore:    planStore,
		events:       make(chan event, queueSize),
	}
}

// Run handles events until ctx is done, and returns once the ones being handled are done too.
func (m *EventTriggerManager) Run(ctx context.Context) {
	for range workers {
		m.wg.Add(1)
		go func() {
			defer m.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case e := <-m.events:
					// A message Discord already got still gets recorded.
					m.handle(context.WithoutCancel(ctx), e)
				}
			}
		}()
	}
	m.wg.Wait()
}

func (m *EventTriggerManager) OnMemberJoin(_ common.ID, member discord.Member) {
	m.enqueue(event{
		guildID: member.GuildID,
		kind:    model.EventTriggerEventMemberJoin,
		user:    member.User,
		member:  &member,
	})
}

func (m *EventTriggerManager) OnMemberLeave(_ common.ID, guildID common.ID, user discord.User) {
	m.enqueue(event{
		guildID: guildID,
		kind:    model.EventTriggerEventMemberLeave,
		user:    user,
	})
}

// enqueue never blocks, it's called from the gateway's read loop.
func (m *EventTriggerManager) enqueue(e event) {
	select {
	case m.events <- e:
	default:
		slog.Warn(
			"Too many events waiting, dropping one",
			slog.String("guild_id", e.guildID.String()),
			slog.String("event", string(e.kind)),
		)
	}
}

func (m *EventTriggerManager) handle(ctx context.Context, e event) {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	triggers, err := m.triggerStore.GetEnabledEventTriggersForEvent(ctx, e.guildID, e.kind)
	if err != nil {
		slog.Error("Failed to get event triggers", slog.Any("error", err), slog.String("guild_id", e.guildID.String()))
		return
	}

	for _, trigger := range triggers {
		if err := m.run(ctx, trigger, e); err != nil {
			slog.Error(
				"Failed to run event trigger",
				slog.Any("error", err),
				slog.String("event_trigger_id", trigger.ID),
			)
		}
	}
}

func (m *EventTriggerManager) run(ctx context.Context, trigger model.EventTrigger, e event) error {
	now := time.Now().UTC()

	allowed, features, err := m.withinPlan(ctx, trigger)
	if err != nil {
		return err
	}
	if !allowed {
		return m.stop(ctx, trigger, PlanLimitReason(features.MaxEventTriggers), now)
	}

	_, err = m.messages.DeliverMessageWith(ctx, asScheduledMessage(trigger), func(src template.Source) template.ContextProvider {
		return template.NewMemberEventProvider(src, e.guildID, e.user, e.member)
	})
	if err != nil {
		// Unlike sticky messages, a trigger that failed for a moment isn't tried again. The member
		// already joined and a late welcome would only confuse.
		if reason, ok := scheduled_messages.UserFailure(err); ok {
			return m.stop(ctx, trigger, reason, now)
		}
		return fmt.Errorf("failed to send event trigger message: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if err := m.triggerStore.RecordEventTriggerRun(ctx, trigger, now); err != nil {
		return fmt.Errorf("failed to record event trigger run: %w", err)
	}
	return nil
}

func (m *EventTriggerManager) stop(ctx context.Context, trigger model.EventTrigger, reason string, now time.Time) error {
	slog.Info(
		"Stopping event trigger",
		slog.String("reason", reason),
		slog.String("event_trigger_id", trigger.ID),
	)

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	if err := m.triggerStore.StopEventTrigger(ctx, trigger, reason, now); err != nil {
		return fmt.Errorf("failed to stop event trigger: %w", err)
	}
	return nil
}

// withinPlan reports whether the guild's plan still covers the trigger. After a downgrade the
// oldest ones keep running.
func (m *EventTriggerManager) withinPlan(ctx context.Context, trigger model.EventTrigger) (bool, model.PlanFeatures, error) {
	features, err := m.planStore.GetPlanFeaturesForGuild(ctx, trigger.GuildID)
	if err != nil {
		return false, features, fmt.Errorf("could not get plan features: %w", err)
	}
	if !features.CustomBot {
		return false, features, nil
	}

	all, err := m.triggerStore.GetEventTriggers(ctx, trigger.GuildID)
	if err != nil {
		return false, features, fmt.Errorf("failed to get event triggers: %w", err)
	}

	return WithinPlan(all, trigger.ID, features.MaxEventTriggers), features, nil
}

// PlanLimitReason tells the user how many event triggers their plan allows.
func PlanLimitReason(max int) string {
	switch max {
	case 0:
		return "Event triggers need a plan with a custom bot."
	case 1:
		return "Your plan allows 1 event trigger."
	}
	return fmt.Sprintf("Your plan allows %d event triggers.", max)
}

// CanEnable reports whether the trigger with id can be turned on without going past a plan that
// allows max, counting every other one that's on.
func CanEnable(all []model.EventTrigger, id string, max int) bool {
	enabled := 0
	for _, other := range all {
		if other.ID != id && other.Enabled {
			enabled++
		}
	}
	return enabled < max
}

// WithinPlan reports whether a plan that allows max event triggers covers the one with id, among
// all of its guild's, oldest first.
func WithinPlan(all []model.EventTrigger, id string, max int) bool {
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

// Check checks that the saved message of a trigger can be sent, as far as that works without
// sending it. UserFailure of the scheduled messages says whether the user can fix an error.
func (m *EventTriggerManager) Check(ctx context.Context, trigger model.EventTrigger, features model.PlanFeatures) error {
	return m.messages.CheckScheduledMessage(ctx, asScheduledMessage(trigger), features)
}

func asScheduledMessage(trigger model.EventTrigger) model.ScheduledMessage {
	return model.ScheduledMessage{
		ID:             trigger.ID,
		CreatorID:      trigger.CreatorID,
		GuildID:        trigger.GuildID,
		ChannelID:      trigger.ChannelID,
		SavedMessageID: trigger.SavedMessageID,
	}
}
