package handler

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// roleRest records the roles that were added and removed, as "user:role".
type roleRest struct {
	*fakeRest
	added, removed []string
}

func (r *roleRest) AddMemberRole(_ snowflake.ID, userID snowflake.ID, roleID snowflake.ID, _ ...rest.RequestOpt) error {
	r.added = append(r.added, fmt.Sprintf("%s:%s", userID, roleID))
	return nil
}

func (r *roleRest) RemoveMemberRole(_ snowflake.ID, userID snowflake.ID, roleID snowflake.ID, _ ...rest.RequestOpt) error {
	r.removed = append(r.removed, fmt.Sprintf("%s:%s", userID, roleID))
	return nil
}

type commandStore struct {
	store.CustomCommandStore
	set actions.ActionSet
}

func (s commandStore) GetCustomCommandByName(context.Context, common.ID, string) (*model.CustomCommand, error) {
	return &model.CustomCommand{Actions: s.set}, nil
}

func roleSet(actionType actions.ActionType, ref *actions.UserRef) actions.ActionSet {
	return actions.ActionSet{Actions: []actions.Action{{Type: actionType, TargetID: "50", User: ref}}}
}

func multiRoleSet(actionType actions.ActionType, ref *actions.UserRef) actions.ActionSet {
	return actions.ActionSet{Actions: []actions.Action{{Type: actionType, TargetID: "50", RoleIDs: []string{"50", "51"}, User: ref}}}
}

// response is the content of the only response, initial or followup.
func response(t *testing.T, f *fakeRest) string {
	t.Helper()
	if len(f.initial) != 1 {
		t.Fatalf("want one initial response, got %+v", f.initial)
	}
	msg, _ := f.initial[0].Data.(discord.MessageCreate)
	return msg.Content
}

func TestRoleActionOnSelectedMembers(t *testing.T) {
	selected := &actions.UserRef{Source: actions.UserSourceSelected}
	// Member 10 has the role already, 11 doesn't.
	const resolved = `"resolved":{"users":{"10":{"id":"10","username":"a"},"11":{"id":"11","username":"b"}},
		"members":{"10":{"roles":["50"]},"11":{"roles":[]}}}`

	tests := []struct {
		name        string
		set         actions.ActionSet
		values      string
		wantAdded   []string
		wantRemoved []string
		wantReply   string
	}{
		{
			name:      "add",
			set:       roleSet(actions.ActionTypeAddRole, selected),
			values:    `["10","11"]`,
			wantAdded: []string{"10:50", "11:50"},
			wantReply: "Added <@&50> to <@10>, <@11>.",
		},
		{
			name:        "toggle",
			set:         roleSet(actions.ActionTypeToggleRole, selected),
			values:      `["10","11"]`,
			wantAdded:   []string{"11:50"},
			wantRemoved: []string{"10:50"},
			wantReply:   "Added <@&50> to <@11>. Removed <@&50> from <@10>.",
		},
		{
			name:      "not a member",
			set:       roleSet(actions.ActionTypeAddRole, selected),
			values:    `["12"]`,
			wantReply: "<@12> isn't a member of this server.",
		},
		{
			name:        "toggle several roles flips each on its own",
			set:         multiRoleSet(actions.ActionTypeToggleRole, selected),
			values:      `["10","11"]`,
			wantAdded:   []string{"11:50", "10:51", "11:51"},
			wantRemoved: []string{"10:50"},
			wantReply:   "Added <@&50> to <@11>. Removed <@&50> from <@10>. Added <@&51> to <@10>, <@11>.",
		},
		{
			name:      "several roles for whoever picked",
			set:       multiRoleSet(actions.ActionTypeAddRole, nil),
			values:    `["10"]`,
			wantAdded: []string{"7:50", "7:51"},
			wantReply: "Added roles <@&50>, <@&51>.",
		},
		{
			name:      "without a target acts on whoever picked",
			set:       roleSet(actions.ActionTypeAddRole, nil),
			values:    `["10"]`,
			wantAdded: []string{"7:50"},
			wantReply: "Added role <@&50>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &ActionHandler{actionSetStore: actionSetStore{set: tt.set}, planStore: freePlanStore{}}
			i, f := newTestInteraction(entitySelectInteraction(t, int(discord.ComponentTypeUserSelectMenu), "action:entities:a",
				`"values":`+tt.values+`,`+resolved))
			r := &roleRest{fakeRest: f}

			if err := h.HandleActionInteraction(r, i); err != nil {
				t.Fatal(err)
			}
			if got := response(t, f); got != tt.wantReply {
				t.Errorf("want reply %q, got %q", tt.wantReply, got)
			}
			if !slices.Equal(r.added, tt.wantAdded) || !slices.Equal(r.removed, tt.wantRemoved) {
				t.Errorf("want added %v and removed %v, got %v and %v", tt.wantAdded, tt.wantRemoved, r.added, r.removed)
			}
		})
	}
}

