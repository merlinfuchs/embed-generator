package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

var _ store.ScheduledMessageStore = (*Client)(nil)

func (c *Client) GetDueScheduledMessages(ctx context.Context, now time.Time, shards common.Shards) ([]model.ScheduledMessage, error) {
	// Owning no shards means owning no guilds, see Shards.Owns.
	if shards.Count <= 0 || len(shards.IDs) == 0 {
		return nil, nil
	}

	shardIDs := make([]int32, len(shards.IDs))
	for i, id := range shards.IDs {
		shardIDs[i] = int32(id)
	}

	rows, err := c.Q.GetDueScheduledMessages(ctx, pgmodel.GetDueScheduledMessagesParams{
		Now:        pgtype.Timestamp{Time: now, Valid: true},
		ShardCount: int32(shards.Count),
		ShardIds:   shardIDs,
	})
	if err != nil {
		return nil, err
	}
	return rowsToScheduledMessages(rows), nil
}

func (c *Client) GetScheduledMessages(ctx context.Context, guildID common.ID) ([]model.ScheduledMessage, error) {
	rows, err := c.Q.GetScheduledMessages(ctx, guildID.String())
	if err != nil {
		return nil, err
	}
	return rowsToScheduledMessages(rows), nil
}

func (c *Client) CountScheduledMessages(ctx context.Context, guildID common.ID) (int64, error) {
	return c.Q.CountScheduledMessages(ctx, guildID.String())
}

func (c *Client) CountPeriodicScheduledMessages(ctx context.Context, guildID common.ID, excludeID string) (int64, error) {
	return c.Q.CountPeriodicScheduledMessages(ctx, pgmodel.CountPeriodicScheduledMessagesParams{
		GuildID:   guildID.String(),
		ExcludeID: excludeID,
	})
}

