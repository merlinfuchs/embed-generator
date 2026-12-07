package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

var _ store.StickyMessageStore = (*Client)(nil)

func (c *Client) GetEnabledStickyMessages(ctx context.Context, shards common.Shards) ([]model.StickyMessage, error) {
	if shards.Count <= 0 || len(shards.IDs) == 0 {
		return nil, nil
	}
	ids := make([]int64, len(shards.IDs))
	for i, id := range shards.IDs {
		ids[i] = int64(id)
	}
	rows, err := c.Q.GetEnabledStickyMessages(ctx, pgmodel.GetEnabledStickyMessagesParams{
		ShardCount: int64(shards.Count),
		ShardIds:   ids,
	})
	if err != nil {
		return nil, err
	}
	return rowsToStickyMessages(rows), nil
}

func (c *Client) GetStickyMessages(ctx context.Context, guildID common.ID) ([]model.StickyMessage, error) {
	rows, err := c.Q.GetStickyMessages(ctx, guildID.String())
	if err != nil {
		return nil, err
	}
	return rowsToStickyMessages(rows), nil
}

func (c *Client) GetStickyMessage(ctx context.Context, guildID common.ID, id string) (*model.StickyMessage, error) {
	row, err := c.Q.GetStickyMessage(ctx, pgmodel.GetStickyMessageParams{
		ID:      id,
		GuildID: guildID.String(),
	})
	if err != nil {
		return nil, stickyMessageError(err)
	}
	return rowToStickyMessage(row), nil
}

func (c *Client) CreateStickyMessage(ctx context.Context, msg model.StickyMessage) (*model.StickyMessage, error) {
	row, err := c.Q.InsertStickyMessage(ctx, pgmodel.InsertStickyMessageParams{
		ID:              msg.ID,
		CreatorID:       msg.CreatorID.String(),
		GuildID:         msg.GuildID.String(),
		ChannelID:       msg.ChannelID.String(),
		SavedMessageID:  msg.SavedMessageID,
		Name:            msg.Name,
		CooldownSeconds: int32(msg.Cooldown / time.Second),
		Enabled:         msg.Enabled,
		RepostPending:   msg.RepostPending,
		CreatedAt:       pgtype.Timestamp{Time: msg.CreatedAt.UTC(), Valid: true},
		UpdatedAt:       pgtype.Timestamp{Time: msg.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		return nil, stickyMessageError(err)
	}
	return rowToStickyMessage(row), nil
}

func (c *Client) UpdateStickyMessage(ctx context.Context, msg model.StickyMessage) (*model.StickyMessage, error) {
	row, err := c.Q.UpdateStickyMessage(ctx, pgmodel.UpdateStickyMessageParams{
		ID:              msg.ID,
		GuildID:         msg.GuildID.String(),
		CreatorID:       msg.CreatorID.String(),
		ChannelID:       msg.ChannelID.String(),
		SavedMessageID:  msg.SavedMessageID,
		Name:            msg.Name,
		CooldownSeconds: int32(msg.Cooldown / time.Second),
		Enabled:         msg.Enabled,
		RepostPending:   msg.RepostPending,
		UpdatedAt:       pgtype.Timestamp{Time: msg.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		return nil, stickyMessageError(err)
	}
	return rowToStickyMessage(row), nil
}

func (c *Client) DeleteStickyMessage(ctx context.Context, guildID common.ID, id string) (*model.StickyMessage, error) {
	row, err := c.Q.DeleteStickyMessage(ctx, pgmodel.DeleteStickyMessageParams{
		ID:      id,
		GuildID: guildID.String(),
	})
	if err != nil {
		return nil, stickyMessageError(err)
	}
	return rowToStickyMessage(row), nil
}

func (c *Client) RecordStickyMessagePost(ctx context.Context, msg model.StickyMessage, messageID common.ID, webhookID common.NullID, at time.Time) (bool, error) {
	rows, err := c.Q.RecordStickyMessagePost(ctx, pgmodel.RecordStickyMessagePostParams{
		MessageID:         pgtype.Text{String: messageID.String(), Valid: true},
		MessageWebhookID:  nullIDText(webhookID),
		LastPostedAt:      pgtype.Timestamp{Time: at.UTC(), Valid: true},
		ID:                msg.ID,
		GuildID:           msg.GuildID.String(),
		UpdatedAt:         pgtype.Timestamp{Time: msg.UpdatedAt, Valid: true},
		PreviousMessageID: nullIDText(msg.MessageID),
	})
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

func (c *Client) StopStickyMessage(ctx context.Context, msg model.StickyMessage, reason string, at time.Time) error {
	return c.Q.StopStickyMessage(ctx, pgmodel.StopStickyMessageParams{
		LastError:   pgtype.Text{String: reason, Valid: true},
		LastErrorAt: pgtype.Timestamp{Time: at.UTC(), Valid: true},
		ID:          msg.ID,
		GuildID:     msg.GuildID.String(),
		UpdatedAt:   pgtype.Timestamp{Time: msg.UpdatedAt, Valid: true},
	})
}

// stickyMessageError turns the database errors callers act on into the store's.
func stickyMessageError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ErrNotFound
	}
	var pgErr *pgconn.PgError
	// unique_violation, the only unique index besides the ID is on the channel.
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return store.ErrAlreadyExists
	}
	return err
}

func rowsToStickyMessages(rows []pgmodel.StickyMessage) []model.StickyMessage {
	messages := make([]model.StickyMessage, len(rows))
	for i, row := range rows {
		messages[i] = *rowToStickyMessage(row)
	}
	return messages
}

func rowToStickyMessage(row pgmodel.StickyMessage) *model.StickyMessage {
	return &model.StickyMessage{
		ID:               row.ID,
		CreatorID:        common.DefinitelyID(row.CreatorID),
		GuildID:          common.DefinitelyID(row.GuildID),
		ChannelID:        common.DefinitelyID(row.ChannelID),
		SavedMessageID:   row.SavedMessageID,
		Name:             row.Name,
		Cooldown:         time.Duration(row.CooldownSeconds) * time.Second,
		Enabled:          row.Enabled,
		RepostPending:    row.RepostPending,
		MessageID:        nullID(row.MessageID),
		MessageChannelID: nullID(row.MessageChannelID),
		MessageWebhookID: nullID(row.MessageWebhookID),
		LastPostedAt:     null.NewTime(row.LastPostedAt.Time, row.LastPostedAt.Valid),
		LastError:        null.NewString(row.LastError.String, row.LastError.Valid),
		LastErrorAt:      null.NewTime(row.LastErrorAt.Time, row.LastErrorAt.Valid),
		CreatedAt:        row.CreatedAt.Time,
		UpdatedAt:        row.UpdatedAt.Time,
	}
}
