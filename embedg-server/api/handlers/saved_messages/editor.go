package saved_messages

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// saverPermissions is what the requesting user may do with the actions of a message they save to a
// server, resolving their member with their own OAuth token. It's nil for personal messages, which
// actions can't use, and for messages without actions.
func (h *SavedMessagesHandler) saverPermissions(c *fiber.Ctx, session *session.Session, guildID common.NullID, data json.RawMessage) (*actions.ActionDerivedPermissions, error) {
	if !guildID.Valid {
		return nil, nil
	}

	var msg struct {
		Actions map[string]actions.ActionSet `json:"actions"`
	}
	// Actions that don't decode can't run, so there's nothing to record for them.
	if err := json.Unmarshal(data, &msg); err != nil || len(msg.Actions) == 0 {
		return nil, nil
	}

	member, err := h.am.GetMemberForUser(c.UserContext(), session, guildID.ID)
	if err != nil {
		return nil, fmt.Errorf("Failed to get member: %w", err)
	}
	perms, err := h.actionParser.DerivePermissionsForActions(c.UserContext(), *member, guildID.ID, 0)
	if err != nil {
		return nil, fmt.Errorf("Failed to create permission context: %w", err)
	}
	return &perms, nil
}

// updatedEditorPermissions is what to record for new data of a saved message.
func (h *SavedMessagesHandler) updatedEditorPermissions(c *fiber.Ctx, session *session.Session, guildID common.NullID, messageID string, data json.RawMessage) (*actions.ActionDerivedPermissions, error) {
	saver, err := h.saverPermissions(c, session, guildID, data)
	if err != nil || saver == nil {
		return nil, err
	}

	existing, err := h.savedMessageStore.GetSavedMessageForGuild(c.UserContext(), guildID.ID, messageID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handlers.NotFound("unknown_message", "The message does not exist.")
		}
		return nil, fmt.Errorf("failed to get saved message: %w", err)
	}
	return recordEditor(existing, saver, data), nil
}

// recordEditor is the authority to record when saver saves data over existing, which is nil for a
// new message. Changed actions get the saver's alone. Unchanged ones keep what was recorded for them
// too, so that someone fixing a typo doesn't take permissions away from them, and someone with more
// permissions can add theirs by saving.
func recordEditor(existing *model.SavedMessage, saver *actions.ActionDerivedPermissions, data json.RawMessage) *actions.ActionDerivedPermissions {
	if saver == nil || existing == nil || existing.EditorPermissions == nil || !actions.SameActions(existing.Data, data) {
		return saver
	}
	merged := saver.MergedWith(*existing.EditorPermissions)
	return &merged
}
