package wire

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type CustomBotInfoWire struct {
	ID                string      `json:"id"`
	ApplicationID     common.ID   `json:"application_id"`
	UserID            common.ID   `json:"user_id"`
	UserName          string      `json:"user_name"`
	UserDiscriminator string      `json:"user_discriminator"`
	UserAvatar        null.String `json:"user_avatar"`

	TokenValid              bool   `json:"token_valid"`
	IsMember                bool   `json:"is_member"`
	HasPermissions          bool   `json:"has_permissions"`
	HandledFirstInteraction bool   `json:"handled_first_interaction"`
	InviteURL               string `json:"invite_url"`
	InteractionEndpointURL  string `json:"interaction_endpoint_url"`

	GatewayStatus        string      `json:"gateway_status"`
	GatewayActivityType  null.Int    `json:"gateway_activity_type"`
	GatewayActivityName  null.String `json:"gateway_activity_name"`
	GatewayActivityState null.String `json:"gateway_activity_state"`
	GatewayActivityURL   null.String `json:"gateway_activity_url"`

	// PlanPaused is set while the server's plan doesn't include a custom bot. The main bot replies
	// until it does again.
	PlanPaused bool `json:"plan_paused"`
}

type CustomBotConfigureRequestWire struct {
	Token string `json:"token"`
}

func (req CustomBotConfigureRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Token, validation.Required),
	)
}

type CustomBotConfigureResponseWire APIResponse[CustomBotInfoWire]

type CustomBotPresenceWire struct {
	GatewayStatus        string `json:"gateway_status"`
	GatewayActivityType  int    `json:"gateway_activity_type,omitempty"`
	GatewayActivityName  string `json:"gateway_activity_name,omitempty"`
	GatewayActivityState string `json:"gateway_activity_state,omitempty"`
	GatewayActivityURL   string `json:"gateway_activity_url,omitempty"`
}

type CustomBotUpdatePresenceRequestWire CustomBotPresenceWire

func (req CustomBotUpdatePresenceRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.GatewayStatus, validation.Required, validation.In("online", "dnd", "idle", "invisible")),
		validation.Field(&req.GatewayActivityType, validation.In(0, 1, 2, 3, 4, 5)),
		/* validation.Field(&req.GatewayActivityName, validation.When(
			req.GatewayActivityType != 4,
			validation.Required, validation.Length(1, 128)),
		), */
		validation.Field(&req.GatewayActivityState, validation.When(
			req.GatewayActivityType == 4,
			validation.Required, validation.Length(1, 128),
		)),
		validation.Field(&req.GatewayActivityURL, is.URL),
	)
}

type CustomBotUpdatePresenceResponseWire APIResponse[CustomBotPresenceWire]

type CustomBotGetResponseWire APIResponse[CustomBotInfoWire]

type CustomBotDisableResponseDataWire struct{}

type CustomBotDisableResponseWire APIResponse[CustomBotDisableResponseDataWire]

type CustomCommandWire struct {
	ID          string                       `json:"id"`
	Name        string                       `json:"name"`
	Description string                       `json:"description"`
	Enabled     bool                         `json:"enabled"`
	Parameters  []CustomCommandParameterWire `json:"parameters"`
	Actions     actions.ActionSet            `json:"actions"`
	// DefaultMemberPermissions is who can use the command, as a permission bit set. Null lets
	// everyone use it.
	DefaultMemberPermissions null.String `json:"default_member_permissions"`
	CreatedAt                time.Time   `json:"created_at"`
	UpdatedAt                time.Time   `json:"updated_at"`
	DeployedAt               null.Time   `json:"deployed_at"`
}

type CustomCommandParameterWire struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        int    `json:"type"`
}

type CustomCommandsListResponseWire APIResponse[[]CustomCommandWire]

type CustomCommandGetResponseWire APIResponse[CustomCommandWire]

