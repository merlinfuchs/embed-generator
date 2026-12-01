package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

var _ store.AuditLogStore = (*Client)(nil)

func (c *Client) InsertAuditLogEntry(ctx context.Context, entry model.AuditLogEntry) error {
	data, err := json.Marshal(entry.Data)
	if err != nil {
		return fmt.Errorf("failed to encode audit log data: %w", err)
	}

	return c.Q.InsertAuditLogEntry(ctx, pgmodel.InsertAuditLogEntryParams{
		GuildID:   int64(entry.GuildID),
		UserID:    int64(entry.UserID),
		Entity:    string(entry.Entity),
		Action:    string(entry.Action),
		TargetID:  pgtype.Text{String: entry.TargetID.String, Valid: entry.TargetID.Valid},
		ChannelID: nullIDToInt8(entry.ChannelID),
		MessageID: nullIDToInt8(entry.MessageID),
		WebhookID: nullIDToInt8(entry.WebhookID),
		Data:      data,
		CreatedAt: pgtype.Timestamp{Time: entry.CreatedAt, Valid: true},
	})
}

func (c *Client) DeleteAuditLogEntriesBefore(ctx context.Context, before time.Time, limit int) (int64, error) {
	return c.Q.DeleteAuditLogEntriesBefore(ctx, pgmodel.DeleteAuditLogEntriesBeforeParams{
		Before:  pgtype.Timestamp{Time: before, Valid: true},
		MaxRows: int32(limit),
	})
}

func nullIDToInt8(id common.NullID) pgtype.Int8 {
	return pgtype.Int8{Int64: int64(id.ID), Valid: id.Valid}
}
