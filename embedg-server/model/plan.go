package model

import "time"

type Plan struct {
	ID    string `toml:"id"`
	SKUID string `toml:"sku_id"`
	// PaddlePriceID is the price the plan is sold at through Paddle. Empty leaves it out of the
	// checkout on the website.
	PaddlePriceID string `toml:"paddle_price_id"`
	// PaddleYearlyPriceID is the price of a year of the plan through Paddle. Only plans that renew
	// have one. Empty leaves yearly billing out.
	PaddleYearlyPriceID string       `toml:"paddle_yearly_price_id"`
	Default             bool         `toml:"default"`
	Features            PlanFeatures `toml:"features"`
	Consumable          bool         `toml:"consumable"`
	// Name is what the app calls the plan. Plans without one aren't offered in the app.
	Name string `toml:"name"`
}

// EmbedLinkAttributionPlanID is the plan that only removes the attribution line from embed links,
// see embedg.example.toml.
const EmbedLinkAttributionPlanID = "embed_link_attribution"

// Grants reports whether the entitlement is for this plan. Entitlements bought through Paddle
// hold the Paddle price in SkuID, Discord's hold the SKU. The two never look alike.
func (p Plan) Grants(e Entitlement) bool {
	return e.SkuID != "" && (e.SkuID == p.SKUID || p.SoldAt(e.SkuID))
}

// SoldAt reports whether the Paddle price is one the plan is sold at, monthly, yearly or once.
func (p Plan) SoldAt(priceID string) bool {
	return priceID != "" && (priceID == p.PaddlePriceID || priceID == p.PaddleYearlyPriceID)
}

// PaddlePrices are the Paddle prices of a plan by how it's paid. Each is empty when that way
// isn't sold through Paddle.
type PaddlePrices struct {
	Monthly  string
	Yearly   string
	Lifetime string
}

// ForGuild reports whether the plan belongs to a server. Plans without a name, like the removal of
// the embed link attribution, belong to the user who bought them.
func (p Plan) ForGuild() bool {
	return p.Name != ""
}

// Renews reports whether the plan is a subscription of a server rather than a lifetime plan.
func (p Plan) Renews() bool {
	return p.ForGuild() && !p.Consumable
}

type PlanFeatures struct {
	MaxSavedMessages       int  `toml:"max_saved_messages"`
	MaxActionsPerComponent int  `toml:"max_actions_per_component"`
	AdvancedActionTypes    bool `toml:"advanced_action_types"`
	CustomBot              bool `toml:"custom_bot"`
	// BotProfile lets the server change the main bot's name, avatar, banner and bio there.
	BotProfile           bool `toml:"bot_profile"`
	MaxCustomCommands    int  `toml:"max_custom_commands"`
	IsPremium            bool `toml:"is_premium"`
	MaxImageUploadSize   int  `toml:"max_image_upload_size"`
	MaxScheduledMessages int  `toml:"max_scheduled_messages"`
	// MaxPeriodicScheduledMessages is how many scheduled messages can repeat or be sent on more
	// than one date. The rest can only be sent once.
	MaxPeriodicScheduledMessages int `toml:"max_periodic_scheduled_messages"`
	// MaxStickyMessages is how many channels can have a sticky message.
	MaxStickyMessages int `toml:"max_sticky_messages"`
	MaxForms          int `toml:"max_forms"`
	MaxTemplateOps    int `toml:"max_template_ops"`
	MaxKVKeys         int `toml:"max_kv_keys"`
	// MaxAIPromptsPerMonth is how many prompts that change the message the AI assistant takes a
	// month. 0 turns it off.
	MaxAIPromptsPerMonth int `toml:"max_ai_prompts_per_month"`
	// MaxSavedMessageVersions is how many earlier versions are kept of each saved message when it's
	// overwritten. 0 turns it off.
	MaxSavedMessageVersions int `toml:"max_saved_message_versions"`
	// RemoveEmbedLinkAttribution leaves the attribution line out of the embed links the user
	// creates. Plans with IsPremium do that already, this is for selling it on its own.
	RemoveEmbedLinkAttribution bool `toml:"remove_embed_link_attribution"`
	// AuditLogDays is how many days back the audit log goes, see AuditLogVisibleDays.
	AuditLogDays int `toml:"audit_log_days"`
}

func (f *PlanFeatures) Merge(b PlanFeatures) {
	if b.MaxSavedMessages > f.MaxSavedMessages {
		f.MaxSavedMessages = b.MaxSavedMessages
	}
	if b.MaxSavedMessageVersions > f.MaxSavedMessageVersions {
		f.MaxSavedMessageVersions = b.MaxSavedMessageVersions
	}
	if b.MaxActionsPerComponent > f.MaxActionsPerComponent {
		f.MaxActionsPerComponent = b.MaxActionsPerComponent
	}
	if b.MaxCustomCommands > f.MaxCustomCommands {
		f.MaxCustomCommands = b.MaxCustomCommands
	}
	if b.MaxImageUploadSize > f.MaxImageUploadSize {
		f.MaxImageUploadSize = b.MaxImageUploadSize
	}
	if b.MaxScheduledMessages > f.MaxScheduledMessages {
		f.MaxScheduledMessages = b.MaxScheduledMessages
	}
	if b.MaxPeriodicScheduledMessages > f.MaxPeriodicScheduledMessages {
		f.MaxPeriodicScheduledMessages = b.MaxPeriodicScheduledMessages
	}
	if b.MaxStickyMessages > f.MaxStickyMessages {
		f.MaxStickyMessages = b.MaxStickyMessages
	}
	if b.MaxForms > f.MaxForms {
		f.MaxForms = b.MaxForms
	}
	if b.MaxTemplateOps > f.MaxTemplateOps {
		f.MaxTemplateOps = b.MaxTemplateOps
	}
	if b.MaxKVKeys > f.MaxKVKeys {
		f.MaxKVKeys = b.MaxKVKeys
	}
	if b.MaxAIPromptsPerMonth > f.MaxAIPromptsPerMonth {
		f.MaxAIPromptsPerMonth = b.MaxAIPromptsPerMonth
	}
	if b.AuditLogVisibleDays() > f.AuditLogVisibleDays() {
		f.AuditLogDays = b.AuditLogVisibleDays()
	}

	f.AdvancedActionTypes = f.AdvancedActionTypes || b.AdvancedActionTypes
	f.IsPremium = f.IsPremium || b.IsPremium
	f.CustomBot = f.CustomBot || b.CustomBot
	f.BotProfile = f.BotProfile || b.BotProfile
	f.RemoveEmbedLinkAttribution = f.RemoveEmbedLinkAttribution || b.RemoveEmbedLinkAttribution
}

// EmbedLinkAttribution is whether the embed links the user creates end with the attribution line.
func (f PlanFeatures) EmbedLinkAttribution() bool {
	return !f.IsPremium && !f.RemoveEmbedLinkAttribution
}

// AuditLogVisibleDays is how many days back the audit log goes. Plans configured before
// audit_log_days existed get 7 days, or 30 with is_premium.
func (f PlanFeatures) AuditLogVisibleDays() int {
	if f.AuditLogDays > 0 {
		return f.AuditLogDays
	}
	if f.IsPremium {
		return 30
	}
	return 7
}

// PlanGracePeriod is how long a server keeps its custom bot and bot profile after its plan stops
// including them, so a failed renewal payment doesn't take them away right away.
const PlanGracePeriod = 7 * 24 * time.Hour
