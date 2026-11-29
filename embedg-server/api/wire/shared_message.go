package wire

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

// MaxSharedMessageDataBytes caps the size of a shared message's data. A shared message holds a
// whole editor document (content, embeds, components and actions), which stays well under this even
// with every field filled. The endpoint is unauthenticated, so without a cap anyone could store
// arbitrary megabytes until the database fills up.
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

// validateSharedMessageData checks that the data is a message object the editor could have
// produced, rather than an arbitrary JSON blob. It doesn't enforce Discord's own field limits;
// those are checked when the message is actually sent.
func validateSharedMessageData(value any) error {
	raw, ok := value.(json.RawMessage)
	if !ok {
		return errors.New("must be a message object")
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("must be a message object")
	}
	if err := json.Unmarshal(raw, &actions.MessageWithActions{}); err != nil {
		return errors.New("must be a valid message")
	}
	return nil
}

type SharedMessageCreateResponseWire APIResponse[SharedMessageWire]

type SharedMessageGetResponseWire APIResponse[SharedMessageWire]
