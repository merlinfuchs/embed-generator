package sticky_messages

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

const (
	testGuild   common.ID = 1
	testChannel common.ID = 2
	oldMessage  common.ID = 100
	newMessage  common.ID = 200
)

type fakeStickies struct {
	store.StickyMessageStore
	sticky   model.StickyMessage
	recorded bool
	// refuse makes recording a post fail like the sticky message was changed meanwhile.
	refuse bool
	// lostReply makes recording a post fail after it was stored.
	lostReply bool
	stopped   string
}

func (f *fakeStickies) GetStickyMessage(context.Context, common.ID, string) (*model.StickyMessage, error) {
	sticky := f.sticky
	return &sticky, nil
}

func (f *fakeStickies) GetEnabledStickyMessages(context.Context) ([]model.StickyMessage, error) {
	return []model.StickyMessage{f.sticky}, nil
}

func (f *fakeStickies) GetStickyMessages(context.Context, common.ID) ([]model.StickyMessage, error) {
	return []model.StickyMessage{f.sticky}, nil
}

func (f *fakeStickies) RecordStickyMessagePost(_ context.Context, _ model.StickyMessage, messageID common.ID, _ common.NullID, _ time.Time) (bool, error) {
	f.recorded = !f.refuse
	if f.recorded {
		f.sticky.MessageID = common.NullID{ID: messageID, Valid: true}
	}
	if f.lostReply {
		return false, errors.New("timeout")
	}
	return !f.refuse, nil
}

func (f *fakeStickies) StopStickyMessage(_ context.Context, _ model.StickyMessage, reason string, _ time.Time) error {
	f.stopped = reason
	return nil
}

type fakeSaved struct {
	store.SavedMessageStore
	data string
}

func (f fakeSaved) GetSavedMessageForGuild(context.Context, common.ID, string) (*model.SavedMessage, error) {
	return &model.SavedMessage{Data: []byte(f.data)}, nil
}

type fakeDiscord struct {
	lastMessage common.ID
	sent        int
	sendErr     error
	deleted     []common.ID
}

func (f *fakeDiscord) GetChannel(common.ID, ...rest.RequestOpt) (discord.Channel, error) {
	var channel discord.GuildTextChannel
	err := channel.UnmarshalJSON([]byte(`{"id":"2","guild_id":"1","type":0,"name":"general","last_message_id":"` + f.lastMessage.String() + `"}`))
	return channel, err
}

func (f *fakeDiscord) DeliverMessage(context.Context, model.ScheduledMessage) (*discord.Message, error) {
	if f.sendErr != nil {
		return nil, f.sendErr
	}
	f.sent++
	return &discord.Message{ID: newMessage}, nil
}

func (f *fakeDiscord) CheckScheduledMessage(context.Context, model.ScheduledMessage, model.PlanFeatures) error {
	return nil
}

func (f *fakeDiscord) DeleteMessage(_ context.Context, _ common.ID, messageID common.ID, _ common.NullID) error {
	f.deleted = append(f.deleted, messageID)
	return nil
}

func (f *fakeDiscord) DeleteActionsForMessage(context.Context, common.ID) error {
	return nil
}

type fakePlan int

func (f fakePlan) GetPlanFeaturesForGuild(context.Context, common.ID) (model.PlanFeatures, error) {
	return model.PlanFeatures{MaxStickyMessages: int(f)}, nil
}

func postedSticky(now time.Time) model.StickyMessage {
	return model.StickyMessage{
		ID:               "sticky",
		GuildID:          testGuild,
		ChannelID:        testChannel,
		Enabled:          true,
		Cooldown:         15 * time.Second,
		MessageID:        common.NullID{ID: oldMessage, Valid: true},
		MessageChannelID: common.NullID{ID: testChannel, Valid: true},
		LastPostedAt:     null.TimeFrom(now.Add(-time.Minute)),
	}
}

