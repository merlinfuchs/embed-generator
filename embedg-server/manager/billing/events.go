package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

// renewalGrace keeps a subscription's access past the end of its billing period, so a renewal
// webhook that arrives late doesn't cut it off.
const renewalGrace = 24 * time.Hour

// HandleEvent applies a webhook event. An error means Paddle should send it again.
func (m *BillingManager) HandleEvent(ctx context.Context, event paddle.Event) error {
	switch event.EventType {
	case "subscription.created", "subscription.updated", "subscription.activated",
		"subscription.trialing", "subscription.past_due", "subscription.paused",
		"subscription.resumed", "subscription.canceled":
		var sub paddle.Subscription
		if err := json.Unmarshal(event.Data, &sub); err != nil {
			return fmt.Errorf("failed to decode subscription: %w", err)
		}
		return m.syncSubscription(ctx, sub, event.OccurredAt)

	case "transaction.completed":
		var txn paddle.Transaction
		if err := json.Unmarshal(event.Data, &txn); err != nil {
			return fmt.Errorf("failed to decode transaction: %w", err)
		}
		// Payments of a subscription come with subscription events of their own.
		if txn.SubscriptionID != nil {
			return nil
		}
		return m.syncPurchase(ctx, txn)

	case "adjustment.created", "adjustment.updated":
		var adj paddle.Adjustment
		if err := json.Unmarshal(event.Data, &adj); err != nil {
			return fmt.Errorf("failed to decode adjustment: %w", err)
		}
		return m.handleAdjustment(ctx, adj)
	}

	return nil
}

func (m *BillingManager) syncSubscription(ctx context.Context, ps paddle.Subscription, occurredAt time.Time) error {
	plan, priceID := m.planForItems(ps.Items)
	if plan == nil {
		// Most likely a product sold through the same Paddle account for something else.
		slog.Debug("Paddle subscription has no price of a plan", slog.String("subscription_id", ps.ID))
		return nil
	}

	var userID, guildID common.ID
	existing, err := m.store.GetSubscription(ctx, ps.ID)
	switch {
	case err == nil:
		// The stored state is already this new, which is what every reconcile sees for a
		// subscription the webhooks kept up with.
		if !occurredAt.After(existing.EventOccurredAt) {
			return nil
		}
		userID, guildID = existing.UserID, existing.GuildID
	case errors.Is(err, store.ErrNotFound):
		owner, err := m.subscriptionOwner(ctx, ps.ID)
		if err != nil {
			return err
		}
		if owner == nil {
			slog.Warn("Paddle subscription wasn't created by the server", slog.String("subscription_id", ps.ID))
			return nil
		}
		if !owner.GuildID.Valid {
			slog.Warn("Paddle subscription has no server", slog.String("subscription_id", ps.ID))
			return nil
		}
		userID, guildID = owner.UserID, owner.GuildID.ID

		// Two checkouts opened for the same server before either was paid both turn into
		// subscriptions. The later one stops at the end of its first period instead of billing the
		// server twice.
		if ps.Status != paddle.SubscriptionStatusCanceled && ps.ScheduledChange == nil {
			other, err := m.store.GetOpenSubscriptionForGuild(ctx, guildID)
			switch {
			case err == nil && other.ID != ps.ID:
				slog.Warn(
					"Second Paddle subscription for a server, canceling it at the end of its period",
					slog.String("subscription_id", ps.ID),
					slog.String("other_subscription_id", other.ID),
				)
				canceled, err := m.paddle.CancelSubscription(ctx, ps.ID)
				if err != nil {
					return fmt.Errorf("failed to cancel second subscription: %w", err)
				}
				ps, occurredAt = *canceled, canceled.UpdatedAt
			case err != nil && !errors.Is(err, store.ErrNotFound):
				return fmt.Errorf("failed to get open subscription of server: %w", err)
			}
		}
	default:
		return fmt.Errorf("failed to get subscription: %w", err)
	}

	sub := model.Subscription{
		ID:              ps.ID,
		Type:            model.BillingTypePaddle,
		UserID:          userID,
		GuildID:         guildID,
		CustomerID:      ps.CustomerID,
		PriceID:         priceID,
		Status:          ps.Status,
		CanceledAt:      subscriptionCanceledAt(ps),
		EventOccurredAt: occurredAt,
		CreatedAt:       ps.CreatedAt,
		UpdatedAt:       m.now(),
	}
	if ps.CurrentBillingPeriod != nil {
		sub.CurrentPeriodEndsAt = null.TimeFrom(ps.CurrentBillingPeriod.EndsAt)
	}

	startsAt := ps.CreatedAt
	if ps.StartedAt != nil {
		startsAt = *ps.StartedAt
	}

	entitlement := model.Entitlement{
		ID:        ps.ID,
		UserID:    common.NullID{ID: userID, Valid: true},
		GuildID:   common.NullID{ID: guildID, Valid: true},
		UpdatedAt: m.now(),
		SkuID:     priceID,
		StartsAt:  null.TimeFrom(startsAt),
		EndsAt:    null.TimeFrom(subscriptionEndsAt(ps, occurredAt)),
	}

	// The store drops it too if a newer event was stored since the read above.
	if _, err := m.store.UpsertSubscription(ctx, sub, entitlement); err != nil {
		return fmt.Errorf("failed to store subscription: %w", err)
	}
	return nil
}

