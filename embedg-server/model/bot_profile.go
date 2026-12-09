package model

import (
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

// BotProfile is what the main bot looks like in one server. Discord holds the profile, this is what
// was last set, so the server's plan can be checked and the profile cleared when it ends.
type BotProfile struct {
	GuildID common.ID
	// Nick, AvatarHash, BannerHash and Bio are null where the bot's own is used.
	Nick       null.String
	AvatarHash null.String
	BannerHash null.String
	Bio        null.String
	UpdatedBy  common.ID
	UpdatedAt  time.Time
	// PlanLapsedAt is when the server's plan was first found without a bot profile. The profile is
	// reset PlanGracePeriod later.
	PlanLapsedAt null.Time
}

// AvatarURL and BannerURL are null where the bot's own is used. botUserID is the main bot's.
func (p BotProfile) AvatarURL(botUserID common.ID) null.String {
	return null.StringFromPtr(p.member(botUserID).AvatarURL())
}

func (p BotProfile) BannerURL(botUserID common.ID) null.String {
	if !p.BannerHash.Valid {
		return null.String{}
	}
	return null.StringFrom(p.member(botUserID).EffectiveBannerURL())
}

func (p BotProfile) member(botUserID common.ID) discord.Member {
	return discord.Member{
		GuildID: p.GuildID,
		User:    discord.User{ID: botUserID},
		Avatar:  p.AvatarHash.Ptr(),
		Banner:  p.BannerHash.Ptr(),
	}
}
