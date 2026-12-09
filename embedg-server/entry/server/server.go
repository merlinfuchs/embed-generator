package server

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/forward"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/handler"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/api"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/assistant"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/command"
	"github.com/merlinfuchs/embed-generator/embedg-server/config"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/filecache"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/s3"
	"github.com/merlinfuchs/embed-generator/embedg-server/embedg"
	"github.com/merlinfuchs/embed-generator/embedg-server/embedg/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/billing"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/custom_bot"
	event_triggers "github.com/merlinfuchs/embed-generator/embedg-server/manager/event_trigger"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/guild"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/phishing"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/premium"
	scheduled_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/scheduled_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/shared_message"
	sticky_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/sticky_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/webhook"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
)

const (
	gatewayCloseTimeout = 10 * time.Second
	commandSyncTimeout  = 30 * time.Second
)

func Run(ctx context.Context, pg *postgres.Client, blob *s3.Client, cfg *config.RootConfig) error {
	if cfg.Discord.RestURL != "" {
		slog.Info("Using custom Discord REST URL", "url", cfg.Discord.RestURL)
		rest.ProxyURL = cfg.Discord.RestURL
	}

	discordCfg, err := resolveGatewayConfig(cfg.Discord)
	if err != nil {
		return err
	}
	shards := discordCfg.Shards()

	// Filled in by the sticky message manager, which is the only one that needs message events.
	stickyChannels := sticky_messages.NewChannelFilter()
	embedg, err := embedg.NewEmbedGenerator(embedg.EmbedGeneratorConfig{
		Token:               discordCfg.Token,
		Shards:              shards,
		IdentifyConcurrency: discordCfg.IdentifyConcurrency,
		ActivityName:        discordCfg.ActivityName,
		MessageFilter:       stickyChannels.Keep,
	})
	if err != nil {
		return fmt.Errorf("failed to create embedg: %w", err)
	}

	premiumManager := premium.NewPremiumManager(premium.Config{
		BeneficialGuildID: cfg.Premium.BeneficialGuildID,
		BeneficialRoleID:  cfg.Premium.BeneficialRoleID,
		Plans:             cfg.Premium.Plans,
	}, shards, embedg.Rest(), pg, embedg)
	embedg.Client().AddEventListeners(premiumManager)
	go premiumManager.Run(ctx)

	guildState := guildstate.New(embedg.Rest())
	embedg.Client().AddEventListeners(guildState)

	sessionManager := session.New(session.SessionManagerConfig{
		InsecureCookies: cfg.API.InsecureCookies,
		APIPublicURL:    cfg.API.PublicURL,
		ClientID:        cfg.Discord.ClientID,
		ClientSecret:    cfg.Discord.ClientSecret,
	}, pg)
	go sessionManager.Run(ctx)

	accessManager := access.New(guildState, pg, pg, embedg.Rest(), embedg, sessionManager)

	var fileStore store.FileStore = blob
	if cfg.CDN.CacheDir != "" {
		// Images still load from the object storage without the cache, so a cache directory that
		// can't be used doesn't stop the server.
		cache, err := filecache.New(blob, cfg.CDN.CacheDir, int64(cfg.CDN.CacheMaxSizeMB)*1_000_000)
		if err != nil {
			slog.Error("Failed to set up the image cache, serving images without it", slog.String("dir", cfg.CDN.CacheDir), slog.Any("error", err))
		} else {
			fileStore = cache
		}
	}

	auditLogger := audit.NewLogger(pg, shards, cfg.Premium.Plans)
	go auditLogger.Run(ctx)
	actionParser := parser.New(accessManager, pg, pg, guildState)
	forwarder, err := forward.New(pg, cfg.Forms.ProxyURL)
	if err != nil {
		return err
	}
	actionHandler := handler.New(
		pg,
		pg,
		pg,
		pg,
		pg,
		actionParser,
		premiumManager,
		guildState,
		forwarder,
	)
	// Runs once the event triggers listen for members, further down.
	customBotManager := custom_bot.NewCustomBotManager(pg, embedg.Rest(), shards)

	webhookTracker := webhook.NewWebhookTracker(embedg.Rest(), pg, shards)
	embedg.Client().AddEventListeners(webhookTracker)
	go webhookTracker.Run(ctx)

	webhookManager := webhook.NewWebhookManager(embedg.Rest(), guildState, customBotManager, webhookTracker)

	handler := NewEventHandler(EventHandlerConfig{
		DiscordLink: cfg.Links.Discord,
	}, embedg, embedg.Rest(), pg, actionHandler)
	embedg.Client().AddEventListeners(handler)
	go handler.Run(ctx)

	guildTracker := guild.NewGuildTracker(pg, shards)
	embedg.Client().AddEventListeners(guildTracker)
	go guildTracker.Run(ctx)

	commandHandler := command.NewCommandHandler(command.CommandHandlerConfig{
		DiscordLink:  cfg.Links.Discord,
		AppPublicURL: cfg.App.PublicURL,
	}, guildState, accessManager, embedg.Rest(), embedg, pg, actionParser, webhookManager, auditLogger, pg, pg, premiumManager, pg)
	embedg.Client().AddEventListeners(commandHandler)

	if shards.IsLeader() {
		// disgo waits out every 429 it gets, so a rate limit could otherwise hang this for hours.
		go func() {
			ctx, cancel := context.WithTimeout(ctx, commandSyncTimeout)
			defer cancel()

			if err := commandHandler.SyncCommands(ctx); err != nil {
				slog.Error("Failed to sync commands", slog.Any("error", err))
			}
		}()
	}

	scheduledMessageManager := scheduled_messages.NewScheduledMessageManager(
		pg,
		pg,
		pg,
		actionParser,
		webhookManager,
		guildState,
		embedg.Rest(),
		premiumManager,
		shards,
		auditLogger,
	)
	embedg.Client().AddEventListeners(scheduledMessageManager)
	// Sends still running at shutdown get to finish and be recorded before the process exits,
	// or they'd go out again after the restart.
	schedulerCtx, stopScheduler := context.WithCancel(ctx)
	schedulerDone := make(chan struct{})
	go func() {
		scheduledMessageManager.Run(schedulerCtx)
		close(schedulerDone)
	}()
	defer func() {
		stopScheduler()
		<-schedulerDone
	}()

	stickyMessageManager := sticky_messages.NewStickyMessageManager(
		pg,
		scheduledMessageManager,
		webhookManager,
		actionParser,
		premiumManager,
		shards,
		stickyChannels,
	)
	embedg.Client().AddEventListeners(stickyMessageManager)
	// Like scheduled messages, a post that is going out at shutdown still gets recorded.
	stickyCtx, stopStickies := context.WithCancel(ctx)
	stickiesDone := make(chan struct{})
	go func() {
		stickyMessageManager.Run(stickyCtx)
		close(stickiesDone)
	}()
	defer func() {
		stopStickies()
		<-stickiesDone
	}()

	eventTriggerManager := event_triggers.NewEventTriggerManager(pg, scheduledMessageManager, premiumManager)
	// Like sticky messages, a message that is going out at shutdown still gets recorded.
	triggersCtx, stopTriggers := context.WithCancel(ctx)
	triggersDone := make(chan struct{})
	go func() {
		eventTriggerManager.Run(triggersCtx)
		close(triggersDone)
	}()
	defer func() {
		stopTriggers()
		<-triggersDone
	}()

	// The custom bots of servers with event triggers receive their members joining and leaving.
	customBotManager.ListenForMembers(pg, eventTriggerManager)
	go customBotManager.Run(ctx)

	sharedMessageCleaner := shared_message.NewCleaner(pg, shards)
	go sharedMessageCleaner.Run(ctx)

	phishingChecker := phishing.New(phishing.Config{
		DomainListURL:    cfg.Phishing.DomainListURL,
		ShortenerDomains: cfg.Phishing.ShortenerDomains,
	})
	go phishingChecker.Run(ctx)

	if cfg.API.PprofAddr != "" {
		go servePprof(ctx, cfg.API.PprofAddr)
	}

	slog.Info("Starting Embed Generator")

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), gatewayCloseTimeout)
		defer cancel()
		embedg.Close(closeCtx)
	}()

	// Opening blocks until every shard has identified, which takes minutes at a few hundred
	// shards, so the API serves while that happens. /api/health/shards reports the progress.
	gatewayErr := make(chan error, 1)
	go func() {
		if err := embedg.Open(ctx); err != nil {
			gatewayErr <- err
			cancel()
		}
	}()

	// The assistant stays off without an API key, as it's optional for self hosters.
	var aiAssistant *assistant.Assistant
	if cfg.OpenAI.APIKey != "" {
		// One retry, as the handler bounds the whole prompt anyway.
		client := openai.NewClient(option.WithAPIKey(cfg.OpenAI.APIKey), option.WithMaxRetries(1))
		aiAssistant = assistant.New(&client, assistant.Config{
			Model:           cfg.Assistant.Model,
			ReasoningEffort: cfg.Assistant.ReasoningEffort,
			MaxOutputTokens: cfg.Assistant.MaxOutputTokens,
			MaxRepairs:      cfg.Assistant.MaxRepairs,
		})
	}

	var billingManager *billing.BillingManager
	if cfg.Paddle.Enabled() {
		client := paddle.NewClient(cfg.Paddle.Environment, cfg.Paddle.APIKey)
		billingManager = billing.NewBillingManager(client, pg, premiumManager, shards)
		go billingManager.Run(ctx)
	}

	api.Serve(ctx, &api.Env{
		UserStore:               pg,
		SharedMessageStore:      pg,
		SavedMessageStore:       pg,
		MessageActionSetStore:   pg,
		ScheduledMessageStore:   pg,
		ScheduledMessageManager: scheduledMessageManager,
		StickyMessageStore:      pg,
		StickyMessageManager:    stickyMessageManager,
		EventTriggerStore:       pg,
		EventTriggerManager:     eventTriggerManager,
		CustomBotStore:          pg,
		GuildStore:              pg,
		GuildState:              guildState,
		CustomCommandStore:      pg,
		FormStore:               pg,
		ImageStore:              pg,
		EmbedLinkStore:          pg,
		SessionManager:          sessionManager,
		CustomBotManager:        customBotManager,
		KVEntryStore:            pg,
		EntitlementStore:        pg,
		PremiumManager:          premiumManager,
		BillingManager:          billingManager,
		PhishingChecker:         phishingChecker,
		WebhookManager:          webhookManager,
		AccessManager:           accessManager,
		ActionParser:            actionParser,
		ActionHandler:           actionHandler,
		Rest:                    embedg.Rest(),
		ShardManager:            embedg.ShardManager(),
		Assistant:               aiAssistant,
		AssistantPromptStore:    pg,
		FileStore:               fileStore,
		AppContext:              embedg,
		EventDispatcher:         embedg,
		AuditLogger:             auditLogger,
		AuditLogStore:           pg,
		GuildWebhookStore:       pg,
	}, api.APIConfig{
		Host:             cfg.API.Host,
		Port:             cfg.API.Port,
		AppPublicURL:     cfg.App.PublicURL,
		APIPublicURL:     cfg.API.PublicURL,
		CDNPublicURL:     cfg.CDN.PublicURL,
		DiscordLink:      cfg.Links.Discord,
		SourceLink:       cfg.Links.Source,
		DiscordPublicKey: cfg.Discord.PublicKey,
		SupportGuildID:   cfg.Discord.SupportGuildID,
		InsecureCookies:  cfg.API.InsecureCookies,

		PaddleWebhookSecret: cfg.Paddle.WebhookSecret,
		PaddleEnvironment:   cfg.Paddle.Environment,
		PaddleClientToken:   cfg.Paddle.ClientToken,
	})

	select {
	case err := <-gatewayErr:
		return fmt.Errorf("failed to open the Discord gateway: %w", err)
	default:
		return nil
	}
}

// resolveGatewayConfig fills in the shard count and identify concurrency from Discord's own
// recommendation when they aren't pinned, so a self hoster configures neither and a growing bot
// doesn't outgrow a number someone wrote down once.
func resolveGatewayConfig(cfg config.DiscordConfig) (config.DiscordConfig, error) {
	if cfg.ShardCount != 0 && cfg.IdentifyConcurrency != 0 {
		return cfg, nil
	}

	gatewayBot, err := embedg.GatewayBot(cfg.Token)
	if err != nil {
		return cfg, err
	}

	if cfg.ShardCount == 0 {
		cfg.ShardCount = gatewayBot.Shards
	}
	if cfg.IdentifyConcurrency == 0 {
		cfg.IdentifyConcurrency = gatewayBot.SessionStartLimit.MaxConcurrency
	}

	slog.Info(
		"Using Discord's gateway recommendation",
		slog.Int("shard_count", cfg.ShardCount),
		slog.Int("identify_concurrency", cfg.IdentifyConcurrency),
		slog.Int("sessions_remaining", gatewayBot.SessionStartLimit.Remaining),
	)

	return cfg, nil
}
