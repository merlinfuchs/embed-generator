package sticky_messages

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	scheduled_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/scheduled_message"
	sticky_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/sticky_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type StickyMessageHandler struct {
	stickyStore store.StickyMessageStore
	am          *access.AccessManager
	planStore   store.PlanStore
	manager     *sticky_messages.StickyMessageManager
	auditLog    *audit.Logger
}

func New(stickyStore store.StickyMessageStore, am *access.AccessManager, planStore store.PlanStore, manager *sticky_messages.StickyMessageManager, auditLog *audit.Logger) *StickyMessageHandler {
	return &StickyMessageHandler{
		stickyStore: stickyStore,
		am:          am,
		planStore:   planStore,
		manager:     manager,
		auditLog:    auditLog,
	}
}

// checkAccess is the access sticky messages need. They post on their own like scheduled messages
// do, so the same capability covers both.
func (h *StickyMessageHandler) checkAccess(c *fiber.Ctx) (common.ID, error) {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return 0, err
	}
	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityScheduledMessages); err != nil {
		return 0, err
	}
	return guildID, nil
}

// checkRequest checks the channel and saved message of a sticky message that's about to be saved.
func (h *StickyMessageHandler) checkRequest(c *fiber.Ctx, features model.PlanFeatures, sticky model.StickyMessage) error {
	channel, err := h.am.CheckChannelAccessForRequestInGuild(c, sticky.ChannelID, sticky.GuildID, model.CapabilityScheduledMessages)
	if err != nil {
		return err
	}
	if err := checkChannelType(channel.Type()); err != nil {
		return err
	}

	// A disabled one can be saved while its message still needs fixing.
	if !sticky.Enabled {
		return nil
	}

	err = h.manager.Check(c.UserContext(), sticky, features)
	if errors.Is(err, sticky_messages.ErrPoll) {
		return handlers.BadRequest("invalid_saved_message", sticky_messages.ErrPoll.Message)
	}
	if err != nil {
		if reason, ok := scheduled_messages.UserFailure(err); ok {
			return handlers.BadRequest("invalid_saved_message", reason)
		}
		return err
	}
	return nil
}

// checkCurrentChannels checks access to the channels a sticky message is in before it's changed
// or deleted. Either one deletes its posted message there, which nobody without access to the
// channel may do. A channel the bot can't see anymore has nothing left to protect, and must not
// keep the sticky message from being deleted.
func (h *StickyMessageHandler) checkCurrentChannels(c *fiber.Ctx, sticky model.StickyMessage) error {
	session := c.Locals("session").(*session.Session)
	for _, channelID := range []common.ID{sticky.ChannelID, sticky.MessageChannelID.ID} {
		if channelID == 0 {
			continue
		}
		access, err := h.am.GetChannelAccessForSession(c.UserContext(), session, channelID)
		if err != nil {
			return err
		}
		if !access.ChannelFound || !access.BotAccess() {
			continue
		}
		if err := access.Denied(model.CapabilityScheduledMessages); err != nil {
			return err
		}
	}
	return nil
}

// checkChannelType rejects channels without messages of their own to stay below, like forums.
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
	return handlers.BadRequest("invalid_channel", "Sticky messages only work in channels and threads you can chat in. For a forum, pick one of its posts.")
}

// checkLimit rejects another sticky message past the plan's limit.
func checkLimit(features model.PlanFeatures, existing []model.StickyMessage) error {
	if len(existing) >= features.MaxStickyMessages {
		return handlers.Forbidden("insufficient_plan", sticky_messages.PlanLimitReason(features.MaxStickyMessages))
	}
	return nil
}

func saveError(err error) error {
	switch {
	case errors.Is(err, store.ErrAlreadyExists):
		return handlers.BadRequest("channel_taken", "This channel already has a sticky message.")
	case errors.Is(err, store.ErrNotFound):
		return unknownSticky()
	}
	return err
}

func unknownSticky() error {
	return handlers.NotFound("unknown_sticky_message", "The sticky message does not exist.")
}

