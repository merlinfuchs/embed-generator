package api

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	embedgapp "github.com/merlinfuchs/embed-generator/embedg-app"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/assistant"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/audit_log"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/auth"
	bot_profile_handler "github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/bot_profile"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/custom_bots"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/embed_links"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/forms"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/guild_webhooks"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/guilds"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/health"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/images"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/interaction"
	paddle_handler "github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/paddle"
	premium_handler "github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/premium"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/saved_messages"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/scheduled_messages"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/send_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/shared_messages"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/sticky_messages"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/users"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers/variables"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	embedgsite "github.com/merlinfuchs/embed-generator/embedg-site"
)

func registerRoutes(app *fiber.App, env *Env, config APIConfig) {
	healthHandler := health.New(env.ShardManager)
	healthGroup := app.Group("/api/health")
	healthGroup.Get("/", healthHandler.HandleHealth)
	healthGroup.Get("/shards", healthHandler.HandleShardHealth)

	authHandler := auth.New(auth.AuthHandlerConfig{
		AppPublicURL:    config.AppPublicURL,
		InsecureCookies: config.InsecureCookies,
		SupportGuildID:  config.SupportGuildID,
	}, env.UserStore, env.SessionManager, env.Rest)
	app.Get("/api/auth/login", authHandler.HandleAuthRedirect)
	app.Get("/api/auth/callback", authHandler.HandleAuthCallback)
	app.Get("/api/auth/logout", authHandler.HandleAuthLogout)

	sessionMiddleware := session.NewSessionMiddleware(env.SessionManager)

	usersHandler := users.New(env.UserStore, env.PremiumManager)
	usersGroup := app.Group("/api/users", sessionMiddleware.SessionRequired())
	usersGroup.Get("/:userID", usersHandler.HandleGetUser)

	savedMessagesHandler := saved_messages.New(env.SavedMessageStore, env.AccessManager, env.PremiumManager, env.AuditLogger)
	savedMessagesGroup := app.Group("/api/saved-messages", sessionMiddleware.SessionRequired())
	savedMessagesGroup.Get("/", savedMessagesHandler.HandleListSavedMessages)
	savedMessagesGroup.Post("/", handlers.WithRequestBodyValidated(savedMessagesHandler.HandleCreateSavedMessage))
	savedMessagesGroup.Patch("/", handlers.WithRequestBodyValidated(savedMessagesHandler.HandleImportSavedMessages))
	savedMessagesGroup.Put("/:messageID", handlers.WithRequestBodyValidated(savedMessagesHandler.HandleUpdateSavedMessage))
	savedMessagesGroup.Delete("/:messageID", savedMessagesHandler.HandleDeleteSavedMessage)
	savedMessagesGroup.Get("/:messageID/versions", savedMessagesHandler.HandleListSavedMessageVersions)
	savedMessagesGroup.Get("/:messageID/versions/:versionID", savedMessagesHandler.HandleGetSavedMessageVersion)

	sharedMessageHandler := shared_messages.New(shared_messages.SharedMessageHandlerConfig{
		AppPublicURL: config.AppPublicURL,
	}, env.SharedMessageStore)
	sharedMessagesGroup := app.Group("/api/shared-messages")
	sharedMessagesGroup.Post("/", handlers.WithRequestBodyValidated(sharedMessageHandler.HandleCreateSharedMessage))
	sharedMessagesGroup.Get("/:messageID", sharedMessageHandler.HandleGetSharedMessage)

	assistantHandler := assistant.New(
		env.AccessManager,
		env.PremiumManager,
		env.AssistantPromptStore,
		env.SavedMessageStore,
		env.GuildState,
		env.Assistant,
	)
	assistantGroup := app.Group("/api/assistant", sessionMiddleware.SessionRequired())
	assistantGroup.Get("/usage", assistantHandler.HandleGetUsage)
	assistantGroup.Post("/chat", handlers.WithRequestBodyValidated(assistantHandler.HandleChat))

	guildsHanlder := guilds.New(env.CustomBotStore, env.GuildStore, env.GuildState, env.AccessManager, env.PremiumManager, env.AuditLogger, env.Rest)
	guildsGroup := app.Group("/api/guilds", sessionMiddleware.SessionRequired())
	guildsGroup.Get("/", guildsHanlder.HandleListGuilds)
	guildsGroup.Get("/:guildID", guildsHanlder.HandleGetGuild)
	guildsGroup.Get("/:guildID/channels", guildsHanlder.HandleListGuildChannels)
	guildsGroup.Get("/:guildID/roles", guildsHanlder.HandleListGuildRoles)
	guildsGroup.Get("/:guildID/emojis", guildsHanlder.HandleListGuildEmojis)
	guildsGroup.Get("/:guildID/stickers", guildsHanlder.HandleListGuildStickers)
	guildsGroup.Get("/:guildID/branding", guildsHanlder.HandleGetGuildBranding)
	guildsGroup.Get("/:guildID/access", guildsHanlder.HandleGetAccessPolicy)
	guildsGroup.Put("/:guildID/access", handlers.WithRequestBodyValidated(guildsHanlder.HandleUpdateAccessPolicy))

	guildWebhooksHandler := guild_webhooks.New(env.AccessManager, env.GuildWebhookStore, env.UserStore, env.Rest)
	guildsGroup.Get("/:guildID/webhooks", guildWebhooksHandler.HandleListGuildWebhooks)

	auditLogHandler := audit_log.New(env.AccessManager, env.PremiumManager, env.AuditLogStore, env.UserStore, env.AppContext)
	guildsGroup.Get("/:guildID/audit-log", auditLogHandler.HandleListAuditLog)
	// Names of users who never logged in aren't stored, each one is a request to Discord. The
	// limit is per instance, which is enough to keep one user from making a lot of them.
	guildsGroup.Get("/:guildID/users/:userID", limiter.New(limiter.Config{
		Max:        10,
		Expiration: time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.Locals("session").(*session.Session).UserID.String()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return handlers.TooManyRequests("rate_limited", "You can look up 10 users a minute. Wait a bit and try again.")
		},
	}), guildsHanlder.HandleGetGuildUser)

	variablesHandler := variables.New(env.AccessManager, env.GuildState)
	app.Get("/api/variables", variablesHandler.HandleGetVariables)
	app.Post("/api/variables/preview", sessionMiddleware.SessionOptional(), handlers.WithRequestBodyValidated(variablesHandler.HandlePreviewVariables))
	app.Post("/api/variables/convert", handlers.WithRequestBodyValidated(variablesHandler.HandleConvertVariables))

	sendMessageHandler := send_message.New(
		env.Rest,
		env.GuildState,
		env.KVEntryStore,
		env.WebhookManager,
		env.AccessManager,
		env.ActionParser,
		env.PremiumManager,
		env.AuditLogger,
	)
	app.Post("/api/send-message/channel", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(sendMessageHandler.HandleSendMessageToChannel))
	app.Post("/api/send-message/webhook", handlers.WithRequestBodyValidated(sendMessageHandler.HandleSendMessageToWebhook))
	app.Post("/api/restore-message/channel", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(sendMessageHandler.HandleRestoreMessageFromChannel))
	app.Post("/api/restore-message/webhook", handlers.WithRequestBodyValidated(sendMessageHandler.HandleRestoreMessageFromWebhook))

	premiumHandler := premium_handler.New(env.EntitlementStore, env.Rest, env.AccessManager, env.PremiumManager, env.AppContext, env.BillingManager, premium_handler.CheckoutConfig{
		PaddleEnvironment: config.PaddleEnvironment,
		PaddleClientToken: config.PaddleClientToken,
	})
	app.Get("/api/premium/features", sessionMiddleware.SessionRequired(), premiumHandler.HandleGetFeatures)
	app.Get("/api/premium/plans", premiumHandler.HandleListPlans)
	app.Get("/api/premium/entitlements", sessionMiddleware.SessionRequired(), premiumHandler.HandleListEntitlements)
	app.Post("/api/premium/entitlements/:entitlementID/consume", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(premiumHandler.HandleConsumeEntitlement))
	app.Get("/api/premium/checkout", premiumHandler.HandleGetCheckoutConfig)
	app.Get("/api/premium/subscriptions", sessionMiddleware.SessionRequired(), premiumHandler.HandleListSubscriptions)

	// Buying and changing plans on the website only exists while Paddle is on.
	if env.BillingManager != nil {
		app.Post("/api/premium/checkout", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(premiumHandler.HandleCreateCheckout))
		app.Post("/api/premium/subscriptions/:subscriptionID/change-plan/preview", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(premiumHandler.HandlePreviewPlanChange))
		app.Post("/api/premium/subscriptions/:subscriptionID/change-plan", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(premiumHandler.HandleChangePlan))
		app.Post("/api/premium/subscriptions/:subscriptionID/cancel", sessionMiddleware.SessionRequired(), premiumHandler.HandleCancelSubscription)
		app.Post("/api/premium/subscriptions/:subscriptionID/resume", sessionMiddleware.SessionRequired(), premiumHandler.HandleResumeSubscription)
		app.Post("/api/premium/subscriptions/:subscriptionID/payment-method", sessionMiddleware.SessionRequired(), premiumHandler.HandleUpdatePaymentMethod)

		paddleHandler := paddle_handler.New(config.PaddleWebhookSecret, env.BillingManager)
		app.Post("/api/paddle/webhook", paddleHandler.HandleWebhook)
	}

	customBotHandler := custom_bots.New(
		custom_bots.CustomBotsHandlerConfig{
			APIPublicURL: config.APIPublicURL,
		},
		env.CustomBotManager,
		env.CustomCommandStore,
		env.GuildState,
		env.AccessManager,
		env.PremiumManager,
		env.ActionParser,
		env.ActionHandler,
		env.AuditLogger,
	)
	app.Post("/api/custom-bot", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(customBotHandler.HandleConfigureCustomBot))
	app.Put("/api/custom-bot/presence", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(customBotHandler.HandleUpdateCustomBotPresence))
	app.Get("/api/custom-bot", sessionMiddleware.SessionRequired(), customBotHandler.HandleGetCustomBot)
	app.Delete("/api/custom-bot", sessionMiddleware.SessionRequired(), customBotHandler.HandleDisableCustomBot)
	app.Get("/api/custom-bot/commands", sessionMiddleware.SessionRequired(), customBotHandler.HandleListCustomCommands)
	app.Get("/api/custom-bot/commands/:commandID", sessionMiddleware.SessionRequired(), customBotHandler.HandleGetCustomCommand)
	app.Post("/api/custom-bot/commands", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(customBotHandler.HandleCreateCustomCommand))
	app.Put("/api/custom-bot/commands/:commandID", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(customBotHandler.HandleUpdateCustomCommand))
	app.Delete("/api/custom-bot/commands/:commandID", sessionMiddleware.SessionRequired(), customBotHandler.HandleDeleteCustomCommand)
	app.Post("/api/custom-bot/commands/deploy", sessionMiddleware.SessionRequired(), customBotHandler.HandleDeployCustomCommands)
	app.Post("/api/gateway/:customBotID", customBotHandler.HandleCustomBotInteraction)

	botProfileHandler := bot_profile_handler.New(env.BotProfileManager, env.AccessManager, env.PremiumManager, env.AppContext, env.AuditLogger)
	// Discord doesn't say how often the profile can change, and every change is an image upload.
	// The limit is per instance, like the user lookups above.
	botProfileLimiter := limiter.New(limiter.Config{
		Max:        2,
		Expiration: time.Minute,
		// Per user too, so someone without access to the server can't use up its limit.
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.Locals("session").(*session.Session).UserID.String() + ":" + c.Query("guild_id")
		},
		LimitReached: func(c *fiber.Ctx) error {
			return handlers.TooManyRequests("rate_limited", "You can change the bot's profile twice a minute. Try again in a minute.")
		},
	})
	app.Get("/api/bot-profile", sessionMiddleware.SessionRequired(), botProfileHandler.HandleGetBotProfile)
	app.Put("/api/bot-profile", sessionMiddleware.SessionRequired(), botProfileLimiter, handlers.WithRequestBodyValidated(botProfileHandler.HandleUpdateBotProfile))
	app.Delete("/api/bot-profile", sessionMiddleware.SessionRequired(), botProfileLimiter, botProfileHandler.HandleResetBotProfile)

	formsHandler := forms.New(env.FormStore, env.AccessManager, env.PremiumManager, env.ActionParser, env.AuditLogger)
	app.Get("/api/forms", sessionMiddleware.SessionRequired(), formsHandler.HandleListForms)
	app.Get("/api/forms/:formID", sessionMiddleware.SessionRequired(), formsHandler.HandleGetForm)
	app.Post("/api/forms", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(formsHandler.HandleCreateForm))
	app.Put("/api/forms/:formID", sessionMiddleware.SessionRequired(), handlers.WithRequestBodyValidated(formsHandler.HandleUpdateForm))
	app.Delete("/api/forms/:formID", sessionMiddleware.SessionRequired(), formsHandler.HandleDeleteForm)

	interactionHandler := interaction.New(interaction.InteractionHandlerConfig{
		DiscordPublicKey: config.DiscordPublicKey,
	}, env.EventDispatcher, env.Rest)
	app.Post("/api/gateway", interactionHandler.HandleBotInteraction)

	imagesHandler := images.New(images.ImagesHandlerConfig{
		AppPublicURL: config.AppPublicURL,
		CDNPublicURL: config.CDNPublicURL,
	}, env.ImageStore, env.FileStore, env.AccessManager, env.PremiumManager)
	app.Post("/api/images", sessionMiddleware.SessionRequired(), imagesHandler.HandleUploadImage)
	app.Get("/api/images/:imageID", sessionMiddleware.SessionRequired(), imagesHandler.HandleGetImage)
	app.Get("/cdn/images/:imageKey", imagesHandler.HandleDownloadImage)

	scheduledMessagesHandler := scheduled_messages.New(
		env.ScheduledMessageStore,
		env.AccessManager,
		env.PremiumManager,
		env.WebhookManager,
		env.ScheduledMessageManager,
		env.AuditLogger,
	)
	scheduledMessagesGroup := app.Group("/api/scheduled-messages", sessionMiddleware.SessionRequired())
	scheduledMessagesGroup.Get("/", scheduledMessagesHandler.HandleListScheduledMessages)
	scheduledMessagesGroup.Post("/", handlers.WithRequestBodyValidated(scheduledMessagesHandler.HandleCreateScheduledMessage))
	scheduledMessagesGroup.Post("/preview", handlers.WithRequestBodyValidated(scheduledMessagesHandler.HandlePreviewScheduledMessage))
	scheduledMessagesGroup.Post("/test", handlers.WithRequestBodyValidated(scheduledMessagesHandler.HandleTestScheduledMessage))
	// Before /:messageID, which would take "runs" as an ID.
	scheduledMessagesGroup.Get("/runs", scheduledMessagesHandler.HandleListScheduledMessageRuns)
	scheduledMessagesGroup.Get("/:messageID", scheduledMessagesHandler.HandleGetScheduledMessage)
	scheduledMessagesGroup.Put("/:messageID", handlers.WithRequestBodyValidated(scheduledMessagesHandler.HandleUpdateScheduledMessage))
	scheduledMessagesGroup.Delete("/:messageID", scheduledMessagesHandler.HandleDeleteScheduledMessage)

	stickyMessagesHandler := sticky_messages.New(
		env.StickyMessageStore,
		env.AccessManager,
		env.PremiumManager,
		env.StickyMessageManager,
		env.AuditLogger,
	)
	stickyMessagesGroup := app.Group("/api/sticky-messages", sessionMiddleware.SessionRequired())
	stickyMessagesGroup.Get("/", stickyMessagesHandler.HandleListStickyMessages)
	stickyMessagesGroup.Post("/", handlers.WithRequestBodyValidated(stickyMessagesHandler.HandleCreateStickyMessage))
	stickyMessagesGroup.Put("/:stickyID", handlers.WithRequestBodyValidated(stickyMessagesHandler.HandleUpdateStickyMessage))
	stickyMessagesGroup.Delete("/:stickyID", stickyMessagesHandler.HandleDeleteStickyMessage)

	embedLinksHandler := embed_links.New(embed_links.EmbedLinksHandlerConfig{
		APIPublicURL: config.APIPublicURL,
		AppPublicURL: config.AppPublicURL,
	}, env.EmbedLinkStore, env.PremiumManager, env.PhishingChecker)
	app.Post("/api/embed-links", sessionMiddleware.SessionOptional(), handlers.WithRequestBodyValidated(embedLinksHandler.HandleCreateEmbedLink))
	app.Get("/api/embed-links/:linkID/oembed", embedLinksHandler.HandleRenderEmbedLinkJSON)
	app.Get("/e/:linkID", embedLinksHandler.HandleRenderEmbedLinkHTML)

	app.Get("/invite", func(c *fiber.Ctx) error {
		return c.Redirect(env.AppContext.AppInviteURL(), 302)
	})

	app.Get("/discord", func(c *fiber.Ctx) error {
		return c.Redirect(config.DiscordLink, 302)
	})

	app.Get("/source", func(c *fiber.Ctx) error {
		return c.Redirect(config.SourceLink, 302)
	})

	// /premium is the link to share, and leads to the plans on the site. Discord's store has its own.
	app.Get("/premium", func(c *fiber.Ctx) error {
		return c.Redirect("/pricing", 302)
	})
	app.Get("/premium/discord", func(c *fiber.Ctx) error {
		return c.Redirect(fmt.Sprintf("https://discord.com/application-directory/%s/premium", env.AppContext.ApplicationID()), 302)
	})
	app.Get("/premium/embed-links", func(c *fiber.Ctx) error {
		plan := env.PremiumManager.GetPlanByID(model.EmbedLinkAttributionPlanID)
		if plan == nil || plan.SKUID == "" {
			return c.Redirect("/premium/discord", 302)
		}
		return c.Redirect(fmt.Sprintf("https://discord.com/application-directory/%s/store/%s", env.AppContext.ApplicationID(), plan.SKUID), 302)
	})

	// Serve static files. Hashed assets are cached long term; index.html points
	// at those hashed names so it has to be revalidated on every load, or a
	// deploy leaves browsers asking for assets that no longer exist.
	registerFrontendRoutes(app, "/app/", embedgapp.DistFS, true)
	app.Use("/", sitePages(embedgsite.DistFS))
	registerFrontendRoutes(app, "/", embedgsite.DistFS, false)
}

