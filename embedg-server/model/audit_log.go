package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// AuditLogEntity is the kind of thing an entry is about.
type AuditLogEntity string

const (
	AuditLogEntityMessage          AuditLogEntity = "message"
	AuditLogEntitySavedMessage     AuditLogEntity = "saved_message"
	AuditLogEntityScheduledMessage AuditLogEntity = "scheduled_message"
	AuditLogEntityStickyMessage    AuditLogEntity = "sticky_message"
	AuditLogEntityEventTrigger     AuditLogEntity = "event_trigger"
	AuditLogEntityForm             AuditLogEntity = "form"
	AuditLogEntityCustomBot        AuditLogEntity = "custom_bot"
	AuditLogEntityCustomCommand    AuditLogEntity = "custom_command"
	AuditLogEntityAccess           AuditLogEntity = "access"
	// AuditLogEntityWebhook entries aren't stored. They come from guild_webhooks when reading, for
	// webhooks created and deleted outside the bot.
	AuditLogEntityWebhook AuditLogEntity = "webhook"
)

func (e AuditLogEntity) Valid() bool {
	switch e {
	case AuditLogEntityMessage, AuditLogEntitySavedMessage, AuditLogEntityScheduledMessage, AuditLogEntityStickyMessage,
		AuditLogEntityEventTrigger, AuditLogEntityForm,
		AuditLogEntityCustomBot, AuditLogEntityCustomCommand, AuditLogEntityAccess, AuditLogEntityWebhook:
		return true
	}
	return false
}

// AuditLogAction is what happened to the entity.
type AuditLogAction string

const (
	AuditLogActionSent            AuditLogAction = "sent"
	AuditLogActionEdited          AuditLogAction = "edited"
	AuditLogActionCreated         AuditLogAction = "created"
	AuditLogActionUpdated         AuditLogAction = "updated"
	AuditLogActionDeleted         AuditLogAction = "deleted"
	AuditLogActionImported        AuditLogAction = "imported"
	AuditLogActionConfigured      AuditLogAction = "configured"
	AuditLogActionPresenceUpdated AuditLogAction = "presence_updated"
	AuditLogActionDisabled        AuditLogAction = "disabled"
	AuditLogActionDeployed        AuditLogAction = "deployed"
)

// AuditLogEntry is something a dashboard user did in a guild, or the bot did for them. It never
// holds message content.
type AuditLogEntry struct {
	GuildID common.ID
	// UserID is who did it. For scheduled messages that's who created the schedule. It's 0 when
	// nobody is known, like for a webhook's deletion.
	UserID common.ID
	Entity AuditLogEntity
	Action AuditLogAction
	// TargetID is the ID of the entity, empty for things a guild only has one of.
	TargetID  null.String
	ChannelID common.NullID
	MessageID common.NullID
	WebhookID common.NullID
	Data      AuditLogData
	CreatedAt time.Time
}

// AuditLogData holds the details for showing an entry.
type AuditLogData struct {
	// Name is the name of the saved message, scheduled message, sticky message, event trigger, form,
	// custom command or custom bot the entry is about, as it was then.
	Name string `json:"name,omitempty"`
	// Source is where a sent or edited message came from.
	Source MessageSource `json:"source,omitempty"`
	// Count is how many custom commands were deployed.
	Count int `json:"count,omitempty"`
	// Added and Removed are the grants an access change added and removed.
	Added   []AuditLogGrant `json:"added,omitempty"`
	Removed []AuditLogGrant `json:"removed,omitempty"`
}

type AuditLogGrant struct {
	Type     AccessGrantType `json:"type"`
	TargetID common.ID       `json:"target_id"`
}

type MessageSource string

const (
	MessageSourceDashboard        MessageSource = "dashboard"
	MessageSourceEmbedCommand     MessageSource = "embed_command"
	MessageSourceScheduledMessage MessageSource = "scheduled_message"
	// MessageSourceScheduledTest is a test send from the scheduled message editor.
	MessageSourceScheduledTest MessageSource = "scheduled_test"
)
