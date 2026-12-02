package audit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type fakeStore struct {
	inserted []model.AuditLogEntry
	ctxErr   error
	err      error
}

func (f *fakeStore) InsertAuditLogEntry(ctx context.Context, entry model.AuditLogEntry) error {
	f.inserted = append(f.inserted, entry)
	f.ctxErr = ctx.Err()
	return f.err
}

func (f *fakeStore) DeleteAuditLogEntriesBefore(context.Context, time.Time, int) (int64, error) {
	return 0, nil
}

func (f *fakeStore) ListAuditLogEntries(context.Context, store.ListAuditLogEntriesParams) ([]model.AuditLogEntry, *store.AuditLogCursor, error) {
	return nil, nil, nil
}

func (f *fakeStore) ListMessageAuditLogEntries(context.Context, common.ID, common.ID, time.Time) ([]model.AuditLogEntry, error) {
	return nil, nil
}

func TestLoggerLog(t *testing.T) {
	store := &fakeStore{}
	logger := NewLogger(store, common.Shards{}, nil)

	// A request that's cancelled by now still gets its entry.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	logger.Log(ctx, ChangeEntry(1, 2, model.AuditLogEntityForm, model.AuditLogActionCreated, "abc", model.AuditLogData{}))

	if len(store.inserted) != 1 || store.ctxErr != nil {
		t.Fatalf("Log() wrote %v with context error %v, want one entry and no error", store.inserted, store.ctxErr)
	}
	if store.inserted[0].CreatedAt.IsZero() {
		t.Error("Log() didn't set CreatedAt")
	}

	// A failed write doesn't panic or retry.
	store.err = errors.New("down")
	logger.Log(context.Background(), ChangeEntry(1, 2, model.AuditLogEntityForm, model.AuditLogActionDeleted, "abc", model.AuditLogData{}))
	if len(store.inserted) != 2 {
		t.Fatalf("Log() after a failure wrote %d entries, want 2", len(store.inserted))
	}
}

func TestChangeEntry(t *testing.T) {
	got := ChangeEntry(1, 2, model.AuditLogEntityForm, model.AuditLogActionCreated, "abc", model.AuditLogData{Name: "Apply"})
	if got.Entity != model.AuditLogEntityForm || got.Action != model.AuditLogActionCreated || got.TargetID.String != "abc" || !got.TargetID.Valid || got.Data.Name != "Apply" {
		t.Errorf("ChangeEntry() = %+v", got)
	}
	if got := ChangeEntry(1, 2, model.AuditLogEntityCustomBot, model.AuditLogActionDisabled, "", model.AuditLogData{}); got.TargetID.Valid {
		t.Errorf("ChangeEntry() without a target = %+v", got)
	}
}

func TestMessageEntry(t *testing.T) {
	webhookID := common.ID(30)
	msg := &discord.Message{ID: 10, ChannelID: 20, WebhookID: &webhookID}

	got := MessageEntry(1, 2, true, msg, model.MessageSourceDashboard)
	if got.Entity != model.AuditLogEntityMessage || got.Action != model.AuditLogActionEdited || got.GuildID != 1 || got.UserID != 2 {
		t.Errorf("MessageEntry() = %+v", got)
	}
	if got.MessageID.ID != 10 || got.ChannelID.ID != 20 || got.WebhookID.ID != 30 {
		t.Errorf("MessageEntry() ids = %+v", got)
	}
	if got.Data.Source != model.MessageSourceDashboard {
		t.Errorf("MessageEntry() data = %v", got.Data)
	}

	// A message the bot sent without a webhook, like a custom bot reply, has none.
	if got := MessageEntry(1, 2, false, &discord.Message{ID: 10}, model.MessageSourceEmbedCommand); got.WebhookID.Valid || got.Action != model.AuditLogActionSent {
		t.Errorf("MessageEntry() without webhook = %+v", got)
	}
}

func TestNewLoggerRetention(t *testing.T) {
	plans := []model.Plan{
		{ID: "default", Default: true, Features: model.PlanFeatures{AuditLogDays: 7}},
		{ID: "premium", Name: "Premium", Features: model.PlanFeatures{IsPremium: true, AuditLogDays: 30}},
		{ID: "ultimate", Name: "Ultimate", Features: model.PlanFeatures{IsPremium: true, AuditLogDays: 90}},
	}
	if got := NewLogger(nil, common.Shards{}, plans).retention; got != 90*24*time.Hour {
		t.Errorf("retention = %v, want 90 days", got)
	}
	if got := NewLogger(nil, common.Shards{}, nil).retention; got != 7*24*time.Hour {
		t.Errorf("retention without plans = %v, want 7 days", got)
	}
}
