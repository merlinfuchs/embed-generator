package wire

import "github.com/merlinfuchs/embed-generator/embedg-server/common"

// GuildUserWire is someone the Audit Log and Webhooks tabs show, like who sent a message or who
// created a webhook.
type GuildUserWire struct {
	ID        common.ID `json:"id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
}

type GetGuildUserResponseWire APIResponse[GuildUserWire]
