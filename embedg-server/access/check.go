package access

import (
	"errors"

	"github.com/disgoorg/disgo/discord"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// CheckGuildAccessForRequest denies the request unless the user may do need in the guild. Pass
// model.CapabilityAny for endpoints any access is enough for.
func (m *AccessManager) CheckGuildAccessForRequest(c *fiber.Ctx, guildID common.ID, need model.Capabilities) error {
	session := c.Locals("session").(*session.Session)

	access, err := m.GetGuildAccessForSession(c.UserContext(), session, guildID)
	if err != nil {
		return err
	}

	return access.Denied(need)
}

// CheckGuildAdminForRequest denies the request unless the user is the owner or an administrator,
// by their own Discord permissions and never by grants, so a grant can't hand out more access.
// what names what the others can't do, for the error message.
func (m *AccessManager) CheckGuildAdminForRequest(c *fiber.Ctx, guildID common.ID, what string) (GuildAccess, error) {
	session := c.Locals("session").(*session.Session)

	access, err := m.GetGuildAccessForSession(c.UserContext(), session, guildID)
	if err != nil {
		return access, err
	}
	if err := access.Denied(model.CapabilityAny); err != nil {
		return access, err
	}
	if !access.UserIsAdmin {
		return access, handlers.Forbidden("missing_access", "Only the server owner and administrators can "+what+".")
	}
	return access, nil
}

// CheckChannelAccessForRequest denies the request unless the user may do need in the channel.
func (m *AccessManager) CheckChannelAccessForRequest(c *fiber.Ctx, channelID common.ID, need model.Capabilities) error {
	session := c.Locals("session").(*session.Session)

	access, err := m.GetChannelAccessForSession(c.UserContext(), session, channelID)
	if err != nil {
		return err
	}

	return access.Denied(need)
}

// Denied says what keeps the user from doing need in the guild, or nil if nothing does.
func (g *GuildAccess) Denied(need model.Capabilities) error {
	switch {
	case !g.BotInGuild:
		return handlers.Forbidden("bot_missing_access", "The bot isn't in this server.")
	case !g.HasChannelWithBotAccess():
		return handlers.Forbidden("bot_missing_access", "The bot needs "+requiredPermissionsName+" in at least one channel of this server.")
	case !g.UserInGuild:
		return handlers.Forbidden("missing_access", "You aren't a member of this server.")
	case g.UserHasAccess():
		return missingCapability(g.UserCapabilities, need)
	case g.UserTimedOut:
		return handlers.Forbidden("missing_access", "You're timed out in this server.")
	case g.Policy.Customized:
		return handlers.Forbidden("missing_access", "You don't have access to this server. A server admin can give you access in Server Settings.")
	default:
		return handlers.Forbidden("missing_access", "You need "+requiredPermissionsName+" in at least one channel of this server.")
	}
}

// Denied says what keeps the user from doing need in the channel, or nil if nothing does.
func (c *ChannelAccess) Denied(need model.Capabilities) error {
	switch {
	case !c.ChannelFound:
		return handlers.NotFound("unknown_channel", "The channel doesn't exist, or the bot can't see it.")
	case !c.BotAccess():
		return handlers.Forbidden("bot_missing_access", "The bot needs "+requiredPermissionsName+" in this channel.")
	case !c.UserInGuild:
		return handlers.Forbidden("missing_access", "You aren't a member of this server.")
	case c.UserAccess():
		return missingCapability(c.UserCapabilities, need)
	case c.UserTimedOut:
		return handlers.Forbidden("missing_access", "You're timed out in this server.")
	case c.PolicyCustomized:
		return handlers.Forbidden("missing_access", "You don't have access to this channel. You need to be able to view it and send messages in it. If you can, a server admin can give you access in Server Settings.")
	default:
		return handlers.Forbidden("missing_access", "You need "+requiredPermissionsName+" in this channel.")
	}
}

// capabilityNames name each capability the way the dashboard does.
var capabilityNames = []struct {
	capability model.Capabilities
	name       string
}{
	{model.CapabilitySendMessages, "sending messages"},
	{model.CapabilityViewSavedMessages, "viewing saved messages"},
	{model.CapabilityEditSavedMessages, "editing saved messages"},
	{model.CapabilityScheduledMessages, "scheduled messages"},
	{model.CapabilityForms, "forms"},
	{model.CapabilityCustomBot, "the custom bot"},
}

func missingCapability(has model.Capabilities, need model.Capabilities) error {
	if has.Has(need) {
		return nil
	}
	for _, c := range capabilityNames {
		if need.Has(c.capability) && !has.Has(c.capability) {
			return handlers.Forbidden("missing_access", "Your access to this server doesn't include "+c.name+". A server admin can change that in Server Settings.")
		}
	}
	return handlers.Forbidden("missing_access", "Your access to this server doesn't include this. A server admin can change that in Server Settings.")
}

// CheckChannelAccessForRequestInGuild is CheckChannelAccessForRequest for endpoints that carry a
// guild id alongside the channel. Checking the two separately lets a caller pair a guild they
// have access to with a channel in an entirely different one: the row is then stored under, and
// billed to, the wrong guild, and the guild it actually posts in never sees it in its dashboard.
// It returns the channel it checked.
func (m *AccessManager) CheckChannelAccessForRequestInGuild(c *fiber.Ctx, channelID common.ID, guildID common.ID, need model.Capabilities) (discord.GuildChannel, error) {
	channel, err := m.guildState.Channel(c.UserContext(), channelID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handlers.NotFound("unknown_channel", "The channel does not exist.")
		}
		return nil, err
	}

	if channel.GuildID() != guildID {
		return nil, handlers.BadRequest("channel_guild_mismatch", "The channel doesn't belong to this server.")
	}

	if err := m.CheckChannelAccessForRequest(c, channelID, need); err != nil {
		return nil, err
	}
	return channel, nil
}
