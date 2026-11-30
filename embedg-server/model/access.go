package model

import (
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

// Capabilities is what a member may do in a guild's dashboard. Managing access itself isn't one of
// them, that's always the owner and administrators.
type Capabilities uint64

const (
	CapabilitySendMessages Capabilities = 1 << iota
	CapabilityViewSavedMessages
	CapabilityEditSavedMessages
	CapabilityScheduledMessages
	CapabilityForms
	CapabilityCustomBot

	// CapabilitiesAll is stored as is, so a full grant also covers capabilities added later.
	CapabilitiesAll = ^Capabilities(0)
	// CapabilityAny is for checks that any access is enough for.
	CapabilityAny Capabilities = 0
)

func (c Capabilities) Has(other Capabilities) bool {
	return c&other == other
}

type AccessGrantType string

const (
	AccessGrantTypePermission AccessGrantType = "permission"
	AccessGrantTypeRole       AccessGrantType = "role"
	AccessGrantTypeUser       AccessGrantType = "user"
)

// GrantablePermissions are the permissions a permission grant can be for. A guild has at most one
// permission grant. Anything below Manage Webhooks would hand the dashboard to regular members.
// Administrator isn't one, administrators always have access.
var GrantablePermissions = []discord.Permissions{
	discord.PermissionManageWebhooks,
	discord.PermissionManageMessages,
	discord.PermissionManageGuild,
}

// AccessGrant gives everyone it matches Capabilities. TargetID is the permission bit for
// permission grants, otherwise the role or user id.
type AccessGrant struct {
	Type         AccessGrantType
	TargetID     common.ID
	Capabilities Capabilities
	CreatedBy    common.ID
	CreatedAt    time.Time
}

type AccessPolicy struct {
	GuildID common.ID
	// Customized is false for guilds that never saved their access settings. They get
	// DefaultAccessGrants, which aren't stored.
	Customized bool
	Grants     []AccessGrant
	UpdatedBy  common.ID
	UpdatedAt  time.Time
}

// DefaultAccessGrants is the access every guild had before access settings existed.
func DefaultAccessGrants() []AccessGrant {
	return []AccessGrant{{
		Type:         AccessGrantTypePermission,
		TargetID:     common.ID(discord.PermissionManageWebhooks),
		Capabilities: CapabilitiesAll,
	}}
}

// MaxRoleAndUserAccessGrants is how many roles and users a guild can give access to.
const MaxRoleAndUserAccessGrants = 5