type CustomCommandCreateRequestWire struct {
	Name        string                       `json:"name"`
	Description string                       `json:"description"`
	Parameters  []CustomCommandParameterWire `json:"parameters"`
	Actions     json.RawMessage              `json:"actions"`
	// DefaultMemberPermissions is who can use the command, as a permission bit set. Null lets
	// everyone use it.
	DefaultMemberPermissions null.String `json:"default_member_permissions"`
}

var commandNameRegex = regexp.MustCompile(`^([-_\p{L}\p{N}]+ ?){3}$`)

func (r CustomCommandCreateRequestWire) Validate() error {
	err := validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required, validation.Length(1, 32), validation.Match(commandNameRegex)),
		validation.Field(&r.Description, validation.Required, validation.Length(1, 100)),
	)
	if err != nil {
		return err
	}

	for _, p := range r.Parameters {
		err := validation.ValidateStruct(&p,
			validation.Field(&p.Name, validation.Required, validation.Length(1, 32)),
			validation.Field(&p.Description, validation.Required, validation.Length(1, 100)),
			validation.Field(&p.Type, validation.Required, validation.In(3, 4, 5, 6, 7, 8, 10, 11)),
		)
		if err != nil {
			return err
		}
	}

	if _, err := ParseCommandPermissions(r.DefaultMemberPermissions); err != nil {
		return validation.Errors{"default_member_permissions": err}
	}

	return nil
}

func (r *CustomCommandCreateRequestWire) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
}

type CustomCommandCreateResponseWire APIResponse[CustomCommandWire]

type CustomCommandUpdateRequestWire struct {
	Name        string                       `json:"name"`
	Description string                       `json:"description"`
	Enabled     bool                         `json:"enabled"`
	Parameters  []CustomCommandParameterWire `json:"parameters"`
	Actions     json.RawMessage              `json:"actions"`
	// DefaultMemberPermissions is who can use the command, as a permission bit set. Null lets
	// everyone use it.
	DefaultMemberPermissions null.String `json:"default_member_permissions"`
}

func (r CustomCommandUpdateRequestWire) Validate() error {
	err := validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required, validation.Length(1, 32), validation.Match(commandNameRegex)),
		validation.Field(&r.Description, validation.Required, validation.Length(1, 100)),
	)
	if err != nil {
		return err
	}

	for _, p := range r.Parameters {
		err := validation.ValidateStruct(&p,
			validation.Field(&p.Name, validation.Required, validation.Length(1, 32)),
			validation.Field(&p.Description, validation.Required, validation.Length(1, 100)),
			validation.Field(&p.Type, validation.Required, validation.In(3, 4, 5, 6, 7, 8, 10, 11)),
		)
		if err != nil {
			return err
		}
	}

	if _, err := ParseCommandPermissions(r.DefaultMemberPermissions); err != nil {
		return validation.Errors{"default_member_permissions": err}
	}

	return nil
}

func (r *CustomCommandUpdateRequestWire) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
}

type CustomCommandUpdateResponseWire APIResponse[CustomCommandWire]

// ParseCommandPermissions reads who can use a command. Null lets everyone use it. Otherwise it has
// to name at least one permission, as Discord would read none as only admins.
func ParseCommandPermissions(raw null.String) (null.Int, error) {
	if !raw.Valid {
		return null.Int{}, nil
	}

	perms, err := actions.ParsePermissions(raw.String)
	if err != nil {
		return null.Int{}, err
	}
	return null.IntFrom(int64(perms)), nil
}

// CommandPermissionsWire is the reverse of ParseCommandPermissions.
func CommandPermissionsWire(perms null.Int) null.String {
	if !perms.Valid {
		return null.String{}
	}
	return null.StringFrom(strconv.FormatInt(perms.Int64, 10))
}

type CustomCommandDeleteResponseWire APIResponse[struct{}]

type CustomCommandsDeployResponseWire APIResponse[struct{}]