const (
	// Asset file names carry a content hash. fiber's filesystem.Config.MaxAge
	// can't be used for these: it emits max-age but never immutable.
	assetCacheControl = "public, max-age=2592000, immutable"
	// index.html, which must always reflect the deployed asset hashes.
	noCacheControl = "no-cache"
	// Unhashed files that aren't index.html: logos, fonts, docs images. embed.FS
	// reports no ModTime and fiber sets no ETag, so revalidating one costs a full
	// body. A short TTL is cheaper than no-cache and bounds how long a replaced
	// file stays stale.
	staticCacheControl = "public, max-age=3600"
)

// registerFrontendRoutes serves one embedded dist directory. Assets get their
// own mount so that a miss 404s instead of falling through to NotFoundFile,
// which would answer a request for a chunk from an older deploy with index.html
// at 200 and leave the page blank.
//
// An SPA answers every other path with index.html and routes on the client. The
// site is prerendered, so a miss is a real 404 and gets the site's 404 page.
// Answering it with the homepage at 200 makes search engines see every made-up
// URL as a duplicate of the homepage.
func registerFrontendRoutes(app *fiber.App, mount string, dist fs.FS, spa bool) {
	app.Use(path.Join(mount, "assets"), cacheControl(assetCacheControl), filesystem.New(filesystem.Config{
		Root:       http.FS(dist),
		PathPrefix: "/dist/assets",
	}), func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, noCacheControl)
		return c.SendStatus(fiber.StatusNotFound)
	})

	if spa {
		app.Use(mount, staticCacheHeaders, filesystem.New(filesystem.Config{
			Root:         http.FS(dist),
			NotFoundFile: "dist/index.html",
			PathPrefix:   "/dist",
		}))
		return
	}

	app.Use(mount, staticCacheHeaders, filesystem.New(filesystem.Config{
		Root:       http.FS(dist),
		PathPrefix: "/dist",
	}), func(c *fiber.Ctx) error {
		c.Status(fiber.StatusNotFound)
		return filesystem.SendFile(c, http.FS(dist), "dist/404.html")
	})
}

