package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

var _ store.AuditLogStore = (*Client)(nil)

var auditLogColumns = []string{"guild_id", "user_id", "action", "target_id", "channel_id", "message_id", "webhook_id", "data", "created_at"}

// InsertAuditLogEntries copies the entries in, which is one round trip however many there are.
func (c *Client) InsertAuditLogEntries(ctx context.Context, entries []model.AuditLogEntry) error {
	rows := make([][]any, len(entries))
	for i, entry := range entries {
		data := entry.Data
		if data == nil {
			data = map[string]any{}
		}
		raw, err := json.Marshal(data)
		if err != nil {
			return fmt.Errorf("failed to encode audit log data: %w", err)
		}

		rows[i] = []any{
			int64(entry.GuildID),
			nullIDPtr(entry.UserID),
			string(entry.Action),
			entry.TargetID.Ptr(),
			nullIDPtr(entry.ChannelID),
			nullIDPtr(entry.MessageID),
			nullIDPtr(entry.WebhookID),
			string(raw),
			entry.CreatedAt,
		}
	}

	_, err := c.DB.CopyFrom(ctx, pgx.Identifier{"audit_log"}, auditLogColumns, pgx.CopyFromRows(rows))
	return err
}

func (c *Client) DeleteAuditLogEntriesBefore(ctx context.Context, before time.Time, limit int) (int64, error) {
	return c.Q.DeleteAuditLogEntriesBefore(ctx, pgmodel.DeleteAuditLogEntriesBeforeParams{
		Before:  pgtype.Timestamp{Time: before, Valid: true},
		MaxRows: int32(limit),
	})
}
