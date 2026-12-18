package send_message

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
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

	restored := &actions.MessageWithActions{
		Content:    msg.Content,
		Username:   msg.Author.Username,
		AvatarURL:  msg.Author.EffectiveAvatarURL(discord.WithSize(512)),
		Embeds:     actions.EmbedsFromDiscord(msg.Embeds),
		Components: components,
		Poll:       actions.PollFromMessage(msg.Poll, msg.CreatedAt),
		Actions:    actionSets,
		Flags:      msg.Flags,
		Variables:  actions.VariablesOfActionSets(actionSets),
	}
	if restored.Variables == actions.VariablesExpr {
		// The texts are what was sent, which has to send the same again.
		variables.EscapeMessage(restored)
	}
	return restoreResponse(c, restored, msg.Attachments, true)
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
	}, msg.Attachments, true)
}

// restoreResponse sends the message back to the editor, with the attachments it can download.
// editReplacesFiles is set for messages whose edits replace their files. Then the message points
// at the downloaded files by name, and the files it can't download are listed so an edit keeps
// them. Fluxer's edits leave the files as they are, so its messages keep their URLs and there is
// nothing to keep.
func restoreResponse(c *fiber.Ctx, data *actions.MessageWithActions, attachments []discord.Attachment, editReplacesFiles bool) error {
	// The other flags describe the message as it is now, like it being silent. Hidden link previews
	// are kept so an edit doesn't show them again, but not on a message with embeds.
	data.Flags &= discord.MessageFlagIsComponentsV2 | discord.MessageFlagSuppressEmbeds
	data.ShowEmbeds()

	files, kept := downloadMessageAttachments(c.UserContext(), attachmentClient, attachments)
	if editReplacesFiles {
		linkDownloadedAttachments(data, attachments, kept)
	} else {
		kept = []*wire.MessageKeptAttachmentWire{}
	}

	rawData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("Failed to marshal message data: %w", err)
	}

	return c.JSON(wire.MessageRestoreResponseWire{
		Success: true,
		Data: wire.MessageRestoreResponseDataWire{
			Data:            rawData,
			Attachments:     files,
			KeptAttachments: kept,
		},
	})
}

// The most the editor takes per file and per message, see embedg-app/src/state/attachments.ts.
// Restored files go out again with the next send, so a file the editor wouldn't accept is left
// on Discord instead.
const (
	maxRestoredFileBytes  = 20 * 1024 * 1024
	maxRestoredTotalBytes = 24*1024*1024 + 512*1024
)

// attachmentClient downloads the files of a restored message. A CDN that stops answering fails
// the file instead of the request.
var attachmentClient = &http.Client{Timeout: 30 * time.Second}

// downloadMessageAttachments downloads the attachments of a message for the editor, in the order
// of the message. The ones that are too large or fail to download are returned as kept: they stay
// on the message when it's edited, as the editor doesn't have them to upload again.
func downloadMessageAttachments(ctx context.Context, client *http.Client, attachments []discord.Attachment) (files []*wire.MessageAttachmentWire, kept []*wire.MessageKeptAttachmentWire) {
	downloaded := make([]*wire.MessageAttachmentWire, len(attachments))

	var wg sync.WaitGroup
	total := 0
	for i, attachment := range attachments {
		// Decided in order, so it's the last files that are left when they don't all fit.
		if attachment.Size > maxRestoredFileBytes || total+attachment.Size > maxRestoredTotalBytes {
			continue
		}
		total += attachment.Size

		wg.Add(1)
		go func() {
			defer wg.Done()
			file, err := downloadAttachment(ctx, client, attachment)
			if err != nil {
				slog.Warn(
					"Failed to download attachment of restored message",
					slog.String("attachment_id", attachment.ID.String()),
					slog.Any("error", err),
				)
				return
			}
			downloaded[i] = file
		}()
	}
	wg.Wait()

	files = []*wire.MessageAttachmentWire{}
	kept = []*wire.MessageKeptAttachmentWire{}
	for i, attachment := range attachments {
		if downloaded[i] != nil {
			files = append(files, downloaded[i])
			continue
		}
		kept = append(kept, &wire.MessageKeptAttachmentWire{
			ID:   attachment.ID,
			Name: attachment.Filename,
			Size: attachment.Size,
		})
	}
	return files, kept
}

