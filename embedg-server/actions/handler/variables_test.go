package handler

import (
	"context"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const buttonInteraction = `{"id":"1","application_id":"2","type":3,"token":"t","version":1,
	"guild_id":"6","channel":{"id":"4","type":0,"guild_id":"6","name":"c"},"member":{"user":{"id":"7","username":"u"},"roles":[],"permissions":"0"},
	"data":{"component_type":2,"custom_id":"action:a"},"message":{"id":"3","channel_id":"4"}}`

// Every text uses the engine it was written for, also when both kinds of variables are in it.
func TestActionTextUsesActionSetVariables(t *testing.T) {
	text := "{user.mention} {{.Interaction.User.Mention}}"
	tests := []struct {
		variables actions.Variables
		want      string
	}{
		{actions.VariablesLegacy, "{user.mention} <@7>"},
		{actions.VariablesExpr, "<@7> {{.Interaction.User.Mention}}"},
	}
	for _, tt := range tests {
		t.Run(string(tt.variables), func(t *testing.T) {
			reply := actions.Action{Type: actions.ActionTypeTextResponse, Text: text}
			set := actions.ActionSet{Actions: []actions.Action{reply}, Variables: tt.variables}
			h := &ActionHandler{actionSetStore: actionSetStore{set: set}, planStore: templatePlanStore{}}
			i, f := newTestInteraction(mustInteraction(t, buttonInteraction))

			if err := h.HandleActionInteraction(f, i); err != nil {
				t.Fatal(err)
			}
			if len(f.initial) != 1 {
				t.Fatalf("want one response, got %+v", f.initial)
			}
			msg, _ := f.initial[0].Data.(discord.MessageCreate)
			if msg.Content != tt.want {
				t.Fatalf("content = %q, want %q", msg.Content, tt.want)
			}
		})
	}
}

type savedMessageStore struct {
	store.SavedMessageStore
	data string
}

func (s savedMessageStore) GetSavedMessageForGuild(context.Context, common.ID, string) (*model.SavedMessage, error) {
	return &model.SavedMessage{Data: []byte(s.data)}, nil
}

// A saved message brings its own engine, which can differ from the action set's. A message the
// action carries itself is part of the action set.
func TestResponseMessageVariables(t *testing.T) {
	text := "{user.mention} {{.Interaction.User.Mention}}"
	tests := []struct {
		name   string
		action actions.Action
		set    actions.Variables
		want   string
	}{
		{
			name:   "saved message",
			action: actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "m"},
			set:    actions.VariablesLegacy,
			want:   "<@7> {{.Interaction.User.Mention}}",
		},
		{
			name:   "inline message",
			action: actions.Action{Type: actions.ActionTypeSavedMessageResponse, Message: &actions.MessageWithActions{Content: text}},
			set:    actions.VariablesExpr,
			want:   "<@7> {{.Interaction.User.Mention}}",
		},
		{
			name:   "legacy inline message",
			action: actions.Action{Type: actions.ActionTypeSavedMessageResponse, Message: &actions.MessageWithActions{Content: text, Variables: actions.VariablesExpr}},
			set:    actions.VariablesLegacy,
			want:   "{user.mention} <@7>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := actions.ActionSet{Actions: []actions.Action{tt.action}, Variables: tt.set}
			h := &ActionHandler{
				actionSetStore:    actionSetStore{set: set},
				savedMessageStore: savedMessageStore{data: `{"content":"` + text + `","variables":"expr"}`},
				planStore:         templatePlanStore{},
			}
			i, f := newTestInteraction(mustInteraction(t, buttonInteraction))

			if err := h.HandleActionInteraction(f, i); err != nil {
				t.Fatal(err)
			}
			if len(f.followups) != 1 {
				t.Fatalf("want the response as a followup, got %+v", f.followups)
			}
			if got := f.followups[0].Content; got != tt.want {
				t.Fatalf("content = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExprSelectVariables(t *testing.T) {
	reply := actions.Action{Type: actions.ActionTypeTextResponse, Text: "{selected}|{selected_ids}"}
	set := actions.ActionSet{Actions: []actions.Action{reply}, Variables: actions.VariablesExpr}
	h := &ActionHandler{actionSetStore: actionSetStore{set: set}, planStore: templatePlanStore{}}
	i, f := newTestInteraction(entitySelectInteraction(t, 5, "action:entities:a", `"values":["11","12"]`))

	if err := h.HandleActionInteraction(f, i); err != nil {
		t.Fatal(err)
	}
	msg, _ := f.initial[0].Data.(discord.MessageCreate)
	if msg.Content != "<@11> <@12>|11 12" {
		t.Fatalf("content = %q", msg.Content)
	}
}

func TestExprResponseTooLong(t *testing.T) {
	reply := actions.Action{Type: actions.ActionTypeTextResponse, Text: `{repeat("x", 5000)}`}
	set := actions.ActionSet{Actions: []actions.Action{reply}, Variables: actions.VariablesExpr}
	h := &ActionHandler{actionSetStore: actionSetStore{set: set}, planStore: templatePlanStore{}}
	i, f := newTestInteraction(mustInteraction(t, buttonInteraction))

	if err := h.HandleActionInteraction(f, i); err != nil {
		t.Fatal(err)
	}
	msg, _ := f.initial[0].Data.(discord.MessageCreate)
	if !strings.HasPrefix(msg.Content, "This response is too long") {
		t.Fatalf("content = %q", msg.Content)
	}
}
