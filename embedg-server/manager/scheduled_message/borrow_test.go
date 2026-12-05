package scheduled_messages

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/audit"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/custom_bot"
	"github.com/merlinfuchs/embed-generator/embedg-server/manager/webhook"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

const (
	testGuild   snowflake.ID = 1
	testChannel snowflake.ID = 2
	// adminUser may manage the role targetRole, helperUser may only manage webhooks.
	adminUser  snowflake.ID = 10
	helperUser snowflake.ID = 11
	targetRole snowflake.ID = 50
)

// guildRest is a guild with one text channel that messages can be sent to.
type guildRest struct {
	rest.Rest
}

func (guildRest) GetGuild(snowflake.ID, bool, ...rest.RequestOpt) (*discord.RestGuild, error) {
	return &discord.RestGuild{
		Guild: discord.Guild{ID: testGuild, OwnerID: 99},
		Roles: []discord.Role{
			{ID: testGuild, Position: 0},
			{ID: 20, Position: 1, Permissions: discord.PermissionManageWebhooks},
			{ID: targetRole, Position: 2},
			{ID: 30, Position: 3, Permissions: discord.PermissionManageRoles | discord.PermissionManageWebhooks},
		},
	}, nil
}

func (r guildRest) GetGuildChannels(snowflake.ID, ...rest.RequestOpt) ([]discord.GuildChannel, error) {
	channel, err := textChannel()
	if err != nil {
		return nil, err
	}
	return []discord.GuildChannel{channel}, nil
}

func (guildRest) GetChannel(snowflake.ID, ...rest.RequestOpt) (discord.Channel, error) {
	return textChannel()
}

func textChannel() (discord.GuildTextChannel, error) {
	var channel discord.GuildTextChannel
	err := json.Unmarshal([]byte(`{"id":"2","guild_id":"1","type":0,"name":"c"}`), &channel)
	return channel, err
}

func (guildRest) GetMember(_ snowflake.ID, userID snowflake.ID, _ ...rest.RequestOpt) (*discord.Member, error) {
	switch userID {
	case adminUser:
		return &discord.Member{User: discord.User{ID: userID}, RoleIDs: []snowflake.ID{30}}, nil
	case helperUser:
		return &discord.Member{User: discord.User{ID: userID}, RoleIDs: []snowflake.ID{20}}, nil
	}
	return nil, discordError(404, rest.JSONErrorCodeUnknownMember, "Unknown Member", "")
}

func (guildRest) GetWebhooks(snowflake.ID, ...rest.RequestOpt) ([]discord.Webhook, error) {
	var webhook discord.IncomingWebhook
	if err := json.Unmarshal([]byte(`{"id":"100","type":1,"channel_id":"2","token":"t","application_id":"4"}`), &webhook); err != nil {
		return nil, err
	}
	return []discord.Webhook{webhook}, nil
}

func (guildRest) CreateWebhookMessage(webhookID snowflake.ID, _ string, _ discord.WebhookMessageCreate, _ rest.CreateWebhookMessageParams, _ ...rest.RequestOpt) (*discord.Message, error) {
	return &discord.Message{ID: 1000, ChannelID: testChannel, WebhookID: &webhookID}, nil
}

type noCustomBots struct{ store.CustomBotStore }

func (noCustomBots) GetCustomBotByGuildID(context.Context, common.ID) (*model.CustomBot, error) {
	return nil, store.ErrNotFound
}

type testPlans struct{ store.PlanStore }

func (testPlans) GetPlanFeaturesForGuild(context.Context, common.ID) (model.PlanFeatures, error) {
	return model.PlanFeatures{MaxTemplateOps: 1000, MaxActionsPerComponent: 5}, nil
}

type testAuditLog struct{ store.AuditLogStore }

func (testAuditLog) InsertAuditLogEntry(context.Context, model.AuditLogEntry) error { return nil }

type oneSavedMessage struct {
	store.SavedMessageStore
	message model.SavedMessage
}

func (s oneSavedMessage) GetSavedMessageForGuild(context.Context, common.ID, string) (*model.SavedMessage, error) {
	msg := s.message
	return &msg, nil
}

type recordedActionSets struct {
	store.MessageActionSetStore
	sets *[]model.MessageActionSet
}

func (s recordedActionSets) CreateMessageActionSet(_ context.Context, set model.MessageActionSet) (*model.MessageActionSet, error) {
	*s.sets = append(*s.sets, set)
	return &set, nil
}

func (recordedActionSets) DeleteMessageActionSetsForMessage(context.Context, common.ID) error {
	return nil
}

const scheduledGiveRole = `{"content":"x","components":[{"type":1,"components":[{"type":2,"style":1,"label":"Get","action_set_id":"give"}]}],
	"actions":{"give":{"actions":[{"type":3,"target_id":"50"}]}}}`

// sendScheduled sends the scheduled message and returns the action sets that were registered.
func sendScheduled(t *testing.T, saved model.SavedMessage, scheduled model.ScheduledMessage) ([]model.MessageActionSet, error) {
	t.Helper()
	r := guildRest{}
	guildState := guildstate.New(r)
	var sets []model.MessageActionSet
	actionSets := recordedActionSets{sets: &sets}
	savedStore := oneSavedMessage{message: saved}

	m := NewScheduledMessageManager(
		nil,
		savedStore,
		nil,
		parser.New(access.New(guildState, nil, nil, r, nil, nil), actionSets, savedStore, guildState),
		webhook.NewWebhookManager(r, guildState, custom_bot.NewCustomBotManager(noCustomBots{}, r, common.Shards{}), webhook.NewWebhookTracker(r, nil, common.Shards{})),
		guildState,
		r,
		testPlans{},
		common.Shards{},
		audit.NewLogger(testAuditLog{}, common.Shards{}, nil),
	)

	scheduled.GuildID = testGuild
	scheduled.ChannelID = testChannel
	scheduled.SavedMessageID = "s"
	_, err := m.SendScheduledMessage(context.Background(), scheduled)
	return sets, err
}

// An admin created the schedule, but someone else may have pointed it at another saved message or
// changed the saved message since.
func TestScheduledMessageCannotBorrowCreatorRoles(t *testing.T) {
	sets, err := sendScheduled(t, model.SavedMessage{Data: []byte(scheduledGiveRole)}, model.ScheduledMessage{CreatorID: adminUser})
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 1 {
		t.Fatalf("want one action set, got %+v", sets)
	}
	if sets[0].DerivedPermissions.CanManageRole(targetRole) {
		t.Fatal("the scheduled message's button can give the role with the creator's permissions alone")
	}
}
