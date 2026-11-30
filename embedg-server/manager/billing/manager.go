// Package billing keeps plans bought through Paddle in sync with the subscriptions, purchases and
// entitlements stored for them.
package billing

import (
	"context"
	"log/slog"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const reconcileInterval = 6 * time.Hour

type Paddle interface {
	ListTransactionsForSubscription(ctx context.Context, subscriptionID string) ([]paddle.Transaction, error)
	ListSubscriptions(ctx context.Context, fn func([]paddle.Subscription) error) error
}

type Plans interface {
	GetPlanByPaddlePriceID(priceID string) *model.Plan
}

type BillingManager struct {
	paddle Paddle
	store  store.BillingStore
	plans  Plans
	shards common.Shards
	now    func() time.Time
}

func NewBillingManager(paddle Paddle, billingStore store.BillingStore, plans Plans, shards common.Shards) *BillingManager {
	return &BillingManager{
		paddle: paddle,
		store:  billingStore,
		plans:  plans,
		shards: shards,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Run reconciles all subscriptions with Paddle now and then, in case a webhook got lost. It
// sweeps every subscription, so only the leader runs it.
func (m *BillingManager) Run(ctx context.Context) {
	if !m.shards.IsLeader() {
		return
	}

	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := m.Reconcile(ctx); err != nil {
				slog.Error("Failed to reconcile Paddle subscriptions", slog.Any("error", err))
			}
		}
	}
}

func (m *BillingManager) Reconcile(ctx context.Context) error {
	return m.paddle.ListSubscriptions(ctx, func(subs []paddle.Subscription) error {
		for _, sub := range subs {
			// updated_at stands in for the event time. A webhook for the same state comes a moment
			// later, so this never undoes it.
			if err := m.syncSubscription(ctx, sub, sub.UpdatedAt); err != nil {
				slog.Error(
					"Failed to reconcile Paddle subscription",
					slog.String("subscription_id", sub.ID),
					slog.Any("error", err),
				)
			}
		}
		return nil
	})
}
