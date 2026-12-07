package saved_messages

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type SavedMessagesHandler struct {
	savedMessageStore store.SavedMessageStore
	actionParser      *parser.ActionParser
	am                *access.AccessManager
	planStore         store.PlanStore
	auditLog          *audit.Logger
}

func New(savedMessageStore store.SavedMessageStore, actionParser *parser.ActionParser, am *access.AccessManager, planStore store.PlanStore, auditLog *audit.Logger) *SavedMessagesHandler {
	return &SavedMessagesHandler{
		savedMessageStore: savedMessageStore,
		actionParser:      actionParser,
		am:                am,
		planStore:         planStore,
		auditLog:          auditLog,
	}
}

// logGuildChange logs a change to one of a guild's saved messages. Personal saved messages aren't
// a guild's business, so they aren't logged.
func (h *SavedMessagesHandler) logGuildChange(c *fiber.Ctx, userID common.ID, guildID common.NullID, action model.AuditLogAction, message *model.SavedMessage) {
	if guildID.Valid {
		h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID.ID, userID, model.AuditLogEntitySavedMessage, action, message.ID, model.AuditLogData{Name: message.Name}))
	}
}

func (h *SavedMessagesHandler) HandleListSavedMessages(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)

	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	var messages []model.SavedMessage

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityViewSavedMessages); err != nil {
			return err
		}
		messages, err = h.savedMessageStore.GetSavedMessagesForGuild(c.UserContext(), guildID.ID)
	} else {
		messages, err = h.savedMessageStore.GetSavedMessagesForCreator(c.UserContext(), session.UserID)
	}

	if err != nil {
		slog.Error("Failed to get saved messages", slog.Any("error", err))
		return err
	}

	res := make([]wire.SavedMessageWire, len(messages))
	for i, message := range messages {
		res[i] = savedMessageModelToWire(&message)
	}

	return c.JSON(wire.SavedMessageListResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *SavedMessagesHandler) HandleCreateSavedMessage(c *fiber.Ctx, req wire.SavedMessageCreateRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityEditSavedMessages); err != nil {
			return err
		}
	}

	features, err := h.planFeatures(c.UserContext(), session.UserID, guildID)
	if err != nil {
		return err
	}
	if err := h.checkSavedMessageLimit(c.UserContext(), features, session.UserID, guildID, 1); err != nil {
		return err
	}
	if err := checkActionMessages(features, req.Data); err != nil {
		return err
	}
	editorPerms, err := h.saverPermissions(c, session, guildID, req.Data)
	if err != nil {
		return err
	}

	message, err := h.savedMessageStore.CreateSavedMessage(c.UserContext(), model.SavedMessage{
		ID:          common.InternalID(),
		CreatorID:   session.UserID,
		GuildID:     guildID,
		UpdatedAt:   time.Now().UTC(),
		Name:        req.Name,
		Description: req.Description,
		Data:        req.Data,

		EditorPermissions: editorPerms,
	})
	if err != nil {
		slog.Error("Failed to create saved message", slog.Any("error", err))
		return err
	}
	h.logGuildChange(c, session.UserID, guildID, model.AuditLogActionCreated, message)

	return c.JSON(wire.SavedMessageCreateResponseWire{
		Success: true,
		Data:    savedMessageModelToWire(message),
	})
}

func (h *SavedMessagesHandler) HandleUpdateSavedMessage(c *fiber.Ctx, req wire.SavedMessageUpdateRequestWire) error {
	session := c.Locals("session").(*session.Session)
	messageID := c.Params("messageID")
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityEditSavedMessages); err != nil {
			return err
		}
	}

	update := model.SavedMessage{
		ID:          messageID,
		CreatorID:   session.UserID,
		GuildID:     guildID,
		UpdatedAt:   time.Now().UTC(),
		Name:        req.Name,
		Description: req.Description,
		Data:        req.Data,
	}

	// Renames leave the data as it is, so there are no versions to keep.
	var keepVersions int
	if req.Data != nil {
		features, err := h.planFeatures(c.UserContext(), session.UserID, guildID)
		if err != nil {
			return err
		}
		if err := checkActionMessages(features, req.Data); err != nil {
			return err
		}
		keepVersions = features.MaxSavedMessageVersions

		update.EditorPermissions, err = h.updatedEditorPermissions(c, session, guildID, messageID, req.Data)
		if err != nil {
			return err
		}
	}

	var message *model.SavedMessage
	if guildID.Valid {
		message, err = h.savedMessageStore.UpdateSavedMessageForGuild(c.UserContext(), update, keepVersions)
	} else {
		message, err = h.savedMessageStore.UpdateSavedMessageForCreator(c.UserContext(), update, keepVersions)
	}

	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("unknown_message", "The message does not exist.")
		}
		slog.Error("Failed to update saved message", slog.Any("error", err))
		return err
	}
	h.logGuildChange(c, session.UserID, guildID, model.AuditLogActionUpdated, message)

	return c.JSON(wire.SavedMessageUpdateResponseWire{
		Success: true,
		Data:    savedMessageModelToWire(message),
	})
}

