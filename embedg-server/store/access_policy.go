package store

import (
	"context"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type AccessPolicyStore interface {
	// GetAccessPolicy returns the guild's saved policy, or the default one for guilds that never
	// saved theirs.
	GetAccessPolicy(ctx context.Context, guildID common.ID) (model.AccessPolicy, error)
	// SetAccessPolicy replaces the guild's grants with policy.Grants.
	SetAccessPolicy(ctx context.Context, policy model.AccessPolicy) error
}
