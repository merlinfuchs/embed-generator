package event_triggers

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/disgoorg/disgo/discord"
	disrest "github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/custom_bot"
	event_triggers "github.com/merlinfuchs/embed-generator/embedg-server/manager/event_trigger"
	scheduled_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/scheduled_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type EventTriggerHandler struct {
	triggerStore store.EventTriggerStore
	am           *access.AccessManager
	planStore    store.PlanStore
	manager      *event_triggers.EventTriggerManager
	customBots   *custom_bot.CustomBotManager
	auditLog     *audit.Logger
}

func New(
	triggerStore store.EventTriggerStore,
	am *access.AccessManager,
	planStore store.PlanStore,
	manager *event_triggers.EventTriggerManager,
	customBots *custom_bot.CustomBotManager,
	auditLog *audit.Logger,
) *EventTriggerHandler {
	return &EventTriggerHandler{
		triggerStore: triggerStore,
		am:           am,
		planStore:    planStore,
		manager:      manager,
		customBots:   customBots,
		auditLog:     auditLog,
	}
}

// checkAccess is the access event triggers need. They post on their own like scheduled and sticky
// messages do, so the same capability covers them.
func (h *EventTriggerHandler) checkAccess(c *fiber.Ctx) (common.ID, error) {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return 0, err
	}
	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityScheduledMessages); err != nil {
		return 0, err
	}
	return guildID, nil
}

// checkRequest checks the channel, the custom bot and the saved message of a trigger that's about
// to be saved.
func (h *EventTriggerHandler) checkRequest(c *fiber.Ctx, features model.PlanFeatures, trigger model.EventTrigger) error {
	channel, err := h.am.CheckChannelAccessForRequestInGuild(c, trigger.ChannelID, trigger.GuildID, model.CapabilityScheduledMessages)
	if err != nil {
		return err
	}
	if err := checkChannelType(channel.Type()); err != nil {
		return err
	}

	// A disabled one can be saved while its bot or message still needs fixing.
	if !trigger.Enabled {
		return nil
	}

	if err := h.checkCustomBot(c, trigger.GuildID); err != nil {
		return err
	}

	err = h.manager.Check(c.UserContext(), trigger, features)
	if err != nil {
		if reason, ok := scheduled_messages.UserFailure(err); ok {
			return handlers.BadRequest("invalid_saved_message", reason)
		}
		return err
	}
	return nil
}

// checkCustomBot checks that the server has a custom bot that may see members join and leave. The
// main bot doesn't have the members intent, so it can't listen for them.
func (h *EventTriggerHandler) checkCustomBot(c *fiber.Ctx, guildID common.ID) error {
	client, customBot, err := h.customBots.GetRestForGuild(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get custom bot: %w", err)
	}
	if customBot == nil {
		return handlers.BadRequest("no_custom_bot", "Event triggers need a custom bot. Set one up in Server Settings first.")
	}

	app, err := client.GetCurrentApplication(disrest.WithCtx(c.UserContext()))
	if err != nil {
		return fmt.Errorf("failed to get custom bot application: %w", err)
	}
	if app.Flags&(discord.ApplicationFlagGatewayGuildMembers|discord.ApplicationFlagGatewayGuildMemberLimited) == 0 {
		return handlers.BadRequest("missing_members_intent", "Turn on the Server Members Intent on the Bot page of the Discord Developer Portal for your custom bot, then save again.")
	}
	return nil
}

// checkCurrentChannel checks access to the channel a trigger sends to before it's changed or
// deleted, so nobody without access to a channel can stop its welcome messages. A channel the bot
// can't see anymore has nothing left to protect.
func (h *EventTriggerHandler) checkCurrentChannel(c *fiber.Ctx, trigger model.EventTrigger) error {
	session := c.Locals("session").(*session.Session)
	access, err := h.am.GetChannelAccessForSession(c.UserContext(), session, trigger.ChannelID)
	if err != nil {
		return err
	}
	if !access.ChannelFound || !access.BotAccess() {
		return nil
	}
	return access.Denied(model.CapabilityScheduledMessages)
}

// checkChannelType rejects channels that can't take a message of their own, like forums.
func checkChannelType(channelType discord.ChannelType) error {
	switch channelType {
	case discord.ChannelTypeGuildText,
		discord.ChannelTypeGuildVoice,
		discord.ChannelTypeGuildNews,
		discord.ChannelTypeGuildNewsThread,
		discord.ChannelTypeGuildPublicThread,
		discord.ChannelTypeGuildPrivateThread,
		discord.ChannelTypeGuildStageVoice:
		return nil
	}
	return handlers.BadRequest("invalid_channel", "Event triggers only send to channels and threads you can chat in. For a forum, pick one of its posts.")
}

func planLimitError(features model.PlanFeatures) error {
	return handlers.Forbidden("insufficient_plan", event_triggers.PlanLimitReason(features.MaxEventTriggers))
}

// checkLimit rejects another trigger past the plan's limit.
func checkLimit(features model.PlanFeatures, existing []model.EventTrigger) error {
	if !features.CustomBot || len(existing) >= features.MaxEventTriggers {
		return planLimitError(features)
	}
	return nil
}

func saveError(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return unknownTrigger()
	}
	return err
}

