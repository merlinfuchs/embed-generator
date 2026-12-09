package wire

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/guregu/null.v4"
)

type BotProfileWire struct {
	// Nick, Bio, AvatarURL and BannerURL are null where the bot's own is used.
	Nick      null.String `json:"nick"`
	Bio       null.String `json:"bio"`
	AvatarURL null.String `json:"avatar_url"`
	BannerURL null.String `json:"banner_url"`
	UpdatedAt null.Time   `json:"updated_at"`
	// CustomBotActive is set when the server's custom bot replies instead, which this profile
	// doesn't change.
	CustomBotActive bool `json:"custom_bot_active"`
}

type BotProfileGetResponseWire APIResponse[BotProfileWire]

// BotProfileUpdateRequestWire replaces the whole profile. An empty Nick or Bio uses the bot's own.
type BotProfileUpdateRequestWire struct {
	Nick string `json:"nick"`
	Bio  string `json:"bio"`
	// Avatar and Banner are a data URL of the new image, an empty string to remove it, or null to
	// keep the current one.
	Avatar null.String `json:"avatar"`
	Banner null.String `json:"banner"`
}

func (req BotProfileUpdateRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Nick, validation.RuneLength(0, 32)),
		validation.Field(&req.Bio, validation.RuneLength(0, 190)),
	)
}

type BotProfileUpdateResponseWire APIResponse[BotProfileWire]

type BotProfileResetResponseWire APIResponse[BotProfileWire]
