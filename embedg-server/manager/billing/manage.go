package billing

import (
	"context"
	"errors"
	"fmt"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	// ErrSubscriptionNotChangeable is a subscription that isn't active, or is going to be canceled.
	ErrSubscriptionNotChangeable = errors.New("subscription can't be changed")
	ErrSamePlan                  = errors.New("subscription already has this plan")
	ErrNotAPlan                  = errors.New("price isn't a plan that renews")
)

// GetSubscriptionsForUser returns the subscriptions the user bought on the website.
func (m *BillingManager) GetSubscriptionsForUser(ctx context.Context, userID common.ID) ([]model.Subscription, error) {
	return m.store.GetSubscriptionsForUser(ctx, userID)
}

// ownedSubscription returns the subscription if the user bought it. Others get the same error as
// a subscription that doesn't exist.
func (m *BillingManager) ownedSubscription(ctx context.Context, userID common.ID, id string) (*model.Subscription, error) {
	sub, err := m.store.GetSubscription(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrSubscriptionNotFound
		}
		return nil, err
	}
	if sub.UserID != userID {
		return nil, ErrSubscriptionNotFound
	}
	return sub, nil
}

// apply stores a subscription as Paddle returned it, from a change or the reconcile. updated_at
// stands in for the event time. The webhook for the same state comes a moment later, so this never
// undoes it.
func (m *BillingManager) apply(ctx context.Context, ps *paddle.Subscription) error {
	return m.syncSubscription(ctx, *ps, ps.UpdatedAt)
}

// planChange checks that the subscription can move to the price, and builds the request for it.
// Paddle changes the plan right away in every billing mode, so a downgrade leaves a credit for
// later payments and an upgrade charges the difference now.
func (m *BillingManager) planChange(ctx context.Context, userID common.ID, id string, priceID string) (*paddle.UpdateSubscriptionRequest, error) {
	sub, err := m.ownedSubscription(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if sub.Status != paddle.SubscriptionStatusActive || sub.CanceledAt.Valid {
		return nil, ErrSubscriptionNotChangeable
	}
	if sub.PriceID == priceID {
		return nil, ErrSamePlan
	}
	plan := m.plans.GetPlanByPaddlePriceID(priceID)
	if plan == nil || !plan.Renews() {
		return nil, ErrNotAPlan
	}

	return &paddle.UpdateSubscriptionRequest{
		Items:                []paddle.TransactionItem{{PriceID: priceID, Quantity: 1}},
		ProrationBillingMode: paddle.ProrationProratedImmediately,
	}, nil
}

// PlanChangePreview is what changing the plan costs now. Action is "charge" or "credit", Amount is
// in the lowest denomination of the currency.
type PlanChangePreview struct {
	Action       string
	Amount       string
	CurrencyCode string
}

func (m *BillingManager) PreviewPlanChange(ctx context.Context, userID common.ID, id string, priceID string) (*PlanChangePreview, error) {
	req, err := m.planChange(ctx, userID, id, priceID)
	if err != nil {
		return nil, err
	}

	preview, err := m.paddle.PreviewSubscriptionUpdate(ctx, id, *req)
	if err != nil {
		return nil, fmt.Errorf("failed to preview subscription update: %w", err)
	}
	if preview.UpdateSummary == nil {
		return &PlanChangePreview{Action: "charge", Amount: "0"}, nil
	}

	result := preview.UpdateSummary.Result
	return &PlanChangePreview{Action: result.Action, Amount: result.Amount.Amount, CurrencyCode: result.CurrencyCode}, nil
}

func (m *BillingManager) ChangePlan(ctx context.Context, userID common.ID, id string, priceID string) error {
	req, err := m.planChange(ctx, userID, id, priceID)
	if err != nil {
		return err
	}

	ps, err := m.paddle.UpdateSubscription(ctx, id, *req)
	if err != nil {
		return fmt.Errorf("failed to update subscription: %w", err)
	}
	return m.apply(ctx, ps)
}

// CancelSubscription ends the subscription with its billing period. The app uses Paddle's
// cancellation flow when it can, which cancels on its own, so this is the fallback.
func (m *BillingManager) CancelSubscription(ctx context.Context, userID common.ID, id string) error {
	sub, err := m.ownedSubscription(ctx, userID, id)
	if err != nil {
		return err
	}
	if sub.Status == paddle.SubscriptionStatusCanceled || sub.CanceledAt.Valid {
		return nil
	}

	ps, err := m.paddle.CancelSubscription(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}
	return m.apply(ctx, ps)
}

// ResumeSubscription keeps a subscription that was going to be canceled at the end of the period.
func (m *BillingManager) ResumeSubscription(ctx context.Context, userID common.ID, id string) error {
	sub, err := m.ownedSubscription(ctx, userID, id)
	if err != nil {
		return err
	}
	if sub.Status == paddle.SubscriptionStatusCanceled {
		return ErrSubscriptionNotChangeable
	}
	if !sub.CanceledAt.Valid {
		return nil
	}

	ps, err := m.paddle.RemoveScheduledChange(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to remove scheduled cancel: %w", err)
	}
	return m.apply(ctx, ps)
}

// PaymentMethodTransaction returns the transaction Paddle.js opens to change the subscription's
// card.
func (m *BillingManager) PaymentMethodTransaction(ctx context.Context, userID common.ID, id string) (string, error) {
	sub, err := m.ownedSubscription(ctx, userID, id)
	if err != nil {
		return "", err
	}
	if sub.Status == paddle.SubscriptionStatusCanceled {
		return "", ErrSubscriptionNotChangeable
	}

	txn, err := m.paddle.GetUpdatePaymentMethodTransaction(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to get payment method transaction: %w", err)
	}
	return txn.ID, nil
}