func TestRoleActionSkipsPickedRoles(t *testing.T) {
	h := &ActionHandler{
		actionSetStore: actionSetStore{set: roleSet(actions.ActionTypeAddRole, &actions.UserRef{Source: actions.UserSourceSelected})},
		planStore:      freePlanStore{},
	}
	i, f := newTestInteraction(entitySelectInteraction(t, int(discord.ComponentTypeMentionableSelectMenu), "action:entities:a",
		`"values":["10","60"],"resolved":{"users":{"10":{"id":"10","username":"a"}},"members":{"10":{"roles":[]}},
		"roles":{"60":{"id":"60","name":"r","position":1,"permissions":"0","color":0,"hoist":false,"managed":false,"mentionable":false}}}`))
	r := &roleRest{fakeRest: f}

	if err := h.HandleActionInteraction(r, i); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.added, []string{"10:50"}) {
		t.Fatalf("want only the member to get the role, got %v (%q)", r.added, response(t, f))
	}
}

func TestRoleActionOnCommandOption(t *testing.T) {
	interaction := func(t *testing.T, optionType int) discord.Interaction {
		return mustInteraction(t, fmt.Sprintf(`{"id":"1","application_id":"2","type":2,"token":"t","version":1,
			"guild_id":"6","channel":{"id":"4","type":0,"guild_id":"6","name":"c"},"member":{"user":{"id":"7","username":"u"},"roles":[],"permissions":"0"},
			"data":{"id":"5","name":"give","type":1,"options":[{"name":"member","type":%d,"value":"10"}],
			"resolved":{"users":{"10":{"id":"10","username":"a"}},"members":{"10":{"roles":[]}}}}}`, optionType))
	}

	for _, optionType := range []int{6, 9} {
		h := &ActionHandler{
			customCommandStore: commandStore{set: roleSet(actions.ActionTypeAddRole, &actions.UserRef{Source: actions.UserSourceOption, Name: "member"})},
			planStore:          freePlanStore{},
		}
		i, f := newTestInteraction(interaction(t, optionType))
		r := &roleRest{fakeRest: f}

		if err := h.HandleActionInteraction(r, i); err != nil {
			t.Fatal(err)
		}
		if got := response(t, f); got != "Added <@&50> to <@10>." || !slices.Equal(r.added, []string{"10:50"}) {
			t.Fatalf("option type %d: want the role added to the option's member, got %v and %q", optionType, r.added, got)
		}
	}

	// A select can't give the role to a command option.
	h := &ActionHandler{
		actionSetStore: actionSetStore{set: roleSet(actions.ActionTypeAddRole, &actions.UserRef{Source: actions.UserSourceOption, Name: "member"})},
		planStore:      freePlanStore{},
	}
	i, f := newTestInteraction(entitySelectInteraction(t, int(discord.ComponentTypeUserSelectMenu), "action:entities:a",
		`"values":["10"],"resolved":{"members":{"10":{"roles":[]}}}`))
	r := &roleRest{fakeRest: f}
	if err := h.HandleActionInteraction(r, i); err != nil {
		t.Fatal(err)
	}
	if got := response(t, f); !strings.Contains(got, "only a command can run it") || len(r.added) != 0 {
		t.Fatalf("want the action refused, got %v and %q", r.added, got)
	}
}

func TestInputUsersTargets(t *testing.T) {
	ids := func(n int) []snowflake.ID {
		res := make([]snowflake.ID, n)
		for i := range res {
			res[i] = snowflake.ID(10 + i)
		}
		return res
	}
	members := make(map[snowflake.ID]discord.ResolvedMember)
	for _, id := range ids(actions.MaxActionTargets + 1) {
		members[id] = discord.ResolvedMember{}
	}
	field := &actions.UserRef{Source: actions.UserSourceFormField, Name: "who"}

	// A field that isn't required and was left empty skips the action.
	in := inputUsers{members: members, fields: map[string][]snowflake.ID{"who": {}}}
	if got, err := in.targets(nil, field); err != nil || len(got) != 0 {
		t.Errorf("want no targets for an empty field, got %v, %v", got, err)
	}

	in.fields["who"] = ids(actions.MaxActionTargets)
	if got, err := in.targets(nil, field); err != nil || len(got) != actions.MaxActionTargets {
		t.Errorf("want %d targets, got %v, %v", actions.MaxActionTargets, got, err)
	}

	in.fields["who"] = ids(actions.MaxActionTargets + 1)
	if _, err := in.targets(nil, field); err == nil {
		t.Errorf("want more than %d targets refused", actions.MaxActionTargets)
	}
}
