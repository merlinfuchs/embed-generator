package handler

import (
	"slices"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

// helperPerms may edit saved messages, but only manage role 40.
func helperPerms() *actions.ActionDerivedPermissions {
	return &actions.ActionDerivedPermissions{
		UserID:           11,
		GuildPermissions: uint64(discord.PermissionManageRoles | discord.PermissionManageWebhooks),
		AllowedRoleIDs:   []common.ID{40},
	}
}

func saved(data string, editor *actions.ActionDerivedPermissions) model.SavedMessage {
	return model.SavedMessage{Data: []byte(data), EditorPermissions: editor}
}

func TestSavedMessageRoleNeedsParentAndEditor(t *testing.T) {
	reply := actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "a"}
	ownerPerms := &actions.ActionDerivedPermissions{UserID: 99, GuildIsOwner: true}

	tests := []struct {
		name      string
		parent    *actions.ActionDerivedPermissions
		editor    *actions.ActionDerivedPermissions
		wantAdded []string
		wantReply string
	}{
		{"both may", adminPerms(), adminPerms(), []string{"7:50"}, "Added role <@&50>"},
		{"editor is the owner", adminPerms(), ownerPerms, []string{"7:50"}, "Added role <@&50>"},
		{"parent is the owner", ownerPerms, adminPerms(), []string{"7:50"}, "Added role <@&50>"},
		{"editor may not", adminPerms(), helperPerms(), nil, "whoever last saved"},
		{"parent may not", helperPerms(), adminPerms(), nil, "whoever last saved"},
		{"editor not recorded", adminPerms(), nil, nil, "has to be saved again"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBorrowFixture(reply, map[string]model.SavedMessage{"a": saved(giveRole, tt.editor)})
			parent := f.sets.sets["parent"]
			parent.DerivedPermissions = tt.parent
			f.sets.sets["parent"] = parent

			f.click(t, "parent")
			fake := f.click(t, "give")

			if !slices.Equal(f.rest.added, tt.wantAdded) {
				t.Errorf("want added %v, got %v", tt.wantAdded, f.rest.added)
			}
			if got := response(t, fake); !strings.Contains(got, tt.wantReply) {
				t.Errorf("want a reply containing %q, got %q", tt.wantReply, got)
			}
		})
	}
}

func TestNestedSavedMessagesNeedEveryEditor(t *testing.T) {
	tests := []struct {
		name      string
		outer     *actions.ActionDerivedPermissions
		inner     *actions.ActionDerivedPermissions
		wantAdded []string
	}{
		{"both may", adminPerms(), adminPerms(), []string{"7:50"}},
		{"outer editor may not", helperPerms(), adminPerms(), nil},
		{"inner editor may not", adminPerms(), helperPerms(), nil},
		{"outer editor not recorded", nil, adminPerms(), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBorrowFixture(
				actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "a"},
				map[string]model.SavedMessage{"a": saved(linkTo("b"), tt.outer), "b": saved(giveRole, tt.inner)},
			)

			f.click(t, "parent")
			f.click(t, "next")
			f.click(t, "give")

			if !slices.Equal(f.rest.added, tt.wantAdded) {
				t.Errorf("want added %v, got %v", tt.wantAdded, f.rest.added)
			}
		})
	}
}

func TestSavedMessageCannotBorrowSendingToChannels(t *testing.T) {
	const send = `{"content":"x","components":[{"type":1,"components":[{"type":2,"style":1,"label":"Send","action_set_id":"send"}]}],
		"actions":{"send":{"actions":[{"type":11,"channel_id":"4","text":"hi"}]}}}`
	withoutWebhooks := &actions.ActionDerivedPermissions{UserID: 11}

	for _, tt := range []struct {
		name     string
		editor   *actions.ActionDerivedPermissions
		wantSent int
	}{
		{"editor may", adminPerms(), 1},
		{"editor may not", withoutWebhooks, 0},
		{"editor not recorded", nil, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newBorrowFixture(
				actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "a"},
				map[string]model.SavedMessage{"a": saved(send, tt.editor)},
			)

			f.click(t, "parent")
			f.click(t, "send")

			if f.rest.sent != tt.wantSent {
				t.Errorf("want %d messages sent, got %d", tt.wantSent, f.rest.sent)
			}
		})
	}
}

// An action that carries its message was written by whoever saved the action.
func TestInlineMessageKeepsParentPermissions(t *testing.T) {
	f := newBorrowFixture(actions.Action{
		Type: actions.ActionTypeSavedMessageResponse,
		Message: &actions.MessageWithActions{
			Content: "x",
			Actions: map[string]actions.ActionSet{"give": roleSet(actions.ActionTypeAddRole, nil)},
		},
	}, nil)

	f.click(t, "parent")
	f.click(t, "give")

	if !slices.Equal(f.rest.added, []string{"7:50"}) {
		t.Errorf("want the role added, got %v", f.rest.added)
	}
}

// Rows from before editors were recorded keep everything that needs no permission.
func TestUnrecordedSavedMessageStillReplies(t *testing.T) {
	const reply = `{"content":"x","components":[{"type":1,"components":[{"type":2,"style":1,"label":"Hi","action_set_id":"hi"}]}],
		"actions":{"hi":{"actions":[{"type":1,"text":"hello"}]}}}`
	f := newBorrowFixture(
		actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "a"},
		map[string]model.SavedMessage{"a": saved(reply, nil)},
	)

	f.click(t, "parent")
	if got := response(t, f.click(t, "hi")); got != "hello" {
		t.Errorf("want %q, got %q", "hello", got)
	}
}
