package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type AuditLogAction string

const (
	AuditLogActionMessageSent   AuditLogAction = "message.sent"
	AuditLogActionMessageEdited AuditLogAction = "message.edited"

	AuditLogActionSavedMessageCreated  AuditLogAction = "saved_message.created"
	AuditLogActionSavedMessageUpdated  AuditLogAction = "saved_message.updated"
	AuditLogActionSavedMessageDeleted  AuditLogAction = "saved_message.deleted"
	AuditLogActionSavedMessageImported AuditLogAction = "saved_message.imported"

	AuditLogActionScheduledMessageCreated AuditLogAction = "scheduled_message.created"
	AuditLogActionScheduledMessageUpdated AuditLogAction = "scheduled_message.updated"
	AuditLogActionScheduledMessageDeleted AuditLogAction = "scheduled_message.deleted"

	AuditLogActionFormCreated AuditLogAction = "form.created"
	AuditLogActionFormUpdated AuditLogAction = "form.updated"
	AuditLogActionFormDeleted AuditLogAction = "form.deleted"

	AuditLogActionCustomBotConfigured      AuditLogAction = "custom_bot.configured"
	AuditLogActionCustomBotPresenceUpdated AuditLogAction = "custom_bot.presence_updated"
	AuditLogActionCustomBotDisabled        AuditLogAction = "custom_bot.disabled"

	AuditLogActionCustomCommandCreated   AuditLogAction = "custom_command.created"
	AuditLogActionCustomCommandUpdated   AuditLogAction = "custom_command.updated"
	AuditLogActionCustomCommandDeleted   AuditLogAction = "custom_command.deleted"
	AuditLogActionCustomCommandsDeployed AuditLogAction = "custom_command.deployed"

	AuditLogActionAccessUpdated AuditLogAction = "access.updated"
)

// AuditLogEntry is something a dashboard user did in a guild, or the bot did for them. It never
// holds message content.
type AuditLogEntry struct {
	GuildID common.ID
	// UserID is who did it. For scheduled messages that's who created the schedule.
	UserID    common.NullID
	Action    AuditLogAction
	TargetID  null.String
	ChannelID common.NullID
	MessageID common.NullID
	WebhookID common.NullID
	// Data holds details for showing the entry, like the name of a saved message.
	Data      map[string]any
	CreatedAt time.Time
}

// MessageSource says where a sent message came from, in AuditLogEntry.Data.
type MessageSource string

const (
	MessageSourceDashboard        MessageSource = "dashboard"
	MessageSourceEmbedCommand     MessageSource = "embed_command"
	MessageSourceScheduledMessage MessageSource = "scheduled_message"
)