func TestCheck(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		change      func(*model.StickyMessage, *fakeStickies, *fakeDiscord)
		data        string
		plan        int
		wantSent    int
		wantDeleted []common.ID
		wantWait    time.Duration
		wantStopped bool
		wantErr     bool
	}{
		{name: "still at the bottom", change: func(_ *model.StickyMessage, _ *fakeStickies, d *fakeDiscord) { d.lastMessage = oldMessage }},
		{name: "last message deleted", change: func(_ *model.StickyMessage, _ *fakeStickies, d *fakeDiscord) { d.lastMessage = 50 }},
		{name: "something was sent after it", wantSent: 1, wantDeleted: []common.ID{oldMessage}},
		{
			name: "cooldown",
			change: func(s *model.StickyMessage, _ *fakeStickies, _ *fakeDiscord) {
				s.LastPostedAt = null.TimeFrom(now.Add(-5 * time.Second))
			},
			wantWait: 10 * time.Second,
		},
		{
			name: "just saved",
			change: func(s *model.StickyMessage, _ *fakeStickies, d *fakeDiscord) {
				s.RepostPending, s.LastPostedAt, d.lastMessage = true, null.TimeFrom(now), oldMessage
			},
			wantSent:    1,
			wantDeleted: []common.ID{oldMessage},
		},
		{
			name:        "changed while posting",
			change:      func(_ *model.StickyMessage, f *fakeStickies, _ *fakeDiscord) { f.refuse = true },
			wantSent:    1,
			wantDeleted: []common.ID{newMessage},
		},
		{
			name:        "stored but the reply was lost",
			change:      func(_ *model.StickyMessage, f *fakeStickies, _ *fakeDiscord) { f.lostReply = true },
			wantSent:    1,
			wantDeleted: []common.ID{oldMessage},
		},
		{
			name:        "not stored and the reply was lost",
			change:      func(_ *model.StickyMessage, f *fakeStickies, _ *fakeDiscord) { f.lostReply, f.refuse = true, true },
			wantSent:    1,
			wantDeleted: []common.ID{newMessage},
			wantErr:     true,
		},
		{
			name:    "temporary failure keeps the old one",
			change:  func(_ *model.StickyMessage, _ *fakeStickies, d *fakeDiscord) { d.sendErr = errors.New("timeout") },
			wantErr: true,
		},
		{name: "poll", data: `{"poll":{}}`, wantStopped: true},
		{name: "over the plan", plan: -1, wantStopped: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stickies := &fakeStickies{}
			dc := &fakeDiscord{lastMessage: 150}
			sticky := postedSticky(now)
			if tt.change != nil {
				tt.change(&sticky, stickies, dc)
			}
			stickies.sticky = sticky

			data, plan := tt.data, 1
			if data == "" {
				data = `{"content":"hi"}`
			}
			if tt.plan < 0 {
				plan = 0
			}
			m := NewStickyMessageManager(stickies, fakeSaved{data: data}, dc, dc, dc, dc, fakePlan(plan), common.NewShards(1, nil), NewChannelFilter())

			result, err := m.check(context.Background(), testGuild, "sticky", now)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if dc.sent != tt.wantSent {
				t.Errorf("sent %d, want %d", dc.sent, tt.wantSent)
			}
			if len(dc.deleted) != len(tt.wantDeleted) || (len(dc.deleted) == 1 && dc.deleted[0] != tt.wantDeleted[0]) {
				t.Errorf("deleted %v, want %v", dc.deleted, tt.wantDeleted)
			}
			if result.wait != tt.wantWait {
				t.Errorf("wait %v, want %v", result.wait, tt.wantWait)
			}
			if (stickies.stopped != "") != tt.wantStopped {
				t.Errorf("stopped %q, want stopped %v", stickies.stopped, tt.wantStopped)
			}
		})
	}
}

func TestChecksWaitForMessages(t *testing.T) {
	now := time.Now()
	m := &StickyMessageManager{states: map[common.ID]*state{1: {}}, wake: make(chan struct{}, 1)}
	s := m.states[1]

	m.finish(s, checkResult{}, nil, now)
	if !s.nextCheck.IsZero() {
		t.Fatalf("checked again in %v without a message", s.nextCheck.Sub(now))
	}
	if got := len(m.takeDue(now.Add(time.Hour), make(chan struct{}, 1), 1)); got != 0 {
		t.Errorf("took %d without a message, want 0", got)
	}

	m.notify(1, now)
	if got := len(m.takeDue(now, make(chan struct{}, 1), 1)); got != 1 {
		t.Errorf("took %d after a message, want 1", got)
	}

	// A message during the wait between posts doesn't pull the post forward.
	m.finish(s, checkResult{wait: time.Minute}, nil, now)
	m.notify(1, now)
	if want := now.Add(time.Minute); !s.nextCheck.Equal(want) {
		t.Errorf("next check in %v, want a minute", s.nextCheck.Sub(now))
	}
}

func TestSavedWhileCheckingIsCheckedAgain(t *testing.T) {
	now := time.Now()
	stickies := &fakeStickies{sticky: postedSticky(now)}
	m := NewStickyMessageManager(stickies, nil, nil, nil, nil, nil, nil, common.NewShards(1, nil), NewChannelFilter())
	if err := m.refresh(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	s := m.takeDue(now, make(chan struct{}, 1), 1)[0].state

	stickies.sticky.UpdatedAt = now.Add(time.Second)
	if err := m.refresh(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	// It's posted right away, even when the check was waiting out the time between posts.
	m.finish(s, checkResult{wait: time.Minute}, nil, now)

	if want := now.Add(tickInterval); !s.nextCheck.Equal(want) {
		t.Errorf("next check in %v, want %v", s.nextCheck.Sub(now), tickInterval)
	}
}

func TestTakeDueStopsAtTheLimit(t *testing.T) {
	now := time.Now()
	m := &StickyMessageManager{states: map[common.ID]*state{1: {nextCheck: now}, 2: {nextCheck: now}, 3: {nextCheck: now}}}

	if got := len(m.takeDue(now, make(chan struct{}, 8), 2)); got != 2 {
		t.Errorf("took %d, want 2", got)
	}
	if got := len(m.takeDue(now, make(chan struct{}, 8), 0)); got != 0 {
		t.Errorf("took %d with no budget left, want 0", got)
	}
}

func TestPlanLimit(t *testing.T) {
	all := []model.StickyMessage{{ID: "a"}, {ID: "b", Enabled: true}}
	if CanEnable(all, "a", 1) {
		t.Error("turning on a paused one would stop the one running")
	}
	if !CanEnable(all, "b", 1) {
		t.Error("the one running can't stay on")
	}
	if got := PlanLimitReason(1); got != "Your plan allows 1 sticky message." {
		t.Errorf("reason = %q", got)
	}
}