// subscriptionEndsAt is when the subscription's access ends, as of the event.
func subscriptionEndsAt(ps paddle.Subscription, occurredAt time.Time) time.Time {
	switch ps.Status {
	case paddle.SubscriptionStatusActive, paddle.SubscriptionStatusTrialing, paddle.SubscriptionStatusPastDue:
		// A past-due subscription keeps its plan while Paddle retries the payment.
		if ps.ScheduledChange != nil && ps.ScheduledChange.Action == paddle.ScheduledChangeCancel {
			return ps.ScheduledChange.EffectiveAt
		}
		if ps.CurrentBillingPeriod != nil {
			return ps.CurrentBillingPeriod.EndsAt.Add(renewalGrace)
		}
	case paddle.SubscriptionStatusCanceled:
		if ps.CanceledAt != nil {
			return *ps.CanceledAt
		}
	case paddle.SubscriptionStatusPaused:
		if ps.PausedAt != nil {
			return *ps.PausedAt
		}
	}
	return occurredAt
}

func subscriptionCanceledAt(ps paddle.Subscription) null.Time {
	if ps.CanceledAt != nil {
		return null.TimeFrom(*ps.CanceledAt)
	}
	if ps.ScheduledChange != nil && ps.ScheduledChange.Action == paddle.ScheduledChangeCancel {
		return null.TimeFrom(ps.ScheduledChange.EffectiveAt)
	}
	return null.Time{}
}

type owner struct {
	UserID  common.ID
	GuildID common.NullID
}

// subscriptionOwner returns who a new subscription is for, from the transaction the server created
// for its checkout, or nil if the server didn't create one. Paddle copies custom data from that
// transaction, but the subscription's own copy could also come from a checkout someone opened
// with Paddle.js, so only the server's transaction is trusted.
func (m *BillingManager) subscriptionOwner(ctx context.Context, subscriptionID string) (*owner, error) {
	txns, err := m.paddle.ListTransactionsForSubscription(ctx, subscriptionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions of subscription: %w", err)
	}
	if len(txns) == 0 {
		// The transaction is linked to the subscription right as it's created, so this is most
		// likely a race. Paddle sends the event again.
		return nil, fmt.Errorf("subscription %s has no transactions yet", subscriptionID)
	}

	for _, txn := range txns {
		if txn.Origin != paddle.TransactionOriginAPI {
			continue
		}
		return transactionOwner(txn), nil
	}
	return nil, nil
}

