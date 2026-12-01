package audit

import (
	"context"
	"log/slog"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

const (
	writeTimeout = 5 * time.Second

	freeDays    = 7
	premiumDays = 30
	// retention is how long entries are kept, as long as the longest plan shows them.
	retention     = premiumDays * 24 * time.Hour
	sweepInterval = time.Hour
	sweepBatch    = 10_000
)

// Logger writes audit log entries.
type Logger struct {
	store  store.AuditLogStore
	shards common.Shards
}

func NewLogger(store store.AuditLogStore, shards common.Shards) *Logger {
	return &Logger{store: store, shards: shards}
}

// Log writes the entry right away. Call it after what it logs succeeded. A failed write is only
// logged, it never fails what's being logged.
func (l *Logger) Log(ctx context.Context, entry model.AuditLogEntry) {
	entry.CreatedAt = time.Now().UTC()

	// What's logged already happened, so a request that's cancelled now still gets its entry.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()

	if err := l.store.InsertAuditLogEntry(ctx, entry); err != nil {
		slog.Error(
			"Failed to write audit log entry",
			slog.String("guild_id", entry.GuildID.String()),
			slog.String("entity", string(entry.Entity)),
			slog.String("action", string(entry.Action)),
			slog.Any("error", err),
		)
	}
}

// Run deletes entries past retention on the leader, right away and then every sweepInterval so a
// leader that restarts often still gets to it.
func (l *Logger) Run(ctx context.Context) {
	if !l.shards.IsLeader() {
		return
	}

	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		l.deleteOld(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// deleteOld deletes old entries in batches, so one statement never holds locks on a whole day
// of them.
func (l *Logger) deleteOld(ctx context.Context) {
	before := time.Now().UTC().Add(-retention)
	for {
		deleted, err := l.store.DeleteAuditLogEntriesBefore(ctx, before, sweepBatch)
		if err != nil {
			if ctx.Err() == nil {
				slog.Error("Failed to delete old audit log entries", slog.Any("error", err))
			}
			return
		}
		if deleted < sweepBatch {
			return
		}
	}
}

// PremiumDays is how far back Premium shows the log.
const PremiumDays = premiumDays

// VisibleDays is how far back a server's plan shows the log. It's read from the plan every time, so
// an upgrade shows the older entries right away and a downgrade hides them.
func VisibleDays(features model.PlanFeatures) int {
	if features.IsPremium {
		return premiumDays
	}
	return freeDays
}

// ChangeEntry is the entry for a change userID made to something of the guild's, like a form.
// targetID is the entity's ID, empty for things a guild only has one of.
func ChangeEntry(guildID common.ID, userID common.ID, entity model.AuditLogEntity, action model.AuditLogAction, targetID string, data model.AuditLogData) model.AuditLogEntry {
	return model.AuditLogEntry{
		GuildID:  guildID,
		UserID:   userID,
		Entity:   entity,
		Action:   action,
		TargetID: null.NewString(targetID, targetID != ""),
		Data:     data,
	}
}

// MessageEntry is the entry for a message userID sent or edited through the bot.
func MessageEntry(guildID common.ID, userID common.ID, edited bool, msg *discord.Message, source model.MessageSource) model.AuditLogEntry {
	action := model.AuditLogActionSent
	if edited {
		action = model.AuditLogActionEdited
	}
	return model.AuditLogEntry{
		GuildID:   guildID,
		UserID:    userID,
		Entity:    model.AuditLogEntityMessage,
		Action:    action,
		ChannelID: common.NullIDFrom(msg.ChannelID),
		MessageID: common.NullIDFrom(msg.ID),
		WebhookID: common.NullIDFromPtr(msg.WebhookID),
		Data:      model.AuditLogData{Source: source},
	}
}
