package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type StickyMessageStore interface {
	// GetEnabledStickyMessages returns the enabled sticky messages of guilds on the shards.
	GetEnabledStickyMessages(ctx context.Context, shards common.Shards) ([]model.StickyMessage, error)
	// GetStickyMessages returns the guild's sticky messages, oldest first.
	GetStickyMessages(ctx context.Context, guildID common.ID) ([]model.StickyMessage, error)
	GetStickyMessage(ctx context.Context, guildID common.ID, id string) (*model.StickyMessage, error)
	// CreateStickyMessage returns ErrAlreadyExists if the channel already has one.
	CreateStickyMessage(ctx context.Context, msg model.StickyMessage) (*model.StickyMessage, error)
	// UpdateStickyMessage keeps what's known about the posted message and clears the last error. It
	// returns ErrAlreadyExists if it moves to a channel that already has one.
	UpdateStickyMessage(ctx context.Context, msg model.StickyMessage) (*model.StickyMessage, error)
	// DeleteStickyMessage returns the deleted sticky message, or ErrNotFound if there was none.
	DeleteStickyMessage(ctx context.Context, guildID common.ID, id string) (*model.StickyMessage, error)
	// RecordStickyMessagePost stores the message that was posted. It reports false if the sticky
	// message was changed, disabled, deleted or posted by someone else since it was read as msg.
	RecordStickyMessagePost(ctx context.Context, msg model.StickyMessage, messageID common.ID, webhookID common.NullID, at time.Time) (bool, error)
	// StopStickyMessage disables it with the reason, unless it was changed since it was read as msg.
	StopStickyMessage(ctx context.Context, msg model.StickyMessage, reason string, at time.Time) error
}
