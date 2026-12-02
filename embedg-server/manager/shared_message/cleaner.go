package shared_message

import (
	"context"
	"log/slog"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// sweepInterval is how often expired rows are swept. Nothing needs them gone sooner, this only
// keeps the table from growing.
const sweepInterval = time.Hour

// Cleaner deletes expired shared messages.
type Cleaner struct {
	store  store.SharedMessageStore
	shards common.Shards
}

func NewCleaner(store store.SharedMessageStore, shards common.Shards) *Cleaner {
	return &Cleaner{store: store, shards: shards}
}

// Run deletes expired shared messages on the leader, right away and then every sweepInterval, until
// the context is cancelled.
func (c *Cleaner) Run(ctx context.Context) {
	if !c.shards.IsLeader() {
		return
	}

	ticker := time.NewTicker(sweepInterval)
	defer ticker.Stop()

	for {
		if err := c.store.DeleteExpiredSharedMessages(ctx, time.Now().UTC()); err != nil && ctx.Err() == nil {
			slog.Error("Failed to delete expired shared messages", slog.Any("error", err))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
