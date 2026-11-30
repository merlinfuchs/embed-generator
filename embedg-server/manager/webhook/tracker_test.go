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
	// More changes in the guild during the wait fold into one fetch, and don't move it back.
	tracker.schedule(1, 10, now.Add(time.Second))
	tracker.schedule(1, 11, now.Add(4*time.Second))
	tracker.schedule(2, 20, now.Add(2*time.Second))

	if due := tracker.takeDue(now.Add(trackerDebounce-time.Millisecond), 10); len(due) != 0 {
		t.Fatalf("takeDue() before the wait = %v, want none", due)
	}

	due := tracker.takeDue(now.Add(trackerDebounce), 10)
	if len(due) != 1 || len(due[1].channels) != 2 {
		t.Fatalf("takeDue() after the first wait = %v, want guild 1 with channels 10 and 11", due)
	}

	due = tracker.takeDue(now.Add(time.Minute), 10)
	if _, ok := due[2]; len(due) != 1 || !ok {
		t.Fatalf("takeDue() later = %v, want guild 2", due)
	}

	// A fetched guild can be scheduled again.
	tracker.schedule(1, 10, now.Add(time.Minute))
	if len(tracker.pending) != 1 {
		t.Fatalf("pending = %v, want guild 1 again", tracker.pending)
	}
}

func TestTrackerTakeDueLimit(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()
	for i := range 25 {
		tracker.schedule(common.ID(100+i), 1, now)
	}

	later := now.Add(trackerDebounce)
	if due := tracker.takeDue(later, trackerFetchesPerTick); len(due) != trackerFetchesPerTick {
		t.Fatalf("takeDue() = %d guilds, want %d", len(due), trackerFetchesPerTick)
	}
	if len(tracker.pending) != 25-trackerFetchesPerTick {
		t.Fatalf("pending = %d guilds, want %d", len(tracker.pending), 25-trackerFetchesPerTick)
	}
}

func TestTrackerDropsPastMaxPending(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()
	for i := range trackerMaxPending + 3 {
		tracker.schedule(common.ID(i+1), 1, now)
	}

	if len(tracker.pending) != trackerMaxPending {
		t.Fatalf("pending = %d guilds, want %d", len(tracker.pending), trackerMaxPending)
	}
	if _, dropped := tracker.takeObserved(); dropped != 3 {
		t.Fatalf("dropped = %d, want 3", dropped)
	}
}
