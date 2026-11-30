package wire

import (
	"encoding/json"
	"errors"
	"net/url"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/guregu/null.v4"
)

type EmbedLinkCreateRequestWire struct {
	Url            string          `json:"url"`
	ThemeColor     null.String     `json:"theme_color"`
	OgTitle        null.String     `json:"og_title"`
	OgSiteName     null.String     `json:"og_site_name"`
	OgDescription  null.String     `json:"og_description"`
	OgImage        null.String     `json:"og_image"`
	OeType         null.String     `json:"oe_type"`
	OeAuthorName   null.String     `json:"oe_author_name"`
	OeAuthorUrl    null.String     `json:"oe_author_url"`
	OeProviderName null.String     `json:"oe_provider_name"`
	OeProviderUrl  null.String     `json:"oe_provider_url"`
	TwCard         null.String     `json:"tw_card"`
	ComponentEmbed json.RawMessage `json:"component_embed"`
}

// Creating an Embed Link needs no login and links are kept for good, so every field is capped.
// The text limits match the editor's and Discord's embed limits.
const (
	embedLinkMaxURL   = 2048
	embedLinkMaxText  = 256
	embedLinkMaxDesc  = 4096
	embedLinkMaxShort = 32
)

func (req EmbedLinkCreateRequestWire) Validate() error {
	// The component embed is parsed by the handler, which needs the value.
	return validation.ValidateStruct(&req,
		validation.Field(&req.Url, validation.Required, validation.Length(0, embedLinkMaxURL), validation.By(validateWebURL)),
		validation.Field(&req.ThemeColor, validation.Length(0, embedLinkMaxShort)),
		validation.Field(&req.OgTitle, validation.RuneLength(0, embedLinkMaxText)),
		validation.Field(&req.OgSiteName, validation.RuneLength(0, embedLinkMaxText)),
		validation.Field(&req.OgDescription, validation.RuneLength(0, embedLinkMaxDesc)),
		validation.Field(&req.OgImage, validation.Length(0, embedLinkMaxURL)),
		validation.Field(&req.OeType, validation.Length(0, embedLinkMaxShort)),
		validation.Field(&req.OeAuthorName, validation.RuneLength(0, embedLinkMaxText)),
		validation.Field(&req.OeAuthorUrl, validation.Length(0, embedLinkMaxURL)),
		validation.Field(&req.OeProviderName, validation.RuneLength(0, embedLinkMaxText)),
		validation.Field(&req.OeProviderUrl, validation.Length(0, embedLinkMaxURL)),
		validation.Field(&req.TwCard, validation.Length(0, embedLinkMaxShort)),
	)
}

// The link page only redirects to http and https URLs, so anything else would be a dead link.
func validateWebURL(v any) error {
	u, err := url.Parse(v.(string))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("must start with http:// or https://")
	}
	return nil
}

type EmbedLinkCreateResponseDataWire struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type EmbedLinkCreateResponseWire APIResponse[EmbedLinkCreateResponseDataWire]

type EmbedLinkOEmbedResponseWire struct {
	Type         string `json:"type,omitempty"`
	Title        string `json:"title,omitempty"`
	AuthorName   string `json:"author_name,omitempty"`
	AuthorUrl    string `json:"author_url,omitempty"`
	ProviderName string `json:"provider_name,omitempty"`
	ProviderUrl  string `json:"provider_url,omitempty"`
}
