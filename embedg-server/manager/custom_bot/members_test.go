package custom_bot

import (
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestWantsMembers(t *testing.T) {
	customBots := []model.CustomBot{
		{GuildID: 1, ApplicationID: 10, Token: "a"},
		{GuildID: 2, ApplicationID: 20, Token: "b"},
		// The same bot set up in a second server without triggers.
		{GuildID: 3, ApplicationID: 10, Token: "a"},
		{GuildID: 4, ApplicationID: 40, Token: "c", TokenInvalid: true},
	}
	triggerGuilds := map[common.ID]struct{}{1: {}, 4: {}, 5: {}}

	apps, guilds := wantsMembers(customBots, triggerGuilds)

	if !apps[10] || apps[20] || apps[40] {
		t.Errorf("apps = %v, want only 10", apps)
	}
	if len(guilds) != 1 || guilds[1] != 10 {
		t.Errorf("guilds = %v, want 1 -> 10", guilds)
	}
}
