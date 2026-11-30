package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type AuditLogStore interface {
	InsertAuditLogEntries(ctx context.Context, entries []model.AuditLogEntry) error
	// DeleteAuditLogEntriesBefore deletes up to limit entries created before before.
	DeleteAuditLogEntriesBefore(ctx context.Context, before time.Time, limit int) (int64, error)
}
