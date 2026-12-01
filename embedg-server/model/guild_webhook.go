package model

import (
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// GuildWebhook is a webhook the bot has seen, kept after it's deleted so its creator can still be
// looked up.
type GuildWebhook struct {
	ID            common.ID
	GuildID       common.ID
	ChannelID     common.ID
	Type          discord.WebhookType
	Name          string
	Avatar        null.String
	ApplicationID common.NullID
	CreatorID     common.NullID
	CreatedAt     time.Time
	// DeletedAt is when the bot noticed the webhook was gone. Syncing ignores it.
	DeletedAt null.Time
}

// GuildWebhookFromDiscord takes what's worth keeping from a webhook Discord returned. Tokens are
// left out on purpose.
func GuildWebhookFromDiscord(guildID common.ID, webhook discord.Webhook) GuildWebhook {
	res := GuildWebhook{
		ID:        webhook.ID(),
		GuildID:   guildID,
		Type:      webhook.Type(),
		Name:      webhook.Name(),
		Avatar:    null.StringFromPtr(webhook.Avatar()),
		CreatedAt: webhook.CreatedAt().UTC(),
	}

	switch w := webhook.(type) {
	case discord.IncomingWebhook:
		res.ChannelID = w.ChannelID
		res.ApplicationID = common.NullIDFrom(w.ApplicationID)
		if w.User != nil {
			res.CreatorID = common.NullIDFrom(w.User.ID)
		}
	case discord.ChannelFollowerWebhook:
		res.ChannelID = w.ChannelID
		if w.User != nil {
			res.CreatorID = common.NullIDFrom(w.User.ID)
		}
	case discord.ApplicationWebhook:
		res.ChannelID = w.ChannelID
		res.ApplicationID = common.NullIDFrom(w.ApplicationID)
	}
	return res
}
