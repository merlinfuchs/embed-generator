package send_message

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/vincent-petithory/dataurl"
	"gopkg.in/guregu/null.v4"
)

func (h *SendMessageHandler) HandleRestoreMessageFromChannel(c *fiber.Ctx, req wire.MessageRestoreFromChannelRequestWire) error {
	if _, err := h.accessManager.CheckChannelAccessForRequestInGuild(c, req.ChannelID, req.GuildID, model.CapabilityAny); err != nil {
		return err
	}

	// We don't use a webhook here because we don't need to, but this means that some restored messages can't actually be edited
	msg, err := h.rest.GetMessage(req.ChannelID, req.MessageID, rest.WithCtx(c.UserContext()))
	if err != nil {
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMessage) {
			return handlers.NotFound("unknown_message", "The message to restore does not exist.")
		}
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeMissingAccess) {
			return handlers.Forbidden("missing_access", "The bot doesn't have access to read messages from this channel.")
		}
		return fmt.Errorf("Failed to get message: %w", err)
	}

	components, err := h.actionParser.UnparseMessageComponents(msg.Components)
	if err != nil {
		return fmt.Errorf("Failed to unparse message components: %w", err)
	}

	actionSets, err := h.actionParser.RetrieveActionsForMessage(c.UserContext(), req.MessageID)
	if err != nil {
		return fmt.Errorf("Failed to retrieve actions for message: %w", err)
	}

	return restoreResponse(c, &actions.MessageWithActions{
		Content:    msg.Content,
		Username:   msg.Author.Username,
		AvatarURL:  msg.Author.EffectiveAvatarURL(discord.WithSize(512)),
		Embeds:     actions.EmbedsFromDiscord(msg.Embeds),
		Components: components,
		Poll:       actions.PollFromMessage(msg.Poll, msg.CreatedAt),
		Actions:    actionSets,
		Flags:      msg.Flags,
	}, msg.Attachments)
}

func (h *SendMessageHandler) HandleRestoreMessageFromWebhook(c *fiber.Ctx, req wire.MessageRestoreFromWebhookRequestWire) error {
	if req.WebhookPlatform == wire.WebhookPlatformFluxer {
		return h.restoreFromFluxerWebhook(c, req)
	}

	reqOpts := []rest.RequestOpt{
		rest.WithCtx(c.UserContext()),
	}
	if req.ThreadID.Valid {
		reqOpts = append(reqOpts, rest.WithQueryParam("thread_id", req.ThreadID.String))
	}

	msg, err := h.rest.GetWebhookMessage(req.WebhookID, req.WebhookToken, req.MessageID, reqOpts...)
	if err != nil {
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownWebhook) {
			return handlers.NotFound("unknown_webhook", "The webhook does not exist.")
		}
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMessage) {
			return handlers.NotFound("unknown_message", "The message to restore does not exist.")
		}
		return err
	}

	components, err := h.actionParser.UnparseMessageComponents(msg.Components)
	if err != nil {
		return fmt.Errorf("Failed to unparse message components: %w", err)
	}

	// Webhooks only send link buttons and layout components, so there are no actions to restore.
	return restoreResponse(c, &actions.MessageWithActions{
		Content:    msg.Content,
		Username:   msg.Author.Username,
		AvatarURL:  msg.Author.EffectiveAvatarURL(discord.WithSize(512)),
		Embeds:     actions.EmbedsFromDiscord(msg.Embeds),
		Components: components,
		Poll:       actions.PollFromMessage(msg.Poll, msg.CreatedAt),
		Flags:      msg.Flags,
	}, msg.Attachments)
}

// restoreResponse sends the message back to the editor, with the attachments it can download.
func restoreResponse(c *fiber.Ctx, data *actions.MessageWithActions, attachments []discord.Attachment) error {
	// The other flags describe the message as it is now, like embeds the user hid in Discord. Kept,
	// they would go out with every message sent from the draft and hide its embeds too.
	data.Flags &= discord.MessageFlagIsComponentsV2

	rawData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("Failed to marshal message data: %w", err)
	}

	return c.JSON(wire.MessageRestoreResponseWire{
		Success: true,
		Data: wire.MessageRestoreResponseDataWire{
			Data:        rawData,
			Attachments: downloadMessageAttachments(attachments),
		},
	})
}

func downloadMessageAttachments(attachments []discord.Attachment) (files []*wire.MessageAttachmentWire) {
	filesC := make(chan *wire.MessageAttachmentWire)

	// TODO: can this block forever?

	for _, attachment := range attachments {
		go func(attachment discord.Attachment) {
			if attachment.Size > 8*1024*1024 {
				filesC <- nil
				return
			}

			// We don't know what to do with attachments without a content type
			if attachment.ContentType == nil {
				filesC <- nil
				return
			}

			resp, err := http.Get(attachment.URL)
			if err != nil {
				filesC <- nil
				return
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				filesC <- nil
				return
			}

			parts := strings.Split(*attachment.ContentType, "/")
			if len(parts) != 2 {
				filesC <- nil
				return
			}

			dataURL := dataurl.New(body, *attachment.ContentType)
			filesC <- &wire.MessageAttachmentWire{
				Name:        attachment.Filename,
				Description: null.String{},
				DataURL:     dataURL.String(),
				Size:        attachment.Size,
			}
		}(attachment)
	}

	for i := 0; i < len(attachments); i++ {
		file := <-filesC
		if file == nil {
			continue
		}
		files = append(files, file)
	}

	return
}
