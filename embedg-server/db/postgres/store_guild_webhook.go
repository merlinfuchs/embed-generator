package postgres

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres/pgmodel"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

var _ store.GuildWebhookStore = (*Client)(nil)

// upsertGuildWebhooksQuery is hand written for the same reason as upsertGuildsQuery: sqlc can't
// parse multi-argument unnest. Rows are only written when something changed, so syncing a guild
// whose webhooks are the same costs no writes.
const upsertGuildWebhooksQuery = `
INSERT INTO guild_webhooks (id, guild_id, channel_id, type, name, avatar, application_id, creator_id, created_at, updated_at, deleted_at)
SELECT id, guild_id, channel_id, type, name, avatar, application_id, creator_id, created_at, $10, NULL
FROM unnest($1::bigint[], $2::bigint[], $3::bigint[], $4::smallint[], $5::text[], $6::text[], $7::bigint[], $8::bigint[], $9::timestamp[])
    AS t(id, guild_id, channel_id, type, name, avatar, application_id, creator_id, created_at)
ON CONFLICT (id)
DO UPDATE SET
    guild_id = EXCLUDED.guild_id,
    channel_id = EXCLUDED.channel_id,
    name = EXCLUDED.name,
    avatar = EXCLUDED.avatar,
    -- A webhook's creator never changes, so one Discord left out doesn't clear what was seen.
    creator_id = COALESCE(EXCLUDED.creator_id, guild_webhooks.creator_id),
    updated_at = EXCLUDED.updated_at,
    -- A list fetched before the webhook was marked deleted can't bring it back.
    deleted_at = CASE WHEN guild_webhooks.deleted_at > EXCLUDED.updated_at THEN guild_webhooks.deleted_at END
WHERE guild_webhooks.guild_id IS DISTINCT FROM EXCLUDED.guild_id
   OR guild_webhooks.channel_id IS DISTINCT FROM EXCLUDED.channel_id
   OR guild_webhooks.name IS DISTINCT FROM EXCLUDED.name
   OR guild_webhooks.avatar IS DISTINCT FROM EXCLUDED.avatar
   OR (EXCLUDED.creator_id IS NOT NULL AND guild_webhooks.creator_id IS DISTINCT FROM EXCLUDED.creator_id)
   OR guild_webhooks.deleted_at <= EXCLUDED.updated_at`

func (c *Client) SyncGuildWebhooks(ctx context.Context, guildID common.ID, webhooks []model.GuildWebhook, now time.Time) error {
	return c.syncWebhooks(ctx, webhooks, now, func(q *pgmodel.Queries, keepIDs []int64) error {
		return q.MarkMissingGuildWebhooksDeleted(ctx, pgmodel.MarkMissingGuildWebhooksDeletedParams{
			Now:     pgtype.Timestamp{Time: now, Valid: true},
			GuildID: int64(guildID),
			KeepIds: keepIDs,
		})
	})
}

func (c *Client) SyncChannelWebhooks(ctx context.Context, channelID common.ID, webhooks []model.GuildWebhook, now time.Time) error {
	return c.syncWebhooks(ctx, webhooks, now, func(q *pgmodel.Queries, keepIDs []int64) error {
		return q.MarkMissingChannelWebhooksDeleted(ctx, pgmodel.MarkMissingChannelWebhooksDeletedParams{
			Now:       pgtype.Timestamp{Time: now, Valid: true},
			ChannelID: int64(channelID),
			KeepIds:   keepIDs,
		})
	})
}