func unknownTrigger() error {
	return handlers.NotFound("unknown_event_trigger", "The event trigger does not exist.")
}

func (h *EventTriggerHandler) HandleListEventTriggers(c *fiber.Ctx) error {
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	triggers, err := h.triggerStore.GetEventTriggers(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get event triggers: %w", err)
	}

	res := make([]wire.EventTriggerWire, len(triggers))
	for i, trigger := range triggers {
		res[i] = eventTriggerToWire(trigger)
	}

	return c.JSON(wire.EventTriggerListResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *EventTriggerHandler) HandleCreateEventTrigger(c *fiber.Ctx, req wire.EventTriggerSaveRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	existing, err := h.triggerStore.GetEventTriggers(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get event triggers: %w", err)
	}
	if err := checkLimit(features, existing); err != nil {
		return err
	}

	now := time.Now().UTC()
	trigger := triggerFromRequest(req, common.InternalID(), guildID, session.UserID, now)
	trigger.CreatedAt = now
	if err := h.checkRequest(c, features, trigger); err != nil {
		return err
	}

	created, err := h.triggerStore.CreateEventTrigger(c.UserContext(), trigger)
	if err != nil {
		return saveError(err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityEventTrigger, model.AuditLogActionCreated, created.ID, model.AuditLogData{Name: created.Name}))

	return c.JSON(wire.EventTriggerSaveResponseWire{
		Success: true,
		Data:    eventTriggerToWire(*created),
	})
}

func (h *EventTriggerHandler) HandleUpdateEventTrigger(c *fiber.Ctx, req wire.EventTriggerSaveRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	existing, err := h.triggerStore.GetEventTriggers(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get event triggers: %w", err)
	}

	triggerID := c.Params("triggerID")
	i := slices.IndexFunc(existing, func(other model.EventTrigger) bool { return other.ID == triggerID })
	if i < 0 {
		return unknownTrigger()
	}
	if err := h.checkCurrentChannel(c, existing[i]); err != nil {
		return err
	}

	// Like sticky messages, after a downgrade the oldest ones keep running and the others can only
	// be disabled or deleted.
	if req.Enabled {
		allowed := features.CustomBot && event_triggers.CanEnable(existing, triggerID, features.MaxEventTriggers)
		if existing[i].Enabled {
			allowed = features.CustomBot && event_triggers.WithinPlan(existing, triggerID, features.MaxEventTriggers)
		}
		if !allowed {
			return planLimitError(features)
		}
	}

	// Whoever saves it takes over the authority its actions run with, so that nobody can point
	// someone else's trigger at actions of their own.
	trigger := triggerFromRequest(req, triggerID, guildID, session.UserID, time.Now().UTC())
	if err := h.checkRequest(c, features, trigger); err != nil {
		return err
	}

	updated, err := h.triggerStore.UpdateEventTrigger(c.UserContext(), trigger)
	if err != nil {
		return saveError(err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityEventTrigger, model.AuditLogActionUpdated, updated.ID, model.AuditLogData{Name: updated.Name}))

	return c.JSON(wire.EventTriggerSaveResponseWire{
		Success: true,
		Data:    eventTriggerToWire(*updated),
	})
}

func (h *EventTriggerHandler) HandleDeleteEventTrigger(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	trigger, err := h.triggerStore.GetEventTrigger(c.UserContext(), guildID, c.Params("triggerID"))
	if err != nil {
		return saveError(err)
	}
	if err := h.checkCurrentChannel(c, *trigger); err != nil {
		return err
	}

	deleted, err := h.triggerStore.DeleteEventTrigger(c.UserContext(), guildID, trigger.ID)
	if err != nil {
		return saveError(err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityEventTrigger, model.AuditLogActionDeleted, deleted.ID, model.AuditLogData{Name: deleted.Name}))

	return c.JSON(wire.EventTriggerDeleteResponseWire{
		Success: true,
		Data:    struct{}{},
	})
}

func triggerFromRequest(req wire.EventTriggerSaveRequestWire, id string, guildID, userID common.ID, now time.Time) model.EventTrigger {
	return model.EventTrigger{
		ID:             id,
		CreatorID:      userID,
		GuildID:        guildID,
		Event:          model.EventTriggerEvent(req.Event),
		ChannelID:      req.ChannelID,
		SavedMessageID: req.SavedMessageID,
		Name:           req.Name,
		Enabled:        req.Enabled,
		UpdatedAt:      now,
	}
}

func eventTriggerToWire(trigger model.EventTrigger) wire.EventTriggerWire {
	return wire.EventTriggerWire{
		ID:              trigger.ID,
		CreatorID:       trigger.CreatorID,
		GuildID:         trigger.GuildID,
		Event:           string(trigger.Event),
		ChannelID:       trigger.ChannelID,
		SavedMessageID:  trigger.SavedMessageID,
		Name:            trigger.Name,
		Enabled:         trigger.Enabled,
		CreatedAt:       trigger.CreatedAt,
		UpdatedAt:       trigger.UpdatedAt,
		LastTriggeredAt: trigger.LastTriggeredAt,
		LastError:       trigger.LastError,
		LastErrorAt:     trigger.LastErrorAt,
	}
}
