package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	_ "embed"

	"log/slog"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

var ErrChannelNotFound = errors.New("channel not found")

// ErrMessageNotEditable marks a message Embed Generator can't edit, which trying again won't change.
var ErrMessageNotEditable = errors.New("message not editable")

// notEditable is a user error, so the API shows its message, that is also ErrMessageNotEditable.
func notEditable(message string) error {
	return fmt.Errorf("%w: %w", ErrMessageNotEditable, common.NewUserError(message))
}

// channel resolves a channel, reporting a channel the bot can no longer see as ErrChannelNotFound
// so callers can tell that apart from a failed request.
func (m *WebhookManager) channel(ctx context.Context, channelID common.ID) (discord.GuildChannel, error) {
	channel, err := m.guildState.Channel(ctx, channelID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrChannelNotFound
		}
		return nil, err
	}

	return channel, nil
}

// webhookChannel resolves the channel a webhook has to live on. Threads can't own webhooks, so
// messages to a thread go through the parent's webhook with a thread id.
func (m *WebhookManager) webhookChannel(ctx context.Context, channel discord.GuildChannel) (discord.GuildChannel, error) {
	if _, ok := channel.(discord.GuildThread); !ok {
		return channel, nil
	}

	parentID := channel.ParentID()
	if parentID == nil {
		return nil, fmt.Errorf("thread %s has no parent channel", channel.ID())
	}

	return m.channel(ctx, *parentID)
}

//go:embed logo-512.png
var logoFile []byte

func (m *WebhookManager) SendMessageToChannel(ctx context.Context, channelID common.ID, params discord.WebhookMessageCreate) (*discord.Message, error) {
	channel, err := m.channel(ctx, channelID)
	if err != nil {
		return nil, err
	}

	useCustomBot := false
	restClient, customBot, err := m.customBotManager.GetRestForGuild(ctx, channel.GuildID())
	if err != nil {
		return nil, fmt.Errorf("Failed to get custom bot: %w", err)
	} else if customBot != nil && params.Username == "" && params.AvatarURL == "" {
		useCustomBot = true
	} else if customBot != nil {
		if params.Username == "" {
			params.Username = customBot.UserName
		}
		if params.AvatarURL == "" {
			params.AvatarURL = common.DiscordAvatarURL(customBot.UserID, customBot.UserDiscriminator, customBot.UserAvatar.String)
		}
	}

	var newMessage *discord.Message

	if useCustomBot {
		newMessage, err = restClient.CreateMessage(channelID, discord.MessageCreate{
			Content:         params.Content,
			Embeds:          params.Embeds,
			TTS:             params.TTS,
			Components:      params.Components,
			Files:           params.Files,
			AllowedMentions: params.AllowedMentions,
			Flags:           params.Flags,
			Poll:            params.Poll,
		}, rest.WithCtx(ctx))
		if err != nil {
			return nil, fmt.Errorf("Failed to send message: %w", err)
		}
	} else {
		newMessage, err = m.sendWithWebhook(ctx, channel, restClient, customBot, params)
		if err != nil {
			return nil, err
		}
	}

	return newMessage, nil
}

func (m *WebhookManager) UpdateMessageInChannel(ctx context.Context, channelID common.ID, messageID common.ID, params discord.WebhookMessageUpdate) (*discord.Message, error) {
	channel, restClient, customBot, err := m.editContext(ctx, channelID)
	if err != nil {
		return nil, err
	}

	sender, err := messageSender(ctx, restClient, customBot, channelID, messageID)
	if err != nil {
		return nil, err
	}

	return m.updateAsSender(ctx, channel, restClient, customBot, messageID, sender, params)
}

