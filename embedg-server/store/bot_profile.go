package store

import (
	"context"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type BotProfileStore interface {
	UpsertBotProfile(ctx context.Context, profile model.BotProfile) (*model.BotProfile, error)
	GetBotProfile(ctx context.Context, guildID common.ID) (*model.BotProfile, error)
	GetBotProfiles(ctx context.Context) ([]model.BotProfile, error)
	DeleteBotProfile(ctx context.Context, guildID common.ID) error
}
