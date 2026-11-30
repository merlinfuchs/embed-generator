package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type GuildWebhookStore interface {
	// SyncChannelWebhooks saves the channel's webhooks as Discord listed them and marks the ones
	// that are gone as deleted.
	SyncChannelWebhooks(ctx context.Context, channelID common.ID, webhooks []model.GuildWebhook, now time.Time) error
	MarkChannelWebhooksDeleted(ctx context.Context, channelID common.ID, now time.Time) error
	DeleteGuildWebhooksDeletedBefore(ctx context.Context, before time.Time) (int64, error)
}