// CrosspostMessage publishes a message in an announcement channel to the servers following it. The
// bot needs Manage Messages for messages it didn't send itself, like those sent through webhooks.
func (m *WebhookManager) CrosspostMessage(ctx context.Context, guildID common.ID, channelID common.ID, messageID common.ID) error {
	restClient, _, err := m.customBotManager.GetRestForGuild(ctx, guildID)
	if err != nil {
		return fmt.Errorf("Failed to get custom bot: %w", err)
	}

	_, err = restClient.CrosspostMessage(channelID, messageID, rest.WithCtx(ctx))
	if err != nil {
		return fmt.Errorf("Failed to crosspost message: %w", err)
	}
	return nil
}

// MessageSender finds who can edit a message: the webhook that sent it, or the custom bot when it
// sent the message itself, which is reported as an invalid id. It fetches the message, which
// Discord only allows with Read Message History, so callers that edit the same message again
// should keep the result and use UpdateMessageAsSender.
func (m *WebhookManager) MessageSender(ctx context.Context, channelID common.ID, messageID common.ID) (common.NullID, error) {
	_, restClient, customBot, err := m.editContext(ctx, channelID)
	if err != nil {
		return common.NullID{}, err
	}

	return messageSender(ctx, restClient, customBot, channelID, messageID)
}

// UpdateMessageAsSender edits a message whose sender MessageSender found.
func (m *WebhookManager) UpdateMessageAsSender(ctx context.Context, channelID common.ID, messageID common.ID, sender common.NullID, params discord.WebhookMessageUpdate) (*discord.Message, error) {
	channel, restClient, customBot, err := m.editContext(ctx, channelID)
	if err != nil {
		return nil, err
	}

	return m.updateAsSender(ctx, channel, restClient, customBot, messageID, sender, params)
}

func (m *WebhookManager) editContext(ctx context.Context, channelID common.ID) (discord.GuildChannel, rest.Rest, *model.CustomBot, error) {
	channel, err := m.channel(ctx, channelID)
	if err != nil {
		return nil, nil, nil, err
	}

	restClient, customBot, err := m.customBotManager.GetRestForGuild(ctx, channel.GuildID())
	if err != nil {
		return nil, nil, nil, fmt.Errorf("Failed to get custom bot: %w", err)
	}

	return channel, restClient, customBot, nil
}

func messageSender(ctx context.Context, restClient rest.Rest, customBot *model.CustomBot, channelID common.ID, messageID common.ID) (common.NullID, error) {
	msg, err := restClient.GetMessage(channelID, messageID, rest.WithCtx(ctx))
	if err != nil {
		return common.NullID{}, fmt.Errorf("Failed to get message from channel: %w", err)
	}

	if msg.WebhookID != nil {
		return common.NullID{ID: *msg.WebhookID, Valid: true}, nil
	}
	if customBot != nil && msg.Author.ID == customBot.UserID {
		return common.NullID{}, nil
	}
	return common.NullID{}, notEditable("Message wasn't sent by a webhook and can therefore not be edited.")
}

func (m *WebhookManager) updateAsSender(ctx context.Context, channel discord.GuildChannel, restClient rest.Rest, customBot *model.CustomBot, messageID common.ID, sender common.NullID, params discord.WebhookMessageUpdate) (*discord.Message, error) {
	if sender.Valid {
		return m.updateWithWebhook(ctx, channel, restClient, sender.ID, messageID, params)
	}

	// Sent by the custom bot itself, which may have been removed or replaced since.
	if customBot == nil {
		return nil, notEditable("Your custom bot sent this message, and it's paused or was removed. Renew Premium or set the bot up again to edit it.")
	}

	newMessage, err := restClient.UpdateMessage(channel.ID(), messageID, discord.MessageUpdate{
		Content:         params.Content,
		Embeds:          params.Embeds,
		Components:      params.Components,
		Files:           params.Files,
		AllowedMentions: params.AllowedMentions,
		Attachments:     params.Attachments,
		Flags:           params.Flags,
	}, rest.WithCtx(ctx))
	if err != nil {
		return nil, fmt.Errorf("Failed to edit message: %w", err)
	}
	return newMessage, nil
}