func downloadAttachment(ctx context.Context, client *http.Client, attachment discord.Attachment) (*wire.MessageAttachmentWire, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, attachment.URL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// An expired or deleted file is an error page, not the file.
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	// One byte over the limit tells a file that grew from one that fits.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRestoredFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxRestoredFileBytes {
		return nil, fmt.Errorf("file is larger than %d bytes", maxRestoredFileBytes)
	}

	mediaType, params := attachmentMediaType(attachment.ContentType)
	return &wire.MessageAttachmentWire{
		Name:        attachment.Filename,
		Description: null.String{},
		DataURL:     dataurl.New(body, mediaType, params...).String(),
		Size:        len(body),
	}, nil
}

// attachmentMediaType is the media type for the data URL and its parameters as pairs. Discord
// leaves out the type of files it doesn't recognize, and those are restored as plain files.
func attachmentMediaType(contentType *string) (string, []string) {
	if contentType != nil {
		mediaType, params, err := mime.ParseMediaType(*contentType)
		if err == nil && strings.Count(mediaType, "/") == 1 {
			pairs := make([]string, 0, len(params)*2)
			for k, v := range params {
				pairs = append(pairs, k, v)
			}
			return mediaType, pairs
		}
	}
	return "application/octet-stream", nil
}

// linkDownloadedAttachments replaces the URLs that point at a downloaded file of the message with
// attachment://<filename>. Discord returns its CDN URL where the message used attachment://, and an
// edit replaces the downloaded files with new uploads, so the CDN URL would point at a deleted file.
// Kept files stay on the message and keep their URLs. A name that more than one downloaded file has
// can't tell them apart, so those URLs are left as well.
func linkDownloadedAttachments(data *actions.MessageWithActions, attachments []discord.Attachment, kept []*wire.MessageKeptAttachmentWire) {
	keptIDs := make(map[common.ID]bool, len(kept))
	for _, k := range kept {
		keptIDs[k.ID] = true
	}

	nameCount := make(map[string]int, len(attachments))
	for _, a := range attachments {
		if !keptIDs[a.ID] {
			nameCount[a.Filename]++
		}
	}

	names := make(map[common.ID]string, len(attachments))
	for _, a := range attachments {
		if !keptIDs[a.ID] && nameCount[a.Filename] == 1 {
			names[a.ID] = a.Filename
		}
	}
	if len(names) == 0 {
		return
	}

	link := func(u *string) {
		if id, ok := discordAttachmentID(*u); ok {
			if name, ok := names[id]; ok {
				*u = "attachment://" + name
			}
		}
	}

	for i := range data.Embeds {
		e := &data.Embeds[i].Embed
		if e.Image != nil {
			link(&e.Image.URL)
		}
		if e.Thumbnail != nil {
			link(&e.Thumbnail.URL)
		}
		if e.Author != nil {
			link(&e.Author.IconURL)
		}
		if e.Footer != nil {
			link(&e.Footer.IconURL)
		}
	}

	var linkComponents func(components []actions.ComponentWithActions)
	linkComponents = func(components []actions.ComponentWithActions) {
		for i := range components {
			c := &components[i]
			if c.Media != nil {
				link(&c.Media.URL)
			}
			if c.File != nil {
				link(&c.File.URL)
			}
			for j := range c.Items {
				link(&c.Items[j].Media.URL)
				linkComponents(c.Items[j].Components)
			}
			if c.Accessory != nil && c.Accessory.Media != nil {
				link(&c.Accessory.Media.URL)
			}
			linkComponents(c.Components)
		}
	}
	linkComponents(data.Components)
}

// discordAttachmentID is the ID of the file a Discord CDN URL points at, like
// https://cdn.discordapp.com/attachments/<channel id>/<attachment id>/<filename>?ex=...
func discordAttachmentID(rawURL string) (common.ID, bool) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Host != "cdn.discordapp.com" && u.Host != "media.discordapp.net") {
		return 0, false
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "attachments" {
		return 0, false
	}
	id, err := common.ParseID(parts[2])
	if err != nil {
		return 0, false
	}
	return id, true
}
