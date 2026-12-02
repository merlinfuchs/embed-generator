package paddle

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/billing"
	"github.com/merlinfuchs/embed-generator/embedg-server/paddle"
)

type PaddleHandler struct {
	webhookSecret string
	billing       *billing.BillingManager
}

func New(webhookSecret string, billing *billing.BillingManager) *PaddleHandler {
	return &PaddleHandler{
		webhookSecret: webhookSecret,
		billing:       billing,
	}
}

// HandleWebhook applies Paddle's notifications. Any status other than 2xx makes Paddle retry, so
// a failure to store an event answers 500.
func (h *PaddleHandler) HandleWebhook(c *fiber.Ctx) error {
	// The signature covers the exact bytes Paddle sent.
	body := c.Request().Body()

	if err := paddle.VerifySignature(c.Get("Paddle-Signature"), body, h.webhookSecret, time.Now()); err != nil {
		return handlers.Unauthorized("invalid_signature", "Invalid webhook signature")
	}

	var event paddle.Event
	if err := json.Unmarshal(body, &event); err != nil {
		return handlers.BadRequest("invalid_event", "Invalid webhook event")
	}

	if err := h.billing.HandleEvent(c.UserContext(), event); err != nil {
		slog.Error(
			"Failed to handle Paddle event",
			slog.String("event_id", event.EventID),
			slog.String("event_type", event.EventType),
			slog.Any("error", err),
		)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.SendStatus(fiber.StatusOK)
}