// DeleteMessage deletes a message Embed Generator sent. With the webhook that sent it that needs
// no permission in the channel. Otherwise, or if the webhook is gone, the bot deletes it itself.
func (m *WebhookManager) DeleteMessage(ctx context.Context, channelID common.ID, messageID common.ID, webhookID common.NullID) error {
	channel, restClient, _, err := m.editContext(ctx, channelID)
	if err != nil {
		return err
	}

	if webhookID.Valid {
		webhookChannel, err := m.webhookChannel(ctx, channel)
		if err != nil {
			return fmt.Errorf("Failed to get the webhook that was used to create the message: %w", err)
		}

		_, err = m.withCachedWebhook(editWebhookKey(webhookChannel.ID(), webhookID.ID), func() (*discord.IncomingWebhook, error) {
			return m.fetchWebhook(ctx, webhookChannel, webhookID.ID)
		}, func(webhook *discord.IncomingWebhook) (*discord.Message, error) {
			return nil, restClient.DeleteWebhookMessage(webhook.ID(), webhook.Token, messageID, threadID(webhook, channel), rest.WithCtx(ctx))
		})
		if err == nil || common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMessage) {
			return nil
		}
	}

	err = restClient.DeleteMessage(channel.ID(), messageID, rest.WithCtx(ctx))
	if err != nil && !common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownMessage) {
		return fmt.Errorf("Failed to delete message: %w", err)
	}
	return nil
}

var errWebhookMoved = errors.New("webhook was moved to another channel")

// sendWithWebhook sends through the channel's webhook of the sending application, creating one if
// there is none.
func (m *WebhookManager) sendWithWebhook(ctx context.Context, channel discord.GuildChannel, restClient rest.Rest, customBot *model.CustomBot, params discord.WebhookMessageCreate) (*discord.Message, error) {
	webhookChannel, err := m.webhookChannel(ctx, channel)
	if err != nil {
		return nil, fmt.Errorf("Failed to find webhook: %w", err)
	}

	if err := makeFilesRewindable(params.Files); err != nil {
		return nil, fmt.Errorf("Failed to read attachments: %w", err)
	}

	return m.withCachedWebhook(sendWebhookKey(webhookChannel.ID(), customBot), func() (*discord.IncomingWebhook, error) {
		webhook, err := m.fetchOrCreateWebhook(ctx, webhookChannel, restClient, customBot)
		if err != nil {
			return nil, fmt.Errorf("Failed to find webhook: %w", err)
		}
		return webhook, nil
	}, func(webhook *discord.IncomingWebhook) (*discord.Message, error) {
		if err := rewindFiles(params.Files); err != nil {
			return nil, fmt.Errorf("Failed to read attachments: %w", err)
		}

		msg, err := restClient.CreateWebhookMessage(webhook.ID(), webhook.Token, params, rest.CreateWebhookMessageParams{
			Wait:           true,
			ThreadID:       threadID(webhook, channel),
			WithComponents: true,
		}, rest.WithCtx(ctx))
		if err != nil {
			return nil, fmt.Errorf("Failed to send message: %w", err)
		}

		// A forum post lands in the thread it creates, so only other sends can be checked. Sends to a
		// thread of the webhook's old channel fail instead.
		if params.ThreadName == "" && msg.ChannelID != channel.ID() {
			if err := restClient.DeleteWebhookMessage(webhook.ID(), webhook.Token, msg.ID, 0, rest.WithCtx(ctx)); err != nil {
				slog.Error("Failed to delete message sent through a moved webhook", slog.Any("error", err))
			}
			return nil, errWebhookMoved
		}

		return msg, nil
	})
}

