package store

import (
	"context"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type EventTriggerStore interface {
	// GetEnabledEventTriggerGuildIDs returns the guilds with at least one enabled event trigger.
	GetEnabledEventTriggerGuildIDs(ctx context.Context) ([]common.ID, error)
	// GetEnabledEventTriggersForEvent returns the guild's enabled triggers for the event, oldest first.
	GetEnabledEventTriggersForEvent(ctx context.Context, guildID common.ID, event model.EventTriggerEvent) ([]model.EventTrigger, error)
	// GetEventTriggers returns the guild's event triggers, oldest first.
	GetEventTriggers(ctx context.Context, guildID common.ID) ([]model.EventTrigger, error)
	GetEventTrigger(ctx context.Context, guildID common.ID, id string) (*model.EventTrigger, error)
	CreateEventTrigger(ctx context.Context, trigger model.EventTrigger) (*model.EventTrigger, error)
	// UpdateEventTrigger clears the last error.
	UpdateEventTrigger(ctx context.Context, trigger model.EventTrigger) (*model.EventTrigger, error)
	// DeleteEventTrigger returns the deleted trigger, or ErrNotFound if there was none.
	DeleteEventTrigger(ctx context.Context, guildID common.ID, id string) (*model.EventTrigger, error)
	RecordEventTriggerRun(ctx context.Context, trigger model.EventTrigger, at time.Time) error
	// StopEventTrigger disables it with the reason, unless it was changed since it was read as trigger.
	StopEventTrigger(ctx context.Context, trigger model.EventTrigger, reason string, at time.Time) error
	// StopEventTriggersForGuilds disables every enabled trigger of the guilds with the reason.
	StopEventTriggersForGuilds(ctx context.Context, guildIDs []common.ID, reason string, at time.Time) error
}
