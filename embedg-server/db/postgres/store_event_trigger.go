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

var _ store.EventTriggerStore = (*Client)(nil)

func (c *Client) GetEnabledEventTriggerGuildIDs(ctx context.Context) ([]common.ID, error) {
	rows, err := c.Q.GetEnabledEventTriggerGuildIDs(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]common.ID, len(rows))
	for i, row := range rows {
		ids[i] = common.DefinitelyID(row)
	}
	return ids, nil
}

func (c *Client) GetEnabledEventTriggersForEvent(ctx context.Context, guildID common.ID, event model.EventTriggerEvent) ([]model.EventTrigger, error) {
	rows, err := c.Q.GetEnabledEventTriggersForEvent(ctx, pgmodel.GetEnabledEventTriggersForEventParams{
		GuildID: guildID.String(),
		Event:   string(event),
	})
	if err != nil {
		return nil, err
	}
	return rowsToEventTriggers(rows), nil
}

func (c *Client) GetEventTriggers(ctx context.Context, guildID common.ID) ([]model.EventTrigger, error) {
	rows, err := c.Q.GetEventTriggers(ctx, guildID.String())
	if err != nil {
		return nil, err
	}
	return rowsToEventTriggers(rows), nil
}

func (c *Client) GetEventTrigger(ctx context.Context, guildID common.ID, id string) (*model.EventTrigger, error) {
	row, err := c.Q.GetEventTrigger(ctx, pgmodel.GetEventTriggerParams{
		ID:      id,
		GuildID: guildID.String(),
	})
	if err != nil {
		return nil, eventTriggerError(err)
	}
	return rowToEventTrigger(row), nil
}

func (c *Client) CreateEventTrigger(ctx context.Context, trigger model.EventTrigger) (*model.EventTrigger, error) {
	row, err := c.Q.InsertEventTrigger(ctx, pgmodel.InsertEventTriggerParams{
		ID:             trigger.ID,
		CreatorID:      trigger.CreatorID.String(),
		GuildID:        trigger.GuildID.String(),
		Event:          string(trigger.Event),
		ChannelID:      trigger.ChannelID.String(),
		SavedMessageID: trigger.SavedMessageID,
		Name:           trigger.Name,
		Enabled:        trigger.Enabled,
		CreatedAt:      pgtype.Timestamp{Time: trigger.CreatedAt.UTC(), Valid: true},
		UpdatedAt:      pgtype.Timestamp{Time: trigger.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		return nil, eventTriggerError(err)
	}
	return rowToEventTrigger(row), nil
}

func (c *Client) UpdateEventTrigger(ctx context.Context, trigger model.EventTrigger) (*model.EventTrigger, error) {
	row, err := c.Q.UpdateEventTrigger(ctx, pgmodel.UpdateEventTriggerParams{
		ID:             trigger.ID,
		GuildID:        trigger.GuildID.String(),
		CreatorID:      trigger.CreatorID.String(),
		Event:          string(trigger.Event),
		ChannelID:      trigger.ChannelID.String(),
		SavedMessageID: trigger.SavedMessageID,
		Name:           trigger.Name,
		Enabled:        trigger.Enabled,
		UpdatedAt:      pgtype.Timestamp{Time: trigger.UpdatedAt.UTC(), Valid: true},
	})
	if err != nil {
		return nil, eventTriggerError(err)
	}
	return rowToEventTrigger(row), nil
}

func (c *Client) DeleteEventTrigger(ctx context.Context, guildID common.ID, id string) (*model.EventTrigger, error) {
	row, err := c.Q.DeleteEventTrigger(ctx, pgmodel.DeleteEventTriggerParams{
		ID:      id,
		GuildID: guildID.String(),
	})
	if err != nil {
		return nil, eventTriggerError(err)
	}
	return rowToEventTrigger(row), nil
}

func (c *Client) RecordEventTriggerRun(ctx context.Context, trigger model.EventTrigger, at time.Time) error {
	return c.Q.RecordEventTriggerRun(ctx, pgmodel.RecordEventTriggerRunParams{
		LastTriggeredAt: pgtype.Timestamp{Time: at.UTC(), Valid: true},
		ID:              trigger.ID,
		GuildID:         trigger.GuildID.String(),
	})
}

func (c *Client) StopEventTrigger(ctx context.Context, trigger model.EventTrigger, reason string, at time.Time) error {
	return c.Q.StopEventTrigger(ctx, pgmodel.StopEventTriggerParams{
		LastError:   pgtype.Text{String: reason, Valid: true},
		LastErrorAt: pgtype.Timestamp{Time: at.UTC(), Valid: true},
		ID:          trigger.ID,
		GuildID:     trigger.GuildID.String(),
		UpdatedAt:   pgtype.Timestamp{Time: trigger.UpdatedAt, Valid: true},
	})
}

func (c *Client) StopEventTriggersForGuilds(ctx context.Context, guildIDs []common.ID, reason string, at time.Time) error {
	ids := make([]string, len(guildIDs))
	for i, id := range guildIDs {
		ids[i] = id.String()
	}
	return c.Q.StopEventTriggersForGuilds(ctx, pgmodel.StopEventTriggersForGuildsParams{
		LastError:   pgtype.Text{String: reason, Valid: true},
		LastErrorAt: pgtype.Timestamp{Time: at.UTC(), Valid: true},
		GuildIds:    ids,
	})
}

func eventTriggerError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ErrNotFound
	}
	return err
}

func rowsToEventTriggers(rows []pgmodel.EventTrigger) []model.EventTrigger {
	triggers := make([]model.EventTrigger, len(rows))
	for i, row := range rows {
		triggers[i] = *rowToEventTrigger(row)
	}
	return triggers
}

func rowToEventTrigger(row pgmodel.EventTrigger) *model.EventTrigger {
	return &model.EventTrigger{
		ID:              row.ID,
		CreatorID:       common.DefinitelyID(row.CreatorID),
		GuildID:         common.DefinitelyID(row.GuildID),
		Event:           model.EventTriggerEvent(row.Event),
		ChannelID:       common.DefinitelyID(row.ChannelID),
		SavedMessageID:  row.SavedMessageID,
		Name:            row.Name,
		Enabled:         row.Enabled,
		LastTriggeredAt: null.NewTime(row.LastTriggeredAt.Time, row.LastTriggeredAt.Valid),
		LastError:       null.NewString(row.LastError.String, row.LastError.Valid),
		LastErrorAt:     null.NewTime(row.LastErrorAt.Time, row.LastErrorAt.Valid),
		CreatedAt:       row.CreatedAt.Time,
		UpdatedAt:       row.UpdatedAt.Time,
	}
}
