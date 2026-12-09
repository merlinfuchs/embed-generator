package custom_bot

import (
	"context"
	"log/slog"
	"maps"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

// How often the servers with event triggers are read again. Triggers are saved through whichever
// instance serves the request, so this is how long the one running the bot takes to notice.
const memberCheckInterval = 10 * time.Second

// DisallowedIntentReason is why event triggers stop when the custom bot may not receive members.
const DisallowedIntentReason = "Discord didn't let your custom bot see members join and leave. Turn on the Server Members Intent on the Bot page of the Discord Developer Portal, then save it again."

// MemberEventHandler is told about members joining and leaving the servers of custom bots that
// listen for them. It's called from the gateway's read loop and must not block.
type MemberEventHandler interface {
	OnMemberJoin(applicationID common.ID, member discord.Member)
	OnMemberLeave(applicationID common.ID, guildID common.ID, user discord.User)
}

type eventTriggerStore interface {
	// GetEnabledEventTriggerGuildIDs returns the guilds with at least one enabled event trigger.
	GetEnabledEventTriggerGuildIDs(ctx context.Context) ([]common.ID, error)
	StopEventTriggersForGuilds(ctx context.Context, guildIDs []common.ID, reason string, at time.Time) error
}

// ListenForMembers has custom bots of servers with an enabled event trigger receive their members
// joining and leaving, which goes to handler. Call it before Run.
func (m *CustomBotManager) ListenForMembers(triggers eventTriggerStore, handler MemberEventHandler) {
	m.eventTriggers = triggers
	m.memberHandler = handler
}

// memberGuilds maps the guilds whose members are listened for to the application of their custom
// bot. Events from any other bot that happens to be in the guild are dropped.
type memberGuilds map[common.ID]common.ID

// triggerGuilds reads the guilds with enabled event triggers. Without ListenForMembers there are
// none.
func (m *CustomBotManager) triggerGuilds(ctx context.Context) (map[common.ID]struct{}, error) {
	if m.eventTriggers == nil {
		return nil, nil
	}
	ids, err := m.eventTriggers.GetEnabledEventTriggerGuildIDs(ctx)
	if err != nil {
		return nil, err
	}
	guilds := make(map[common.ID]struct{}, len(ids))
	for _, id := range ids {
		guilds[id] = struct{}{}
	}
	return guilds, nil
}

// checkTriggerGuilds syncs the bots again when servers got or lost their event triggers since the
// last sync, so their bots start or stop listening for members.
func (m *CustomBotManager) checkTriggerGuilds(ctx context.Context) {
	guilds, err := m.triggerGuilds(ctx)
	if err != nil {
		slog.Error("Failed to get servers with event triggers", slog.Any("error", err))
		return
	}
	if maps.Equal(guilds, m.lastTriggerGuilds) {
		return
	}
	if err := m.syncCustomBots(ctx); err != nil {
		slog.Error("Failed to sync custom bots", slog.Any("error", err))
	}
}

// onEvent passes the member events of a bot on, for the guilds it listens to.
func (m *CustomBotManager) onEvent(applicationID common.ID) gateway.EventHandlerFunc {
	return func(_ gateway.Gateway, _ gateway.EventType, _ int, data gateway.EventData) {
		guilds := m.memberGuilds.Load()
		if guilds == nil || m.memberHandler == nil {
			return
		}

		switch e := data.(type) {
		case gateway.EventGuildMemberAdd:
			if (*guilds)[e.GuildID] == applicationID {
				m.memberHandler.OnMemberJoin(applicationID, e.Member)
			}
		case gateway.EventGuildMemberRemove:
			if (*guilds)[e.GuildID] == applicationID {
				m.memberHandler.OnMemberLeave(applicationID, e.GuildID, e.User)
			}
		}
	}
}

// stopMemberTriggers stops the event triggers of every guild the bot listens to, as Discord won't
// let it.
func (m *CustomBotManager) stopMemberTriggers(ref botRef) {
	guilds := m.memberGuilds.Load()
	if guilds == nil || m.eventTriggers == nil {
		return
	}

	var guildIDs []common.ID
	for guildID, applicationID := range *guilds {
		if applicationID == ref.applicationID {
			guildIDs = append(guildIDs, guildID)
		}
	}
	if len(guildIDs) == 0 {
		return
	}

	slog.Warn("Custom bot may not receive members, stopping its event triggers", slog.String("custom_bot_id", ref.id))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := m.eventTriggers.StopEventTriggersForGuilds(ctx, guildIDs, DisallowedIntentReason, time.Now().UTC()); err != nil {
		slog.Error("Failed to stop event triggers", slog.Any("error", err))
	}
}

// wantsMembers reports which of the bots have a guild with an enabled event trigger, and maps
// those guilds to their bot.
func wantsMembers(customBots []model.CustomBot, triggerGuilds map[common.ID]struct{}) (map[common.ID]bool, memberGuilds) {
	apps := make(map[common.ID]bool)
	guilds := make(memberGuilds)
	for _, customBot := range customBots {
		if !customBot.TokenUsable() {
			continue
		}
		if _, ok := triggerGuilds[customBot.GuildID]; !ok {
			continue
		}
		apps[customBot.ApplicationID] = true
		guilds[customBot.GuildID] = customBot.ApplicationID
	}
	return apps, guilds
}
