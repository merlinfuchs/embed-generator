package saved_messages

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestRecordEditor(t *testing.T) {
	const (
		before    = `{"content":"a","actions":{"x":{"actions":[{"type":3,"target_id":"50"}]}}}`
		sameRoles = `{"content":"b","actions":{"x":{"actions":[{"type":3,"target_id":"50"}]}}}`
		changed   = `{"content":"a","actions":{"x":{"actions":[{"type":3,"target_id":"60"}]}}}`
	)
	manage := uint64(discord.PermissionManageRoles)
	admin := &actions.ActionDerivedPermissions{UserID: 10, GuildPermissions: manage, AllowedRoleIDs: []common.ID{40, 50, 60}}
	helper := &actions.ActionDerivedPermissions{UserID: 11, GuildPermissions: manage, AllowedRoleIDs: []common.ID{40}}

	tests := []struct {
		name     string
		existing *model.SavedMessage
		saver    *actions.ActionDerivedPermissions
		data     string
		want50   bool
	}{
		{"new message", nil, admin, before, true},
		{"helper changes the actions", &model.SavedMessage{Data: []byte(before), EditorPermissions: admin}, helper, changed, false},
		{"helper changes only the text", &model.SavedMessage{Data: []byte(before), EditorPermissions: admin}, helper, sameRoles, true},
		{"admin saves a helper's actions", &model.SavedMessage{Data: []byte(before), EditorPermissions: helper}, admin, before, true},
		{"helper saves an unrecorded message", &model.SavedMessage{Data: []byte(before)}, helper, before, false},
		{"admin saves an unrecorded message", &model.SavedMessage{Data: []byte(before)}, admin, before, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recordEditor(tt.existing, tt.saver, []byte(tt.data))
			if got == nil {
				t.Fatal("want an editor recorded")
			}
			if got.CanManageRole(50) != tt.want50 {
				t.Errorf("CanManageRole(50) = %v, want %v", !tt.want50, tt.want50)
			}
		})
	}

	if got := recordEditor(&model.SavedMessage{Data: []byte(before), EditorPermissions: admin}, nil, []byte(before)); got != nil {
		t.Errorf("without a saver nothing is recorded, got %+v", got)
	}
}
