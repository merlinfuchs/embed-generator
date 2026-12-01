package billing

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"gopkg.in/guregu/null.v4"
)

func newManageTest(stored model.Subscription) (*BillingManager, *fakeStore, *fakePaddle) {
	s := newFakeStore()
	s.subs[stored.ID] = stored
	ps := activeSub(stored.PriceID)
	ps.UpdatedAt = t0.Add(time.Hour)
	f := &fakePaddle{subscription: ps}
	ultimate := model.Plan{ID: "ultimate_server", Name: "Ultimate", PaddlePriceID: "pri_ultimate"}
	m := NewBillingManager(f, s, append(fakePlans{ultimate}, plans...), common.Shards{})
	m.now = func() time.Time { return t0 }
	return m, s, f
}

func storedSub() model.Subscription {
	return model.Subscription{
		ID:              "sub_1",
		UserID:          common.DefinitelyID(userID),
		GuildID:         common.DefinitelyID(guildID),
		PriceID:         "pri_premium",
		Status:          paddle.SubscriptionStatusActive,
		EventOccurredAt: t0,
	}
}

func TestChangePlan(t *testing.T) {
	ctx := context.Background()
	user := common.DefinitelyID(userID)

	t.Run("upgrade is charged now and applied right away", func(t *testing.T) {
		m, s, f := newManageTest(storedSub())
		if err := m.ChangePlan(ctx, user, "sub_1", "pri_ultimate"); err != nil {
			t.Fatal(err)
		}
		if f.updated[0].ProrationBillingMode != paddle.ProrationProratedImmediately || f.updated[0].Items[0].PriceID != "pri_ultimate" {
			t.Errorf("request = %+v", f.updated[0])
		}
		if got := s.entitlements["sub_1"].SkuID; got != "pri_ultimate" {
			t.Errorf("entitlement sku = %s, want pri_ultimate without waiting for the webhook", got)
		}
	})

	errorCases := []struct {
		name    string
		edit    func(*model.Subscription)
		user    common.ID
		priceID string
		want    error
	}{
		{"someone else's subscription", func(*model.Subscription) {}, common.DefinitelyID("999"), "pri_ultimate", ErrSubscriptionNotFound},
		{"same plan", func(*model.Subscription) {}, user, "pri_premium", ErrSamePlan},
		{"to a lifetime plan", func(*model.Subscription) {}, user, "pri_lifetime", ErrNotAPlan},
		{"to a user plan", func(*model.Subscription) {}, user, "pri_attribution", ErrNotAPlan},
		{"past due", func(s *model.Subscription) { s.Status = paddle.SubscriptionStatusPastDue }, user, "pri_ultimate", ErrSubscriptionNotChangeable},
		{"going to be canceled", func(s *model.Subscription) { s.CanceledAt = null.TimeFrom(periodE) }, user, "pri_ultimate", ErrSubscriptionNotChangeable},
	}
	for _, tt := range errorCases {
		t.Run(tt.name, func(t *testing.T) {
			sub := storedSub()
			tt.edit(&sub)
			m, _, f := newManageTest(sub)
			if err := m.ChangePlan(ctx, tt.user, "sub_1", tt.priceID); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if len(f.updated) != 0 {
				t.Error("sent the change to Paddle anyway")
			}
		})
	}
}

func TestCancelAndResume(t *testing.T) {
	ctx := context.Background()
	user := common.DefinitelyID(userID)
	m, s, _ := newManageTest(storedSub())

	if err := m.CancelSubscription(ctx, user, "sub_1"); err != nil {
		t.Fatal(err)
	}
	if got := s.entitlements["sub_1"].EndsAt.Time; !got.Equal(periodE) {
		t.Errorf("ends at %v after cancel, want the period end %v", got, periodE)
	}
	if !s.subs["sub_1"].CanceledAt.Valid {
		t.Error("canceled_at not set")
	}

	if err := m.ResumeSubscription(ctx, user, "sub_1"); err != nil {
		t.Fatal(err)
	}
	if s.subs["sub_1"].CanceledAt.Valid {
		t.Error("canceled_at still set after resume")
	}
	if got := s.entitlements["sub_1"].EndsAt.Time; !got.Equal(periodE.Add(renewalGrace)) {
		t.Errorf("ends at %v after resume, want it to renew", got)
	}

	if err := m.CancelSubscription(ctx, common.DefinitelyID("999"), "sub_1"); !errors.Is(err, ErrSubscriptionNotFound) {
		t.Errorf("someone else canceled it: %v", err)
	}
}
