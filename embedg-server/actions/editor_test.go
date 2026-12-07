package actions

import (
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func TestDerivedPermissionsLimitedBy(t *testing.T) {
	roles := uint64(discord.PermissionManageRoles)
	owner := ActionDerivedPermissions{GuildIsOwner: true}
	admin := ActionDerivedPermissions{GuildPermissions: uint64(discord.PermissionAdministrator), AllowedRoleIDs: []common.ID{40, 50}}
	manager := ActionDerivedPermissions{GuildPermissions: roles, AllowedRoleIDs: []common.ID{40}}
	// Ranks above role 50, but may not manage roles.
	noRoles := ActionDerivedPermissions{AllowedRoleIDs: []common.ID{40, 50}}

	all := []ActionDerivedPermissions{owner, admin, manager, noRoles}
	for i, a := range all {
		for j, b := range all {
			got := a.LimitedBy(&b)
			for _, role := range []common.ID{40, 50, 60} {
				if want := a.CanManageRole(role) && b.CanManageRole(role); got.CanManageRole(role) != want {
					t.Errorf("%d limited by %d: CanManageRole(%d) = %v, want %v", i, j, role, !want, want)
				}
			}
			if want := a.CanSendToOtherChannels() && b.CanSendToOtherChannels(); got.CanSendToOtherChannels() != want {
				t.Errorf("%d limited by %d: CanSendToOtherChannels() = %v, want %v", i, j, !want, want)
			}
		}
	}

	unknown := owner.LimitedBy(nil)
	if unknown.CanManageRole(40) || unknown.CanSendToOtherChannels() || !unknown.EditorUnrecorded {
		t.Errorf("an unrecorded editor has to allow nothing, got %+v", unknown)
	}
	if again := unknown.LimitedBy(&owner); again.CanManageRole(40) || !again.EditorUnrecorded {
		t.Errorf("a later editor can't give back what an unrecorded one took, got %+v", again)
	}
}

func TestDerivedPermissionsMergedWith(t *testing.T) {
	// Ranks high but may not manage roles, so its roles mustn't combine with the other's permission.
	noRoles := ActionDerivedPermissions{AllowedRoleIDs: []common.ID{40, 50}}
	manager := ActionDerivedPermissions{GuildPermissions: uint64(discord.PermissionManageRoles), AllowedRoleIDs: []common.ID{40}}

	for _, got := range []ActionDerivedPermissions{noRoles.MergedWith(manager), manager.MergedWith(noRoles)} {
		if !got.CanManageRole(40) || got.CanManageRole(50) {
			t.Errorf("want role 40 only, got %+v", got)
		}
	}

	owner := ActionDerivedPermissions{GuildIsOwner: true}
	if got := manager.MergedWith(owner); !got.CanManageRole(60) {
		t.Errorf("want the owner's authority, got %+v", got)
	}
}

func TestSameActions(t *testing.T) {
	const base = `{"content":"a","components":[{"type":1}],"actions":{"x":{"actions":[{"type":3,"target_id":"50"}]}}}`

	tests := []struct {
		name string
		data string
		want bool
	}{
		{"same", base, true},
		{"reordered with other content", `{"actions":{"x":{"actions":[{"target_id":"50","type":3}]}},"components":[{"type":1}],"content":"b"}`, true},
		{"other role", `{"components":[{"type":1}],"actions":{"x":{"actions":[{"type":3,"target_id":"60"}]}}}`, false},
		{"other components", `{"components":[],"actions":{"x":{"actions":[{"type":3,"target_id":"50"}]}}}`, false},
		// encoding/json also reads these into the Actions field.
		{"actions under another case", `{"components":[{"type":1}],"actions":{"x":{"actions":[{"type":3,"target_id":"50"}]}},"Actions":{"y":{"actions":[]}}}`, false},
		{"invalid", `[`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SameActions([]byte(base), []byte(tt.data)); got != tt.want {
				t.Errorf("SameActions() = %v, want %v", got, tt.want)
			}
		})
	}
}
