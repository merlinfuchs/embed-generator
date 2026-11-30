package access

import (
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestCapabilities(t *testing.T) {
	const (
		view = discord.PermissionViewChannel
		send = discord.PermissionSendMessages
		mw   = discord.PermissionManageWebhooks
	)

	grants := []model.AccessGrant{
		{Type: model.AccessGrantTypePermission, TargetID: common.ID(discord.PermissionManageGuild), Capabilities: model.CapabilityForms},
		{Type: model.AccessGrantTypeRole, TargetID: staffRole, Capabilities: model.CapabilitySendMessages},
		{Type: model.AccessGrantTypeUser, TargetID: userID, Capabilities: model.CapabilityScheduledMessages},
	}

	member := func(roles ...common.ID) discord.Member {
		return discord.Member{User: discord.User{ID: userID}, RoleIDs: roles}
	}
	later := time.Now().Add(time.Hour)
	timedOut := discord.Member{User: discord.User{ID: userID}, CommunicationDisabledUntil: &later}

	tests := []struct {
		name           string
		grants         []model.AccessGrant
		member         discord.Member
		permissions    discord.Permissions
		sendPermission discord.Permissions
		want           model.Capabilities
	}{
		{"default grant with manage webhooks", model.DefaultAccessGrants(), member(), mw, send, model.CapabilitiesAll},
		// Manage Webhooks alone has always been enough, so the permission grant doesn't ask for Send Messages.
		{"default grant without send messages", model.DefaultAccessGrants(), member(), view | mw, send, model.CapabilitiesAll},
		{"default grant without manage webhooks", model.DefaultAccessGrants(), member(), view | send, send, 0},
		{"administrator grant without administrator", []model.AccessGrant{{Type: model.AccessGrantTypePermission, TargetID: common.ID(discord.PermissionAdministrator), Capabilities: model.CapabilitiesAll}}, member(), view | send | mw, send, 0},
		{"no grants, administrator", nil, member(), discord.PermissionsAll, send, model.CapabilitiesAll},
		{"no grants", nil, member(), view | send | mw, send, 0},
		{"grants are combined", grants, member(staffRole), view | send | discord.PermissionManageGuild, send, model.CapabilityForms | model.CapabilitySendMessages | model.CapabilityScheduledMessages},
		{"role and user grants need send messages in the channel", grants, member(staffRole), view, send, 0},
		{"role and user grants need view channel in the channel", grants, member(staffRole), send, send, 0},
		{"threads need send messages in threads", grants, member(staffRole), view | send, discord.PermissionSendMessagesInThreads, 0},
		{"other permission grants need send messages in the channel", grants, member(), view | discord.PermissionManageGuild, send, 0},
		{"role and user grants only need to match at guild level", grants, member(staffRole), 0, 0, model.CapabilitySendMessages | model.CapabilityScheduledMessages},
		{"other roles don't match", grants, discord.Member{User: discord.User{ID: ownerID}, RoleIDs: []common.ID{adminRole}}, view | send, send, 0},
		{"timed out members get nothing", grants, timedOut, view | send, send, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := capabilities(tt.grants, tt.member, tt.permissions, tt.sendPermission); got != tt.want {
				t.Errorf("capabilities() = %b, want %b", got, tt.want)
			}
		})
	}
}
