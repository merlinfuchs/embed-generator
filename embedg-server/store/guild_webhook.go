package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type GuildWebhookStore interface {
	// SyncGuildWebhooks saves the guild's webhooks as Discord listed them at now and marks the
	// ones that are gone as deleted.
	SyncGuildWebhooks(ctx context.Context, guildID common.ID, webhooks []model.GuildWebhook, now time.Time) error
	// SyncChannelWebhooks is SyncGuildWebhooks for a single channel's list.
	SyncChannelWebhooks(ctx context.Context, channelID common.ID, webhooks []model.GuildWebhook, now time.Time) error
	// DeleteGuildWebhooksDeletedBefore deletes webhooks deleted before before, and the webhooks of
	// guilds the bot left before before.
	DeleteGuildWebhooksDeletedBefore(ctx context.Context, before time.Time) (int64, error)
	// ListGuildWebhooks lists the guild's incoming and channel follower webhooks, newest first.
	ListGuildWebhooks(ctx context.Context, guildID common.ID, includeDeleted bool) ([]model.GuildWebhook, error)
	// GetGuildWebhook returns the guild's webhook, deleted or not, or ErrNotFound.
	GetGuildWebhook(ctx context.Context, guildID common.ID, webhookID common.ID) (*model.GuildWebhook, error)
}
