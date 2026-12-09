package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type CustomBot struct {
	ID                      string
	GuildID                 common.ID
	ApplicationID           common.ID
	Token                   string
	PublicKey               string
	UserID                  common.ID
	UserName                string
	UserDiscriminator       string
	UserAvatar              null.String
	HandledFirstInteraction bool
	CreatedAt               time.Time
	TokenInvalid            bool
	GatewayStatus           string
	GatewayActivityType     null.Int
	GatewayActivityName     null.String
	GatewayActivityState    null.String
	GatewayActivityUrl      null.String

	// PlanPaused is set once the server's plan has been without a custom bot for PlanGracePeriod.
	// The main bot takes over until the plan includes it again. PlanLapsedAt is when the plan was
	// first found without it.
	PlanPaused   bool
	PlanLapsedAt null.Time
}

// TokenUsable reports whether the bot token can still be used. A token Discord rejected stays on
// the row until the user replaces it.
func (c CustomBot) TokenUsable() bool {
	return c.Token != "" && !c.TokenInvalid
}

// Active reports whether the bot is used for the server, which needs a usable token and a plan that
// includes it.
func (c CustomBot) Active() bool {
	return c.TokenUsable() && !c.PlanPaused
}
