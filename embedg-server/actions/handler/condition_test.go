package handler

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
)

func TestPermissionCheckConditions(t *testing.T) {
	option := &actions.UserRef{Source: actions.UserSourceOption, Name: "member"}
	// Whoever runs the command is 7 with role 60. The option names 10 with role 61, or 7 itself.
	interaction := func(t *testing.T, member string) discord.Interaction {
		return mustInteraction(t, `{"id":"1","application_id":"2","type":2,"token":"t","version":1,
			"guild_id":"6","channel":{"id":"4","type":0,"guild_id":"6","name":"c"},
			"member":{"user":{"id":"7","username":"u"},"roles":["60"],"permissions":"0"},
			"data":{"id":"5","name":"check","type":1,"options":[{"name":"member","type":6,"value":"`+member+`"}],
			"resolved":{"users":{"7":{"id":"7","username":"u"},"10":{"id":"10","username":"a"}},
			"members":{"7":{"roles":["60"],"permissions":"0"},"10":{"roles":["61"],"permissions":"8192"}}}}}`)
	}

	tests := []struct {
		name      string
		member    string
		condition actions.Condition
		check     actions.Action
		want      string
	}{
		{
			name:      "member has the permissions",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeHasPermissions, Permissions: "8192", User: option},
			want:      "ok",
		},
		{
			name:      "invoker lacks the permissions",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeHasPermissions, Permissions: "8192"},
			want:      "You don't have the permissions to use this.",
		},
		{
			name:      "member lacks a role",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeHasRoles, RoleIDs: []string{"61", "62"}, User: option},
			want:      "<@10> needs <@&62> for this.",
		},
		{
			name:      "invoker has a role it shouldn't",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeLacksRoles, RoleIDs: []string{"60"}},
			want:      "You can't use this while you have <@&60>.",
		},
		{
			name:      "member lacks the roles",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeLacksRoles, RoleIDs: []string{"60"}, User: option},
			want:      "ok",
		},
		{
			name:      "someone else",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeNotSelf, User: option},
			want:      "ok",
		},
		{
			name:      "self",
			member:    "7",
			condition: actions.Condition{Type: actions.ConditionTypeNotSelf, User: option},
			want:      "You can't use this on yourself.",
		},
		{
			name:      "text matches",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeCompare, Text: " {{.User.ID}} ", Operator: actions.CompareOperatorEquals, Value: "7"},
			want:      "ok",
		},
		{
			name:      "text doesn't match",
			member:    "10",
			condition: actions.Condition{Type: actions.ConditionTypeCompare, Text: "{{.User.ID}}", Operator: actions.CompareOperatorNotEquals, Value: "7"},
			want:      "You don't meet the conditions to use this.",
		},
		{
			name:      "custom response",
			member:    "7",
			condition: actions.Condition{Type: actions.ConditionTypeNotSelf, User: option},
			check:     actions.Action{DisableDefaultResponse: true, Text: "Pick someone else."},
			want:      "Pick someone else.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := tt.check
			check.Type = actions.ActionTypeCheckConditions
			check.Conditions = []actions.Condition{tt.condition}
			set := actions.ActionSet{Actions: []actions.Action{check, {Type: actions.ActionTypeTextResponse, Text: "ok"}}}

			h := &ActionHandler{customCommandStore: commandStore{set: set}, planStore: templatePlanStore{}}
			i, f := newTestInteraction(interaction(t, tt.member))
			if err := h.HandleActionInteraction(f, i); err != nil {
				t.Fatal(err)
			}
			if got := response(t, f); got != tt.want {
				t.Errorf("want %q, got %q", tt.want, got)
			}
		})
	}
}

func TestOutranks(t *testing.T) {
	state := &guildstate.State{
		Guild: discord.Guild{OwnerID: 1},
		Roles: []discord.Role{{ID: 50, Position: 5}, {ID: 51, Position: 3}, {ID: 52, Position: 3}},
	}
	member := func(id snowflake.ID, roles ...snowflake.ID) actionTarget {
		return actionTarget{id: id, roles: roles}
	}

	tests := []struct {
		name string
		a, b actionTarget
		want bool
	}{
		{"higher role", member(2, 51, 50), member(3, 51), true},
		{"lower role", member(2, 51), member(3, 50), false},
		{"same position, older role", member(2, 51), member(3, 52), true},
		{"same position, newer role", member(2, 52), member(3, 51), false},
		{"same role", member(2, 51), member(3, 51), false},
		{"any role over none", member(2, 51), member(3), true},
		{"no roles", member(2), member(3), false},
		{"owner", member(1), member(3, 50), true},
		{"over the owner", member(2, 50), member(1), false},
		{"unknown role", member(2, 99), member(3), false},
	}
	for _, tt := range tests {
		if got := outranks(state, tt.a, tt.b); got != tt.want {
			t.Errorf("%s: want %v, got %v", tt.name, tt.want, got)
		}
	}
}

// Picking only roles in a mentionable select leaves no member to check, which must not pass.
func TestConditionWithoutPickedMembersFails(t *testing.T) {
	set := actions.ActionSet{Actions: []actions.Action{
		{Type: actions.ActionTypeCheckConditions, Conditions: []actions.Condition{
			{Type: actions.ConditionTypeNotSelf, User: &actions.UserRef{Source: actions.UserSourceSelected}},
		}},
		{Type: actions.ActionTypeTextResponse, Text: "ok"},
	}}
	h := &ActionHandler{actionSetStore: actionSetStore{set: set}, planStore: templatePlanStore{}}
	i, f := newTestInteraction(entitySelectInteraction(t, int(discord.ComponentTypeMentionableSelectMenu), "action:entities:a",
		`"values":["60"],"resolved":{"roles":{"60":{"id":"60","name":"r","position":1,"permissions":"0","color":0,"hoist":false,"managed":false,"mentionable":false}}}`))

	if err := h.HandleActionInteraction(f, i); err != nil {
		t.Fatal(err)
	}
	if got := response(t, f); got != "Pick a member to use this." {
		t.Fatalf("want the check to fail, got %q", got)
	}
}
