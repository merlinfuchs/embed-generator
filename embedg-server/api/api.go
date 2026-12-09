package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"os"

	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/disgo/sharding"
	"github.com/gofiber/fiber/v2"
	recovermw "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/handler"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/assistant"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/billing"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/custom_bot"
	event_triggers "github.com/merlinfuchs/embed-generator/embedg-server/manager/event_trigger"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/phishing"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/premium"
	scheduled_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/scheduled_message"
	sticky_messages "github.com/merlinfuchs/embed-generator/embedg-server/manager/sticky_message"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/webhook"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type APIConfig struct {
	Host string
	Port int

	AppPublicURL string
	APIPublicURL string
	CDNPublicURL string

	DiscordLink string
	SourceLink  string

	DiscordPublicKey string
	SupportGuildID   common.ID
	InsecureCookies  bool

	// PaddleWebhookSecret verifies Paddle's webhooks. They're only accepted with BillingManager set.
	PaddleWebhookSecret string
	PaddleEnvironment   string
	PaddleClientToken   string
}

func Serve(ctx context.Context, env *Env, config APIConfig) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) (handlerErr error) {
			// Fiber calls this outside the recover middleware below, so a panic in here takes
			// the process down. err.Error() is the risk: disgo's rest.Error renders Discord's
			// error tree and has panicked on shapes it didn't expect.
			defer func() {
				if r := recover(); r != nil {
					slog.Error(
						"Panic while rendering rest endpoint error",
						slog.String("method", c.Method()),
						slog.String("path", c.Path()),
						slog.Any("panic", r),
					)
					handlerErr = c.Status(fiber.StatusInternalServerError).JSON(wire.Error{
						Status:  fiber.StatusInternalServerError,
						Code:    "internal_server_error",
						Message: "Internal server error",
					})
				}
			}()

			var e *wire.Error
			var userErr *common.UserError
			var fiberErr *fiber.Error
			if errors.As(err, &e) {
				return c.Status(e.Status).JSON(e)
			} else if errors.As(err, &userErr) {
				return c.Status(fiber.StatusBadRequest).JSON(wire.Error{
					Status:  fiber.StatusBadRequest,
					Code:    "bad_request",
					Message: userErr.Message,
				})
			} else if errors.As(err, &fiberErr) {
				return c.Status(fiberErr.Code).JSON(wire.Error{
					Status:  fiberErr.Code,
					Code:    "http_error",
					Message: fiberErr.Message,
				})
			} else if msg, ok := common.DiscordRejectionMessage(err); ok {
				// Discord rejected what the user asked for (message too large, unknown channel,
				// missing permissions), so its error is the useful answer. Always a 400: passing on
				// Discord's 401 would read as our own session expiring.
				slog.Warn(
					"Discord rejected request from rest endpoint",
					slog.String("method", c.Method()),
					slog.String("path", c.Path()),
					slog.Any("error", err),
				)
				return c.Status(fiber.StatusBadRequest).JSON(wire.Error{
					Status:  fiber.StatusBadRequest,
					Code:    "discord_error",
					Message: msg,
				})
			} else if errors.Is(err, session.ErrSessionInvalid) {
				// Discord no longer accepts the user's token and the session is gone, so this is a
				// re-login, not a server error.
				return c.Status(fiber.StatusUnauthorized).JSON(wire.Error{
					Status:  fiber.StatusUnauthorized,
					Code:    "invalid_session",
					Message: "Your Discord login is no longer valid, try logging in again.",
				})
			} else {
				// Network errors carry the request URL, which holds the webhook token on sends.
				var urlErr *url.Error
				if errors.As(err, &urlErr) {
					if u, parseErr := url.Parse(urlErr.URL); parseErr == nil {
						urlErr.URL = u.Host
					}
				}
				slog.Error(
					"Unhandled error in rest endpoint",
					slog.String("method", c.Method()),
					slog.String("path", c.Path()),
					slog.Any("error", err),
				)
				// The error is logged above; the text of a pgx, Discord or oauth2 failure says
				// more about our internals than the client has any use for.
				return c.Status(fiber.StatusInternalServerError).JSON(wire.Error{
					Status:  fiber.StatusInternalServerError,
					Code:    "internal_server_error",
					Message: "Internal server error",
				})
			}
		},
		// Attachments arrive base64 encoded, which is a third larger, so the 24.5 MiB of files the
		// editor allows under Discord's 25 MiB per message need about 32.7 MiB plus the message.
		BodyLimit: 1024 * 1024 * 35,
	})

	// We don't want the whole app to crash but panics are still very bad
	app.Use(recovermw.New(recovermw.Config{
		EnableStackTrace: true,
	}))

	// Handlers pass this to pgx, minio and oauth2, which all derive cancelable contexts from
	// it. fasthttp's RequestCtx closes Done() without ever setting Err(), which panics the
	// watcher goroutine the context package spawns for a non-stdlib parent. That goroutine is
	// outside the recover above, so it takes the process down.
	//
	// Cancelling when the handler returns keeps derived contexts from piling up under the
	// server context. Nothing that outlives the request may take this context: both
	// interaction handlers answer after three seconds while their goroutine keeps working,
	// so threading this into one of those would cancel the work as the response goes out.
	app.Use(func(c *fiber.Ctx) error {
		reqCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		c.SetUserContext(reqCtx)
		return c.Next()
	})

	registerRoutes(app, env, config)

	slog.Info("Starting API server", slog.String("host", config.Host), slog.Int("port", config.Port))

	go func() {
		<-ctx.Done()
		app.Shutdown()
	}()

	err := app.Listen(fmt.Sprintf("%s:%d", config.Host, config.Port))
	if err != nil {
		slog.Error("Failed to start server", slog.Any("error", err))
		os.Exit(1)
	}
}

