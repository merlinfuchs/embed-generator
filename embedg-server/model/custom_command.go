package model

import (
	"encoding/json"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type CustomCommand struct {
	ID                 string
	GuildID            common.ID
	Name               string
	Description        string
	Enabled            bool
	Parameters         json.RawMessage
	Actions            actions.ActionSet
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeployedAt         null.Time
	DerivedPermissions *actions.ActionDerivedPermissions
	LastUsedAt         null.Time
	// DefaultMemberPermissions are the permissions a member needs to see and use the command. Discord
	// enforces them, and admins can change who may use it in the server's integration settings.
	// Without them everyone can use the command.
	DefaultMemberPermissions null.Int
}
