package audit_log

import (
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestEntryToWire(t *testing.T) {
	deleted := entryToWire(model.AuditLogEntry{
		Entity:    model.AuditLogEntityWebhook,
		Action:    model.AuditLogActionDeleted,
		Data:      model.AuditLogData{Name: "Captain Hook"},
		CreatedAt: time.Now(),
	})
	if deleted.UserID.Valid {
		t.Errorf("UserID = %v, want null for an entry without a user", deleted.UserID)
	}
	if deleted.Name.String != "Captain Hook" || deleted.Source.Valid || deleted.Count.Valid {
		t.Errorf("got name %v, source %v, count %v, want only the name", deleted.Name, deleted.Source, deleted.Count)
	}
	if deleted.Added == nil || deleted.Removed == nil {
		t.Error("Added and Removed are nil, want empty lists so the app can read them")
	}

	sent := entryToWire(model.AuditLogEntry{
		UserID: 42,
		Entity: model.AuditLogEntityMessage,
		Action: model.AuditLogActionSent,
		Data:   model.AuditLogData{Source: model.MessageSourceEmbedCommand},
	})
	if !sent.UserID.Valid || sent.UserID.ID != 42 || sent.Source.String != "embed_command" {
		t.Errorf("got user %v and source %v, want 42 and embed_command", sent.UserID, sent.Source)
	}
}
