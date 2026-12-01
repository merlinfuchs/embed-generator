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

	sweepInterval = time.Hour
	sweepBatch    = 10_000
)

// Logger writes audit log entries.
type Logger struct {
	store  store.AuditLogStore
	shards common.Shards
	// retention is how long entries are kept, as long as the plan that shows the most days.
	retention time.Duration
}

func NewLogger(store store.AuditLogStore, shards common.Shards, plans []model.Plan) *Logger {
	// Without a default plan, free servers have no features and still see the log.
	days := model.PlanFeatures{}.AuditLogVisibleDays()
	for _, plan := range plans {
		days = max(days, plan.Features.AuditLogVisibleDays())
	}
	return &Logger{store: store, shards: shards, retention: time.Duration(days) * 24 * time.Hour}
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
	before := time.Now().UTC().Add(-l.retention)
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