type Env struct {
	UserStore             store.UserStore
	SharedMessageStore    store.SharedMessageStore
	SavedMessageStore     store.SavedMessageStore
	MessageActionSetStore store.MessageActionSetStore
	ScheduledMessageStore store.ScheduledMessageStore
	CustomBotStore        store.CustomBotStore
	GuildStore            store.GuildStore
	GuildState            *guildstate.Provider
	CustomCommandStore    store.CustomCommandStore
	FormStore             store.FormStore
	ImageStore            store.ImageStore
	EmbedLinkStore        store.EmbedLinkStore
	CustomBotManager      *custom_bot.CustomBotManager
	KVEntryStore          store.KVEntryStore
	EntitlementStore      store.EntitlementStore
	SessionManager        *session.SessionManager
	PremiumManager        *premium.PremiumManager
	// BillingManager is nil while Paddle is turned off.
	BillingManager  *billing.BillingManager
	PhishingChecker *phishing.Checker
	WebhookManager  *webhook.WebhookManager
	AccessManager   *access.AccessManager
	// ScheduledMessageManager sends scheduled messages, also to check one before it's saved.
	ScheduledMessageManager *scheduled_messages.ScheduledMessageManager
	StickyMessageStore      store.StickyMessageStore
	// StickyMessageManager posts sticky messages, also to check one before it's saved.
	StickyMessageManager *sticky_messages.StickyMessageManager
	EventTriggerStore    store.EventTriggerStore
	// EventTriggerManager sends the messages of event triggers, also to check one before it's saved.
	EventTriggerManager  *event_triggers.EventTriggerManager
	ActionParser         *parser.ActionParser
	ActionHandler        *handler.ActionHandler
	Rest                 rest.Rest
	ShardManager         sharding.ShardManager
	Assistant            *assistant.Assistant
	AssistantPromptStore store.AssistantPromptStore
	FileStore            store.FileStore
	AppContext           store.AppContext
	EventDispatcher      store.EventDispatcher
	AuditLogger          *audit.Logger
	AuditLogStore        store.AuditLogStore
	GuildWebhookStore    store.GuildWebhookStore
}
