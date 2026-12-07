package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// StickyMessage keeps a saved message at the bottom of a channel by posting it again whenever
// something else is sent after it.
type StickyMessage struct {
	ID string
	// CreatorID is who saved it last. The actions of the message run with their permissions.
	CreatorID      common.ID
	GuildID        common.ID
	ChannelID      common.ID
	SavedMessageID string
	Name           string
	// Cooldown is the least time between two posts.
	Cooldown time.Duration
	Enabled  bool
	// RepostPending posts it again even if nothing was sent after it, as it was just saved.
	RepostPending bool
	// MessageID is the posted message and MessageChannelID the channel it's in, which an edit may
	// have moved the sticky message away from.
	MessageID        common.NullID
	MessageChannelID common.NullID
	// MessageWebhookID is the webhook that sent MessageID, invalid when the custom bot sent it.
	MessageWebhookID common.NullID
	LastPostedAt     null.Time
	// LastError explains to the user why it was stopped.
	LastError   null.String
	LastErrorAt null.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
