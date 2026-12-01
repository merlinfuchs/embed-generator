package premium

import (
	"errors"
	"fmt"

	"log/slog"

	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type PremiumHandler struct {
	entitlementStore store.EntitlementStore
	rest             rest.Rest
	am               *access.AccessManager
	planStore        store.PlanStore
	appContext       store.AppContext
}

func New(
	entitlementStore store.EntitlementStore,
	rest rest.Rest,
	am *access.AccessManager,
	planStore store.PlanStore,
	appContext store.AppContext,
) *PremiumHandler {
	return &PremiumHandler{
		entitlementStore: entitlementStore,
		rest:             rest,
		am:               am,
		planStore:        planStore,
		appContext:       appContext,
	}
}

func (h *PremiumHandler) HandleGetFeatures(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	var plan string
	var features model.PlanFeatures

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityAny); err != nil {
			return err
		}
		plan, features, err = h.planStore.GetPlanForGuild(c.UserContext(), guildID.ID)
	} else {
		plan, features, err = h.planStore.GetPlanForUser(c.UserContext(), session.UserID)
	}

	if err != nil {
		slog.Error("Failed to get premium plan features", slog.Any("error", err))
		return err
	}

	return c.JSON(wire.GetPremiumPlanFeaturesResponseWire{
		Success: true,
		Data:    planFeaturesToWire(plan, features),
	})
}

func (h *PremiumHandler) HandleListPlans(c *fiber.Ctx) error {
	plans := h.planStore.GetPaidPlans()

	res := make([]wire.GetPremiumPlanFeaturesResponseDataWire, len(plans))
	for i, plan := range plans {
		res[i] = planFeaturesToWire(plan.Name, plan.Features)
	}

	return c.JSON(wire.ListPremiumPlansResponseWire{
		Success: true,
		Data:    res,
	})
}

func planFeaturesToWire(plan string, features model.PlanFeatures) wire.GetPremiumPlanFeaturesResponseDataWire {
	return wire.GetPremiumPlanFeaturesResponseDataWire{
		Plan:                         plan,
		MaxSavedMessages:             features.MaxSavedMessages,
		MaxSavedMessageVersions:      features.MaxSavedMessageVersions,
		MaxActionsPerComponent:       features.MaxActionsPerComponent,
		AdvancedActionTypes:          features.AdvancedActionTypes,
		MaxAIPromptsPerMonth:         features.MaxAIPromptsPerMonth,
		CustomBot:                    features.CustomBot,
		MaxCustomCommands:            features.MaxCustomCommands,
		IsPremium:                    features.IsPremium,
		MaxImageUploadSize:           features.MaxImageUploadSize,
		MaxScheduledMessages:         features.MaxScheduledMessages,
		MaxPeriodicScheduledMessages: features.MaxPeriodicScheduledMessages,
		MaxForms:                     features.MaxForms,
		MaxTemplateOps:               features.MaxTemplateOps,
		MaxKVKeys:                    features.MaxKVKeys,
		EmbedLinkAttribution:         features.EmbedLinkAttribution(),
	}
}

func (h *PremiumHandler) HandleListEntitlements(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	guildID, err := handlers.QueryNullID(c, "guild_id")
	if err != nil {
		return err
	}

	var entitlements []model.Entitlement

	if guildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityAny); err != nil {
			return err
		}
		entitlements, err = h.entitlementStore.GetActiveEntitlementsForGuild(c.UserContext(), guildID.ID)
	} else {
		entitlements, err = h.entitlementStore.GetActiveEntitlementsForUser(c.UserContext(), session.UserID)
	}

	if err != nil {
		slog.Error("Failed to get premium entitlements", slog.Any("error", err))
		return err
	}

	resp := wire.ListPremiumEntitlementsResponseDataWire{
		Entitlements: make([]wire.PremiumEntitlementWire, len(entitlements)),
	}
	for i, e := range entitlements {
		consumable := false
		planName := ""
		if plan := h.planStore.GetPlanForEntitlement(e); plan != nil {
			consumable = plan.Consumable
			planName = plan.Name
		}

		resp.Entitlements[i] = wire.PremiumEntitlementWire{
			ID:              e.ID,
			SkuID:           e.SkuID,
			UserID:          e.UserID,
			GuildID:         e.GuildID,
			UpdatedAt:       e.UpdatedAt,
			Deleted:         e.Deleted,
			StartsAt:        e.StartsAt,
			EndsAt:          e.EndsAt,
			Consumable:      consumable,
			Plan:            planName,
			Consumed:        e.Consumed,
			ConsumedGuildID: e.ConsumedGuildID,
		}
	}

	return c.JSON(wire.ListPremiumEntitlementsResponseWire{
		Success: true,
		Data:    resp,
	})
}

func (h *PremiumHandler) HandleConsumeEntitlement(c *fiber.Ctx, req wire.ConsumeEntitlementRequestWire) error {
	session := c.Locals("session").(*session.Session)
	entitlementID, err := handlers.ParamID(c, "entitlementID")
	if err != nil {
		return err
	}

	entitlement, err := h.entitlementStore.GetEntitlement(c.UserContext(), entitlementID, session.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("entitlement_not_found", "Entitlement not found")
		}
		return err
	}

	// Lifetime plans bought on the website get their server at checkout.
	if entitlement.SubscriptionID.Valid || entitlement.PurchaseID.Valid {
		return handlers.BadRequest("entitlement_not_consumable", "This purchase can't be activated on a server")
	}

	// Only lifetime plans are activated on a server. The others, like the one-time removal of the
	// embed link attribution, already apply to the user who bought them.
	if plan := h.planStore.GetPlanForEntitlement(*entitlement); plan == nil || !plan.Consumable {
		return handlers.BadRequest("entitlement_not_consumable", "This purchase can't be activated on a server")
	}

	if entitlement.ConsumedGuildID.Valid {
		return handlers.BadRequest("entitlement_already_consumed", "Entitlement already consumed")
	}

	_, err = h.entitlementStore.UpdateEntitlementConsumedGuildID(c.UserContext(), entitlementID, common.NullID{
		ID:    req.GuildID,
		Valid: true,
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			// A concurrent request consumed it between the read above and this write.
			return handlers.BadRequest("entitlement_already_consumed", "Entitlement already consumed")
		}
		return fmt.Errorf("failed to update entitlement: %w", err)
	}

	if !entitlement.Consumed {
		err = h.rest.ConsumeEntitlement(h.appContext.ApplicationID(), entitlementID, rest.WithCtx(c.UserContext()))
		if err != nil {
			return fmt.Errorf("failed to consume entitlement: %w", err)
		}
	}

	return c.JSON(wire.ConsumeEntitlementResponseWire{
		Success: true,
	})
}
