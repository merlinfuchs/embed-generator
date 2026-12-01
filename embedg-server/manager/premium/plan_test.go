package premium

import (
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"gopkg.in/guregu/null.v4"
)

func newPlanTestManager() *PremiumManager {
	return NewPremiumManager(Config{Plans: []model.Plan{
		{ID: "default", Default: true, Features: model.PlanFeatures{MaxSavedMessages: 25}},
		{ID: "premium_server", Name: "Premium", SKUID: "premium", Features: model.PlanFeatures{MaxSavedMessages: 100, MaxScheduledMessages: 25}},
		{ID: "premium_lifetime", Name: "Premium", SKUID: "premium-lifetime", Consumable: true, Features: model.PlanFeatures{MaxSavedMessages: 100, MaxScheduledMessages: 25}},
		{ID: "legacy", SKUID: "legacy", Features: model.PlanFeatures{MaxScheduledMessages: 50}},
		{ID: "ultimate_server", Name: "Ultimate", SKUID: "ultimate", Features: model.PlanFeatures{MaxSavedMessages: 500, MaxScheduledMessages: 100}},
		// Listed after Ultimate, but still ranked as Premium.
		{ID: "premium_gift", Name: "Premium", SKUID: "premium-gift", Features: model.PlanFeatures{MaxSavedMessages: 100, MaxScheduledMessages: 25}},
	}}, common.Shards{}, nil, nil, nil)
}

func TestGetPaidPlans(t *testing.T) {
	plans := newPlanTestManager().GetPaidPlans()

	if len(plans) != 2 || plans[0].ID != "premium_server" || plans[1].ID != "ultimate_server" {
		t.Errorf("plans = %+v, want premium_server and ultimate_server", plans)
	}
}

func TestGetFreePlanFeatures(t *testing.T) {
	if got := newPlanTestManager().GetFreePlanFeatures().MaxSavedMessages; got != 25 {
		t.Errorf("MaxSavedMessages = %d, want 25 from the default plan", got)
	}
}

func TestPlanForEntitlements(t *testing.T) {
	m := newPlanTestManager()

	tests := []struct {
		name          string
		skus          []string
		wantPlan      string
		wantSaved     int
		wantScheduled int
	}{
		{"free", nil, "", 25, 0},
		{"premium", []string{"premium-lifetime"}, "Premium", 100, 25},
		{"unnamed plan keeps the name of a named one", []string{"premium", "legacy"}, "Premium", 100, 50},
		// Ultimate comes after Premium in the config, whatever order the entitlements are in.
		{"highest plan wins", []string{"ultimate", "premium"}, "Ultimate", 500, 100},
		{"unknown sku", []string{"other"}, "", 25, 0},
		{"same name further down keeps its rank", []string{"ultimate", "premium-gift"}, "Ultimate", 500, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entitlements := make([]model.Entitlement, len(tt.skus))
			for i, sku := range tt.skus {
				entitlements[i] = model.Entitlement{SkuID: sku}
			}

			plan, features := m.planForEntitlements(entitlements)
			if plan != tt.wantPlan || features.MaxSavedMessages != tt.wantSaved || features.MaxScheduledMessages != tt.wantScheduled {
				t.Errorf("got %q with %d saved and %d scheduled, want %q with %d and %d",
					plan, features.MaxSavedMessages, features.MaxScheduledMessages, tt.wantPlan, tt.wantSaved, tt.wantScheduled)
			}
		})
	}
}

func TestEmbedLinkAttribution(t *testing.T) {
	m := NewPremiumManager(Config{Plans: []model.Plan{
		{ID: "default", Default: true, Features: model.PlanFeatures{MaxSavedMessages: 25}},
		{ID: "premium_server", Name: "Premium", SKUID: "premium", Features: model.PlanFeatures{MaxSavedMessages: 100, IsPremium: true}},
		{ID: "embed_link_attribution", SKUID: "attribution", Features: model.PlanFeatures{RemoveEmbedLinkAttribution: true}},
	}}, common.Shards{}, nil, nil, nil)

	tests := []struct {
		name            string
		skus            []string
		wantAttribution bool
		wantPlan        string
		wantSaved       int
	}{
		{"free", nil, true, "", 25},
		{"premium", []string{"premium"}, false, "Premium", 100},
		// Only the line goes, the rest stays free.
		{"one-time purchase", []string{"attribution"}, false, "", 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entitlements := make([]model.Entitlement, len(tt.skus))
			for i, sku := range tt.skus {
				entitlements[i] = model.Entitlement{SkuID: sku}
			}

			plan, features := m.planForEntitlements(entitlements)
			if features.EmbedLinkAttribution() != tt.wantAttribution || plan != tt.wantPlan || features.MaxSavedMessages != tt.wantSaved {
				t.Errorf("got attribution %v, plan %q and %d saved, want %v, %q and %d",
					features.EmbedLinkAttribution(), plan, features.MaxSavedMessages, tt.wantAttribution, tt.wantPlan, tt.wantSaved)
			}
		})
	}
}

