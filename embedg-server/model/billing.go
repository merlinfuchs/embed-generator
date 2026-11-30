package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// BillingTypePaddle is the type of subscriptions and purchases made through Paddle.
const BillingTypePaddle = "paddle"

// Subscription is the billing state of a plan bought outside Discord that renews. Access comes from
// the entitlement linked to it.
type Subscription struct {
	ID                  string
	Type                string
	UserID              common.ID
	GuildID             common.ID
	CustomerID          string
	PriceID             string
	Status              string
	CurrentPeriodEndsAt null.Time
	// CanceledAt is when a canceled subscription ends or ended. It's set as soon as the cancel is
	// scheduled, while the subscription still runs until the end of the paid period.
	CanceledAt      null.Time
	EventOccurredAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Purchase is a plan bought once outside Discord. Lifetime plans belong to a server, others like
// the removal of the embed link attribution to the user.
type Purchase struct {
	ID         string
	Type       string
	UserID     common.ID
	GuildID    common.NullID
	CustomerID string
	PriceID    string
	RefundedAt null.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
