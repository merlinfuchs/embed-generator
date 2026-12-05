package actions

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	"github.com/disgoorg/disgo/discord"
)

// Saved messages are loaded when an action uses them, and scheduled messages are sent long after
// they were set up. Their actions need the authority of whoever last saved them on top of the
// authority they run with, or editing one would be a way to borrow someone else's.

// LimitedBy is what both may do. A nil editor isn't known and may do nothing.
func (a ActionDerivedPermissions) LimitedBy(editor *ActionDerivedPermissions) ActionDerivedPermissions {
	res := ActionDerivedPermissions{UserID: a.UserID, Limited: true, EditorUnrecorded: a.EditorUnrecorded}
	if editor == nil {
		res.EditorUnrecorded = true
		return res
	}

	res.EditorUnrecorded = a.EditorUnrecorded || editor.EditorUnrecorded
	res.GuildIsOwner = a.GuildIsOwner && editor.GuildIsOwner
	res.GuildPermissions = a.effective(a.GuildPermissions) & editor.effective(editor.GuildPermissions)
	res.ChannelPermissions = a.effective(a.ChannelPermissions) & editor.effective(editor.ChannelPermissions)

	// The owner may manage every role, whatever the list says.
	switch {
	case a.GuildIsOwner:
		res.AllowedRoleIDs = slices.Clone(editor.AllowedRoleIDs)
	case editor.GuildIsOwner:
		res.AllowedRoleIDs = slices.Clone(a.AllowedRoleIDs)
	default:
		for _, roleID := range a.AllowedRoleIDs {
			if slices.Contains(editor.AllowedRoleIDs, roleID) {
				res.AllowedRoleIDs = append(res.AllowedRoleIDs, roleID)
			}
		}
	}
	return res
}

// MergedWith is what either may do, for actions that both have saved.
func (a ActionDerivedPermissions) MergedWith(other ActionDerivedPermissions) ActionDerivedPermissions {
	res := ActionDerivedPermissions{
		UserID:             a.UserID,
		GuildIsOwner:       a.GuildIsOwner || other.GuildIsOwner,
		GuildPermissions:   a.GuildPermissions | other.GuildPermissions,
		ChannelPermissions: a.ChannelPermissions | other.ChannelPermissions,
	}

	// Roles only count from someone who may manage roles, so one's rank can't combine with the
	// other's permission.
	for _, perms := range []ActionDerivedPermissions{a, other} {
		if !perms.HasGuildPermission(discord.PermissionManageRoles) {
			continue
		}
		for _, roleID := range perms.AllowedRoleIDs {
			if !slices.Contains(res.AllowedRoleIDs, roleID) {
				res.AllowedRoleIDs = append(res.AllowedRoleIDs, roleID)
			}
		}
	}
	return res
}

// effective is the permission bits with what owning the server or being an administrator implies.
func (a ActionDerivedPermissions) effective(bits uint64) uint64 {
	if a.GuildIsOwner || discord.Permissions(a.GuildPermissions).Has(discord.PermissionAdministrator) {
		return ^uint64(0)
	}
	return bits
}

// SameActions is whether two versions of a message have the same actions and components, which
// decide who gets to run which actions. Invalid JSON is never the same.
func SameActions(a, b []byte) bool {
	partsA, okA := actionParts(a)
	partsB, okB := actionParts(b)
	return okA && okB && reflect.DeepEqual(partsA, partsB)
}

func actionParts(data []byte) (map[string]any, bool) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var message map[string]any
	if err := decoder.Decode(&message); err != nil {
		return nil, false
	}

	res := map[string]any{}
	for key, value := range message {
		// encoding/json matches field names regardless of case, so every spelling counts.
		if strings.EqualFold(key, "actions") || strings.EqualFold(key, "components") {
			res[key] = value
		}
	}
	return res, true
}
