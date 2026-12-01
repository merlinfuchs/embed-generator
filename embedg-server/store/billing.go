package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

// BillingStore keeps subscriptions and purchases made outside Discord together with the
// entitlements that give their access.
type BillingStore interface {
	// UpsertSubscription stores the subscription and its entitlement in one transaction. It
	// returns false and changes nothing when the stored subscription comes from a newer event.
	UpsertSubscription(ctx context.Context, sub model.Subscription, entitlement model.Entitlement) (bool, error)
	GetSubscription(ctx context.Context, id string) (*model.Subscription, error)
	GetSubscriptionsForUser(ctx context.Context, userID common.ID) ([]model.Subscription, error)
	// InsertPurchase stores the purchase and its entitlement in one transaction. It returns false
	// and changes nothing when the purchase is already stored.
	InsertPurchase(ctx context.Context, purchase model.Purchase, entitlement model.Entitlement) (bool, error)
	GetPurchase(ctx context.Context, id string) (*model.Purchase, error)
	GetPurchasesForUser(ctx context.Context, userID common.ID) ([]model.Purchase, error)
	// RefundPurchase marks the purchase refunded and deletes its entitlement.
	RefundPurchase(ctx context.Context, id string, refundedAt time.Time) error
}
