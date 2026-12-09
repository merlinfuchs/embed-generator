package parser

import (
	"context"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type recordingActionSetStore struct {
	store.MessageActionSetStore
	created []model.MessageActionSet
}

func (s *recordingActionSetStore) DeleteMessageActionSetsForMessage(context.Context, common.ID) error {
	return nil
}

func (s *recordingActionSetStore) CreateMessageActionSet(_ context.Context, set model.MessageActionSet) (*model.MessageActionSet, error) {
	s.created = append(s.created, set)
	return &set, nil
}

// The action sets run their texts with the engine of the message they were written in.
func TestCreateActionsForMessageTakesVariables(t *testing.T) {
	sets := &recordingActionSetStore{}
	p := &ActionParser{actionSetStore: sets}
	msg := &actions.MessageWithActions{
		Variables: actions.VariablesExpr,
		Actions:   map[string]actions.ActionSet{"a": {}, "b": {Variables: actions.VariablesLegacy}},
	}

	if err := p.CreateActionsForMessage(context.Background(), msg, actions.ActionDerivedPermissions{}, 1, false); err != nil {
		t.Fatal(err)
	}
	if len(sets.created) != 2 {
		t.Fatalf("created %d action sets", len(sets.created))
	}
	for _, set := range sets.created {
		if set.Actions.Variables != actions.VariablesExpr {
			t.Fatalf("action set %s has variables %q", set.SetID, set.Actions.Variables)
		}
	}
}