// sitePages serves the site's pages without a trailing slash. Docusaurus builds
// /docs/intro as dist/docs/intro.html, which the file server doesn't look for on
// its own, and the slash form is redirected so each page has one URL.
func sitePages(dist fs.FS) fiber.Handler {
	return func(c *fiber.Ctx) error {
		p := c.Path()
		page := strings.TrimSuffix(p, "/")
		if page == "" || path.Ext(page) != "" {
			return c.Next()
		}
		if _, err := fs.Stat(dist, path.Join("dist", page)+".html"); err != nil {
			return c.Next()
		}

		if page != p {
			if query := c.Request().URI().QueryString(); len(query) != 0 {
				page += "?" + string(query)
			}
			return c.Redirect(page, fiber.StatusMovedPermanently)
		}
		c.Path(page + ".html")
		return c.Next()
	}
}

func cacheControl(value string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, value)
		return c.Next()
	}
}

// staticCacheHeaders revalidates HTML on every load and gives the remaining
// unhashed files a short TTL. Set after the fact because which one applies
// depends on what the file server resolved the request to.
func staticCacheHeaders(c *fiber.Ctx) error {
	if err := c.Next(); err != nil {
		return err
	}
	if c.Response().StatusCode() >= fiber.StatusBadRequest {
		return nil
	}

	if bytes.Contains(c.Response().Header.ContentType(), []byte(fiber.MIMETextHTML)) {
		c.Set(fiber.HeaderCacheControl, noCacheControl)
	} else {
		c.Set(fiber.HeaderCacheControl, staticCacheControl)
	}
	return nil
}
