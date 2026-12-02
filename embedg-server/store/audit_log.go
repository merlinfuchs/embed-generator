package store

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type AuditLogStore interface {
	InsertAuditLogEntry(ctx context.Context, entry model.AuditLogEntry) error
	// DeleteAuditLogEntriesBefore deletes up to limit entries created before before.
	DeleteAuditLogEntriesBefore(ctx context.Context, before time.Time, limit int) (int64, error)
	// ListAuditLogEntries returns a page of entries, newest first, and the cursor for the next
	// page, nil on the last one.
	ListAuditLogEntries(ctx context.Context, params ListAuditLogEntriesParams) ([]model.AuditLogEntry, *AuditLogCursor, error)
	// ListMessageAuditLogEntries returns the latest send and the latest edit of the message since
	// since, the ones that exist.
	ListMessageAuditLogEntries(ctx context.Context, guildID common.ID, messageID common.ID, since time.Time) ([]model.AuditLogEntry, error)
}

// AuditLogCursor is where a page of the log starts. Entries with the same time are told apart by
// their kind and ID, so a page break between them doesn't skip any.
type AuditLogCursor struct {
	Time time.Time
	Kind int16
	ID   int64
}

// AuditLogCursorNow starts at the newest entry.
func AuditLogCursorNow() AuditLogCursor {
	return AuditLogCursor{Time: time.Now().UTC(), Kind: 3}
}

func (c AuditLogCursor) String() string {
	return fmt.Sprintf("%d.%d.%d", c.Time.UnixMicro(), c.Kind, c.ID)
}

func ParseAuditLogCursor(s string) (AuditLogCursor, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return AuditLogCursor{}, fmt.Errorf("invalid cursor")
	}
	micros, err1 := strconv.ParseInt(parts[0], 10, 64)
	kind, err2 := strconv.ParseInt(parts[1], 10, 16)
	id, err3 := strconv.ParseInt(parts[2], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return AuditLogCursor{}, fmt.Errorf("invalid cursor")
	}
	return AuditLogCursor{Time: time.UnixMicro(micros).UTC(), Kind: int16(kind), ID: id}, nil
}

type ListAuditLogEntriesParams struct {
	GuildID common.ID
	// AppID is the bot's application. Its webhooks and the custom bot's are left out.
	AppID common.ID
	// Entity only lists entries about this. Empty lists everything.
	Entity model.AuditLogEntity
	Since  time.Time
	After  AuditLogCursor
	Limit  int
}
