package wire

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// AuditLogPageSize is how many entries one page of the audit log holds.
const AuditLogPageSize = 50

type AuditLogGrantWire struct {
	// Type is "permission", "role" or "user".
	Type     string    `json:"type"`
	TargetID common.ID `json:"target_id"`
}

type AuditLogEntryWire struct {
	// UserID is who did it, null when nobody is known, like for a deleted webhook.
	UserID common.NullID `json:"user_id"`
	// Entity is what the entry is about: "message", "saved_message", "scheduled_message", "form",
	// "custom_bot", "custom_command", "access" or "webhook".
	Entity string `json:"entity"`
	// Action is what happened to it, like "sent" or "created".
	Action    string        `json:"action"`
	TargetID  null.String   `json:"target_id"`
	ChannelID common.NullID `json:"channel_id"`
	MessageID common.NullID `json:"message_id"`
	WebhookID common.NullID `json:"webhook_id"`

	// Name is the name of what the entry is about, as it was then. Webhooks have their latest
	// name.
	Name null.String `json:"name"`
	// Source is where a sent or edited message came from: "dashboard", "embed_command",
	// "scheduled_message" or "scheduled_test".
	Source null.String `json:"source"`
	// Count is how many custom commands were deployed.
	Count   null.Int            `json:"count"`
	Added   []AuditLogGrantWire `json:"added"`
	Removed []AuditLogGrantWire `json:"removed"`

	CreatedAt time.Time `json:"created_at"`
}

type AuditLogUserWire struct {
	ID        common.ID `json:"id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
}

type AuditLogWire struct {
	Entries []AuditLogEntryWire `json:"entries"`
	// Users are the users of the entries who logged in to Embed Generator before. The others
	// can be looked up one at a time.
	Users []AuditLogUserWire `json:"users"`
	// Days is how far back the server's plan shows the log, PremiumDays how far Premium does.
	Days        int `json:"days"`
	PremiumDays int `json:"premium_days"`
	// NextCursor gets the next page of older entries when passed as cursor. It's null on the
	// last page.
	NextCursor null.String `json:"next_cursor"`
}

type ListAuditLogResponseWire APIResponse[AuditLogWire]

type GetAuditLogUserResponseWire APIResponse[AuditLogUserWire]
