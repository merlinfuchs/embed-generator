package bot_profile

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/disgoorg/disgo/discord"
	disrest "github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/omit"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/bot_profile"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

// maxImageSize is the most an avatar or banner can be. Discord takes up to 10 MB.
const maxImageSize = 8 * 1024 * 1024

type BotProfileHandler struct {
	manager    *bot_profile.BotProfileManager
	am         *access.AccessManager
	planStore  store.PlanStore
	appContext store.AppContext
	auditLog   *audit.Logger
}

func New(
	manager *bot_profile.BotProfileManager,
	am *access.AccessManager,
	planStore store.PlanStore,
	appContext store.AppContext,
	auditLog *audit.Logger,
) *BotProfileHandler {
	return &BotProfileHandler{
		manager:    manager,
		am:         am,
		planStore:  planStore,
		appContext: appContext,
		auditLog:   auditLog,
	}
}

func (h *BotProfileHandler) HandleGetBotProfile(c *fiber.Ctx) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	profile, err := h.manager.GetBotProfile(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	return c.JSON(wire.BotProfileGetResponseWire{
		Success: true,
		Data:    h.profileToWire(profile),
	})
}

func (h *BotProfileHandler) HandleUpdateBotProfile(c *fiber.Ctx, req wire.BotProfileUpdateRequestWire) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}

	if !features.BotProfile {
		return handlers.Forbidden("insufficient_plan", "Changing the bot's profile needs Embed Generator Premium.")
	}

	avatar, err := parseImage(req.Avatar)
	if err != nil {
		return handlers.BadRequest("invalid_avatar", fmt.Sprintf("The avatar %s.", err))
	}
	banner, err := parseImage(req.Banner)
	if err != nil {
		return handlers.BadRequest("invalid_banner", fmt.Sprintf("The banner %s.", err))
	}

	userID := c.Locals("session").(*session.Session).UserID
	profile, err := h.manager.Update(c.UserContext(), guildID, userID, bot_profile.ProfileUpdate{
		Nick:   strings.TrimSpace(req.Nick),
		Bio:    strings.TrimSpace(req.Bio),
		Avatar: avatar,
		Banner: banner,
	})
	if err != nil {
		return discordError(err)
	}
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, userID, model.AuditLogEntityBotProfile, model.AuditLogActionUpdated, "", model.AuditLogData{}))

	return c.JSON(wire.BotProfileUpdateResponseWire{
		Success: true,
		Data:    h.profileToWire(profile),
	})
}

// HandleResetBotProfile works without the plan, so a server can always go back to the bot's own
// profile.
func (h *BotProfileHandler) HandleResetBotProfile(c *fiber.Ctx) error {
	guildID, err := handlers.QueryID(c, "guild_id")
	if err != nil {
		return err
	}

	if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilityCustomBot); err != nil {
		return err
	}

	if err := h.manager.Reset(c.UserContext(), guildID); err != nil {
		return discordError(err)
	}
	userID := c.Locals("session").(*session.Session).UserID
	h.auditLog.Log(c.UserContext(), audit.ChangeEntry(guildID, userID, model.AuditLogEntityBotProfile, model.AuditLogActionDeleted, "", model.AuditLogData{}))

	return c.JSON(wire.BotProfileResetResponseWire{
		Success: true,
		Data:    h.profileToWire(nil),
	})
}

func (h *BotProfileHandler) profileToWire(profile *model.BotProfile) wire.BotProfileWire {
	if profile == nil {
		return wire.BotProfileWire{}
	}

	// The bot's user ID is its application's.
	botUserID := h.appContext.ApplicationID()
	return wire.BotProfileWire{
		Nick:      profile.Nick,
		Bio:       profile.Bio,
		AvatarURL: profile.AvatarURL(botUserID),
		BannerURL: profile.BannerURL(botUserID),
		UpdatedAt: null.TimeFrom(profile.UpdatedAt),
	}
}

// parseImage reads an avatar or banner sent as a data URL. A null value keeps the current image and
// an empty one removes it. The error finishes a sentence about the image.
func parseImage(value null.String) (omit.Omit[*discord.Icon], error) {
	if !value.Valid {
		return omit.Omit[*discord.Icon]{}, nil
	}
	if value.String == "" {
		return omit.NewNilPtr[discord.Icon](), nil
	}

	rest, ok := strings.CutPrefix(value.String, "data:")
	if !ok {
		return omit.Omit[*discord.Icon]{}, errors.New("isn't an image")
	}
	_, encoded, ok := strings.Cut(rest, ";base64,")
	if !ok {
		return omit.Omit[*discord.Icon]{}, errors.New("isn't an image")
	}
	if base64.StdEncoding.DecodedLen(len(encoded)) > maxImageSize+2 {
		return omit.Omit[*discord.Icon]{}, errors.New("can be at most 8 MB")
	}

	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return omit.Omit[*discord.Icon]{}, errors.New("isn't an image")
	}
	if len(data) > maxImageSize {
		return omit.Omit[*discord.Icon]{}, errors.New("can be at most 8 MB")
	}

	var iconType discord.IconType
	switch http.DetectContentType(data) {
	case "image/png":
		iconType = discord.IconTypePNG
	case "image/jpeg":
		iconType = discord.IconTypeJPEG
	case "image/gif":
		iconType = discord.IconTypeGIF
	case "image/webp":
		iconType = discord.IconTypeWEBP
	default:
		return omit.Omit[*discord.Icon]{}, errors.New("has to be a PNG, JPEG, GIF, or WebP image")
	}

	return omit.New(discord.NewIconRaw(iconType, data)), nil
}

// discordError turns what Discord refused into something the dashboard can show.
func discordError(err error) error {
	switch {
	case errors.Is(err, bot_profile.ErrRateLimited):
		return handlers.TooManyRequests("rate_limited", "Discord limits how often the bot's profile can change. Wait a few minutes and try again.")
	case common.IsDiscordRestErrorCode(err, disrest.JSONErrorCodeLackPermissionsToPerformAction):
		return handlers.BadRequest("missing_permissions", "Embed Generator needs the Change Nickname permission in this server to change its name.")
	case common.IsDiscordRestErrorCode(err, disrest.JSONErrorCodeUnknownGuild, disrest.JSONErrorCodeMissingAccess):
		return handlers.BadRequest("not_in_guild", "Embed Generator isn't in this server. Invite it and try again.")
	case common.IsDiscordRestErrorCode(err, disrest.JSONErrorCodeInvalidFormBody):
		return handlers.BadRequest("invalid_profile", "Discord didn't accept this profile. Try a different name, bio, or image.")
	}
	return err
}