func (h *SavedMessagesHandler) HandleDeleteSavedMessage(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	messageID := c.Params("messageID")
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityEditSavedMessages); err != nil {
			return err
		}
	}

	var deleted *model.SavedMessage
	if guildID.Valid {
		deleted, err = h.savedMessageStore.DeleteSavedMessageForGuild(c.UserContext(), guildID.ID, messageID)
	} else {
		err = h.savedMessageStore.DeleteSavedMessageForCreator(c.UserContext(), session.UserID, messageID)
	}

	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("unknown_message", "The message does not exist.")
		}
		slog.Error("Failed to delete saved message", slog.Any("error", err))
		return err
	}
	h.logGuildChange(c, session.UserID, guildID, model.AuditLogActionDeleted, deleted)

	return c.JSON(wire.SavedMessageDeleteResponseWire{
		Success: true,
		Data:    struct{}{},
	})
}

func (h *SavedMessagesHandler) HandleImportSavedMessages(c *fiber.Ctx, req wire.SavedMessagesImportRequestWire) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityEditSavedMessages); err != nil {
			return err
		}
	}

	features, err := h.planFeatures(c.UserContext(), session.UserID, guildID)
	if err != nil {
		return err
	}
	if err := h.checkSavedMessageLimit(c.UserContext(), features, session.UserID, guildID, len(req.Messages)); err != nil {
		return err
	}
	editorPerms := make([]*actions.ActionDerivedPermissions, len(req.Messages))
	for i, msg := range req.Messages {
		if err := checkActionMessages(features, msg.Data); err != nil {
			return err
		}
		// Resolved before anything is created, so a failure doesn't leave half an import.
		if editorPerms[i], err = h.saverPermissions(c, session, guildID, msg.Data); err != nil {
			return err
		}
	}

	res := make([]wire.SavedMessageWire, len(req.Messages))

	for i, msg := range req.Messages {
		message, err := h.savedMessageStore.CreateSavedMessage(c.UserContext(), model.SavedMessage{
			ID:          common.InternalID(),
			CreatorID:   session.UserID,
			GuildID:     guildID,
			UpdatedAt:   time.Now().UTC(),
			Name:        msg.Name,
			Description: msg.Description,
			Data:        msg.Data,

			EditorPermissions: editorPerms[i],
		})
		if err != nil {
			slog.Error("Failed to create saved message", slog.Any("error", err))
			return err
		}
		res[i] = savedMessageModelToWire(message)
		h.logGuildChange(c, session.UserID, guildID, model.AuditLogActionImported, message)
	}

	return c.JSON(wire.SavedMessagesImportResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *SavedMessagesHandler) HandleListSavedMessageVersions(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	messageID := c.Params("messageID")
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityViewSavedMessages); err != nil {
			return err
		}
	}

	features, err := h.planFeatures(c.UserContext(), session.UserID, guildID)
	if err != nil {
		return err
	}

	var versions []model.SavedMessageVersion
	if guildID.Valid {
		versions, err = h.savedMessageStore.GetSavedMessageVersionsForGuild(c.UserContext(), guildID.ID, messageID, features.MaxSavedMessageVersions)
	} else {
		versions, err = h.savedMessageStore.GetSavedMessageVersionsForCreator(c.UserContext(), session.UserID, messageID, features.MaxSavedMessageVersions)
	}
	if err != nil {
		slog.Error("Failed to get saved message versions", slog.Any("error", err))
		return err
	}

	res := make([]wire.SavedMessageVersionWire, len(versions))
	for i, version := range versions {
		res[i] = savedMessageVersionModelToWire(&version)
	}

	return c.JSON(wire.SavedMessageVersionListResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *SavedMessagesHandler) HandleGetSavedMessageVersion(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	messageID := c.Params("messageID")
	versionID := c.Params("versionID")
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityViewSavedMessages); err != nil {
			return err
		}
	}

	features, err := h.planFeatures(c.UserContext(), session.UserID, guildID)
	if err != nil {
		return err
	}
	if features.MaxSavedMessageVersions == 0 {
		return handlers.Forbidden("insufficient_plan", "Your plan doesn't keep versions of saved messages.")
	}

	var version *model.SavedMessageVersion
	if guildID.Valid {
		version, err = h.savedMessageStore.GetSavedMessageVersionForGuild(c.UserContext(), guildID.ID, messageID, versionID)
	} else {
		version, err = h.savedMessageStore.GetSavedMessageVersionForCreator(c.UserContext(), session.UserID, messageID, versionID)
	}
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("unknown_version", "The version does not exist.")
		}
		slog.Error("Failed to get saved message version", slog.Any("error", err))
		return err
	}

	return c.JSON(wire.SavedMessageVersionGetResponseWire{
		Success: true,
		Data: wire.SavedMessageVersionDataWire{
			SavedMessageVersionWire: savedMessageVersionModelToWire(version),
			Data:                    version.Data,
		},
	})
}

