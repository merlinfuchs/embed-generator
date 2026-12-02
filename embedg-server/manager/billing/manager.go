// Package billing keeps plans bought through Paddle in sync with the subscriptions, purchases and
// entitlements stored for them.
package billing

import (
	"context"
	"errors"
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
	GetTransaction(ctx context.Context, id string) (*paddle.Transaction, error)
	UpdateSubscription(ctx context.Context, id string, req paddle.UpdateSubscriptionRequest) (*paddle.Subscription, error)
	PreviewSubscriptionUpdate(ctx context.Context, id string, req paddle.UpdateSubscriptionRequest) (*paddle.SubscriptionPreview, error)
	CancelSubscription(ctx context.Context, id string) (*paddle.Subscription, error)
	RemoveScheduledChange(ctx context.Context, id string) (*paddle.Subscription, error)
	GetUpdatePaymentMethodTransaction(ctx context.Context, id string) (*paddle.Transaction, error)
	ListTransactionsForSubscription(ctx context.Context, subscriptionID string) ([]paddle.Transaction, error)
	ListSubscriptions(ctx context.Context, fn func([]paddle.Subscription) error) error
}

// Plans is the part of the premium manager billing needs.
type Plans interface {
	GetPlanByPaddlePriceID(priceID string) *model.Plan
	GetPlanForGuild(ctx context.Context, guildID common.ID) (string, model.PlanFeatures, error)
	GetPlanForUser(ctx context.Context, userID common.ID) (string, model.PlanFeatures, error)
	PlanRank(name string) int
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

// Run reconciles all subscriptions with Paddle on start and then now and then, in case a webhook
// got lost. It sweeps every subscription, so only the leader runs it.
func (m *BillingManager) Run(ctx context.Context) {
	if !m.shards.IsLeader() {
		return
	}

	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()

	for {
		if err := m.Reconcile(ctx); err != nil {
			slog.Error("Failed to reconcile Paddle subscriptions", slog.Any("error", err))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *BillingManager) Reconcile(ctx context.Context) error {
	return m.paddle.ListSubscriptions(ctx, func(subs []paddle.Subscription) error {
		for _, sub := range subs {
			if err := m.apply(ctx, &sub); err != nil {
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

var (
	ErrUnknownPrice  = errors.New("price isn't a plan sold on the website")
	ErrGuildRequired = errors.New("plan needs a server")
	// ErrAlreadyOwned is a plan of the user that their features already include.
	ErrAlreadyOwned = errors.New("user already has this plan")
	// ErrSubscriptionExists is a server with a subscription from the website, bought by anyone.
	// Moving it to another plan changes that one instead of billing the server twice. A lifetime
	// plan waits for it to be canceled, as nothing would stop the subscription from renewing.
	ErrSubscriptionExists = errors.New("server already has a subscription")
)

// PlanActiveError is a server that already has the plan, or one above it.
type PlanActiveError struct {
	Plan string
}

func (e *PlanActiveError) Error() string {
	return fmt.Sprintf("server already has %s", e.Plan)
}

// CreateCheckout creates the transaction a checkout on the website opens for, after checking that
// the plan can be bought. Its custom data says who gets the plan once it's paid, and for plans of a
// server, which one. The caller checks that the user can manage the server.
func (m *BillingManager) CreateCheckout(ctx context.Context, userID common.ID, guildID common.NullID, priceID string) (string, error) {
	plan := m.plans.GetPlanByPaddlePriceID(priceID)
	if plan == nil {
		return "", ErrUnknownPrice
	}

	if err := m.checkCanBuy(ctx, userID, &guildID, plan); err != nil {
		return "", err
	}

	customerID, err := m.store.GetLatestCustomerID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get customer of user: %w", err)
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

// checkCanBuy refuses a plan the buyer already has. Plans of the user drop the server.
func (m *BillingManager) checkCanBuy(ctx context.Context, userID common.ID, guildID *common.NullID, plan *model.Plan) error {
	if !plan.ForGuild() {
		*guildID = common.NullID{}

		_, features, err := m.plans.GetPlanForUser(ctx, userID)
		if err != nil {
			return err
		}
		if !features.EmbedLinkAttribution() {
			return ErrAlreadyOwned
		}
		return nil
	}

	if !guildID.Valid {
		return ErrGuildRequired
	}

	current, _, err := m.plans.GetPlanForGuild(ctx, guildID.ID)
	if err != nil {
		return err
	}
	if current != "" && m.plans.PlanRank(current) >= m.plans.PlanRank(plan.Name) {
		return &PlanActiveError{Plan: current}
	}

	_, err = m.store.GetOpenSubscriptionForGuild(ctx, guildID.ID)
	if err == nil {
		return ErrSubscriptionExists
	}
	if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	return nil
}
