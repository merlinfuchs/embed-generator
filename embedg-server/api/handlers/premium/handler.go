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
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/billing"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// CheckoutConfig is what the app needs to sell plans through Paddle.
type CheckoutConfig struct {
	PaddleEnvironment           string
	PaddleClientToken           string
	EmbedLinkAttributionPriceID string
}

type PremiumHandler struct {
	entitlementStore store.EntitlementStore
	rest             rest.Rest
	am               *access.AccessManager
	planStore        store.PlanStore
	appContext       store.AppContext
	// billing is nil while Paddle is turned off.
	billing        *billing.BillingManager
	checkoutConfig CheckoutConfig
}

func New(
	entitlementStore store.EntitlementStore,
	rest rest.Rest,
	am *access.AccessManager,
	planStore store.PlanStore,
	appContext store.AppContext,
	billing *billing.BillingManager,
	checkoutConfig CheckoutConfig,
) *PremiumHandler {
	return &PremiumHandler{
		entitlementStore: entitlementStore,
		rest:             rest,
		am:               am,
		planStore:        planStore,
		appContext:       appContext,
		billing:          billing,
		checkoutConfig:   checkoutConfig,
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

	res := make([]wire.PremiumPlanWire, len(plans))
	for i, plan := range plans {
		res[i] = wire.PremiumPlanWire{GetPremiumPlanFeaturesResponseDataWire: planFeaturesToWire(plan.Name, plan.Features)}
		if h.billing != nil {
			res[i].PaddlePriceID, res[i].PaddleLifetimePriceID = h.planStore.GetPaddlePrices(plan.Name)
		}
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

func (h *PremiumHandler) HandleGetCheckoutConfig(c *fiber.Ctx) error {
	res := wire.CheckoutConfigWire{}
	if h.billing != nil {
		res = wire.CheckoutConfigWire{
			Enabled:                     true,
			Environment:                 h.checkoutConfig.PaddleEnvironment,
			ClientToken:                 h.checkoutConfig.PaddleClientToken,
			EmbedLinkAttributionPriceID: h.checkoutConfig.EmbedLinkAttributionPriceID,
		}
	}

	return c.JSON(wire.GetCheckoutConfigResponseWire{
		Success: true,
		Data:    res,
	})
}

// HandleCreateCheckout creates the Paddle transaction for buying a plan on the website. The server
// decides who gets the plan, so the checkout can't be pointed at another user or a server the user
// can't manage.
func (h *PremiumHandler) HandleCreateCheckout(c *fiber.Ctx, req wire.CreateCheckoutRequestWire) error {
	session := c.Locals("session").(*session.Session)

	if h.billing == nil {
		return handlers.NotFound("checkout_unavailable", "Plans can't be bought on the website right now.")
	}

	plan := h.planStore.GetPlanByPaddlePriceID(req.PriceID)
	if plan == nil {
		return handlers.BadRequest("unknown_price", "This plan can't be bought on the website.")
	}

	guildID := req.GuildID
	if plan.Name == "" {
		// Plans without a name, like the removal of the embed link attribution, belong to the user.
		guildID = common.NullID{}

		_, features, err := h.planStore.GetPlanForUser(c.UserContext(), session.UserID)
		if err != nil {
			return err
		}
		if !features.EmbedLinkAttribution() {
			return handlers.BadRequest("already_owned", "Your Embed Links already leave out the attribution line.")
		}
	} else {
		if !guildID.Valid {
			return handlers.BadRequest("guild_required", "Pick the server to buy the plan for.")
		}
		// Paying for a server's plan only adds to it, so any access to the server is enough.
		if err := h.am.CheckGuildAccessForRequest(c, guildID.ID, model.CapabilityAny); err != nil {
			return err
		}

		current, _, err := h.planStore.GetPlanForGuild(c.UserContext(), guildID.ID)
		if err != nil {
			return err
		}
		if current != "" && h.planRank(current) >= h.planRank(plan.Name) {
			return handlers.BadRequest("plan_already_active", fmt.Sprintf("This server already has %s.", current))
		}

		// A second subscription would bill the server twice. Moving to another plan changes the one
		// it has instead.
		if !plan.Consumable {
			entitlements, err := h.entitlementStore.GetActiveEntitlementsForGuild(c.UserContext(), guildID.ID)
			if err != nil {
				return err
			}
			for _, e := range entitlements {
				if e.SubscriptionID.Valid {
					return handlers.BadRequest("subscription_exists", "This server already has a subscription on the website. Change its plan instead.")
				}
			}
		}
	}

	txnID, err := h.billing.CreateCheckout(c.UserContext(), session.UserID, guildID, req.PriceID)
	if err != nil {
		return err
	}

	return c.JSON(wire.CreateCheckoutResponseWire{
		Success: true,
		Data:    wire.CreateCheckoutResponseDataWire{TransactionID: txnID},
	})
}

// planRank is where the plan is among the paid plans, from the cheapest up, or -1.
func (h *PremiumHandler) planRank(name string) int {
	for i, plan := range h.planStore.GetPaidPlans() {
		if plan.Name == name {
			return i
		}
	}
	return -1
}

func (h *PremiumHandler) HandleListSubscriptions(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)

	res := []wire.PremiumSubscriptionWire{}
	if h.billing != nil {
		subs, err := h.billing.GetSubscriptionsForUser(c.UserContext(), session.UserID)
		if err != nil {
			return err
		}
		for _, sub := range subs {
			var planName string
			if plan := h.planStore.GetPlanByPaddlePriceID(sub.PriceID); plan != nil {
				planName = plan.Name
			}
			res = append(res, wire.PremiumSubscriptionWire{
				ID:                  sub.ID,
				GuildID:             sub.GuildID,
				Plan:                planName,
				PriceID:             sub.PriceID,
				Status:              sub.Status,
				CurrentPeriodEndsAt: sub.CurrentPeriodEndsAt,
				CanceledAt:          sub.CanceledAt,
			})
		}
	}

	return c.JSON(wire.ListPremiumSubscriptionsResponseWire{
		Success: true,
		Data:    res,
	})
}

func (h *PremiumHandler) HandlePreviewPlanChange(c *fiber.Ctx, req wire.SubscriptionChangePlanRequestWire) error {
	session := c.Locals("session").(*session.Session)
	if h.billing == nil {
		return subscriptionError(billing.ErrSubscriptionNotFound)
	}

	preview, err := h.billing.PreviewPlanChange(c.UserContext(), session.UserID, c.Params("subscriptionID"), req.PriceID)
	if err != nil {
		return subscriptionError(err)
	}

	return c.JSON(wire.SubscriptionChangePlanPreviewResponseWire{
		Success: true,
		Data: wire.SubscriptionChangePlanPreviewWire{
			Action:       preview.Action,
			Amount:       preview.Amount,
			CurrencyCode: preview.CurrencyCode,
		},
	})
}

func (h *PremiumHandler) HandleChangePlan(c *fiber.Ctx, req wire.SubscriptionChangePlanRequestWire) error {
	session := c.Locals("session").(*session.Session)
	if h.billing == nil {
		return subscriptionError(billing.ErrSubscriptionNotFound)
	}

	if err := h.billing.ChangePlan(c.UserContext(), session.UserID, c.Params("subscriptionID"), req.PriceID); err != nil {
		return subscriptionError(err)
	}
	return c.JSON(wire.SubscriptionActionResponseWire{Success: true})
}

func (h *PremiumHandler) HandleCancelSubscription(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	if h.billing == nil {
		return subscriptionError(billing.ErrSubscriptionNotFound)
	}

	if err := h.billing.CancelSubscription(c.UserContext(), session.UserID, c.Params("subscriptionID")); err != nil {
		return subscriptionError(err)
	}
	return c.JSON(wire.SubscriptionActionResponseWire{Success: true})
}

func (h *PremiumHandler) HandleResumeSubscription(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	if h.billing == nil {
		return subscriptionError(billing.ErrSubscriptionNotFound)
	}

	if err := h.billing.ResumeSubscription(c.UserContext(), session.UserID, c.Params("subscriptionID")); err != nil {
		return subscriptionError(err)
	}
	return c.JSON(wire.SubscriptionActionResponseWire{Success: true})
}

func (h *PremiumHandler) HandleUpdatePaymentMethod(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)
	if h.billing == nil {
		return subscriptionError(billing.ErrSubscriptionNotFound)
	}

	txnID, err := h.billing.PaymentMethodTransaction(c.UserContext(), session.UserID, c.Params("subscriptionID"))
	if err != nil {
		return subscriptionError(err)
	}
	return c.JSON(wire.CreateCheckoutResponseWire{
		Success: true,
		Data:    wire.CreateCheckoutResponseDataWire{TransactionID: txnID},
	})
}

// subscriptionError turns the billing manager's errors into what the user sees.
func subscriptionError(err error) error {
	switch {
	case errors.Is(err, billing.ErrSubscriptionNotFound):
		return handlers.NotFound("subscription_not_found", "Subscription not found.")
	case errors.Is(err, billing.ErrSubscriptionNotChangeable):
		return handlers.BadRequest("subscription_not_changeable", "This subscription can't be changed right now. If it's going to end, keep it first. If a payment failed, update the payment method.")
	case errors.Is(err, billing.ErrSamePlan):
		return handlers.BadRequest("same_plan", "The subscription already has this plan.")
	case errors.Is(err, billing.ErrNotAPlan):
		return handlers.BadRequest("unknown_price", "The subscription can't be changed to this plan.")
	}

	var apiErr *paddle.APIError
	if errors.As(err, &apiErr) && apiErr.Status < 500 {
		slog.Warn("Paddle refused a subscription change", slog.String("code", apiErr.Code), slog.String("detail", apiErr.Detail))
		return handlers.BadRequest("paddle_refused", "Paddle couldn't make this change right now. Try again in a few minutes.")
	}
	return err
}
