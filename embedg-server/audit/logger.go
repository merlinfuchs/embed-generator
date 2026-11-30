package audit

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const (
	flushInterval = time.Second
	writeTimeout  = 30 * time.Second
	// Entries past this wait for the next flush are dropped, so a database outage can't grow the
	// buffer without bound.
	maxBuffered = 100_000

	// Retention is how long entries are kept, the longest any plan shows them.
	Retention     = 30 * 24 * time.Hour
	sweepInterval = time.Hour
	sweepBatch    = 10_000
)

// Logger writes audit log entries in the background. Logging never blocks or fails what's being
// logged: entries are buffered and written once a second, so a crash can lose the last second.
type Logger struct {
	store  store.AuditLogStore
	shards common.Shards

	mutex   sync.Mutex
	buffer  []model.AuditLogEntry
	dropped int
}

func NewLogger(store store.AuditLogStore, shards common.Shards) *Logger {
	return &Logger{store: store, shards: shards}
}

func (l *Logger) Log(entry model.AuditLogEntry) {
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	if len(l.buffer) >= maxBuffered {
		l.dropped++
		return
	}
	l.buffer = append(l.buffer, entry)
}

func (l *Logger) take() ([]model.AuditLogEntry, int) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	entries, dropped := l.buffer, l.dropped
	l.buffer = nil
	l.dropped = 0
	return entries, dropped
}

// Run writes the buffered entries every second until ctx is done, then writes what's left. The
// leader also deletes entries past Retention.
func (l *Logger) Run(ctx context.Context) {
	if l.shards.IsLeader() {
		go l.sweep(ctx)
	}

	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			l.flush(context.WithoutCancel(ctx))
			return
		case <-ticker.C:
			l.flush(ctx)
		}
	}
}

func (l *Logger) flush(ctx context.Context) {
	entries, dropped := l.take()
	if dropped != 0 {
		slog.Warn("Too many audit log entries waiting to be written, dropped some", slog.Int("count", dropped))
	}
	if len(entries) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	if err := l.store.InsertAuditLogEntries(ctx, entries); err != nil {
		slog.Error("Failed to write audit log entries", slog.Int("count", len(entries)), slog.Any("error", err))
	}
}

// sweep deletes old entries in batches, so one statement never holds locks on a whole day of them.
func (l *Logger) sweep(ctx context.Context) {
	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			before := time.Now().UTC().Add(-Retention)
			for {
				deleted, err := l.store.DeleteAuditLogEntriesBefore(ctx, before, sweepBatch)
				if err != nil {
					slog.Error("Failed to delete old audit log entries", slog.Any("error", err))
					break
				}
				if deleted < sweepBatch {
					break
				}
			}
		}
	}
}

// MessageEntry is the entry for a message userID sent or edited through the bot.
func MessageEntry(guildID common.ID, userID common.ID, edited bool, msg *discord.Message, source model.MessageSource) model.AuditLogEntry {
	action := model.AuditLogActionMessageSent
	if edited {
		action = model.AuditLogActionMessageEdited
	}
	return model.AuditLogEntry{
		GuildID:   guildID,
		UserID:    common.NullIDFrom(userID),
		Action:    action,
		ChannelID: common.NullIDFrom(msg.ChannelID),
		MessageID: common.NullIDFrom(msg.ID),
		WebhookID: common.NullIDFromPtr(msg.WebhookID),
		Data:      map[string]any{"source": source},
	}
}