func TestPlanForPaddleEntitlements(t *testing.T) {
	m := NewPremiumManager(Config{Plans: []model.Plan{
		{ID: "default", Default: true, Features: model.PlanFeatures{MaxSavedMessages: 25}},
		{ID: "premium_server", Name: "Premium", SKUID: "premium", PaddlePriceID: "pri_premium", PaddleYearlyPriceID: "pri_premium_yearly", Features: model.PlanFeatures{MaxSavedMessages: 100}},
		{ID: "ultimate_server", Name: "Ultimate", SKUID: "ultimate", PaddlePriceID: "pri_ultimate", Features: model.PlanFeatures{MaxSavedMessages: 500}},
	}}, common.Shards{}, nil, nil, nil)

	discord := func(sku string) model.Entitlement { return model.Entitlement{SkuID: sku} }
	subscription := func(price string) model.Entitlement {
		return model.Entitlement{SkuID: price, SubscriptionID: null.StringFrom("sub_1")}
	}
	purchase := func(price string) model.Entitlement {
		return model.Entitlement{SkuID: price, PurchaseID: null.StringFrom("txn_1")}
	}

	tests := []struct {
		name         string
		entitlements []model.Entitlement
		wantPlan     string
		wantSaved    int
	}{
		{"paddle subscription", []model.Entitlement{subscription("pri_premium")}, "Premium", 100},
		{"paddle purchase", []model.Entitlement{purchase("pri_ultimate")}, "Ultimate", 500},
		{"yearly paddle subscription", []model.Entitlement{subscription("pri_premium_yearly")}, "Premium", 100},
		{"same plan from both stores", []model.Entitlement{discord("premium"), subscription("pri_premium")}, "Premium", 100},
		{"highest plan across stores", []model.Entitlement{discord("premium"), subscription("pri_ultimate")}, "Ultimate", 500},
		{"unknown price", []model.Entitlement{subscription("pri_other")}, "", 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, features := m.planForEntitlements(tt.entitlements)
			if plan != tt.wantPlan || features.MaxSavedMessages != tt.wantSaved {
				t.Errorf("got %q with %d saved, want %q with %d", plan, features.MaxSavedMessages, tt.wantPlan, tt.wantSaved)
			}
		})
	}
}

func TestGetPaddlePrices(t *testing.T) {
	m := NewPremiumManager(Config{Plans: []model.Plan{
		{ID: "premium_server", Name: "Premium", PaddlePriceID: "pri_monthly", PaddleYearlyPriceID: "pri_yearly"},
		{ID: "premium_lifetime", Name: "Premium", Consumable: true, PaddlePriceID: "pri_lifetime"},
		{ID: "ultimate_server", Name: "Ultimate", PaddlePriceID: "pri_ultimate"},
	}}, common.Shards{}, nil, nil, nil)

	want := model.PaddlePrices{Monthly: "pri_monthly", Yearly: "pri_yearly", Lifetime: "pri_lifetime"}
	if got := m.GetPaddlePrices("Premium"); got != want {
		t.Errorf("GetPaddlePrices(Premium) = %+v, want %+v", got, want)
	}
	if got := m.GetPaddlePrices("Ultimate"); got != (model.PaddlePrices{Monthly: "pri_ultimate"}) {
		t.Errorf("GetPaddlePrices(Ultimate) = %+v, want only monthly", got)
	}
	if plan := m.GetPlanByPaddlePriceID("pri_yearly"); plan == nil || plan.ID != "premium_server" {
		t.Errorf("GetPlanByPaddlePriceID(pri_yearly) = %+v, want premium_server", plan)
	}
}