func (h *StickyMessageHandler) HandleListStickyMessages(c *fiber.Ctx) error {
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	messages, err := h.stickyStore.GetStickyMessages(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get sticky messages: %w", err)
	}

	res := make([]wire.StickyMessageWire, len(messages))
	for i, msg := range messages {
		res[i] = stickyMessageToWire(msg)
	}

	return c.JSON(wire.StickyMessageListResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *StickyMessageHandler) HandleCreateStickyMessage(c *fiber.Ctx, req wire.StickyMessageSaveRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	existing, err := h.stickyStore.GetStickyMessages(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get sticky messages: %w", err)
	}
	if err := checkLimit(features, existing); err != nil {
		return err
	}

	now := time.Now().UTC()
	sticky := stickyFromRequest(req, common.InternalID(), guildID, session.UserID, now)
	sticky.CreatedAt = now
	if err := h.checkRequest(c, features, sticky); err != nil {
		return err
	}

	created, err := h.stickyStore.CreateStickyMessage(c.UserContext(), sticky)
	if err != nil {
		return saveError(err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityStickyMessage, model.AuditLogActionCreated, created.ID, model.AuditLogData{Name: created.Name}))

	return c.JSON(wire.StickyMessageSaveResponseWire{
		Success: true,
		Data:    stickyMessageToWire(*created),
	})
}

func (h *StickyMessageHandler) HandleUpdateStickyMessage(c *fiber.Ctx, req wire.StickyMessageSaveRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	existing, err := h.stickyStore.GetStickyMessages(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("failed to get sticky messages: %w", err)
	}

	stickyID := c.Params("stickyID")
	i := slices.IndexFunc(existing, func(other model.StickyMessage) bool { return other.ID == stickyID })
	if i < 0 {
		return unknownSticky()
	}
	if err := h.checkCurrentChannels(c, existing[i]); err != nil {
		return err
	}

	// After a downgrade there can be more than the plan allows. The oldest ones keep running,
	// the others can't be enabled but can still be disabled or deleted. Turning on a paused one
	// also needs room next to the ones running, or it would stop a newer one.
	if req.Enabled {
		allowed := sticky_messages.WithinPlan(existing, stickyID, features.MaxStickyMessages)
		if !existing[i].Enabled {
			allowed = allowed && sticky_messages.CanEnable(existing, stickyID, features.MaxStickyMessages)
		}
		if !allowed {
			return handlers.Forbidden("insufficient_plan", sticky_messages.PlanLimitReason(features.MaxStickyMessages))
		}
	}

	// Whoever saves it takes over the authority its actions run with, so that nobody can point
	// someone else's sticky message at actions of their own.
	sticky := stickyFromRequest(req, stickyID, guildID, session.UserID, time.Now().UTC())
	if err := h.checkRequest(c, features, sticky); err != nil {
		return err
	}

	updated, err := h.stickyStore.UpdateStickyMessage(c.UserContext(), sticky)
	if err != nil {
		return saveError(err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityStickyMessage, model.AuditLogActionUpdated, updated.ID, model.AuditLogData{Name: updated.Name}))

	return c.JSON(wire.StickyMessageSaveResponseWire{
		Success: true,
		Data:    stickyMessageToWire(*updated),
	})
}

// HandleDeleteStickyMessage also deletes the posted message, which would otherwise be left behind.
func (h *StickyMessageHandler) HandleDeleteStickyMessage(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := h.checkAccess(c)
	if err != nil {
		return err
	}

	sticky, err := h.stickyStore.GetStickyMessage(c.UserContext(), guildID, c.Params("stickyID"))
	if err != nil {
		return saveError(err)
	}
	if err := h.checkCurrentChannels(c, *sticky); err != nil {
		return err
	}

	deleted, err := h.stickyStore.DeleteStickyMessage(c.UserContext(), guildID, sticky.ID)
	if err != nil {
		return saveError(err)
	}
	h.manager.RemovePosted(c.UserContext(), *deleted)
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, session.UserID, model.AuditLogEntityStickyMessage, model.AuditLogActionDeleted, deleted.ID, model.AuditLogData{Name: deleted.Name}))

	return c.JSON(wire.StickyMessageDeleteResponseWire{
		Success: true,
		Data:    struct{}{},
	})
}

func stickyFromRequest(req wire.StickyMessageSaveRequestWire, id string, guildID, userID common.ID, now time.Time) model.StickyMessage {
	return model.StickyMessage{
		ID:             id,
		CreatorID:      userID,
		GuildID:        guildID,
		ChannelID:      req.ChannelID,
		SavedMessageID: req.SavedMessageID,
		Name:           req.Name,
		Cooldown:       time.Duration(req.CooldownSeconds) * time.Second,
		Enabled:        req.Enabled,
		// Saved changes show right away.
		RepostPending: req.Enabled,
		UpdatedAt:     now,
	}
}

func stickyMessageToWire(msg model.StickyMessage) wire.StickyMessageWire {
	return wire.StickyMessageWire{
		ID:              msg.ID,
		CreatorID:       msg.CreatorID,
		GuildID:         msg.GuildID,
		ChannelID:       msg.ChannelID,
		SavedMessageID:  msg.SavedMessageID,
		Name:            msg.Name,
		CooldownSeconds: int(msg.Cooldown / time.Second),
		Enabled:         msg.Enabled,
		CreatedAt:       msg.CreatedAt,
		UpdatedAt:       msg.UpdatedAt,
		LastPostedAt:    msg.LastPostedAt,
		LastError:       msg.LastError,
		LastErrorAt:     msg.LastErrorAt,
	}
}
