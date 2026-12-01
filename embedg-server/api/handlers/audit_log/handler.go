package audit_log

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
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
	appContext    store.AppContext
}

func New(am *access.AccessManager, planStore store.PlanStore, auditLogStore store.AuditLogStore, userStore store.UserStore, appContext store.AppContext) *AuditLogHandler {
	return &AuditLogHandler{
		am:            am,
		planStore:     planStore,
		auditLogStore: auditLogStore,
		userStore:     userStore,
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
	// Read from the plan every time, so an upgrade shows the older entries right away and a
	// downgrade hides them.
	days := features.AuditLogVisibleDays()
	premiumDays := days
	if plans := h.planStore.GetPaidPlans(); len(plans) > 0 {
		premiumDays = plans[0].Features.AuditLogVisibleDays()
	}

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
	usersWire := handlers.GuildUsers(users)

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
			PremiumDays: premiumDays,
			NextCursor:  nextCursor,
		},
	})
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
