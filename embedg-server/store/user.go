package store

import (
	"context"

	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type UserStore interface {
	UpsertUser(ctx context.Context, user model.User) error
	GetUser(ctx context.Context, userID snowflake.ID) (*model.User, error)
	// GetUsers returns the users that logged in before, leaving out IDs it doesn't know.
	GetUsers(ctx context.Context, userIDs []common.ID) ([]model.User, error)
	DeleteUser(ctx context.Context, userID snowflake.ID) error
}
