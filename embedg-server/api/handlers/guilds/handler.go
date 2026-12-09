package guilds

import (
	"errors"
	"fmt"

	"log/slog"
	"slices"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

type GuildsHanlder struct {
	customBotStore  store.CustomBotStore
	botProfileStore store.BotProfileStore
	appContext      store.AppContext
	guildStore      store.GuildStore
	guildState      *guildstate.Provider
	am              *access.AccessManager
	planStore       store.PlanStore
	auditLog        *audit.Logger
	rest            rest.Rest
}

func New(customBotStore store.CustomBotStore, botProfileStore store.BotProfileStore, appContext store.AppContext, guildStore store.GuildStore, guildState *guildstate.Provider, am *access.AccessManager, planStore store.PlanStore, auditLog *audit.Logger, rest rest.Rest) *GuildsHanlder {
	return &GuildsHanlder{
		customBotStore:  customBotStore,
		botProfileStore: botProfileStore,
		appContext:      appContext,
		guildStore:      guildStore,
		guildState:      guildState,
		am:              am,
		planStore:       planStore,
		auditLog:        auditLog,
		rest:            rest,
	}
}

func (h *GuildsHanlder) HandleListGuilds(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)

	// The user's own guild list, not session.GuildIDs, which is captured at login and never refreshed.
	userGuilds, err := h.am.GetGuildsForUser(c.UserContext(), session)
	if err != nil {
		slog.Error("Failed to get guilds for user", slog.Any("error", err))
		return err
	}

	guildIDs := make([]common.ID, 0, len(userGuilds))
	canManageWebhooks := make(map[common.ID]bool, len(userGuilds))
	for _, guild := range userGuilds {
		guildIDs = append(guildIDs, guild.ID)
		canManageWebhooks[guild.ID] = userCanManageWebhooks(guild)
	}

	// Intersect with the guilds the bot is in. Name and icon come from there so the list shows what
	// the bot sees; computing channel level access for every guild would be a REST fan out each.
	guilds, err := h.guildStore.GetGuilds(c.UserContext(), guildIDs)
	if err != nil {
		slog.Error("Failed to get guilds", slog.Any("error", err))
		return err
	}

	res := make([]wire.GuildWire, 0, len(guilds))
	for _, guild := range guilds {
		res = append(res, wire.GuildWire{
			ID:                guild.ID,
			Name:              guild.Name,
			Icon:              guild.Icon,
			CanManageWebhooks: canManageWebhooks[guild.ID],
		})
	}

	return c.JSON(wire.ListGuildsResponseWire{
		Success: true,
		Data:    res,
	})
}

// userCanManageWebhooks is the server level hint the guild list carries. Discord leaves the owner's
// implicit permissions out of the field, so ownership is checked on its own.
func userCanManageWebhooks(guild discord.OAuth2Guild) bool {
	return guild.Owner || access.HasRequiredPermissions(guild.Permissions)
}

func (h *GuildsHanlder) HandleGetGuild(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	// This already resolves the user's and the bot's permissions in the guild and 403s without them.
	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
		return err
	}

	// Name and icon come from the guilds table, the same source the list uses, rather than a second
	// pass over the guild's channels and roles.
	guilds, err := h.guildStore.GetGuilds(c.UserContext(), []common.ID{guildID})
	if err != nil {
		slog.Error("Failed to get guild", slog.Any("error", err))
		return err
	}

	if len(guilds) == 0 {
		return handlers.NotFound("unknown_guild", "The guild does not exist.")
	}

	// The same source the list uses, so both endpoints agree. Cached per session.
	userGuilds, err := h.am.GetGuildsForUser(c.UserContext(), session)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(userGuilds, func(g discord.OAuth2Guild) bool { return g.ID == guildID })

	return c.JSON(wire.GetGuildResponseWire{
		Success: true,
		Data: wire.GuildWire{
			ID:                guilds[0].ID,
			Name:              guilds[0].Name,
			Icon:              guilds[0].Icon,
			CanManageWebhooks: i >= 0 && userCanManageWebhooks(userGuilds[i]),
		},
	})
}

