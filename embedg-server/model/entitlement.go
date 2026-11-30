package model

import (
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"gopkg.in/guregu/null.v4"
)

type Entitlement struct {
	ID              string
	UserID          common.NullID
	GuildID         common.NullID
	UpdatedAt       time.Time
	Deleted         bool
	SkuID           string
	StartsAt        null.Time
	EndsAt          null.Time
	Consumed        bool
	ConsumedGuildID common.NullID
	// SubscriptionID and PurchaseID link entitlements of plans bought outside Discord to their
	// billing state. Both are empty for Discord's own.
	SubscriptionID null.String
	PurchaseID     null.String
}
