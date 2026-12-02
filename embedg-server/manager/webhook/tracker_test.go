package webhook

import (
	"testing"
	"time"

	"github.com/jellydator/ttlcache/v3"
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
	if len(due) != 1 || due[0].guildID != 1 || len(due[0].channels) != 2 {
		t.Fatalf("takeDue() after the first wait = %v, want guild 1 with channels 10 and 11", due)
	}

	due = tracker.takeDue(now.Add(time.Minute), 10)
	if len(due) != 1 || due[0].guildID != 2 {
		t.Fatalf("takeDue() later = %v, want guild 2", due)
	}

	// A fetched guild can be scheduled again.
	tracker.schedule(1, 10, now.Add(time.Minute))
	if len(tracker.pending) != 1 || len(tracker.queue) != 1 {
		t.Fatalf("pending = %v, want guild 1 again", tracker.pending)
	}
}

func TestTrackerTakeDueBudget(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()
	for i := range 25 {
		tracker.schedule(common.ID(100+i), 1, now)
	}

	later := now.Add(trackerDebounce)
	if due := tracker.takeDue(later, trackerRequestsPerTick); len(due) != trackerRequestsPerTick {
		t.Fatalf("takeDue() = %d guilds, want %d", len(due), trackerRequestsPerTick)
	}
	if len(tracker.pending) != 25-trackerRequestsPerTick {
		t.Fatalf("pending = %d guilds, want %d", len(tracker.pending), 25-trackerRequestsPerTick)
	}
}

func TestTrackerTakeDueChannelCost(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()

	// Guild 1 can't be listed as a whole, so its 3 channels cost 3 requests.
	tracker.noGuildAccess.Set(1, struct{}{}, ttlcache.DefaultTTL)
	for _, channelID := range []common.ID{10, 11, 12} {
		tracker.schedule(1, channelID, now)
	}
	tracker.schedule(2, 20, now)
	tracker.schedule(3, 30, now)

	due := tracker.takeDue(now.Add(trackerDebounce), 4)
	if len(due) != 2 || due[0].guildID != 1 || due[1].guildID != 2 {
		t.Fatalf("takeDue() = %v, want guilds 1 and 2", due)
	}

	// Channels known to deny listing don't count.
	tracker.noChannelAccess.Set(51, struct{}{}, ttlcache.DefaultTTL)
	tracker.noGuildAccess.Set(5, struct{}{}, ttlcache.DefaultTTL)
	tracker.schedule(5, 50, now)
	tracker.schedule(5, 51, now)
	if cost := tracker.requestCost(5, tracker.pending[5].channels); cost != 1 {
		t.Fatalf("requestCost() = %d, want 1", cost)
	}
	tracker.takeDue(now.Add(time.Minute), 10)

	// A guild over the whole budget still goes out on its own.
	tracker.noGuildAccess.Set(4, struct{}{}, ttlcache.DefaultTTL)
	for _, channelID := range []common.ID{40, 41, 42} {
		tracker.schedule(4, channelID, now)
	}
	tracker.takeDue(now.Add(trackerDebounce), 10)
	tracker.schedule(4, 40, now)
	tracker.schedule(4, 41, now)
	if due := tracker.takeDue(now.Add(trackerDebounce), 1); len(due) != 1 || due[0].guildID != 4 {
		t.Fatalf("takeDue() over budget = %v, want guild 4", due)
	}
	if len(tracker.pending) != 0 || tracker.queue != nil {
		t.Fatalf("pending = %v, queue = %v, want both empty", tracker.pending, tracker.queue)
	}
}

func TestTrackerRequeue(t *testing.T) {
	tracker := NewWebhookTracker(nil, nil, common.Shards{})
	now := time.Now()

	tracker.requeue(1, []common.ID{10, 11}, now)
	tracker.schedule(1, 12, now)
	due := tracker.takeDue(now, 10)
	if len(due) != 1 || len(due[0].channels) != 3 {
		t.Fatalf("takeDue() = %v, want guild 1 with 3 channels right away", due)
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
	if dropped := tracker.takeDropped(); dropped != 3 {
		t.Fatalf("dropped = %d, want 3", dropped)
	}
}
