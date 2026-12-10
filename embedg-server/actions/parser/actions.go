package parser

import (
	"context"
	"fmt"

	"log/slog"

	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

// CreateActionsForMessage stores the action sets of a sent message. They take the message's
// variables, so their texts use the same engine as the message they were written in.
func (m *ActionParser) CreateActionsForMessage(ctx context.Context, msg *actions.MessageWithActions, derivedPerms actions.ActionDerivedPermissions, messageID common.ID, ephemeral bool) error {
	err := m.actionSetStore.DeleteMessageActionSetsForMessage(ctx, messageID)
	if err != nil {
		slog.Error("Failed to delete message action sets", slog.Any("error", err))
	}

	for actionSetID, actionSet := range msg.Actions {
		actionSet.Variables = msg.Variables
		_, err = m.actionSetStore.CreateMessageActionSet(ctx, model.MessageActionSet{
			ID:                 common.InternalID(),
			MessageID:          messageID,
			SetID:              actionSetID,
			Actions:            actionSet,
			DerivedPermissions: &derivedPerms,
			Ephemeral:          ephemeral,
		})
		if err != nil {
			slog.Error("Failed to insert message action set", slog.Any("error", err))
		}
	}
	return nil
}

func (m *ActionParser) RetrieveActionsForMessage(ctx context.Context, messageID common.ID) (map[string]actions.ActionSet, error) {
	rows, err := m.actionSetStore.GetMessageActionSets(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("Failed to get message action sets: %w", err)
	}

	res := make(map[string]actions.ActionSet, len(rows))

	for _, row := range rows {
		res[row.SetID] = row.Actions
	}

	return res, nil
}

func (m *ActionParser) DeleteActionsForMessage(ctx context.Context, messageID common.ID) error {
	return m.actionSetStore.DeleteMessageActionSetsForMessage(ctx, messageID)
}
