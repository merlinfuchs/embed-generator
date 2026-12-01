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
	row := make([]any, len(auditLogColumns))
	_, err := c.DB.CopyFrom(ctx, pgx.Identifier{"audit_log"}, auditLogColumns, pgx.CopyFromSlice(len(entries), func(i int) ([]any, error) {
		entry := entries[i]
		data, err := json.Marshal(entry.Data)
		if err != nil {
			return nil, fmt.Errorf("failed to encode audit log data: %w", err)
		}

		row[0] = int64(entry.GuildID)
		row[1] = int64(entry.UserID)
		row[2] = string(entry.Action)
		row[3] = entry.TargetID.Ptr()
		row[4] = nullIDPtr(entry.ChannelID)
		row[5] = nullIDPtr(entry.MessageID)
		row[6] = nullIDPtr(entry.WebhookID)
		row[7] = data
		row[8] = entry.CreatedAt
		return row, nil
	}))
	return err
}

func (c *Client) DeleteAuditLogEntriesBefore(ctx context.Context, before time.Time, limit int) (int64, error) {
	return c.Q.DeleteAuditLogEntriesBefore(ctx, pgmodel.DeleteAuditLogEntriesBeforeParams{
		Before:  pgtype.Timestamp{Time: before, Valid: true},
		MaxRows: int32(limit),
	})
}
