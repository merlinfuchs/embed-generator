package model

import (
	"encoding/json"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func TestGuildWebhookFromDiscord(t *testing.T) {
	tests := []struct {
		name            string
		json            string
		wantType        discord.WebhookType
		wantCreator     common.NullID
		wantApplication common.NullID
	}{
		{
			"created by a user",
			`{"id":"1234567890123456789","type":1,"channel_id":"6","name":"Captain Hook","token":"secret","user":{"id":"42","username":"alex"}}`,
			discord.WebhookTypeIncoming, common.NullID{ID: 42, Valid: true}, common.NullID{},
		},
		{
			"created by a bot for its application",
			`{"id":"1234567890123456789","type":1,"channel_id":"6","name":"Embed Generator","token":"secret","application_id":"7","user":{"id":"7","username":"Embed Generator"}}`,
			discord.WebhookTypeIncoming, common.NullID{ID: 7, Valid: true}, common.NullID{ID: 7, Valid: true},
		},
		{
			"channel follower",
			`{"id":"1234567890123456789","type":2,"channel_id":"6","name":"Announcements","user":{"id":"42","username":"alex"}}`,
			discord.WebhookTypeChannelFollower, common.NullID{ID: 42, Valid: true}, common.NullID{},
		},
		{
			"application",
			`{"id":"1234567890123456789","type":3,"channel_id":"6","name":"App","application_id":"7"}`,
			discord.WebhookTypeApplication, common.NullID{}, common.NullID{ID: 7, Valid: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var webhook discord.UnmarshalWebhook
			if err := json.Unmarshal([]byte(tt.json), &webhook); err != nil {
				t.Fatal(err)
			}

			got := GuildWebhookFromDiscord(5, webhook.Webhook)
			if got.ID != 1234567890123456789 || got.GuildID != 5 || got.ChannelID != 6 {
				t.Errorf("ids = %v %v %v", got.ID, got.GuildID, got.ChannelID)
			}
			if got.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", got.Type, tt.wantType)
			}
			if got.CreatorID != tt.wantCreator {
				t.Errorf("CreatorID = %v, want %v", got.CreatorID, tt.wantCreator)
			}
			if got.ApplicationID != tt.wantApplication {
				t.Errorf("ApplicationID = %v, want %v", got.ApplicationID, tt.wantApplication)
			}
			if got.CreatedAt.IsZero() {
				t.Error("CreatedAt is zero")
			}
		})
	}
}
