package wire

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type EventTriggerWire struct {
	ID        string    `json:"id"`
	CreatorID common.ID `json:"creator_id"`
	GuildID   common.ID `json:"guild_id"`
	// Event is what it listens for, MEMBER_JOIN or MEMBER_LEAVE.
	Event          string    `json:"event"`
	ChannelID      common.ID `json:"channel_id"`
	SavedMessageID string    `json:"saved_message_id"`
	Name           string    `json:"name"`
	Enabled        bool      `json:"enabled"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	// LastTriggeredAt is when it last sent its message.
	LastTriggeredAt null.Time `json:"last_triggered_at"`
	// LastError is why it was stopped.
	LastError   null.String `json:"last_error"`
	LastErrorAt null.Time   `json:"last_error_at"`
}

type EventTriggerListResponseWire APIResponse[[]EventTriggerWire]

type EventTriggerSaveRequestWire struct {
	Event          string    `json:"event"`
	ChannelID      common.ID `json:"channel_id"`
	SavedMessageID string    `json:"saved_message_id"`
	Name           string    `json:"name"`
	Enabled        bool      `json:"enabled"`
}

func (req EventTriggerSaveRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Event, validation.Required, validation.In("MEMBER_JOIN", "MEMBER_LEAVE")),
		validation.Field(&req.ChannelID, validation.Required),
		validation.Field(&req.SavedMessageID, validation.Required),
		validation.Field(&req.Name, validation.Required, validation.Length(1, 32)),
	)
}

type EventTriggerSaveResponseWire APIResponse[EventTriggerWire]

type EventTriggerDeleteResponseWire APIResponse[struct{}]