func (m *WebhookManager) updateWithWebhook(ctx context.Context, channel discord.GuildChannel, restClient rest.Rest, webhookID common.ID, messageID common.ID, params discord.WebhookMessageUpdate) (*discord.Message, error) {
	webhookChannel, err := m.webhookChannel(ctx, channel)
	if err != nil {
		return nil, fmt.Errorf("Failed to get the webhook that was used to create the message: %w", err)
	}

	if err := makeFilesRewindable(params.Files); err != nil {
		return nil, fmt.Errorf("Failed to read attachments: %w", err)
	}

	return m.withCachedWebhook(editWebhookKey(webhookChannel.ID(), webhookID), func() (*discord.IncomingWebhook, error) {
		webhook, err := m.fetchWebhook(ctx, webhookChannel, webhookID)
		if err != nil {
			return nil, fmt.Errorf("Failed to get the webhook that was used to create the message: %w", err)
		}
		return webhook, nil
	}, func(webhook *discord.IncomingWebhook) (*discord.Message, error) {
		if err := rewindFiles(params.Files); err != nil {
			return nil, fmt.Errorf("Failed to read attachments: %w", err)
		}

		msg, err := restClient.UpdateWebhookMessage(webhook.ID(), webhook.Token, messageID, params, rest.UpdateWebhookMessageParams{
			ThreadID:       threadID(webhook, channel),
			WithComponents: true,
		}, rest.WithCtx(ctx))
		if err != nil {
			return nil, fmt.Errorf("Failed to edit message: %w", err)
		}
		return msg, nil
	})
}

// withCachedWebhook runs use with the webhook cached under key, fetching it on a miss. A cached
// webhook can have been deleted or moved since, so when use fails like that it is dropped and use
// retried once with a fresh one.
func (m *WebhookManager) withCachedWebhook(key string, fetch func() (*discord.IncomingWebhook, error), use func(*discord.IncomingWebhook) (*discord.Message, error)) (*discord.Message, error) {
	if item := m.webhooks.Get(key); item != nil {
		msg, err := use(item.Value())
		if !isStaleWebhookError(err) {
			return msg, err
		}
		m.webhooks.Delete(key)
	}

	webhook, err := common.GetOrSet(&m.singleFlight, key, m.webhooks, fetch)
	if err != nil {
		return nil, err
	}
	return use(webhook)
}

// isStaleWebhookError reports failures a deleted or moved webhook causes: an unknown webhook or
// token, a thread that isn't in the webhook's new channel, or a new channel that is a forum and
// wants a thread.
func isStaleWebhookError(err error) bool {
	return errors.Is(err, errWebhookMoved) ||
		common.IsDiscordRestStatusCode(err, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound) ||
		common.IsDiscordRestErrorCode(err, rest.JSONErrorCodeUnknownChannel, rest.JSONErrorCodeWebhooksPostedToForumChannelsMustHaveThreadNameOrID)
}

// makeFilesRewindable buffers attachments that can't be read twice, as every attempt reads them.
func makeFilesRewindable(files []*discord.File) error {
	for _, file := range files {
		if _, ok := file.Reader.(io.Seeker); ok {
			continue
		}
		data, err := io.ReadAll(file.Reader)
		if err != nil {
			return err
		}
		file.Reader = bytes.NewReader(data)
	}
	return nil
}

// rewindFiles resets the attachments so a retry sends them again, not what the last attempt left.
func rewindFiles(files []*discord.File) error {
	for _, file := range files {
		if _, err := file.Reader.(io.Seeker).Seek(0, io.SeekStart); err != nil {
			return err
		}
	}
	return nil
}

// threadID is the thread to post in when the target is one, as its webhook belongs to the parent.
func threadID(webhook *discord.IncomingWebhook, target discord.GuildChannel) common.ID {
	if webhook.ChannelID != target.ID() {
		return target.ID()
	}
	return 0
}

