package guild_webhooks

import (
	"context"
	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"golang.org/x/sync/errgroup"
	"gopkg.in/guregu/null.v4"
)

type GuildWebhooksHandler struct {
	am           *access.AccessManager
	webhookStore store.GuildWebhookStore
	userStore    store.UserStore
	// rest caches users, which is where the bots' names come from.
	rest rest.Rest
}

func New(am *access.AccessManager, webhookStore store.GuildWebhookStore, userStore store.UserStore, rest rest.Rest) *GuildWebhooksHandler {
	return &GuildWebhooksHandler{am: am, webhookStore: webhookStore, userStore: userStore, rest: rest}
}

func (h *GuildWebhooksHandler) HandleListGuildWebhooks(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}
	if _, err := h.am.CheckGuildAdminForRequest(c, guildID, "see the server's webhooks"); err != nil {
		return err
	}

	webhooks, err := h.webhookStore.ListGuildWebhooks(c.UserContext(), guildID, c.QueryBool("deleted"))
	if err != nil {
		return err
	}

	res := make([]wire.GuildWebhookWire, len(webhooks))
	appIDs := make(map[common.ID]bool)
	var userIDs []common.ID
	for i, webhook := range webhooks {
		// Webhooks have no discriminator, and disgo gives no default avatar without one. "0" picks
		// it from the ID like Discord does for the new usernames.
		avatar := discord.User{ID: webhook.ID, Discriminator: "0", Avatar: webhook.Avatar.Ptr()}
		res[i] = wire.GuildWebhookWire{
			ID:            webhook.ID,
			ChannelID:     webhook.ChannelID,
			Type:          int(webhook.Type),
			Name:          webhook.Name,
			AvatarURL:     avatar.EffectiveAvatarURL(discord.WithSize(64)),
			ApplicationID: webhook.ApplicationID,
			CreatorID:     webhook.CreatorID,
			CreatedAt:     webhook.CreatedAt,
			DeletedAt:     webhook.DeletedAt,
		}

		if webhook.ApplicationID.Valid {
			appIDs[webhook.ApplicationID.ID] = true
		}
		// A bot's own webhooks are created by its user, which has the application's ID. Apps like
		// Zapier create them for the person who connected them.
		if webhook.CreatorID.Valid && webhook.CreatorID.ID != webhook.ApplicationID.ID {
			userIDs = append(userIDs, webhook.CreatorID.ID)
		}
	}

	users, err := h.userStore.GetUsers(c.UserContext(), userIDs)
	if err != nil {
		return err
	}

	return c.JSON(wire.ListGuildWebhooksResponseWire{
		Success: true,
		Data: wire.GuildWebhooksWire{
			Webhooks: res,
			Apps:     h.getApps(c.UserContext(), appIDs),
			Users:    handlers.GuildUsers(users),
		},
	})
}

// maxAppLookups caps the Discord requests one page load makes. The busiest server has 8 apps.
const maxAppLookups = 25

// getApps looks up the apps by their bot users, which have the application's ID, a few at a time.
// An app without a bot user, or past maxAppLookups, gets no name.
func (h *GuildWebhooksHandler) getApps(ctx context.Context, appIDs map[common.ID]bool) []wire.GuildWebhookAppWire {
	apps := make([]wire.GuildWebhookAppWire, 0, len(appIDs))
	for appID := range appIDs {
		apps = append(apps, wire.GuildWebhookAppWire{ID: appID})
	}

	var group errgroup.Group
	group.SetLimit(5)
	for i := range apps[:min(len(apps), maxAppLookups)] {
		group.Go(func() error {
			user, err := h.rest.GetUser(apps[i].ID, rest.WithCtx(ctx))
			if err != nil {
				slog.Error("Failed to get bot user for webhooks", slog.String("application_id", apps[i].ID.String()), slog.Any("error", err))
				return nil
			}
			if user != nil {
				apps[i].Name = null.StringFrom(user.EffectiveName())
				apps[i].AvatarURL = null.StringFrom(user.EffectiveAvatarURL(discord.WithSize(64)))
			}
			return nil
		})
	}
	_ = group.Wait()
	return apps
}
