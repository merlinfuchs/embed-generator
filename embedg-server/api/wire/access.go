package wire

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type AccessGrantWire struct {
	// Type is "permission", "role" or "user".
	Type string `json:"type"`
	// TargetID is the permission bit for permission grants, otherwise the role or user id.
	TargetID common.ID `json:"target_id"`

	// UserName and UserAvatar describe the user of a user grant. They're null when Discord no
	// longer knows the user as a member of the server.
	UserName   null.String `json:"user_name"`
	UserAvatar null.String `json:"user_avatar"`
}

// MaxRoleAndUserAccessGrants is how many roles and users a server can give access to.
const MaxRoleAndUserAccessGrants = 5

type AccessPolicyWire struct {
	// Grants holds the default grant until someone saves the server's access settings.
	Grants []AccessGrantWire `json:"grants"`
	// CanEdit is whether the user can change the settings, which only the owner and
	// administrators can.
	CanEdit bool `json:"can_edit"`
}

type GetAccessPolicyResponseWire APIResponse[AccessPolicyWire]

type AccessGrantRequestWire struct {
	Type     string    `json:"type"`
	TargetID common.ID `json:"target_id"`
}

func (r AccessGrantRequestWire) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Type, validation.Required, validation.In("permission", "role", "user")),
		validation.Field(&r.TargetID, validation.Required),
	)
}

type UpdateAccessPolicyRequestWire struct {
	Grants []AccessGrantRequestWire `json:"grants"`
}

func (r UpdateAccessPolicyRequestWire) Validate() error {
	return validation.ValidateStruct(&r,
		// One permission plus the role and user grants, the handler checks each limit on its own.
		validation.Field(&r.Grants, validation.Required, validation.Length(1, 1+MaxRoleAndUserAccessGrants)),
	)
}

type UpdateAccessPolicyResponseWire APIResponse[AccessPolicyWire]
