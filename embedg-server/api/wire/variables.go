package wire

import (
	"errors"
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// VariableWire is a variable or a field of one. Type is text, number, boolean, object or list. A
// list has the fields of its items.
type VariableWire struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"`
	Fields      []VariableWire `json:"fields"`
}

type VariableFunctionWire struct {
	Name        string `json:"name"`
	Signature   string `json:"signature"`
	Description string `json:"description"`
}

type VariablesWire struct {
	Variables []VariableWire         `json:"variables"`
	Functions []VariableFunctionWire `json:"functions"`
}

type GetVariablesResponseWire APIResponse[VariablesWire]

const (
	// A message has a few hundred texts at most, each up to Discord's 4096 characters.
	maxPreviewTexts      = 1000
	maxPreviewTextLength = 4096
	// maxPreviewLength bounds all texts together, as the preview needs no login. A full message
	// has well under that, and the editor only sends the texts with placeholders.
	maxPreviewLength = 64 << 10
)

type VariablesPreviewRequestWire struct {
	// Scope is webhook, message, component, command or form.
	Scope string `json:"scope"`
	// GuildID and ChannelID are where the message is sent. Without a server, the variables show
	// as their names in brackets.
	GuildID   common.NullID `json:"guild_id"`
	ChannelID common.NullID `json:"channel_id"`
	Texts     []string      `json:"texts"`
}

func (req VariablesPreviewRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Scope, validation.Required, validation.By(func(any) error {
			_, err := variables.ParseScope(req.Scope)
			return err
		})),
		validation.Field(&req.ChannelID, validation.By(func(any) error {
			if req.ChannelID.Valid && !req.GuildID.Valid {
				return errors.New("needs guild_id")
			}
			return nil
		})),
		validation.Field(&req.Texts, validation.Length(0, maxPreviewTexts), validation.Each(validation.RuneLength(0, maxPreviewTextLength)), validation.By(func(any) error {
			total := 0
			for _, text := range req.Texts {
				total += len(text)
			}
			if total > maxPreviewLength {
				return fmt.Errorf("must be at most %d bytes together", maxPreviewLength)
			}
			return nil
		})),
	)
}

// PlaceholderPreviewWire is what a placeholder is replaced with, or why it's sent as written.
// Start and End count UTF-16 code units, like JavaScript, and include the braces.
type PlaceholderPreviewWire struct {
	Start int         `json:"start"`
	End   int         `json:"end"`
	Value null.String `json:"value"`
	// Reason is unknown, unavailable, invalid, failed, empty or too_long when there's no value.
	Reason string `json:"reason"`
	// Detail is the name for unknown and unavailable, and the error for invalid and failed.
	Detail string `json:"detail"`
}

// VariablesPreviewWire has the placeholders of each text of the request, in the same order.
type VariablesPreviewWire struct {
	Texts [][]PlaceholderPreviewWire `json:"texts"`
}

type VariablesPreviewResponseWire APIResponse[VariablesPreviewWire]