func (h *GuildsHanlder) HandleListGuildChannels(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
		return err
	}

	channels, err := h.am.ChannelAccessForGuild(c.UserContext(), session, guildID)
	if err != nil {
		slog.Error("Failed to check channel access", slog.Any("error", err))
		return err
	}

	res := make([]wire.GuildChannelWire, 0, len(channels))
	for _, channel := range channels {
		res = append(res, wire.GuildChannelWire{
			ID:              channel.Channel.ID(),
			Name:            channel.Channel.Name(),
			Position:        channel.Channel.Position(),
			ParentID:        common.NullIDFromPtr(channel.Channel.ParentID()),
			Type:            int(channel.Channel.Type()),
			UserAccess:      channel.Access.UserAccess(),
			UserPermissions: fmt.Sprintf("%d", channel.Access.UserPermissions),
			BotAccess:       channel.Access.BotAccess(),
			BotPermissions:  fmt.Sprintf("%d", channel.Access.BotPermissions),
			BotCanSend:      channel.Access.BotCanSend(channel.Channel),
			BotCanEmbed:     channel.Access.BotPermissions.Has(discord.PermissionEmbedLinks),
		})
	}

	return c.JSON(wire.ListChannelsResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *GuildsHanlder) HandleListGuildRoles(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
		return err
	}

	state, err := h.guildState.Guild(c.UserContext(), guildID)
	if err != nil {
		slog.Error("Failed to get guild state", slog.Any("error", err))
		return err
	}
	roles := state.Roles

	res := make([]wire.GuildRoleWire, 0)
	for _, role := range roles {
		res = append(res, wire.GuildRoleWire{
			ID:       role.ID,
			Name:     role.Name,
			Managed:  role.Managed,
			Color:    role.Color,
			Position: role.Position,
		})
	}

	return c.JSON(wire.ListRolesResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *GuildsHanlder) HandleListGuildEmojis(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
		return err
	}

	state, err := h.guildState.Guild(c.UserContext(), guildID)
	if err != nil {
		slog.Error("Failed to get guild state", slog.Any("error", err))
		return err
	}
	emojis := state.Emojis

	res := make([]wire.GuildEmojiWire, 0)
	for _, emoji := range emojis {
		res = append(res, wire.GuildEmojiWire{
			ID:        emoji.ID,
			Name:      emoji.Name,
			Managed:   emoji.Managed,
			Available: emoji.Available,
			Animated:  emoji.Animated,
		})
	}

	return c.JSON(wire.ListEmojisResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *GuildsHanlder) HandleListGuildStickers(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
		return err
	}

	state, err := h.guildState.Guild(c.UserContext(), guildID)
	if err != nil {
		slog.Error("Failed to get guild state", slog.Any("error", err))
		return err
	}
	stickers := state.Stickers

	res := make([]wire.GuildStickerWire, 0)
	for _, sticker := range stickers {
		var available bool
		if sticker.Available != nil {
			available = *sticker.Available
		}

		res = append(res, wire.GuildStickerWire{
			ID:          sticker.ID,
			Name:        sticker.Name,
			Available:   available,
			Description: sticker.Description,
		})
	}

	return c.JSON(wire.ListStickersResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *GuildsHanlder) HandleGetGuildBranding(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityAny); err != nil {
		return err
	}

	res := wire.GuildBrandingWire{}

	customBot, err := h.customBotStore.GetCustomBotByGuildID(c.UserContext(), guildID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if customBot != nil && customBot.Active() {
		res.DefaultUsername = null.NewString(customBot.UserName, true)
		res.DefaultAvatarURL = null.NewString(
			common.DiscordAvatarURL(customBot.UserID, customBot.UserDiscriminator, customBot.UserAvatar.String),
			true,
		)
	} else {
		// Without a custom bot the main bot replies, with the server's profile if it has one.
		profile, err := h.botProfileStore.GetBotProfile(c.UserContext(), guildID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
		if profile != nil {
			res.DefaultUsername = profile.Nick
			res.DefaultAvatarURL = profile.AvatarURL(h.appContext.ApplicationID())
		}
	}

	return c.JSON(wire.GetGuildBrandingResponseWire{
		Success: true,
		Data:    res,
	})
}
