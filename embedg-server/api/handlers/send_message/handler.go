package send_message

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/webhook"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"github.com/vincent-petithory/dataurl"
)

type SendMessageHandler struct {
	rest           rest.Rest
	fluxer         *fluxerClient
	guildState     *guildstate.Provider
	kvEntryStore   store.KVEntryStore
	webhookManager *webhook.WebhookManager
	accessManager  *access.AccessManager
	actionParser   *parser.ActionParser
	planStore      store.PlanStore
	auditLog       *audit.Logger
}

func New(
	rest rest.Rest,
	guildState *guildstate.Provider,
	kvEntryStore store.KVEntryStore,
	webhookManager *webhook.WebhookManager,
	accessManager *access.AccessManager,
	actionParser *parser.ActionParser,
	planStore store.PlanStore,
	auditLog *audit.Logger,
) *SendMessageHandler {
	return &SendMessageHandler{
		rest:           rest,
		fluxer:         newFluxerClient(fluxerAPIURL),
		guildState:     guildState,
		kvEntryStore:   kvEntryStore,
		webhookManager: webhookManager,
		accessManager:  accessManager,
		actionParser:   actionParser,
		planStore:      planStore,
		auditLog:       auditLog,
	}
}

func (h *SendMessageHandler) HandleSendMessageToChannel(c *fiber.Ctx, req wire.MessageSendToChannelRequestWire) error {
	session := c.Locals("session").(*session.Session)

	channel, err := h.accessManager.CheckChannelAccessForRequestInGuild(c, req.ChannelID, req.GuildID, model.CapabilitySendMessages)
	if err != nil {
		return err
	}

	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), channel.GuildID())
	if err != nil {
		return fmt.Errorf("could not get plan features: %w", err)
	}

	data := &actions.MessageWithActions{}
	err = json.Unmarshal([]byte(req.Data), data)
	if err != nil {
		return invalidMessage(err)
	}

	if err := checkMessageLimits(data, features); err != nil {
		return err
	}

	if data.Variables == actions.VariablesExpr {
		internalErr, err := variables.FillChannelMessage(c.UserContext(), h.guildState, channel.GuildID(), req.ChannelID, channel, data)
		if internalErr != nil {
			return fmt.Errorf("failed to fill in message variables: %w", internalErr)
		}
		if err != nil {
			return handlers.BadRequest("invalid_variables", fmt.Sprintf("The message is too long after filling in its variables: %v", err))
		}
	} else {
		templateSource := template.NewSource(c.UserContext(), h.guildState)
		templates := template.NewContext(
			"SEND_MESSAGE", features.MaxTemplateOps,
			template.NewGuildProvider(templateSource, channel.GuildID(), nil),
			template.NewChannelProvider(templateSource, req.ChannelID, channel),
			template.NewKVProvider(templateSource, channel.GuildID(), h.kvEntryStore, features.MaxKVKeys),
		)

		// Unless a lookup behind it failed, a template that fails here is the user's to fix, like
		// using .Interaction in a message that isn't sent in response to one.
		err = templates.ParseAndExecuteMessage(data)
		if err != nil {
			if internalErr := templateSource.Err(); internalErr != nil {
				return fmt.Errorf("failed to render message template: %w", internalErr)
			}
			return handlers.BadRequest("invalid_template", fmt.Sprintf("Failed to render a variable in the message: %v", err))
		}
	}

	params := discord.WebhookMessageCreate{
		Username:        data.Username,
		AvatarURL:       data.AvatarURL,
		ThreadName:      req.ThreadName.String,
		AllowedMentions: data.AllowedMentions,
		Flags:           data.Flags,
	}
	if !data.ComponentsV2Enabled() {
		params.Content = data.Content
		params.Embeds = data.DiscordEmbeds(actions.SendTime(req.MessageID))
		params.TTS = data.TTS
	}

	params.Poll, err = data.PollForSend(req.MessageID.Valid)
	if err != nil {
		return handlers.BadRequest("invalid_poll", fmt.Sprintf("Invalid poll: %v", err))
	}
	if params.Poll != nil && len(req.Attachments) > 0 {
		return pollWithAttachmentsError
	}

	if err := checkAttachmentCount(req.Attachments, req.KeepAttachmentIDs, req.MessageID.Valid); err != nil {
		return err
	}
	params.Files, err = decodeAttachments(req.Attachments)
	if err != nil {
		return err
	}

	params.Components, err = h.actionParser.ParseMessageComponents(data.Components, true)
	if err != nil {
		return handlers.BadRequest("invalid_actions", err.Error())
	}

	// Derived before sending, so a failure doesn't leave a sent message without its actions.
	member, err := h.accessManager.GetMemberForUser(c.UserContext(), session, req.GuildID)
	if err != nil {
		return fmt.Errorf("Failed to get member: %w", err)
	}

	permContext, err := h.actionParser.DerivePermissionsForActions(c.UserContext(), *member, req.GuildID, req.ChannelID)
	if err != nil {
		return fmt.Errorf("Failed to create permission context: %w", err)
	}

	var msg *discord.Message
	if req.MessageID.Valid {
		msg, err = h.webhookManager.UpdateMessageInChannel(c.UserContext(), req.ChannelID, req.MessageID.ID, discord.WebhookMessageUpdate{
			Content:         &params.Content,
			Embeds:          &params.Embeds,
			Components:      &params.Components,
			AllowedMentions: params.AllowedMentions,
			Attachments:     editAttachments(req.KeepAttachmentIDs, params.Files),
			Files:           params.Files,
			Flags:           data.EditFlags(),
		})
	} else {
		msg, err = h.webhookManager.SendMessageToChannel(c.UserContext(), req.ChannelID, params)
	}
	if err != nil {
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMessage) {
			return handlers.NotFound("unknown_message", "The message to edit does not exist.")
		}
		if editsComponentsV2ToLegacy(err) {
			return componentsV2EditError
		}
		return fmt.Errorf("Failed to send or edit message: %w", err)
	}
	h.auditLog.Log(c.UserContext(), audit.MessageEntry(req.GuildID, session.UserID, req.MessageID.Valid, msg, model.MessageSourceDashboard))

	err = h.actionParser.CreateActionsForMessage(c.UserContext(), data, permContext, msg.ID, false)
	if err != nil {
		slog.Error("failed to create actions for message", slog.Any("error", err))
		return err
	}

	return c.JSON(wire.MessageSendResponseWire{
		Success: true,
		Data: wire.MessageSendResponseDataWire{
			MessageID: msg.ID,
			ChannelID: msg.ChannelID,
		},
	})
}

