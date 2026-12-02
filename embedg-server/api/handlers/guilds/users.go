package guilds

import (
	"log/slog"

	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

// HandleGetGuildUser looks up someone the Audit Log or Webhooks tab shows by ID because they never
// logged in, as a member of the server first and as a user if they left. Names aren't stored, so
// the route is rate limited instead.
func (h *GuildsHanlder) HandleGetGuildUser(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}
	userID, err := handlers.ParamID(c, "userID")
	if err != nil {
		return err
	}
	if _, err := h.am.CheckGuildAdminForRequest(c, guildID, "look up who someone is"); err != nil {
		return err
	}

	var user wire.GuildUserWire
	member, err := h.am.GetGuildMember(c.UserContext(), guildID, userID)
	switch {
	case err == nil:
		user = handlers.GuildUser(userID, member.EffectiveName(), member.EffectiveAvatarURL)
	case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMember):
		// They left, so look them up as a user.
		discordUser, err := h.rest.GetUser(userID, rest.WithCtx(c.UserContext()))
		if err != nil {
			slog.Error("Failed to get user", slog.Any("error", err))
			return err
		}
		// The cached client returns nil for users Discord doesn't know.
		if discordUser == nil {
			return handlers.NotFound("unknown_user", "This Discord account doesn't exist anymore.")
		}
		user = handlers.GuildUser(userID, discordUser.EffectiveName(), discordUser.EffectiveAvatarURL)
	default:
		slog.Error("Failed to get member", slog.Any("error", err))
		return err
	}

	return c.JSON(wire.GetGuildUserResponseWire{Success: true, Data: user})
}
