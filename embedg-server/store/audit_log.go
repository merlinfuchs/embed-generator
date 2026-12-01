package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type AuditLogStore interface {
	InsertAuditLogEntry(ctx context.Context, entry model.AuditLogEntry) error
	// DeleteAuditLogEntriesBefore deletes up to limit entries created before before.
	DeleteAuditLogEntriesBefore(ctx context.Context, before time.Time, limit int) (int64, error)
}