// transactionOwner reads the user and server from the custom data of a transaction the server
// created, or returns nil if they're missing.
func transactionOwner(txn paddle.Transaction) *owner {
	if txn.CustomData == nil {
		return nil
	}
	userID, err := common.ParseID(txn.CustomData.UserID)
	if err != nil {
		return nil
	}

	o := &owner{UserID: userID}
	if txn.CustomData.GuildID != "" {
		guildID, err := common.ParseID(txn.CustomData.GuildID)
		if err != nil {
			return nil
		}
		o.GuildID = common.NullID{ID: guildID, Valid: true}
	}
	return o
}

func (m *BillingManager) syncPurchase(ctx context.Context, txn paddle.Transaction) error {
	if txn.Origin != paddle.TransactionOriginAPI {
		slog.Warn("Paddle transaction wasn't created by the server", slog.String("transaction_id", txn.ID))
		return nil
	}

	plan, priceID := m.planForItems(txn.Items)
	if plan == nil {
		slog.Debug("Paddle transaction has no price of a plan", slog.String("transaction_id", txn.ID))
		return nil
	}

	o := transactionOwner(txn)
	if o == nil {
		slog.Warn("Paddle transaction has no user", slog.String("transaction_id", txn.ID))
		return nil
	}

	purchase := model.Purchase{
		ID:        txn.ID,
		Type:      model.BillingTypePaddle,
		UserID:    o.UserID,
		PriceID:   priceID,
		CreatedAt: txn.CreatedAt,
		UpdatedAt: m.now(),
	}
	if txn.CustomerID != nil {
		purchase.CustomerID = *txn.CustomerID
	}

	entitlement := model.Entitlement{
		ID:        txn.ID,
		UserID:    common.NullID{ID: o.UserID, Valid: true},
		UpdatedAt: m.now(),
		SkuID:     priceID,
	}

	// Lifetime plans belong to the server picked at checkout and count as activated there right
	// away. Other purchases, like the removal of the embed link attribution, stay with the user.
	if plan.ForGuild() {
		if !o.GuildID.Valid {
			slog.Warn("Paddle lifetime purchase has no server", slog.String("transaction_id", txn.ID))
			return nil
		}
		purchase.GuildID = o.GuildID
		entitlement.Consumed = true
		entitlement.ConsumedGuildID = o.GuildID
	}

	if err := m.store.InsertPurchase(ctx, purchase, entitlement); err != nil {
		return fmt.Errorf("failed to store purchase: %w", err)
	}
	return nil
}

// handleAdjustment removes the plan of a purchase that was fully refunded or charged back.
// Refunds of subscription payments don't end the subscription on their own. Canceling it does,
// through the subscription events.
func (m *BillingManager) handleAdjustment(ctx context.Context, adj paddle.Adjustment) error {
	if adj.SubscriptionID != nil || adj.Status != paddle.AdjustmentStatusApproved {
		return nil
	}

	fullRefund := adj.Action == paddle.AdjustmentActionRefund && adj.Type != nil && *adj.Type == paddle.AdjustmentTypeFull
	if !fullRefund && adj.Action != paddle.AdjustmentActionChargeback {
		return nil
	}

	err := m.store.RefundPurchase(ctx, adj.TransactionID, adj.CreatedAt)
	if errors.Is(err, store.ErrNotFound) {
		// The refund came before the purchase, like when storing the purchase failed and Paddle
		// retries it later. Storing it now keeps the retry from bringing back a refunded plan.
		// Purchases that aren't the server's stay unknown and leave nothing to refund.
		txn, getErr := m.paddle.GetTransaction(ctx, adj.TransactionID)
		if getErr != nil {
			return fmt.Errorf("failed to get refunded transaction: %w", getErr)
		}
		if txn.SubscriptionID != nil {
			return nil
		}
		if syncErr := m.syncPurchase(ctx, *txn); syncErr != nil {
			return syncErr
		}
		err = m.store.RefundPurchase(ctx, adj.TransactionID, adj.CreatedAt)
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("failed to refund purchase: %w", err)
	}
	return nil
}

func (m *BillingManager) planForItems(items []paddle.Item) (*model.Plan, string) {
	for _, item := range items {
		if plan := m.plans.GetPlanByPaddlePriceID(item.Price.ID); plan != nil {
			return plan, item.Price.ID
		}
	}
	return nil, ""
}
