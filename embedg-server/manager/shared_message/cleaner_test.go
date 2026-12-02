package shared_message

import (
	"context"
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type fakeStore struct {
	deletes chan time.Time
}

func (f *fakeStore) CreateSharedMessage(context.Context, model.SharedMessage) (*model.SharedMessage, error) {
	return nil, nil
}

func (f *fakeStore) GetSharedMessage(context.Context, string) (*model.SharedMessage, error) {
	return nil, nil
}

func (f *fakeStore) DeleteExpiredSharedMessages(_ context.Context, now time.Time) error {
	f.deletes <- now
	return nil
}

func TestCleanerRunOnLeader(t *testing.T) {
	store := &fakeStore{deletes: make(chan time.Time, 1)}
	cleaner := NewCleaner(store, common.NewShards(1, nil))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		cleaner.Run(ctx)
		close(done)
	}()

	// The first sweep happens right away, not after the first interval.
	select {
	case <-store.deletes:
	case <-time.After(5 * time.Second):
		t.Fatal("Run() didn't sweep on the leader")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run() didn't return after the context was cancelled")
	}
}

func TestCleanerRunSkipsNonLeader(t *testing.T) {
	store := &fakeStore{deletes: make(chan time.Time, 1)}
	cleaner := NewCleaner(store, common.NewShards(4, []int{2, 3}))

	// Run returns on its own, a non-leader has nothing to wait for.
	cleaner.Run(context.Background())

	select {
	case <-store.deletes:
		t.Error("Run() swept on an instance that isn't the leader")
	default:
	}
}
