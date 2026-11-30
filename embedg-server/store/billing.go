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
	// GetOpenSubscriptionForGuild returns a subscription of the server that still bills, whoever
	// bought it, or ErrNotFound. Paused and canceled ones don't count.
	GetOpenSubscriptionForGuild(ctx context.Context, guildID common.ID) (*model.Subscription, error)
	// GetLatestCustomerID returns the customer of the user's latest subscription or purchase, or an
	// empty string.
	GetLatestCustomerID(ctx context.Context, userID common.ID) (string, error)
	// InsertPurchase stores the purchase and its entitlement in one transaction. A purchase that's
	// already stored is left as it is.
	InsertPurchase(ctx context.Context, purchase model.Purchase, entitlement model.Entitlement) error
	// RefundPurchase marks the purchase refunded and deletes its entitlement. It returns
	// ErrNotFound when the purchase isn't stored.
	RefundPurchase(ctx context.Context, id string, refundedAt time.Time) error
}
