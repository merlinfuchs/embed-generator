// Package billing keeps plans bought through Paddle in sync with the subscriptions, purchases and
// entitlements stored for them.
package billing

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const reconcileInterval = 6 * time.Hour

type Paddle interface {
	CreateTransaction(ctx context.Context, req paddle.CreateTransactionRequest) (*paddle.Transaction, error)
	UpdateSubscription(ctx context.Context, id string, req paddle.UpdateSubscriptionRequest) (*paddle.Subscription, error)
	PreviewSubscriptionUpdate(ctx context.Context, id string, req paddle.UpdateSubscriptionRequest) (*paddle.SubscriptionPreview, error)
	CancelSubscription(ctx context.Context, id string) (*paddle.Subscription, error)
	RemoveScheduledChange(ctx context.Context, id string) (*paddle.Subscription, error)
	GetUpdatePaymentMethodTransaction(ctx context.Context, id string) (*paddle.Transaction, error)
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

// CreateCheckout creates the transaction a checkout on the website opens for. Its custom data says
// who gets the plan once it's paid, and for plans of a server, which one.
func (m *BillingManager) CreateCheckout(ctx context.Context, userID common.ID, guildID common.NullID, priceID string) (string, error) {
	customerID, err := m.customerID(ctx, userID)
	if err != nil {
		return "", err
	}

	data := paddle.CustomData{UserID: userID.String()}
	if guildID.Valid {
		data.GuildID = guildID.ID.String()
	}

	txn, err := m.paddle.CreateTransaction(ctx, paddle.CreateTransactionRequest{
		Items:      []paddle.TransactionItem{{PriceID: priceID, Quantity: 1}},
		CustomerID: customerID,
		CustomData: data,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create transaction: %w", err)
	}
	return txn.ID, nil
}

// customerID is the Paddle customer of the user's latest subscription or purchase, or empty for
// someone who hasn't bought anything on the website yet.
func (m *BillingManager) customerID(ctx context.Context, userID common.ID) (string, error) {
	subs, err := m.store.GetSubscriptionsForUser(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get subscriptions of user: %w", err)
	}
	purchases, err := m.store.GetPurchasesForUser(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get purchases of user: %w", err)
	}

	var customerID string
	var latest time.Time
	for _, sub := range subs {
		if sub.CustomerID != "" && sub.CreatedAt.After(latest) {
			customerID, latest = sub.CustomerID, sub.CreatedAt
		}
	}
	for _, p := range purchases {
		if p.CustomerID != "" && p.CreatedAt.After(latest) {
			customerID, latest = p.CustomerID, p.CreatedAt
		}
	}
	return customerID, nil
}
