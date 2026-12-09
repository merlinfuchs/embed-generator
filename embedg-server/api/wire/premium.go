package wire

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type GetPremiumPlanFeaturesResponseDataWire struct {
	// Plan is the name of the plan. For a user or guild it's their most expensive one, or empty for free.
	Plan                         string `json:"plan"`
	MaxSavedMessages             int    `json:"max_saved_messages"`
	MaxSavedMessageVersions      int    `json:"max_saved_message_versions"`
	MaxActionsPerComponent       int    `json:"max_actions_per_component"`
	AdvancedActionTypes          bool   `json:"advanced_action_types"`
	MaxAIPromptsPerMonth         int    `json:"max_ai_prompts_per_month"`
	CustomBot                    bool   `json:"custom_bot"`
	MaxCustomCommands            int    `json:"max_custom_commands"`
	IsPremium                    bool   `json:"is_premium"`
	MaxImageUploadSize           int    `json:"max_image_upload_size"`
	MaxScheduledMessages         int    `json:"max_scheduled_messages"`
	MaxPeriodicScheduledMessages int    `json:"max_periodic_scheduled_messages"`
	MaxStickyMessages            int    `json:"max_sticky_messages"`
	MaxEventTriggers             int    `json:"max_event_triggers"`
	MaxForms                     int    `json:"max_forms"`
	MaxTemplateOps               int    `json:"max_template_ops"`
	MaxKVKeys                    int    `json:"max_kv_keys"`
	// AuditLogDays is how many days back the server's audit log goes.
	AuditLogDays int `json:"audit_log_days"`
	// EmbedLinkAttribution is whether embed links end with the "Link preview from message.style" line.
	EmbedLinkAttribution bool `json:"embed_link_attribution"`
}

type GetPremiumPlanFeaturesResponseWire APIResponse[GetPremiumPlanFeaturesResponseDataWire]

type PremiumPlanWire struct {
	GetPremiumPlanFeaturesResponseDataWire `tstype:",extends"`
	// PaddlePriceID, PaddleYearlyPriceID and PaddleLifetimePriceID buy the plan on the website,
	// every month, every year or once.
	// They're empty when it's only sold in Discord's store.
	PaddlePriceID         string `json:"paddle_price_id"`
	PaddleYearlyPriceID   string `json:"paddle_yearly_price_id"`
	PaddleLifetimePriceID string `json:"paddle_lifetime_price_id"`
}

// ListPremiumPlansResponseWire has the free plan, with an empty name, then the plans that can be
// bought, from the cheapest to the most expensive.
type ListPremiumPlansResponseWire APIResponse[[]PremiumPlanWire]

// CheckoutConfigWire is what Paddle.js needs to run in the app. Enabled is false when plans are
// only sold in Discord's store.
type CheckoutConfigWire struct {
	Enabled     bool   `json:"enabled"`
	Environment string `json:"environment"`
	ClientToken string `json:"client_token"`
	// EmbedLinkAttributionPriceID buys the removal of the embed link attribution line. Empty when
	// it's only sold in Discord's store.
	EmbedLinkAttributionPriceID string `json:"embed_link_attribution_price_id"`
}

type GetCheckoutConfigResponseWire APIResponse[CheckoutConfigWire]

type CreateCheckoutRequestWire struct {
	PriceID string `json:"price_id"`
	// GuildID is the server a plan for a server is bought for. Plans of the user leave it out.
	GuildID common.NullID `json:"guild_id"`
}

func (req CreateCheckoutRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.PriceID, validation.Required, validation.Length(1, 64)),
	)
}

type CreateCheckoutResponseDataWire struct {
	// TransactionID is opened with Paddle.Checkout.open({ transactionId }).
	TransactionID string `json:"transaction_id"`
}

type CreateCheckoutResponseWire APIResponse[CreateCheckoutResponseDataWire]

type PremiumEntitlementWire struct {
	ID              string        `json:"id"`
	SkuID           string        `json:"sku_id"`
	UserID          common.NullID `json:"user_id"`
	GuildID         common.NullID `json:"guild_id"`
	UpdatedAt       time.Time     `json:"updated_at"`
	Deleted         bool          `json:"deleted"`
	StartsAt        null.Time     `json:"starts_at"`
	EndsAt          null.Time     `json:"ends_at"`
	Consumable      bool          `json:"consumable"`
	Plan            string        `json:"plan"`
	Consumed        bool          `json:"consumed"`
	ConsumedGuildID common.NullID `json:"consumed_guild_id"`
}

type ListPremiumEntitlementsResponseDataWire struct {
	Entitlements []PremiumEntitlementWire `json:"entitlements"`
}

type ListPremiumEntitlementsResponseWire APIResponse[ListPremiumEntitlementsResponseDataWire]

type ConsumeEntitlementRequestWire struct {
	GuildID common.ID `json:"guild_id"`
}

func (req ConsumeEntitlementRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.GuildID, validation.Required),
	)
}

type ConsumeEntitlementResponseWire APIResponse[struct{}]

// PremiumSubscriptionWire is a subscription the user bought on the website.
type PremiumSubscriptionWire struct {
	ID      string    `json:"id"`
	GuildID common.ID `json:"guild_id"`
	// Plan is the name of the plan, like Premium.
	Plan string `json:"plan"`
	// Yearly is whether it renews every year instead of every month.
	Yearly bool `json:"yearly"`
	// Status is active, past_due, paused or canceled.
	Status              string    `json:"status"`
	CurrentPeriodEndsAt null.Time `json:"current_period_ends_at"`
	// CanceledAt is when a canceled subscription ends or ended. It's set as soon as the cancel is
	// scheduled.
	CanceledAt null.Time `json:"canceled_at"`
}

type ListPremiumSubscriptionsResponseWire APIResponse[[]PremiumSubscriptionWire]

type SubscriptionChangePlanRequestWire struct {
	PriceID string `json:"price_id"`
}

func (req SubscriptionChangePlanRequestWire) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.PriceID, validation.Required, validation.Length(1, 64)),
	)
}

type SubscriptionChangePlanPreviewWire struct {
	// Action is "charge" when the change costs something now, or "credit" when it leaves a credit
	// that pays for later renewals.
	Action string `json:"action"`
	// Amount is in the lowest denomination of the currency, like cents.
	Amount       string `json:"amount"`
	CurrencyCode string `json:"currency_code"`
}

type SubscriptionChangePlanPreviewResponseWire APIResponse[SubscriptionChangePlanPreviewWire]

type SubscriptionActionResponseWire APIResponse[struct{}]