func (m *WebhookManager) fetchOrCreateWebhook(ctx context.Context, channel discord.GuildChannel, restClient rest.Rest, customBot *model.CustomBot) (*discord.IncomingWebhook, error) {
	webhooks, err := restClient.GetWebhooks(channel.ID(), rest.WithCtx(ctx))
	if err != nil {
		return nil, fmt.Errorf("Failed to list webhooks: %w", err)
	}
	m.observe(channel, webhooks)

	for _, webhook := range webhooks {
		incomingWebhook, ok := webhook.(discord.IncomingWebhook)
		if !ok {
			continue
		}
		if incomingWebhook.ApplicationID != 0 && incomingWebhook.Token != "" {
			return &incomingWebhook, nil
		}
	}

	username := "Embed Generator"
	if customBot != nil {
		username = customBot.UserName
	}

	webhook, err := restClient.CreateWebhook(channel.ID(), discord.WebhookCreate{
		Name:   username,
		Avatar: discord.NewIconRaw(discord.IconTypePNG, logoFile),
	}, rest.WithCtx(ctx))
	if err != nil {
		return nil, fmt.Errorf("Failed to create webhook: %w", err)
	}

	return webhook, nil
}

func (m *WebhookManager) fetchWebhook(ctx context.Context, channel discord.GuildChannel, webhookID common.ID) (*discord.IncomingWebhook, error) {
	// First try to get the webhook with the default rest client
	webhook, err := m.getWebhookForChannelWithRestClient(ctx, channel, webhookID, m.rest)
	if err != nil {
		return nil, fmt.Errorf("Failed to get webhook: %w", err)
	}

	if webhook != nil && webhook.Token != "" {
		return webhook, nil
	}

	if webhook != nil {
		// The webhook was found, but it belongs to another application
		// so let's try with the custom bot session if any
		restClient, customBot, err := m.customBotManager.GetRestForGuild(ctx, channel.GuildID())
		if err != nil {
			return nil, fmt.Errorf("Failed to get custom bot: %w", err)
		}

		if customBot != nil {
			webhook, err := m.getWebhookForChannelWithRestClient(ctx, channel, webhookID, restClient)
			if err != nil {
				return nil, fmt.Errorf("Failed to get webhook: %w", err)
			}

			if webhook != nil && webhook.Token != "" {
				return webhook, nil
			} else if webhook != nil {
				return nil, notEditable("The webhook belongs to another application and can't be used by Embed Generator.")
			}
		}
	}

	return nil, notEditable("No webhook found that matches the given ID.")
}

// LookupWebhook finds a webhook in the list of the channel's webhooks, which also gets the list
// saved. It's nil when the webhook isn't in the channel anymore.
func (m *WebhookManager) LookupWebhook(ctx context.Context, channelID common.ID, webhookID common.ID) (*model.GuildWebhook, error) {
	channel, err := m.channel(ctx, channelID)
	if err != nil {
		return nil, err
	}
	channel, err = m.webhookChannel(ctx, channel)
	if err != nil {
		return nil, err
	}

	webhook, err := m.getWebhookForChannelWithRestClient(ctx, channel, webhookID, m.rest)
	if err != nil || webhook == nil {
		return nil, err
	}
	res := model.GuildWebhookFromDiscord(channel.GuildID(), *webhook)
	return &res, nil
}

func (m *WebhookManager) getWebhookForChannelWithRestClient(ctx context.Context, channel discord.GuildChannel, webhookID common.ID, restClient rest.Rest) (*discord.IncomingWebhook, error) {
	webhooks, err := restClient.GetWebhooks(channel.ID(), rest.WithCtx(ctx))
	if err != nil {
		return nil, fmt.Errorf("Failed to list webhooks: %w", err)
	}
	m.observe(channel, webhooks)

	var webhook *discord.IncomingWebhook

	for _, w := range webhooks {
		if w.ID() == webhookID {
			if wh, ok := w.(discord.IncomingWebhook); ok {
				webhook = &wh
			}
			break
		}
	}

	return webhook, nil
}
