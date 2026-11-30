package wire

import (
	"encoding/json"
	"errors"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

// MaxSharedMessageDataBytes caps a shared message's data. Sharing needs no login, so without a cap
// anyone could fill the database. A whole editor message stays well under it.
const MaxSharedMessageDataBytes = 1024 * 1024

type SharedMessageWire struct {
	ID        string          `json:"id"`
	CreatedAt time.Time       `json:"created_at"`
	ExpiresAt time.Time       `json:"expires_at"`
	Data      json.RawMessage `json:"data"`
	URL       string          `json:"url"`
}

type SharedMessageCreateRequestWire struct {
	Data json.RawMessage `json:"data"`
}

func (req SharedMessageCreateRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Data,
			validation.Required,
			validation.Length(0, MaxSharedMessageDataBytes),
			validation.By(validateSharedMessageData),
		),
	)
}

// validateSharedMessageData checks that the data is a JSON object whose known message fields have
// the right types. Unknown fields are kept, as the editor saves some the server doesn't model. It
// doesn't enforce Discord's own field limits; those are checked when the message is actually sent.
func validateSharedMessageData(value any) error {
	var msg *actions.MessageWithActions
	if err := json.Unmarshal(value.(json.RawMessage), &msg); err != nil {
		return err
	}
	if msg == nil {
		return errors.New("the message must be a JSON object, got null")
	}
	return nil
}

type SharedMessageCreateResponseWire APIResponse[SharedMessageWire]

type SharedMessageGetResponseWire APIResponse[SharedMessageWire]
