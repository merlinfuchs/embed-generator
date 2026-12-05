package scheduled_messages

import (
	"testing"

	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func editedBy(userID snowflake.ID) common.NullID {
	return common.NullID{ID: userID, Valid: true}
}

func TestScheduledMessageRoleNeedsEveryone(t *testing.T) {
	admin := &actions.ActionDerivedPermissions{UserID: adminUser, GuildIsOwner: true}
	helper := &actions.ActionDerivedPermissions{UserID: helperUser}

	tests := []struct {
		name        string
		creator     snowflake.ID
		editor      common.NullID
		savedEditor *actions.ActionDerivedPermissions
		want        bool
	}{
		{"all may", adminUser, editedBy(adminUser), admin, true},
		{"schedule edited by someone who may not", adminUser, editedBy(helperUser), admin, false},
		{"saved message edited by someone who may not", adminUser, editedBy(adminUser), helper, false},
		{"creator may not", helperUser, editedBy(adminUser), admin, false},
		{"schedule editor not recorded", adminUser, common.NullID{}, admin, false},
		{"saved message editor not recorded", adminUser, editedBy(adminUser), nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sets, err := sendScheduled(t,
				model.SavedMessage{Data: []byte(scheduledGiveRole), EditorPermissions: tt.savedEditor},
				model.ScheduledMessage{CreatorID: tt.creator, EditorID: tt.editor},
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(sets) != 1 {
				t.Fatalf("want one action set, got %+v", sets)
			}
			if got := sets[0].DerivedPermissions.CanManageRole(targetRole); got != tt.want {
				t.Errorf("CanManageRole() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScheduledMessageStopsWhenEditorLeft(t *testing.T) {
	_, err := sendScheduled(t,
		model.SavedMessage{Data: []byte(scheduledGiveRole)},
		model.ScheduledMessage{CreatorID: adminUser, EditorID: editedBy(12)},
	)
	if outcome, _ := classifyFailure(err); outcome != outcomeStop {
		t.Fatalf("want the schedule stopped, got %v", err)
	}
}
