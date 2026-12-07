package server

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const (
	deletedMessagesInterval = 5 * time.Second
	deletedMessagesBatch    = 1000
	// While the database is too slow to keep up, messages past this are forgotten.
	deletedMessagesMax     = 10 * deletedMessagesBatch
	deletedMessagesTimeout = 10 * time.Second
)

// deletedMessages removes the action sets of deleted messages in batches. Message deletes only
// arrive with discord.message_events on, and then they come from every guild of our shards, so a
// query for each one would add up. Almost none of them have action sets.
type deletedMessages struct {
	store store.MessageActionSetStore

	mu   sync.Mutex
	ids  []common.ID
	full chan struct{}
}

func newDeletedMessages(store store.MessageActionSetStore) *deletedMessages {
	return &deletedMessages{
		store: store,
		full:  make(chan struct{}, 1),
	}
}

func (d *deletedMessages) add(id common.ID) {
	d.mu.Lock()
	if len(d.ids) < deletedMessagesMax {
		d.ids = append(d.ids, id)
	}
	full := len(d.ids) >= deletedMessagesBatch
	d.mu.Unlock()

	if full {
		select {
		case d.full <- struct{}{}:
		default:
		}
	}
}

// run deletes what was collected every deletedMessagesInterval, or sooner once a batch is full,
// until ctx is done. What's collected at shutdown is lost, which only leaves rows nothing uses.
func (d *deletedMessages) run(ctx context.Context) {
	ticker := time.NewTicker(deletedMessagesInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-d.full:
		}
		d.flush()
	}
}

func (d *deletedMessages) flush() {
	for {
		d.mu.Lock()
		n := min(len(d.ids), deletedMessagesBatch)
		batch := d.ids[:n:n]
		d.ids = d.ids[n:]
		d.mu.Unlock()

		if n == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), deletedMessagesTimeout)
		err := d.store.DeleteMessageActionSetsForMessages(ctx, batch)
		cancel()
		if err != nil {
			// They're only left over rows, so they aren't tried again.
			slog.Error("Failed to delete action sets of deleted messages", slog.Int("count", n), slog.Any("error", err))
		}
		if n < deletedMessagesBatch {
			return
		}
	}
}