// syncWebhooks upserts webhooks and lets markMissing mark the rest of the list's scope as deleted,
// in one transaction. now is when the list was fetched.
func (c *Client) syncWebhooks(ctx context.Context, webhooks []model.GuildWebhook, now time.Time, markMissing func(q *pgmodel.Queries, keepIDs []int64) error) error {
	// Rows are locked in ID order, so a guild and a channel sync running at once can't deadlock.
	webhooks = slices.SortedFunc(slices.Values(webhooks), func(a, b model.GuildWebhook) int {
		return cmp.Compare(a.ID, b.ID)
	})

	ids := make([]int64, len(webhooks))
	guildIDs := make([]int64, len(webhooks))
	channelIDs := make([]int64, len(webhooks))
	types := make([]int16, len(webhooks))
	names := make([]string, len(webhooks))
	avatars := make([]*string, len(webhooks))
	applicationIDs := make([]*int64, len(webhooks))
	creatorIDs := make([]*int64, len(webhooks))
	createdAts := make([]time.Time, len(webhooks))

	for i, webhook := range webhooks {
		ids[i] = int64(webhook.ID)
		guildIDs[i] = int64(webhook.GuildID)
		channelIDs[i] = int64(webhook.ChannelID)
		types[i] = int16(webhook.Type)
		names[i] = webhook.Name
		avatars[i] = webhook.Avatar.Ptr()
		applicationIDs[i] = nullIDPtr(webhook.ApplicationID)
		creatorIDs[i] = nullIDPtr(webhook.CreatorID)
		createdAts[i] = webhook.CreatedAt
	}

	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if len(webhooks) != 0 {
		_, err = tx.Exec(ctx, upsertGuildWebhooksQuery, ids, guildIDs, channelIDs, types, names, avatars, applicationIDs, creatorIDs, createdAts, now)
		if err != nil {
			return err
		}
	}

	if err := markMissing(c.Q.WithTx(tx), ids); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (c *Client) DeleteGuildWebhooksDeletedBefore(ctx context.Context, before time.Time) (int64, error) {
	deleted, err := c.Q.DeleteGuildWebhooksDeletedBefore(ctx, pgtype.Timestamp{Time: before, Valid: true})
	if err != nil {
		return 0, err
	}
	left, err := c.Q.DeleteGuildWebhooksOfGuildsLeftBefore(ctx, pgtype.Timestamp{Time: before, Valid: true})
	return deleted + left, err
}

func nullIDPtr(id common.NullID) *int64 {
	if !id.Valid {
		return nil
	}
	v := int64(id.ID)
	return &v
}

func (c *Client) ListGuildWebhooks(ctx context.Context, guildID common.ID, includeDeleted bool) ([]model.GuildWebhook, error) {
	rows, err := c.Q.ListGuildWebhooks(ctx, pgmodel.ListGuildWebhooksParams{
		GuildID:        int64(guildID),
		IncludeDeleted: includeDeleted,
	})
	if err != nil {
		return nil, err
	}

	webhooks := make([]model.GuildWebhook, len(rows))
	for i, row := range rows {
		webhooks[i] = rowToGuildWebhook(row)
	}
	return webhooks, nil
}

func (c *Client) GetGuildWebhook(ctx context.Context, guildID common.ID, webhookID common.ID) (*model.GuildWebhook, error) {
	row, err := c.Q.GetGuildWebhook(ctx, pgmodel.GetGuildWebhookParams{
		ID:      int64(webhookID),
		GuildID: int64(guildID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	webhook := rowToGuildWebhook(row)
	return &webhook, nil
}

func rowToGuildWebhook(row pgmodel.GuildWebhook) model.GuildWebhook {
	return model.GuildWebhook{
		ID:            common.ID(row.ID),
		GuildID:       common.ID(row.GuildID),
		ChannelID:     common.ID(row.ChannelID),
		Type:          discord.WebhookType(row.Type),
		Name:          row.Name,
		Avatar:        null.NewString(row.Avatar.String, row.Avatar.Valid),
		ApplicationID: int8ToNullID(row.ApplicationID),
		CreatorID:     int8ToNullID(row.CreatorID),
		CreatedAt:     row.CreatedAt.Time,
		DeletedAt:     null.NewTime(row.DeletedAt.Time, row.DeletedAt.Valid),
	}
}
