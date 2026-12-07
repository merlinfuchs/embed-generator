package server

import (
	"context"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type fakeActionSets struct {
	store.MessageActionSetStore
	batches [][]common.ID
}

func (f *fakeActionSets) DeleteMessageActionSetsForMessages(_ context.Context, ids []common.ID) error {
	f.batches = append(f.batches, ids)
	return nil
}

func TestDeletedMessagesBatches(t *testing.T) {
	sets := &fakeActionSets{}
	d := newDeletedMessages(sets)

	d.flush()
	if len(sets.batches) != 0 {
		t.Fatalf("got %d queries for nothing deleted", len(sets.batches))
	}

	for i := range deletedMessagesBatch + 5 {
		d.add(common.ID(i + 1))
	}
	select {
	case <-d.full:
	default:
		t.Error("a full batch didn't wake the flush")
	}

	d.flush()
	if len(sets.batches) != 2 || len(sets.batches[0]) != deletedMessagesBatch || len(sets.batches[1]) != 5 {
		t.Fatalf("got batches of %v, want %d and 5", batchSizes(sets.batches), deletedMessagesBatch)
	}
	if sets.batches[1][4] != common.ID(deletedMessagesBatch+5) {
		t.Errorf("last id = %v", sets.batches[1][4])
	}

	// A message deleted after a flush took its batch doesn't overwrite it.
	d.add(1)
	if got := sets.batches[0][:cap(sets.batches[0])]; len(got) != deletedMessagesBatch || got[len(got)-1] != common.ID(deletedMessagesBatch) {
		t.Error("a flushed batch was changed")
	}
}

func TestDeletedMessagesForgetPastTheLimit(t *testing.T) {
	d := newDeletedMessages(&fakeActionSets{})
	for i := range deletedMessagesMax + 10 {
		d.add(common.ID(i + 1))
	}
	if len(d.ids) != deletedMessagesMax {
		t.Errorf("kept %d, want %d", len(d.ids), deletedMessagesMax)
	}
}

func batchSizes(batches [][]common.ID) []int {
	sizes := make([]int, len(batches))
	for i, b := range batches {
		sizes[i] = len(b)
	}
	return sizes
}
