package wire

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

const (
	// MinStickyCooldownSeconds and MaxStickyCooldownSeconds bound the time between two posts of
	// a sticky message.
	MinStickyCooldownSeconds = 5
	MaxStickyCooldownSeconds = 3600
)

type StickyMessageWire struct {
	ID             string    `json:"id"`
	CreatorID      common.ID `json:"creator_id"`
	GuildID        common.ID `json:"guild_id"`
	ChannelID      common.ID `json:"channel_id"`
	SavedMessageID string    `json:"saved_message_id"`
	Name           string    `json:"name"`
	// CooldownSeconds is the least time between two posts.
	CooldownSeconds int       `json:"cooldown_seconds"`
	Enabled         bool      `json:"enabled"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	LastPostedAt    null.Time `json:"last_posted_at"`
	// LastError is why it was stopped.
	LastError   null.String `json:"last_error"`
	LastErrorAt null.Time   `json:"last_error_at"`
}

type StickyMessageListResponseWire APIResponse[[]StickyMessageWire]

type StickyMessageSaveRequestWire struct {
	ChannelID       common.ID `json:"channel_id"`
	SavedMessageID  string    `json:"saved_message_id"`
	Name            string    `json:"name"`
	CooldownSeconds int       `json:"cooldown_seconds"`
	Enabled         bool      `json:"enabled"`
}

func (req StickyMessageSaveRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.ChannelID, validation.Required),
		validation.Field(&req.SavedMessageID, validation.Required),
		validation.Field(&req.Name, validation.Required, validation.Length(1, 32)),
		validation.Field(&req.CooldownSeconds,
			validation.Required,
			validation.Min(MinStickyCooldownSeconds),
			validation.Max(MaxStickyCooldownSeconds),
		),
	)
}

type StickyMessageSaveResponseWire APIResponse[StickyMessageWire]

type StickyMessageDeleteResponseWire APIResponse[struct{}]
