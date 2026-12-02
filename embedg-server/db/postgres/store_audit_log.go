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
	"gopkg.in/guregu/null.v4"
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

func (c *Client) ListAuditLogEntries(ctx context.Context, params store.ListAuditLogEntriesParams) ([]model.AuditLogEntry, *store.AuditLogCursor, error) {
	// One more than a page, to know whether there's another one.
	rows, err := c.Q.ListAuditLogEntries(ctx, pgmodel.ListAuditLogEntriesParams{
		GuildID:    int64(params.GuildID),
		AppID:      int64(params.AppID),
		Entity:     string(params.Entity),
		Since:      pgtype.Timestamp{Time: params.Since, Valid: true},
		Before:     pgtype.Timestamp{Time: params.After.Time, Valid: true},
		BeforeKind: params.After.Kind,
		BeforeID:   params.After.ID,
		MaxRows:    int32(params.Limit + 1),
	})
	if err != nil {
		return nil, nil, err
	}

	var next *store.AuditLogCursor
	if len(rows) > params.Limit {
		rows = rows[:params.Limit]
		last := rows[len(rows)-1]
		next = &store.AuditLogCursor{Time: last.CreatedAt.Time, Kind: last.Kind, ID: last.SortID}
	}

	entries := make([]model.AuditLogEntry, len(rows))
	for i, row := range rows {
		var data model.AuditLogData
		if err := json.Unmarshal(row.Data, &data); err != nil {
			return nil, nil, fmt.Errorf("failed to decode audit log data: %w", err)
		}

		entries[i] = model.AuditLogEntry{
			GuildID:   params.GuildID,
			UserID:    common.ID(row.UserID),
			Entity:    model.AuditLogEntity(row.Entity),
			Action:    model.AuditLogAction(row.Action),
			TargetID:  null.NewString(row.TargetID.String, row.TargetID.Valid),
			ChannelID: int8ToNullID(row.ChannelID),
			MessageID: int8ToNullID(row.MessageID),
			WebhookID: int8ToNullID(row.WebhookID),
			Data:      data,
			CreatedAt: row.CreatedAt.Time,
		}
	}
	return entries, next, nil
}

func (c *Client) ListMessageAuditLogEntries(ctx context.Context, guildID common.ID, messageID common.ID, since time.Time) ([]model.AuditLogEntry, error) {
	rows, err := c.Q.ListMessageAuditLogEntries(ctx, pgmodel.ListMessageAuditLogEntriesParams{
		MessageID: pgtype.Int8{Int64: int64(messageID), Valid: true},
		GuildID:   int64(guildID),
		Since:     pgtype.Timestamp{Time: since, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	entries := make([]model.AuditLogEntry, len(rows))
	for i, row := range rows {
		var data model.AuditLogData
		if err := json.Unmarshal(row.Data, &data); err != nil {
			return nil, fmt.Errorf("failed to decode audit log data: %w", err)
		}
		entries[i] = model.AuditLogEntry{
			GuildID:   common.ID(row.GuildID),
			UserID:    common.ID(row.UserID),
			Entity:    model.AuditLogEntity(row.Entity),
			Action:    model.AuditLogAction(row.Action),
			TargetID:  null.NewString(row.TargetID.String, row.TargetID.Valid),
			ChannelID: int8ToNullID(row.ChannelID),
			MessageID: int8ToNullID(row.MessageID),
			WebhookID: int8ToNullID(row.WebhookID),
			Data:      data,
			CreatedAt: row.CreatedAt.Time,
		}
	}
	return entries, nil
}

func int8ToNullID(v pgtype.Int8) common.NullID {
	return common.NullID{ID: common.ID(v.Int64), Valid: v.Valid}
}

func nullIDToInt8(id common.NullID) pgtype.Int8 {
	return pgtype.Int8{Int64: int64(id.ID), Valid: id.Valid}
}
