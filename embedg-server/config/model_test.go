package config

import (
	"github.com/go-playground/validator/v10"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestValidateShards(t *testing.T) {
	tests := []struct {
		name    string
		config  DiscordConfig
		wantErr bool
	}{
		{"no ids is a single instance", DiscordConfig{ShardCount: 4}, false},
		{"ids within the count", DiscordConfig{ShardCount: 4, ShardIDs: []int{0, 3}}, false},
		{"id at the count is out of range", DiscordConfig{ShardCount: 4, ShardIDs: []int{4}}, true},
		{"negative id", DiscordConfig{ShardCount: 4, ShardIDs: []int{-1}}, true},
		{"duplicate id", DiscordConfig{ShardCount: 4, ShardIDs: []int{1, 1}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.validateShards(); (err != nil) != tt.wantErr {
				t.Errorf("validateShards() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateShardInstances(t *testing.T) {
	tests := []struct {
		name    string
		config  DiscordConfig
		wantErr bool
	}{
		{"index within count", DiscordConfig{ShardCount: 4, InstanceCount: 2, InstanceIndex: 1}, false},
		{"index at the count", DiscordConfig{ShardCount: 4, InstanceCount: 2, InstanceIndex: 2}, true},
		{"more instances than shards", DiscordConfig{ShardCount: 2, InstanceCount: 4}, true},
		{"both forms at once", DiscordConfig{ShardCount: 4, InstanceCount: 2, ShardIDs: []int{0}}, true},
		{"negative index", DiscordConfig{ShardCount: 4, InstanceCount: 2, InstanceIndex: -1}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.validateShards(); (err != nil) != tt.wantErr {
				t.Errorf("validateShards() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateShardsUnpinnedCount(t *testing.T) {
	// shard_count 0 means "ask Discord", so the instance checks can't compare against it yet.
	cfg := DiscordConfig{ShardCount: 0, InstanceCount: 4, InstanceIndex: 1}
	if err := cfg.validateShards(); err != nil {
		t.Errorf("validateShards() error = %v, want nil", err)
	}
}

func TestValidatePlans(t *testing.T) {
	premium := model.PlanFeatures{MaxSavedMessages: 100}
	ultimate := model.PlanFeatures{MaxSavedMessages: 500}

	tests := []struct {
		name    string
		plans   []model.Plan
		wantErr bool
	}{
		{"same name, same features", []model.Plan{{ID: "a", Name: "Premium", Features: premium}, {ID: "b", Name: "Premium", Features: premium}}, false},
		{"different names", []model.Plan{{ID: "a", Name: "Premium", Features: premium}, {ID: "b", Name: "Ultimate", Features: ultimate}}, false},
		{"unnamed plans may differ", []model.Plan{{ID: "a", Features: premium}, {ID: "b", Features: ultimate}}, false},
		{"same name, different features", []model.Plan{{ID: "a", Name: "Premium", Features: premium}, {ID: "b", Name: "Premium", Features: ultimate}}, true},
		{"unnamed consumable", []model.Plan{{ID: "a", Consumable: true, Features: premium}}, true},
		{"different paddle prices", []model.Plan{{ID: "a", PaddlePriceID: "pri_a"}, {ID: "b", PaddlePriceID: "pri_b"}}, false},
		{"same paddle price", []model.Plan{{ID: "a", PaddlePriceID: "pri_a"}, {ID: "b", PaddlePriceID: "pri_a"}}, true},
		{"yearly price", []model.Plan{{ID: "a", Name: "Premium", PaddlePriceID: "pri_a", PaddleYearlyPriceID: "pri_a_yearly"}}, false},
		{"yearly price of another plan", []model.Plan{{ID: "a", Name: "Premium", PaddlePriceID: "pri_a", PaddleYearlyPriceID: "pri_y"}, {ID: "b", Name: "Ultimate", PaddlePriceID: "pri_y"}}, true},
		{"yearly price same as monthly", []model.Plan{{ID: "a", Name: "Premium", PaddlePriceID: "pri_a", PaddleYearlyPriceID: "pri_a"}}, true},
		{"yearly price on lifetime plan", []model.Plan{{ID: "a", Name: "Premium", Consumable: true, PaddlePriceID: "pri_a", PaddleYearlyPriceID: "pri_y"}}, true},
		{"yearly price on unnamed plan", []model.Plan{{ID: "a", PaddlePriceID: "pri_a", PaddleYearlyPriceID: "pri_y"}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := (PremiumConfig{Plans: tt.plans}).validatePlans(); (err != nil) != tt.wantErr {
				t.Errorf("validatePlans() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidatePaddle(t *testing.T) {
	tests := []struct {
		name    string
		config  PaddleConfig
		wantErr bool
	}{
		{"off without an api key", PaddleConfig{}, false},
		{"complete", PaddleConfig{Environment: "sandbox", APIKey: "key", ClientToken: "token", WebhookSecret: "secret"}, false},
		{"unknown environment", PaddleConfig{Environment: "live", APIKey: "key", ClientToken: "token", WebhookSecret: "secret"}, true},
		{"no webhook secret", PaddleConfig{Environment: "production", APIKey: "key", ClientToken: "token"}, true},
		{"no client token", PaddleConfig{Environment: "production", APIKey: "key", WebhookSecret: "secret"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateCDNCache(t *testing.T) {
	validate := validator.New(validator.WithRequiredStructEnabled())
	tests := []struct {
		name    string
		cdn     CDNConfig
		wantErr bool
	}{
		{"off", CDNConfig{PublicURL: "x"}, false},
		{"on", CDNConfig{PublicURL: "x", CacheDir: "/var/cache/embedg/images", CacheMaxSizeMB: 5000}, false},
		{"on without a size", CDNConfig{PublicURL: "x", CacheDir: "/var/cache/embedg/images"}, true},
		{"negative size", CDNConfig{PublicURL: "x", CacheMaxSizeMB: -1}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validate.Struct(tt.cdn); (err != nil) != tt.wantErr {
				t.Errorf("validate error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
