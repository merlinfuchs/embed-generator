// Package paddle talks to the Paddle Billing API and checks its webhooks. It covers only what
// Embed Generator uses.
package paddle

import (
	"encoding/json"
	"time"
)

const (
	SubscriptionStatusActive   = "active"
	SubscriptionStatusCanceled = "canceled"
	SubscriptionStatusPastDue  = "past_due"
	SubscriptionStatusPaused   = "paused"
	SubscriptionStatusTrialing = "trialing"

	// TransactionOriginAPI marks transactions created with the API key, which only the server has.
	// Paddle.js can open a checkout for a price without one, so other origins aren't trusted.
	TransactionOriginAPI = "api"

	ScheduledChangeCancel = "cancel"

	AdjustmentActionRefund     = "refund"
	AdjustmentActionChargeback = "chargeback"
	AdjustmentStatusApproved   = "approved"
	AdjustmentTypeFull         = "full"
)

// Event is a webhook notification.
type Event struct {
	EventID    string          `json:"event_id"`
	EventType  string          `json:"event_type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

// CustomData is what the server attaches to the transactions it creates.
type CustomData struct {
	UserID  string `json:"user_id"`
	GuildID string `json:"guild_id,omitempty"`
}

type Item struct {
	Price struct {
		ID string `json:"id"`
	} `json:"price"`
}

type BillingPeriod struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

type ScheduledChange struct {
	Action      string    `json:"action"`
	EffectiveAt time.Time `json:"effective_at"`
}

type Subscription struct {
	ID                   string           `json:"id"`
	Status               string           `json:"status"`
	CustomerID           string           `json:"customer_id"`
	Items                []Item           `json:"items"`
	CurrentBillingPeriod *BillingPeriod   `json:"current_billing_period"`
	ScheduledChange      *ScheduledChange `json:"scheduled_change"`
	StartedAt            *time.Time       `json:"started_at"`
	PausedAt             *time.Time       `json:"paused_at"`
	CanceledAt           *time.Time       `json:"canceled_at"`
	CreatedAt            time.Time        `json:"created_at"`
	UpdatedAt            time.Time        `json:"updated_at"`
}

type Transaction struct {
	ID             string      `json:"id"`
	Status         string      `json:"status"`
	Origin         string      `json:"origin"`
	CustomerID     *string     `json:"customer_id"`
	SubscriptionID *string     `json:"subscription_id"`
	CustomData     *CustomData `json:"custom_data"`
	Items          []Item      `json:"items"`
	BilledAt       *time.Time  `json:"billed_at"`
	CreatedAt      time.Time   `json:"created_at"`
}

type Adjustment struct {
	ID             string    `json:"id"`
	Action         string    `json:"action"`
	Type           *string   `json:"type"`
	Status         string    `json:"status"`
	TransactionID  string    `json:"transaction_id"`
	SubscriptionID *string   `json:"subscription_id"`
	CreatedAt      time.Time `json:"created_at"`
}
