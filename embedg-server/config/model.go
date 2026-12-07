package config

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type RootConfig struct {
	API       APIConfig       `toml:"api"`
	App       AppConfig       `toml:"app"`
	CDN       CDNConfig       `toml:"cdn"`
	Discord   DiscordConfig   `toml:"discord"`
	Premium   PremiumConfig   `toml:"premium"`
	Links     LinksConfig     `toml:"links"`
	Logging   LoggingConfig   `toml:"logging"`
	Database  DatabaseConfig  `toml:"database"`
	OpenAI    OpenAIConfig    `toml:"openai"`
	Assistant AssistantConfig `toml:"assistant"`
	Phishing  PhishingConfig  `toml:"phishing"`
	Forms     FormsConfig     `toml:"forms"`
	Paddle    PaddleConfig    `toml:"paddle"`
}

func (cfg *RootConfig) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(cfg); err != nil {
		return err
	}

	if err := cfg.Premium.validatePlans(); err != nil {
		return err
	}

	if err := cfg.Paddle.validate(); err != nil {
		return err
	}

	return cfg.Discord.validateShards()
}

type APIConfig struct {
	PublicURL string `toml:"public_url" validate:"required"`
	// PprofAddr turns on net/http/pprof when set, along with block and mutex sampling. Keep it
	// on localhost, the dumps carry tokens and message content.
	PprofAddr       string `toml:"pprof_addr"`
	Host            string `toml:"host" validate:"required"`
	Port            int    `toml:"port" validate:"required"`
	InsecureCookies bool   `toml:"insecure_cookies"`
}

type CDNConfig struct {
	PublicURL string `toml:"public_url" validate:"required"`
	// CacheDir keeps a copy of the images the CDN serves on disk, so they still load while the
	// object storage is down. Empty turns it off.
	CacheDir string `toml:"cache_dir"`
	// CacheMaxSizeMB is how large the cache gets before the least recently used images are
	// deleted.
	CacheMaxSizeMB int `toml:"cache_max_size_mb" validate:"required_with=CacheDir,min=0"`
}

type AppConfig struct {
	PublicURL string `toml:"public_url" validate:"required"`
}

type DiscordConfig struct {
	Token        string `toml:"token" validate:"required"`
	ClientID     string `toml:"client_id" validate:"required"`
	ClientSecret string `toml:"client_secret" validate:"required"`
	// PublicKey verifies interactions sent to the HTTP interactions endpoint. Unset rejects them all,
	// which is fine when interactions arrive over the gateway.
	PublicKey string `toml:"public_key"`
	// SupportGuildID is the guild users are added to when they opt into joining the support
	// server while logging in. Unset skips the join.
	SupportGuildID common.ID `toml:"support_guild_id"`
	RestURL        string    `toml:"rest_url"`
	// ActivityName is what the bot shows as "Watching <name>". Empty leaves it without a
	// presence.
	ActivityName string `toml:"activity_name"`
	// MessageEvents subscribes to the GUILD_MESSAGES intent, so sticky messages are posted again
	// right away instead of when their channel is next checked. Events of channels without one are
	// dropped before they are decoded, see sticky_messages.ChannelFilter, but Discord still sends
	// every message, so it's off by default.
	MessageEvents bool `toml:"message_events"`
	// ShardCount is 0 to use the count Discord recommends for this bot, which is what a self
	// hoster wants and what keeps a growing bot from outgrowing a hardcoded number. Every
	// instance of a deployment has to agree on it, so pin it once you run more than one.
	ShardCount int `toml:"shard_count" validate:"min=0"`
	// IdentifyConcurrency is how many shards may identify per five second window. 0 uses what
	// Discord grants this bot. Lowering it spreads the guild burst at boot, which is worth doing
	// if the process can't keep up with the events while all the shards come up.
	IdentifyConcurrency int `toml:"identify_concurrency" validate:"min=0"`
	// ShardIDs is empty for a single instance that runs every shard. Prefer InstanceCount and
	// InstanceIndex below unless you need an irregular split.
	ShardIDs []int `toml:"shard_ids"`
	// InstanceCount and InstanceIndex derive the shard ids, so every instance of a deployment
	// runs the same config apart from its index. Zero or one means a single instance.
	InstanceCount int `toml:"instance_count"`
	InstanceIndex int `toml:"instance_index"`
}

func (c DiscordConfig) Shards() common.Shards {
	if c.InstanceCount > 1 {
		return common.ShardsForInstance(c.ShardCount, c.InstanceIndex, c.InstanceCount)
	}

	return common.NewShards(c.ShardCount, c.ShardIDs)
}

// validateShards catches what the shard math would otherwise absorb in silence: an id outside the
// range owns nothing, so nobody ever serves those guilds.
func (c DiscordConfig) validateShards() error {
	if c.InstanceCount < 0 || c.InstanceIndex < 0 {
		return fmt.Errorf("discord.instance_count and discord.instance_index can't be negative")
	}
	if c.InstanceCount > 0 {
		if c.InstanceIndex >= c.InstanceCount {
			return fmt.Errorf("discord.instance_index %d is outside instance_count %d", c.InstanceIndex, c.InstanceCount)
		}
		if c.ShardCount > 0 && c.InstanceCount > c.ShardCount {
			return fmt.Errorf("discord.instance_count %d is above shard_count %d, so some instances would run no shards", c.InstanceCount, c.ShardCount)
		}
		if len(c.ShardIDs) != 0 && c.InstanceCount > 1 {
			return fmt.Errorf("set either discord.shard_ids or discord.instance_count, not both")
		}
	}

	seen := make(map[int]struct{}, len(c.ShardIDs))
	for _, id := range c.ShardIDs {
		if id < 0 || id >= c.ShardCount {
			return fmt.Errorf("discord.shard_ids has %d, outside the range of shard_count %d", id, c.ShardCount)
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("discord.shard_ids has %d twice", id)
		}
		seen[id] = struct{}{}
	}

	return nil
}

