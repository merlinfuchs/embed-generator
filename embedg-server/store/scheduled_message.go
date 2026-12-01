package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type ScheduledMessageStore interface {
	// GetDueScheduledMessages returns the enabled messages due at now of the guilds on shards, oldest first.
	GetDueScheduledMessages(ctx context.Context, now time.Time, shards common.Shards) ([]model.ScheduledMessage, error)
	GetScheduledMessages(ctx context.Context, guildID common.ID) ([]model.ScheduledMessage, error)
	GetScheduledMessage(ctx context.Context, guildID common.ID, id string) (*model.ScheduledMessage, error)
	CountScheduledMessages(ctx context.Context, guildID common.ID) (int64, error)
	// CountPeriodicScheduledMessages counts the messages that don't send once, leaving out excludeID.
	CountPeriodicScheduledMessages(ctx context.Context, guildID common.ID, excludeID string) (int64, error)
	// DeleteScheduledMessage returns the deleted message, or ErrNotFound if there was none.
	DeleteScheduledMessage(ctx context.Context, guildID common.ID, id string) (*model.ScheduledMessage, error)
	CreateScheduledMessage(ctx context.Context, msg model.ScheduledMessage) (*model.ScheduledMessage, error)
	UpdateScheduledMessage(ctx context.Context, msg model.ScheduledMessage) (*model.ScheduledMessage, error)
	RecordScheduledMessageRun(ctx context.Context, guildID common.ID, id string, run model.ScheduledMessageRun) error
}
