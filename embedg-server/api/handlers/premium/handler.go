package premium

import (
	"context"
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
	PaddleEnvironment string
	PaddleClientToken string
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

	res := make([]wire.PremiumPlanWire, 0, len(plans)+1)
	res = append(res, wire.PremiumPlanWire{GetPremiumPlanFeaturesResponseDataWire: planFeaturesToWire("", h.planStore.GetFreePlanFeatures())})
	for _, plan := range plans {
		p := wire.PremiumPlanWire{GetPremiumPlanFeaturesResponseDataWire: planFeaturesToWire(plan.Name, plan.Features)}
		if h.billing != nil {
			prices := h.planStore.GetPaddlePrices(plan.Name)
			p.PaddlePriceID, p.PaddleYearlyPriceID, p.PaddleLifetimePriceID = prices.Monthly, prices.Yearly, prices.Lifetime
		}
		res = append(res, p)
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
		MaxStickyMessages:            features.MaxStickyMessages,
		MaxEventTriggers:             features.MaxEventTriggers,
		MaxForms:                     features.MaxForms,
		MaxTemplateOps:               features.MaxTemplateOps,
		MaxKVKeys:                    features.MaxKVKeys,
		AuditLogDays:                 features.AuditLogVisibleDays(),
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

// attributionPriceID is the Paddle price of the embed link attribution removal, or empty.
func (h *PremiumHandler) attributionPriceID() string {
	if plan := h.planStore.GetPlanByID(model.EmbedLinkAttributionPlanID); plan != nil {
		return plan.PaddlePriceID
	}
	return ""
}

func (h *PremiumHandler) HandleGetCheckoutConfig(c *fiber.Ctx) error {
	res := wire.CheckoutConfigWire{}
	if h.billing != nil {
		res = wire.CheckoutConfigWire{
			Enabled:                     true,
			Environment:                 h.checkoutConfig.PaddleEnvironment,
			ClientToken:                 h.checkoutConfig.PaddleClientToken,
			EmbedLinkAttributionPriceID: h.attributionPriceID(),
		}
	}

	return c.JSON(wire.GetCheckoutConfigResponseWire{
		Success: true,
		Data:    res,
	})
}

// HandleCreateCheckout creates the Paddle transaction for buying a plan on the website. The server
// decides who gets the plan, so the checkout can't be pointed at another user or a server the user
// can't manage. Only registered while Paddle is on, like the handlers below that use h.billing.
func (h *PremiumHandler) HandleCreateCheckout(c *fiber.Ctx, req wire.CreateCheckoutRequestWire) error {
	session := c.Locals("session").(*session.Session)

	// Paying for a server's plan only adds to it, so any access to the server is enough.
	if req.GuildID.Valid {
		if err := h.am.CheckGuildAccessForRequest(c, req.GuildID.ID, model.CapabilityAny); err != nil {
			return err
		}
	}

	txnID, err := h.billing.CreateCheckout(c.UserContext(), session.UserID, req.GuildID, req.PriceID)
	if err != nil {
		return checkoutError(err)
	}

	return c.JSON(wire.CreateCheckoutResponseWire{
		Success: true,
		Data:    wire.CreateCheckoutResponseDataWire{TransactionID: txnID},
	})
}

func checkoutError(err error) error {
	var active *billing.PlanActiveError
	switch {
	case errors.Is(err, billing.ErrUnknownPrice):
		return handlers.BadRequest("unknown_price", "This plan can't be bought on the website. You can buy it in Discord's store instead.")
	case errors.Is(err, billing.ErrGuildRequired):
		return handlers.BadRequest("guild_required", "Pick the server to buy the plan for at the top of the sidebar.")
	case errors.Is(err, billing.ErrAlreadyOwned):
		return handlers.BadRequest("already_owned", "Your Embed Links already leave out the \"Link preview from message.style\" line.")
	case errors.As(err, &active):
		return handlers.BadRequest("plan_already_active", fmt.Sprintf("This server already has %s.", active.Plan))
	case errors.Is(err, billing.ErrSubscriptionExists):
		return handlers.BadRequest("subscription_exists", "This server already has a subscription from the website. Whoever bought it can switch its plan on the Premium page, or cancel it to buy a lifetime plan instead.")
	}
	return err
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
			var yearly bool
			if plan := h.planStore.GetPlanByPaddlePriceID(sub.PriceID); plan != nil {
				planName = plan.Name
				yearly = sub.PriceID == plan.PaddleYearlyPriceID
			}
			res = append(res, wire.PremiumSubscriptionWire{
				ID:                  sub.ID,
				GuildID:             sub.GuildID,
				Plan:                planName,
				Yearly:              yearly,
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
	return h.subscriptionAction(c, func(ctx context.Context, userID common.ID, id string) error {
		return h.billing.ChangePlan(ctx, userID, id, req.PriceID)
	})
}

func (h *PremiumHandler) HandleCancelSubscription(c *fiber.Ctx) error {
	return h.subscriptionAction(c, h.billing.CancelSubscription)
}

func (h *PremiumHandler) HandleResumeSubscription(c *fiber.Ctx) error {
	return h.subscriptionAction(c, h.billing.ResumeSubscription)
}

func (h *PremiumHandler) subscriptionAction(c *fiber.Ctx, action func(ctx context.Context, userID common.ID, id string) error) error {
	session := c.Locals("session").(*session.Session)

	if err := action(c.UserContext(), session.UserID, c.Params("subscriptionID")); err != nil {
		return subscriptionError(err)
	}
	return c.JSON(wire.SubscriptionActionResponseWire{Success: true})
}

func (h *PremiumHandler) HandleUpdatePaymentMethod(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)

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
		return handlers.NotFound("subscription_not_found", "This subscription wasn't found. Only the person who bought it can change it.")
	case errors.Is(err, billing.ErrSubscriptionNotChangeable):
		return handlers.BadRequest("subscription_not_changeable", "This subscription can't be changed right now. If it's going to end, keep it first. If a payment failed, update the payment method.")
	case errors.Is(err, billing.ErrSamePlan):
		return handlers.BadRequest("same_plan", "This server already has this plan.")
	case errors.Is(err, billing.ErrNotAPlan):
		return handlers.BadRequest("unknown_price", "A subscription can only switch between Premium and Ultimate.")
	}

	var apiErr *paddle.APIError
	if errors.As(err, &apiErr) && apiErr.Status < 500 {
		slog.Warn("Paddle refused a subscription change", slog.String("code", apiErr.Code), slog.String("detail", apiErr.Detail))
		return handlers.BadRequest("paddle_refused", "Paddle couldn't make this change right now. Try again in a few minutes.")
	}
	return err
}
