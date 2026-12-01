package common

import (
	"encoding/json"
	"time"

	"github.com/disgoorg/snowflake/v2"
	gonanoid "github.com/matoous/go-nanoid"
)

type ID = snowflake.ID

func init() {
	// Discord sends some snowflakes as JSON numbers instead of strings. Without this the whole
	// event fails to decode ("failed to unquote snowflake") and we silently drop the guild.
	snowflake.AllowUnquoted = true
}

type NullID struct {
	Valid bool
	ID    ID
}

func (n NullID) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(n.ID)
}

func (n *NullID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		n.Valid = false
		return nil
	}

	n.Valid = true
	return json.Unmarshal(data, &n.ID)
}

const (
	internalIDAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// 62^12 is about 3e21, so a collision between two IDs is practically impossible. The IDs are
	// primary keys, and a collision would make the insert fail.
	internalIDLength = 12
)

func InternalID() string {
	id, _ := gonanoid.Generate(internalIDAlphabet, internalIDLength)
	return id
}

func SnowflakeID() snowflake.ID {
	return snowflake.New(time.Now().UTC())
}

func ParseID(id string) (ID, error) {
	return snowflake.Parse(id)
}

func DefinitelyID(id string) ID {
	res, _ := snowflake.Parse(id)
	return res
}

func NullIDFromPtr(id *ID) NullID {
	if id == nil {
		return NullID{Valid: false}
	}
	return NullID{Valid: true, ID: *id}
}

// NullIDFrom treats 0 as no ID, which is how Discord leaves optional IDs out.
func NullIDFrom(id ID) NullID {
	return NullID{Valid: id != 0, ID: id}
}
