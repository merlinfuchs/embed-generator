package audit_log

import (
	"log/slog"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"gopkg.in/guregu/null.v4"
)

type AuditLogHandler struct {
	am            *access.AccessManager
	planStore     store.PlanStore
	auditLogStore store.AuditLogStore
	userStore     store.UserStore
	rest          rest.Rest
	appContext    store.AppContext
}

func New(am *access.AccessManager, planStore store.PlanStore, auditLogStore store.AuditLogStore, userStore store.UserStore, rest rest.Rest, appContext store.AppContext) *AuditLogHandler {
	return &AuditLogHandler{
		am:            am,
		planStore:     planStore,
		auditLogStore: auditLogStore,
		userStore:     userStore,
		rest:          rest,
		appContext:    appContext,
	}
}

func (h *AuditLogHandler) HandleListAuditLog(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}
	if _, err := h.am.CheckGuildAdminForRequest(c, guildID, "see the audit log"); err != nil {
		return err
	}

	after := store.AuditLogCursorNow()
	if raw := c.Query("cursor"); raw != "" {
		after, err = store.ParseAuditLogCursor(raw)
		if err != nil {
			return handlers.BadRequest("invalid_cursor", "The cursor isn't one the audit log returned.")
		}
	}

	entity := model.AuditLogEntity(c.Query("entity"))
	if entity != "" && !entity.Valid() {
		return handlers.BadRequest("invalid_entity", "That isn't a type of entry the audit log has.")
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return err
	}
	days := audit.VisibleDays(features)

	entries, next, err := h.auditLogStore.ListAuditLogEntries(c.UserContext(), store.ListAuditLogEntriesParams{
		GuildID: guildID,
		AppID:   h.appContext.ApplicationID(),
		Entity:  entity,
		Since:   time.Now().UTC().AddDate(0, 0, -days),
		After:   after,
		Limit:   wire.AuditLogPageSize,
	})
	if err != nil {
		return err
	}

	userIDs := make([]common.ID, 0, len(entries))
	res := make([]wire.AuditLogEntryWire, len(entries))
	for i, entry := range entries {
		res[i] = entryToWire(entry)
		if entry.UserID != 0 {
			userIDs = append(userIDs, entry.UserID)
		}
		for _, grant := range append(entry.Data.Added, entry.Data.Removed...) {
			if grant.Type == model.AccessGrantTypeUser {
				userIDs = append(userIDs, grant.TargetID)
			}
		}
	}

	users, err := h.userStore.GetUsers(c.UserContext(), userIDs)
	if err != nil {
		return err
	}
	usersWire := make([]wire.AuditLogUserWire, len(users))
	for i, user := range users {
		usersWire[i] = userToWire(user.ID, user.Name, discord.User{ID: user.ID, Avatar: user.Avatar.Ptr()}.EffectiveAvatarURL)
	}

	var nextCursor null.String
	if next != nil {
		nextCursor = null.StringFrom(next.String())
	}

	return c.JSON(wire.ListAuditLogResponseWire{
		Success: true,
		Data: wire.AuditLogWire{
			Entries:     res,
			Users:       usersWire,
			Days:        days,
			PremiumDays: audit.PremiumDays,
			NextCursor:  nextCursor,
		},
	})
}

// HandleGetAuditLogUser looks up a user of the log who never logged in, as a member of the server
// first and as a user if they left. Names aren't stored, so the route is rate limited instead.
func (h *AuditLogHandler) HandleGetAuditLogUser(c *fiber.Ctx) error {
	guildID, err := handlers.ParamID(c, "guildID")
	if err != nil {
		return err
	}
	userID, err := handlers.ParamID(c, "userID")
	if err != nil {
		return err
	}
	if _, err := h.am.CheckGuildAdminForRequest(c, guildID, "see the audit log"); err != nil {
		return err
	}

	var user wire.AuditLogUserWire
	member, err := h.am.GetGuildMember(c.UserContext(), guildID, userID)
	switch {
	case err == nil:
		user = userToWire(userID, member.EffectiveName(), member.EffectiveAvatarURL)
	case common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMember):
		// They left, so look them up as a user.
		discordUser, err := h.rest.GetUser(userID, rest.WithCtx(c.UserContext()))
		if err != nil {
			if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownUser) {
				return handlers.NotFound("unknown_user", "This Discord account doesn't exist anymore.")
			}
			slog.Error("Failed to get user for audit log", slog.Any("error", err))
			return err
		}
		user = userToWire(userID, discordUser.EffectiveName(), discordUser.EffectiveAvatarURL)
	default:
		slog.Error("Failed to get member for audit log", slog.Any("error", err))
		return err
	}

	return c.JSON(wire.GetAuditLogUserResponseWire{Success: true, Data: user})
}

func userToWire(id common.ID, name string, avatarURL func(...discord.CDNOpt) string) wire.AuditLogUserWire {
	return wire.AuditLogUserWire{ID: id, Name: name, AvatarURL: avatarURL(discord.WithSize(64))}
}

func entryToWire(entry model.AuditLogEntry) wire.AuditLogEntryWire {
	res := wire.AuditLogEntryWire{
		Entity:    string(entry.Entity),
		Action:    string(entry.Action),
		TargetID:  entry.TargetID,
		ChannelID: entry.ChannelID,
		MessageID: entry.MessageID,
		WebhookID: entry.WebhookID,
		Name:      null.NewString(entry.Data.Name, entry.Data.Name != ""),
		Source:    null.NewString(string(entry.Data.Source), entry.Data.Source != ""),
		Count:     null.NewInt(int64(entry.Data.Count), entry.Data.Count != 0),
		Added:     grantsToWire(entry.Data.Added),
		Removed:   grantsToWire(entry.Data.Removed),
		CreatedAt: entry.CreatedAt,
	}
	if entry.UserID != 0 {
		res.UserID = common.NullIDFrom(entry.UserID)
	}
	return res
}

func grantsToWire(grants []model.AuditLogGrant) []wire.AuditLogGrantWire {
	res := make([]wire.AuditLogGrantWire, len(grants))
	for i, grant := range grants {
		res[i] = wire.AuditLogGrantWire{Type: string(grant.Type), TargetID: grant.TargetID}
	}
	return res
}
