package webhook

import (
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func TestTrackerDebounce(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()

	tracker.schedule(1, 10, now)
	// More changes in the same channel during the debounce fold into one fetch.
	tracker.schedule(1, 10, now.Add(time.Second))
	tracker.schedule(1, 11, now.Add(2*time.Second))

	if due := tracker.takeDue(now.Add(trackerDebounce-time.Millisecond), 10); len(due) != 0 {
		t.Fatalf("takeDue() before the debounce = %v, want none", due)
	}

	due := tracker.takeDue(now.Add(trackerDebounce), 10)
	if len(due) != 1 || due[10].guildID != 1 {
		t.Fatalf("takeDue() after the first debounce = %v, want channel 10", due)
	}

	due = tracker.takeDue(now.Add(time.Minute), 10)
	if len(due) != 1 || due[11].guildID != 1 {
		t.Fatalf("takeDue() later = %v, want channel 11", due)
	}

	// A fetched channel can be scheduled again.
	tracker.schedule(1, 10, now.Add(time.Minute))
	if len(tracker.pending) != 1 {
		t.Fatalf("pending = %v, want channel 10 again", tracker.pending)
	}
}

func TestTrackerTakeDueLimit(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()
	for i := range 25 {
		tracker.schedule(1, common.ID(100+i), now)
	}

	later := now.Add(trackerDebounce)
	if due := tracker.takeDue(later, trackerFetchesPerTick); len(due) != trackerFetchesPerTick {
		t.Fatalf("takeDue() = %d channels, want %d", len(due), trackerFetchesPerTick)
	}
	if len(tracker.pending) != 25-trackerFetchesPerTick {
		t.Fatalf("pending = %d channels, want %d", len(tracker.pending), 25-trackerFetchesPerTick)
	}
}

func TestTrackerDropsPastMaxPending(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()
	for i := range trackerMaxPending + 3 {
		tracker.schedule(1, common.ID(i+1), now)
	}

	if len(tracker.pending) != trackerMaxPending {
		t.Fatalf("pending = %d channels, want %d", len(tracker.pending), trackerMaxPending)
	}
	if _, dropped := tracker.takeObserved(); dropped != 3 {
		t.Fatalf("dropped = %d, want 3", dropped)
	}
}
