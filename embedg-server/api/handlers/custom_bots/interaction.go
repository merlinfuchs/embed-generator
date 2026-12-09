package custom_bots

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/handler"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/embedg/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

func (h *CustomBotsHandler) HandleCustomBotInteraction(c *fiber.Ctx) error {
	customBotID := c.Params("customBotID")

	customBot, err := h.customBotManager.GetCustomBot(c.UserContext(), customBotID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("unknown_bot", "Custom bot not found")
		}
		return err
	}

	if !verifyInteractionSignaure(c, customBot.PublicKey) {
		return handlers.Unauthorized("invalid_signature", "Invalid signature")
	}

	interaction, err := discord.UnmarshalInteraction(c.Body())
	if err != nil {
		return err
	}

	if interaction.ApplicationID() != customBot.ApplicationID {
		return fmt.Errorf("application id mismatch")
	}

	err = h.customBotManager.SetCustomBotHandledFirstInteraction(c.UserContext(), customBotID)
	if err != nil {
		slog.Error("Failed to set custom bot handled first interaction", slog.Any("error", err))
	}

	if interaction.Type() == discord.InteractionTypePing {
		return c.JSON(discord.InteractionResponse{
			Type: discord.InteractionResponseTypePong,
		})
	}

	handle := false
	switch i := interaction.(type) {
	case discord.ComponentInteraction:
		if strings.HasPrefix(i.Data.CustomID(), "action:") {
			handle = true
		}
	case discord.ApplicationCommandInteraction:
		handle = true
	case discord.ModalSubmitInteraction:
		if strings.HasPrefix(i.Data.CustomID, actions.FormCustomIDPrefix) {
			handle = true
		}
	}

	if handle {
		if h.planPaused(c, customBot, interaction.GuildID()) {
			return c.JSON(discord.InteractionResponse{
				Type: discord.InteractionResponseTypeCreateMessage,
				Data: discord.MessageCreate{
					Content: "This bot is paused because this server no longer has Embed Generator Premium. Ask a server admin to renew Premium.",
					Flags:   discord.MessageFlagEphemeral,
				},
			})
		}

		responder := handlers.NewInteractionResponder()
		client := rest.ClientForToken(customBot.Token)
		ri := handler.NewInteraction(interaction, client, responder.Respond)

		go func() {
			// Nothing recovers a panic in here, and an interaction is something any member of the
			// guild can trigger.
			defer func() {
				if r := recover(); r != nil {
					slog.Error(
						"Panic while handling custom bot interaction",
						slog.String("custom_bot_id", customBotID),
						slog.Any("panic", r),
					)
				}
			}()

			err := h.actionHandler.HandleActionInteraction(client, ri)
			if err != nil {
				slog.Error("Failed to handle action interaction", slog.Any("error", err))
			}
		}()

		return responder.Wait(c)
	} else {
		return c.SendStatus(fiber.StatusBadRequest)
	}
}

func verifyInteractionSignaure(c *fiber.Ctx, publicKey string) bool {
	key, err := hex.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return false
	}

	headers := c.GetReqHeaders()

	signature := headers["X-Signature-Ed25519"]
	if signature == "" {
		return false
	}

	sig, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	if len(sig) != ed25519.SignatureSize {
		return false
	}

	timestamp := headers["X-Signature-Timestamp"]
	if timestamp == "" {
		return false
	}

	var msg bytes.Buffer
	msg.WriteString(timestamp)
	msg.Write(c.Body())

	return ed25519.Verify(key, msg.Bytes(), sig)
}

// planPaused reports whether the interaction's server has lost the plan for its custom bot. Two
// servers can use the same bot, and Discord sends both their interactions to the endpoint of one.
func (h *CustomBotsHandler) planPaused(c *fiber.Ctx, endpointBot *model.CustomBot, guildID *common.ID) bool {
	if guildID == nil || *guildID == endpointBot.GuildID {
		return endpointBot.PlanPaused
	}

	guildBot, err := h.customBotManager.GetCustomBotByGuildID(c.UserContext(), *guildID)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			slog.Error("Failed to get custom bot of interaction guild", slog.Any("error", err))
		}
		return endpointBot.PlanPaused
	}
	if guildBot.ApplicationID != endpointBot.ApplicationID {
		return endpointBot.PlanPaused
	}
	return guildBot.PlanPaused
}
