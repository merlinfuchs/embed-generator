package audit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type fakeStore struct {
	inserted [][]model.AuditLogEntry
	err      error
}

func (f *fakeStore) InsertAuditLogEntries(_ context.Context, entries []model.AuditLogEntry) error {
	f.inserted = append(f.inserted, entries)
	return f.err
}

func (f *fakeStore) DeleteAuditLogEntriesBefore(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func TestLoggerFlush(t *testing.T) {
	store := &fakeStore{}
	logger := NewLogger(store, common.Shards{})

	logger.flush(context.Background())
	if len(store.inserted) != 0 {
		t.Fatalf("flush() with nothing logged wrote %v", store.inserted)
	}

	logger.Log(model.AuditLogEntry{GuildID: 1, Action: model.AuditLogActionFormCreated})
	logger.Log(model.AuditLogEntry{GuildID: 1, Action: model.AuditLogActionFormDeleted})
	logger.flush(context.Background())

	if len(store.inserted) != 1 || len(store.inserted[0]) != 2 {
		t.Fatalf("flush() wrote %v, want one batch of 2", store.inserted)
	}
	if store.inserted[0][0].CreatedAt.IsZero() {
		t.Error("Log() didn't set CreatedAt")
	}

	// A failed write is logged and dropped, not retried forever.
	store.err = errors.New("down")
	logger.Log(model.AuditLogEntry{GuildID: 1})
	logger.flush(context.Background())
	logger.flush(context.Background())
	if len(store.inserted) != 2 {
		t.Fatalf("flush() after a failure wrote %d batches, want 2", len(store.inserted))
	}
}

func TestLoggerDropsPastMaxBuffered(t *testing.T) {
	logger := NewLogger(&fakeStore{}, common.Shards{})
	for range maxBuffered + 2 {
		logger.Log(model.AuditLogEntry{GuildID: 1})
	}

	entries, dropped := logger.take()
	if len(entries) != maxBuffered || dropped != 2 {
		t.Fatalf("take() = %d entries, %d dropped, want %d and 2", len(entries), dropped, maxBuffered)
	}
}

func TestChangeEntry(t *testing.T) {
	got := ChangeEntry(1, 2, model.AuditLogActionFormCreated, "abc", model.AuditLogData{Name: "Apply"})
	if got.TargetID.String != "abc" || !got.TargetID.Valid || got.Data.Name != "Apply" {
		t.Errorf("ChangeEntry() = %+v", got)
	}
	if got := ChangeEntry(1, 2, model.AuditLogActionCustomBotDisabled, "", model.AuditLogData{}); got.TargetID.Valid {
		t.Errorf("ChangeEntry() without a target = %+v", got)
	}
}

func TestMessageEntry(t *testing.T) {
	webhookID := common.ID(30)
	msg := &discord.Message{ID: 10, ChannelID: 20, WebhookID: &webhookID}

	got := MessageEntry(1, 2, true, msg, model.MessageSourceDashboard)
	if got.Action != model.AuditLogActionMessageEdited || got.GuildID != 1 || got.UserID != 2 {
		t.Errorf("MessageEntry() = %+v", got)
	}
	if got.MessageID.ID != 10 || got.ChannelID.ID != 20 || got.WebhookID.ID != 30 {
		t.Errorf("MessageEntry() ids = %+v", got)
	}
	if got.Data.Source != model.MessageSourceDashboard {
		t.Errorf("MessageEntry() data = %v", got.Data)
	}

	// A message the bot sent without a webhook, like a custom bot reply, has none.
	if got := MessageEntry(1, 2, false, &discord.Message{ID: 10}, model.MessageSourceEmbedCommand); got.WebhookID.Valid || got.Action != model.AuditLogActionMessageSent {
		t.Errorf("MessageEntry() without webhook = %+v", got)
	}
}

func TestLoggerClose(t *testing.T) {
	store := &fakeStore{}
	logger := NewLogger(store, common.Shards{})

	logger.Log(model.AuditLogEntry{GuildID: 1})
	logger.Close(context.Background())
	if len(store.inserted) != 1 {
		t.Fatalf("Close() wrote %d batches, want 1", len(store.inserted))
	}
}
