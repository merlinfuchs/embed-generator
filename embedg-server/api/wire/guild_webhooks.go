package wire

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type GuildWebhookWire struct {
	ID        common.ID `json:"id"`
	ChannelID common.ID `json:"channel_id"`
	// Type is 1 for webhooks created in Discord or by a bot, 2 for following an announcement
	// channel.
	Type      int    `json:"type"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	// ApplicationID is the bot that created the webhook, null when a person created it.
	ApplicationID common.NullID `json:"application_id"`
	// CreatorID is who created it. That's the bot's own user, with the application's ID, for
	// webhooks a bot created itself, and the person who connected the app for apps like Zapier.
	CreatorID common.NullID `json:"creator_id"`
	CreatedAt time.Time     `json:"created_at"`
	// DeletedAt is when the bot noticed the webhook was deleted.
	DeletedAt null.Time `json:"deleted_at"`
}

type GuildWebhookAppWire struct {
	ID common.ID `json:"id"`
	// Name and AvatarURL are null when Discord doesn't know the bot anymore.
	Name      null.String `json:"name"`
	AvatarURL null.String `json:"avatar_url"`
}

type GuildWebhooksWire struct {
	Webhooks []GuildWebhookWire `json:"webhooks"`
	// Apps are the bots that created any of the webhooks.
	Apps []GuildWebhookAppWire `json:"apps"`
	// Users are the people who created any of the webhooks and logged in to Embed Generator
	// before. The others can be looked up one at a time.
	Users []GuildUserWire `json:"users"`
}

type ListGuildWebhooksResponseWire APIResponse[GuildWebhooksWire]