type PremiumConfig struct {
	BeneficialGuildID common.ID    `toml:"beneficial_guild_id" `
	BeneficialRoleID  common.ID    `toml:"beneficial_role_id"`
	Plans             []model.Plan `toml:"plans"`
}

// validatePlans makes sure plans that share a name, like a subscription and its lifetime version,
// have the same features, because the app shows the features of the first one. Lifetime plans need
// a name, the app only offers to activate the ones it knows.
func (c PremiumConfig) validatePlans() error {
	for i, a := range c.Plans {
		if a.Consumable && a.Name == "" {
			return fmt.Errorf("premium plan %s is consumable and needs a name", a.ID)
		}
		if a.PaddleYearlyPriceID != "" && !a.Renews() {
			return fmt.Errorf("premium plan %s has a paddle_yearly_price_id but doesn't renew", a.ID)
		}
		if a.PaddleYearlyPriceID != "" && a.PaddleYearlyPriceID == a.PaddlePriceID {
			return fmt.Errorf("premium plan %s has the same monthly and yearly paddle price", a.ID)
		}
		for _, b := range c.Plans[:i] {
			if a.Name != "" && a.Name == b.Name && a.Features != b.Features {
				return fmt.Errorf("premium plans %s and %s are both named %q but have different features", b.ID, a.ID, a.Name)
			}
			if b.SoldAt(a.PaddlePriceID) || b.SoldAt(a.PaddleYearlyPriceID) {
				return fmt.Errorf("premium plans %s and %s share a paddle price", b.ID, a.ID)
			}
		}
	}
	return nil
}

// PaddleConfig sets up selling plans on the website through Paddle. An empty api_key turns it off,
// and plans are then only sold in Discord's store.
type PaddleConfig struct {
	// Environment is "sandbox" for testing with Paddle's test cards, or "production".
	Environment string `toml:"environment"`
	APIKey      string `toml:"api_key"`
	// ClientToken is the client-side token Paddle.js runs with in the app. It's public.
	ClientToken string `toml:"client_token"`
	// WebhookSecret is the secret key of the notification destination, used to verify that
	// webhooks come from Paddle.
	WebhookSecret string `toml:"webhook_secret"`
}

func (c PaddleConfig) Enabled() bool {
	return c.APIKey != ""
}

func (c PaddleConfig) validate() error {
	if !c.Enabled() {
		return nil
	}
	if c.Environment != "sandbox" && c.Environment != "production" {
		return fmt.Errorf("paddle.environment must be sandbox or production, got %q", c.Environment)
	}
	if c.ClientToken == "" || c.WebhookSecret == "" {
		return fmt.Errorf("paddle.client_token and paddle.webhook_secret are required with paddle.api_key")
	}
	return nil
}

type PhishingConfig struct {
	// DomainListURL serves a JSON array of phishing domains that embed links can't lead to. Empty
	// turns the check off.
	DomainListURL string `toml:"domain_list_url"`
	// ShortenerDomains are link shorteners new embed links can't use, as they hide where a link
	// goes from the phishing check.
	ShortenerDomains []string `toml:"shortener_domains"`
}

type LinksConfig struct {
	Discord string `toml:"discord"`
	Source  string `toml:"source"`
}

type LoggingConfig struct {
	Filename   string `toml:"filename"`
	MaxSize    int    `toml:"max_size"`
	MaxAge     int    `toml:"max_age"`
	MaxBackups int    `toml:"max_backups"`
	Debug      bool   `toml:"debug"`
}

type DatabaseConfig struct {
	Postgres PostgresConfig `toml:"postgres"`
	S3       S3Config       `toml:"s3"`
}

type PostgresConfig struct {
	Host     string `toml:"host" validate:"required"`
	Port     int    `toml:"port" validate:"required"`
	DBName   string `toml:"db_name" validate:"required"`
	User     string `toml:"user" validate:"required"`
	Password string `toml:"password"`
}

type S3Config struct {
	Endpoint        string `toml:"endpoint" validate:"required"`
	AccessKeyID     string `toml:"access_key_id" validate:"required"`
	SecretAccessKey string `toml:"secret_access_key" validate:"required"`
	Secure          bool   `toml:"secure"`
	SSECKey         string `toml:"ssec_key"`
}

type OpenAIConfig struct {
	APIKey string `toml:"api_key"`
}

// AssistantConfig configures the AI assistant that builds messages in the editor. It uses the
// OpenAI API key.
type AssistantConfig struct {
	Model           string `toml:"model"`
	ReasoningEffort string `toml:"reasoning_effort"`
	// MaxOutputTokens caps each model call, reasoning included, so a prompt's cost is bounded.
	MaxOutputTokens int `toml:"max_output_tokens"`
	// MaxRepairs is how often the assistant may fix problems with the message it produced
	// without them counting as new prompts.
	MaxRepairs int `toml:"max_repairs"`
}

type FormsConfig struct {
	// ProxyURL is an egress proxy, like Smokescreen, that the answers of forms are sent to URLs
	// through. The proxy then checks where the URLs point instead of this server. Unset sends them
	// directly.
	ProxyURL string `toml:"proxy_url" validate:"omitempty,url"`
}
