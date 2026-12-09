package store

import (
	"context"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"gopkg.in/guregu/null.v4"
)

type BotProfileStore interface {
	UpsertBotProfile(ctx context.Context, profile model.BotProfile) (*model.BotProfile, error)
	GetBotProfile(ctx context.Context, guildID common.ID) (*model.BotProfile, error)
	GetBotProfiles(ctx context.Context) ([]model.BotProfile, error)
	DeleteBotProfile(ctx context.Context, guildID common.ID) error
	// SetBotProfilePlanLapsedAt records when the plan was first found without a profile, see
	// BotProfile.PlanLapsedAt.
	SetBotProfilePlanLapsedAt(ctx context.Context, guildID common.ID, lapsedAt null.Time) error
}