// planFeatures returns the plan of the guild, or of the user for their personal messages.
func (h *SavedMessagesHandler) planFeatures(ctx context.Context, userID common.ID, guildID common.NullID) (model.PlanFeatures, error) {
	if guildID.Valid {
		return h.planStore.GetPlanFeaturesForGuild(ctx, guildID.ID)
	}
	return h.planStore.GetPlanFeaturesForUser(ctx, userID)
}

// checkSavedMessageLimit checks that adding messages stays within the plan of the guild, or of the
// user for their personal messages.
func (h *SavedMessagesHandler) checkSavedMessageLimit(ctx context.Context, features model.PlanFeatures, userID common.ID, guildID common.NullID, adding int) error {
	var existing int64
	var err error
	if guildID.Valid {
		existing, err = h.savedMessageStore.CountSavedMessagesForGuild(ctx, guildID.ID)
	} else {
		existing, err = h.savedMessageStore.CountSavedMessagesForCreator(ctx, userID)
	}
	if err != nil {
		return err
	}

	if int(existing)+adding > features.MaxSavedMessages {
		return handlers.Forbidden("insufficient_plan", "You have reached the maximum number of saved messages for your plan!")
	}
	return nil
}

// checkActionMessages checks the response messages that actions in the message carry themselves,
// that Show Form actions can open their form, and that there are no actions only a form can have.
// A saved message brings its actions along when it's sent or used as a response, so they're
// checked when it's saved like they are when a message is sent.
func checkActionMessages(features model.PlanFeatures, data json.RawMessage) error {
	if len(data) == 0 {
		return nil
	}

	var msg struct {
		Actions    map[string]actions.ActionSet `json:"actions"`
		Components json.RawMessage              `json:"components"`
	}
	// Saved messages have always been stored as they come. One whose actions don't decode can't
	// run them either, sent or as a response, so there's nothing to check.
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil
	}

	for _, actionSet := range msg.Actions {
		if err := handlers.CheckActionSetContent(actionSet, features); err != nil {
			return err
		}
	}

	// Components that don't decode can't be sent, so their actions are checked as if no select
	// had them.
	var components []actions.ComponentWithActions
	_ = json.Unmarshal(msg.Components, &components)
	return handlers.CheckMessageUserTargets(msg.Actions, components)
}

func savedMessageModelToWire(model *model.SavedMessage) wire.SavedMessageWire {
	return wire.SavedMessageWire{
		ID:          model.ID,
		CreatorID:   model.CreatorID,
		GuildID:     model.GuildID,
		UpdatedAt:   model.UpdatedAt,
		Name:        model.Name,
		Description: model.Description,
		Data:        model.Data,
	}
}

func savedMessageVersionModelToWire(model *model.SavedMessageVersion) wire.SavedMessageVersionWire {
	return wire.SavedMessageVersionWire{
		ID:        model.ID,
		CreatedAt: model.CreatedAt,
		Name:      model.Name,
	}
}