func (h *SendMessageHandler) HandleSendMessageToWebhook(c *fiber.Ctx, req wire.MessageSendToWebhookRequestWire) error {
	data := &actions.MessageWithActions{}
	err := json.Unmarshal([]byte(req.Data), data)
	if err != nil {
		return invalidMessage(err)
	}

	if req.WebhookPlatform == wire.WebhookPlatformFluxer {
		return h.sendToFluxerWebhook(c, req, data)
	}

	params := discord.WebhookMessageCreate{
		Username:        data.Username,
		AvatarURL:       data.AvatarURL,
		AllowedMentions: data.AllowedMentions,
		Flags:           data.Flags,
	}
	if !data.ComponentsV2Enabled() {
		params.Content = data.Content
		params.Embeds = data.DiscordEmbeds(actions.SendTime(req.MessageID))
		params.TTS = data.TTS
	}

	params.Poll, err = data.PollForSend(req.MessageID.Valid)
	if err != nil {
		return handlers.BadRequest("invalid_poll", fmt.Sprintf("Invalid poll: %v", err))
	}
	if params.Poll != nil && len(req.Attachments) > 0 {
		return pollWithAttachmentsError
	}

	// Only the bot can handle interactive components, but webhooks send the rest. Checked before
	// the attachments are decoded, as the request fails either way.
	params.Components, err = h.actionParser.ParseMessageComponents(data.Components, false)
	if errors.Is(err, parser.ErrInteractiveNotAllowed) {
		return handlers.BadRequest("invalid_components", "Buttons with actions and select menus only work when the bot sends the message. Select a server and channel instead of a webhook.")
	}
	if err != nil {
		return handlers.BadRequest("invalid_components", err.Error())
	}

	if err := checkAttachmentCount(req.Attachments, req.KeepAttachmentIDs, req.MessageID.Valid); err != nil {
		return err
	}
	params.Files, err = decodeAttachments(req.Attachments)
	if err != nil {
		return err
	}

	var msg *discord.Message
	if req.MessageID.Valid {
		msg, err = h.rest.UpdateWebhookMessage(
			common.DefinitelyID(req.WebhookID),
			req.WebhookToken,
			req.MessageID.ID,
			discord.WebhookMessageUpdate{
				Content:         &params.Content,
				Embeds:          &params.Embeds,
				Components:      &params.Components,
				AllowedMentions: params.AllowedMentions,
				Attachments:     editAttachments(req.KeepAttachmentIDs, params.Files),
				Files:           params.Files,
				Flags:           data.EditFlags(),
			},
			rest.UpdateWebhookMessageParams{
				ThreadID:       req.ThreadID.ID,
				WithComponents: true,
			},
		)
	} else {
		msg, err = h.rest.CreateWebhookMessage(
			common.DefinitelyID(req.WebhookID),
			req.WebhookToken,
			params,
			rest.CreateWebhookMessageParams{
				Wait:           true,
				ThreadID:       req.ThreadID.ID,
				WithComponents: true,
			},
		)
	}
	if err != nil {
		if common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownWebhook) {
			return handlers.NotFound("unknown_webhook", "The webhook does not exist.")
		}
		if editsComponentsV2ToLegacy(err) {
			return componentsV2EditError
		}
		return err
	}

	return c.JSON(wire.MessageSendResponseWire{
		Success: true,
		Data: wire.MessageSendResponseDataWire{
			MessageID: msg.ID,
			ChannelID: msg.ChannelID,
		},
	})
}