func (c *Client) GetScheduledMessage(ctx context.Context, guildID common.ID, id string) (*model.ScheduledMessage, error) {
	row, err := c.Q.GetScheduledMessage(ctx, pgmodel.GetScheduledMessageParams{
		ID:      id,
		GuildID: guildID.String(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToScheduledMessage(row), nil
}

func (c *Client) DeleteScheduledMessage(ctx context.Context, guildID common.ID, id string) (*model.ScheduledMessage, error) {
	row, err := c.Q.DeleteScheduledMessage(ctx, pgmodel.DeleteScheduledMessageParams{
		ID:      id,
		GuildID: guildID.String(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToScheduledMessage(row), nil
}

// Start and end, and next for one-time messages, come from the client and may carry an offset.
// pgx writes the wall clock of a TIMESTAMP, not the instant, so they have to be in UTC.
func (c *Client) CreateScheduledMessage(ctx context.Context, msg model.ScheduledMessage) (*model.ScheduledMessage, error) {
	row, err := c.Q.InsertScheduledMessage(ctx, pgmodel.InsertScheduledMessageParams{
		ID:               msg.ID,
		CreatorID:        msg.CreatorID.String(),
		GuildID:          msg.GuildID.String(),
		ChannelID:        msg.ChannelID.String(),
		MessageID:        pgtype.Text{String: msg.MessageID.ID.String(), Valid: msg.MessageID.Valid},
		MessageWebhookID: pgtype.Text{String: msg.MessageWebhookID.ID.String(), Valid: msg.MessageWebhookID.Valid},
		ThreadName:       pgtype.Text{String: msg.ThreadName.String, Valid: msg.ThreadName.Valid},
		SavedMessageID:   msg.SavedMessageID,
		Name:             msg.Name,
		Description:      pgtype.Text{String: msg.Description.String, Valid: msg.Description.Valid},
		CronExpression:   pgtype.Text{String: msg.CronExpression.String, Valid: msg.CronExpression.Valid},
		CronTimezone:     pgtype.Text{String: msg.CronTimezone.String, Valid: msg.CronTimezone.Valid},
		CronInterval:     int16(msg.CronInterval),
		Crosspost:        msg.Crosspost,
		StartAt:          pgtype.Timestamp{Time: msg.StartAt.UTC(), Valid: true},
		EndAt:            pgtype.Timestamp{Time: msg.EndAt.Time.UTC(), Valid: msg.EndAt.Valid},
		NextAt:           pgtype.Timestamp{Time: msg.NextAt.UTC(), Valid: true},
		RunTimes:         timestamps(msg.RunTimes),
		Enabled:          msg.Enabled,
		CreatedAt:        pgtype.Timestamp{Time: msg.CreatedAt, Valid: true},
		UpdatedAt:        pgtype.Timestamp{Time: msg.UpdatedAt, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	return rowToScheduledMessage(row), nil
}

func (c *Client) UpdateScheduledMessage(ctx context.Context, msg model.ScheduledMessage) (*model.ScheduledMessage, error) {
	row, err := c.Q.UpdateScheduledMessage(ctx, pgmodel.UpdateScheduledMessageParams{
		ID:               msg.ID,
		GuildID:          msg.GuildID.String(),
		ChannelID:        msg.ChannelID.String(),
		MessageID:        pgtype.Text{String: msg.MessageID.ID.String(), Valid: msg.MessageID.Valid},
		MessageWebhookID: pgtype.Text{String: msg.MessageWebhookID.ID.String(), Valid: msg.MessageWebhookID.Valid},
		ThreadName:       pgtype.Text{String: msg.ThreadName.String, Valid: msg.ThreadName.Valid},
		SavedMessageID:   msg.SavedMessageID,
		Name:             msg.Name,
		Description:      pgtype.Text{String: msg.Description.String, Valid: msg.Description.Valid},
		CronExpression:   pgtype.Text{String: msg.CronExpression.String, Valid: msg.CronExpression.Valid},
		NextAt:           pgtype.Timestamp{Time: msg.NextAt.UTC(), Valid: true},
		StartAt:          pgtype.Timestamp{Time: msg.StartAt.UTC(), Valid: true},
		EndAt:            pgtype.Timestamp{Time: msg.EndAt.Time.UTC(), Valid: msg.EndAt.Valid},
		RunTimes:         timestamps(msg.RunTimes),
		Enabled:          msg.Enabled,
		UpdatedAt:        pgtype.Timestamp{Time: msg.UpdatedAt, Valid: true},
		CronTimezone:     pgtype.Text{String: msg.CronTimezone.String, Valid: msg.CronTimezone.Valid},
		CronInterval:     int16(msg.CronInterval),
		Crosspost:        msg.Crosspost,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return rowToScheduledMessage(row), nil
}

func (c *Client) RecordScheduledMessageRun(ctx context.Context, guildID common.ID, id string, run model.ScheduledMessageRun) error {
	return c.Q.RecordScheduledMessageRun(ctx, pgmodel.RecordScheduledMessageRunParams{
		ID:                 id,
		GuildID:            guildID.String(),
		NextAt:             pgtype.Timestamp{Time: run.NextAt, Valid: true},
		Enabled:            run.Enabled,
		LastSentAt:         pgtype.Timestamp{Time: run.LastSentAt.Time, Valid: run.LastSentAt.Valid},
		LastError:          pgtype.Text{String: run.LastError.String, Valid: run.LastError.Valid},
		LastErrorAt:        pgtype.Timestamp{Time: run.LastErrorAt.Time, Valid: run.LastErrorAt.Valid},
		LastCrosspostError: pgtype.Text{String: run.LastCrosspostError.String, Valid: run.LastCrosspostError.Valid},
		UpdatedAt:          pgtype.Timestamp{Time: run.UpdatedAt, Valid: true},
	})
}

func rowsToScheduledMessages(rows []pgmodel.ScheduledMessage) []model.ScheduledMessage {
	messages := make([]model.ScheduledMessage, len(rows))
	for i, row := range rows {
		messages[i] = *rowToScheduledMessage(row)
	}
	return messages
}

func timestamps(ts []time.Time) []pgtype.Timestamp {
	if ts == nil {
		return nil
	}
	res := make([]pgtype.Timestamp, len(ts))
	for i, t := range ts {
		res[i] = pgtype.Timestamp{Time: t.UTC(), Valid: true}
	}
	return res
}

func times(ts []pgtype.Timestamp) []time.Time {
	if ts == nil {
		return nil
	}
	res := make([]time.Time, len(ts))
	for i, t := range ts {
		res[i] = t.Time
	}
	return res
}

func nullID(text pgtype.Text) common.NullID {
	if !text.Valid {
		return common.NullID{}
	}
	return common.NullID{Valid: true, ID: common.DefinitelyID(text.String)}
}

func rowToScheduledMessage(row pgmodel.ScheduledMessage) *model.ScheduledMessage {

	return &model.ScheduledMessage{
		ID:                 row.ID,
		CreatorID:          common.DefinitelyID(row.CreatorID),
		GuildID:            common.DefinitelyID(row.GuildID),
		ChannelID:          common.DefinitelyID(row.ChannelID),
		MessageID:          nullID(row.MessageID),
		MessageWebhookID:   nullID(row.MessageWebhookID),
		SavedMessageID:     row.SavedMessageID,
		Name:               row.Name,
		Description:        null.NewString(row.Description.String, row.Description.Valid),
		CronExpression:     null.NewString(row.CronExpression.String, row.CronExpression.Valid),
		RunTimes:           times(row.RunTimes),
		StartAt:            row.StartAt.Time,
		EndAt:              null.NewTime(row.EndAt.Time, row.EndAt.Valid),
		NextAt:             row.NextAt.Time,
		Enabled:            row.Enabled,
		CreatedAt:          row.CreatedAt.Time,
		UpdatedAt:          row.UpdatedAt.Time,
		CronTimezone:       null.NewString(row.CronTimezone.String, row.CronTimezone.Valid),
		CronInterval:       int(row.CronInterval),
		ThreadName:         null.NewString(row.ThreadName.String, row.ThreadName.Valid),
		Crosspost:          row.Crosspost,
		LastSentAt:         null.NewTime(row.LastSentAt.Time, row.LastSentAt.Valid),
		LastError:          null.NewString(row.LastError.String, row.LastError.Valid),
		LastErrorAt:        null.NewTime(row.LastErrorAt.Time, row.LastErrorAt.Valid),
		LastCrosspostError: null.NewString(row.LastCrosspostError.String, row.LastCrosspostError.Valid),
	}
}
