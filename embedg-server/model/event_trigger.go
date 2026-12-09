package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// EventTriggerEvent is what an event trigger listens for.
type EventTriggerEvent string

const (
	EventTriggerEventMemberJoin  EventTriggerEvent = "MEMBER_JOIN"
	EventTriggerEventMemberLeave EventTriggerEvent = "MEMBER_LEAVE"
)

func (e EventTriggerEvent) Valid() bool {
	switch e {
	case EventTriggerEventMemberJoin, EventTriggerEventMemberLeave:
		return true
	}
	return false
}

// EventTrigger sends a saved message to a channel whenever something happens in the server, like
// a member joining. The custom bot of the server listens for it, the main bot can't.
type EventTrigger struct {
	ID string
	// CreatorID is who saved it last. The actions of the message run with their permissions.
	CreatorID      common.ID
	GuildID        common.ID
	Event          EventTriggerEvent
	ChannelID      common.ID
	SavedMessageID string
	Name           string
	Enabled        bool
	// LastTriggeredAt is when it last sent its message.
	LastTriggeredAt null.Time
	// LastError explains to the user why it was stopped.
	LastError   null.String
	LastErrorAt null.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