func decodeAttachments(attachments []*wire.MessageAttachmentWire) ([]*discord.File, error) {
	files := make([]*discord.File, 0, len(attachments))
	for _, attachment := range attachments {
		dataURL, err := dataurl.DecodeString(attachment.DataURL)
		if err != nil {
			return nil, handlers.BadRequest("invalid_attachments", "Failed to parse attachment data URL")
		}

		files = append(files, &discord.File{
			Name: attachment.Name,
			// ContentType: dataURL.ContentType(),
			Reader: bytes.NewReader(dataURL.Data),
		})
	}
	return files, nil
}

// editAttachments lists every file the edited message ends up with: the kept ones by their ID and
// the uploaded ones by their index. Without the list Discord keeps all files the message had and
// adds the uploaded ones, so restoring and editing a message doubled its files and a file removed
// in the editor stayed on the message. An empty list removes them all.
//
// disgo adds the files that have a description or are spoilers to the list itself, which the
// editor's attachments never are.
func editAttachments(keep []common.ID, files []*discord.File) *[]discord.AttachmentUpdate {
	attachments := make([]discord.AttachmentUpdate, 0, len(keep)+len(files))
	for _, id := range keep {
		attachments = append(attachments, discord.NewAttachmentKeep(id))
	}
	for i := range files {
		attachments = append(attachments, discord.NewAttachmentCreate(i))
	}
	return &attachments
}

// maxAttachments is the most files Discord allows on a message.
const maxAttachments = 10

// checkAttachmentCount fails when the message would end up with more files than Discord allows.
// The kept files only stay on an edit.
func checkAttachmentCount(attachments []*wire.MessageAttachmentWire, keep []common.ID, editing bool) error {
	count := len(attachments)
	if editing {
		count += len(keep)
	}
	if count > maxAttachments {
		return handlers.BadRequest(
			"too_many_attachments",
			fmt.Sprintf("A message can have at most %d attachments, and this one would have %d. Remove some in the editor and try again.", maxAttachments, count),
		)
	}
	return nil
}

// Discord rejects any file on a message with a poll, with INVALID_POLL_ATTACHMENTS.
var pollWithAttachmentsError = handlers.BadRequest(
	"invalid_poll",
	"Discord doesn't allow attachments when you send a message with a poll. Remove the attachments or the poll, or send the files in a message of their own.",
)

var componentsV2EditError = handlers.BadRequest(
	"components_v2_edit",
	"This message uses Components V2, which Discord doesn't let an edit turn off again. Enable Components V2 in the editor, or send it as a new message.",
)

// editsComponentsV2ToLegacy reports whether Discord refused an edit because it sends content or
// embeds to a message that is already Components V2, or takes the flag away from it.
func editsComponentsV2ToLegacy(err error) bool {
	var restErr *rest.Error
	return errors.As(err, &restErr) &&
		(bytes.Contains(restErr.Errors, []byte("MESSAGE_CANNOT_USE_LEGACY_FIELDS_WITH_COMPONENTS_V2")) ||
			bytes.Contains(restErr.Errors, []byte("MESSAGE_CANNOT_REMOVE_COMPONENTS_V2_FLAG")))
}

func checkMessageLimits(data *actions.MessageWithActions, features model.PlanFeatures) error {
	for _, actionSet := range data.Actions {
		if err := handlers.CheckActionSetLimit(actionSet, features); err != nil {
			return err
		}
	}

	return handlers.CheckMessageUserTargets(data.Actions, data.Components)
}

// invalidMessage turns a message that doesn't decode into a 400 that says why.
func invalidMessage(err error) error {
	return handlers.BadRequest("invalid_message", fmt.Sprintf("Invalid message: %v", err))
}
