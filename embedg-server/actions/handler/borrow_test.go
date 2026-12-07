package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/parser"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// A saved message is loaded when its action runs, so whoever edited it last decides what it does.
// These check that its actions can't use more than that editor may do themselves.

type savedMessages struct {
	store.SavedMessageStore
	messages map[string]model.SavedMessage
}

func (s savedMessages) GetSavedMessageForGuild(_ context.Context, _ common.ID, id string) (*model.SavedMessage, error) {
	msg, ok := s.messages[id]
	if !ok {
		return nil, store.ErrNotFound
	}
	return &msg, nil
}

// memoryActionSets keeps the action sets that get registered, by set ID.
type memoryActionSets struct {
	store.MessageActionSetStore
	sets map[string]model.MessageActionSet
}

func (s memoryActionSets) GetMessageActionSet(_ context.Context, _ common.ID, setID string) (*model.MessageActionSet, error) {
	set, ok := s.sets[setID]
	if !ok {
		return nil, store.ErrNotFound
	}
	return &set, nil
}

func (s memoryActionSets) CreateMessageActionSet(_ context.Context, set model.MessageActionSet) (*model.MessageActionSet, error) {
	s.sets[set.SetID] = set
	return &set, nil
}

func (s memoryActionSets) DeleteMessageActionSetsForMessage(context.Context, common.ID) error {
	return nil
}

type derivedCommandStore struct {
	store.CustomCommandStore
	command model.CustomCommand
}

func (s derivedCommandStore) GetCustomCommandByName(context.Context, common.ID, string) (*model.CustomCommand, error) {
	return &s.command, nil
}

type derivedFormStore struct {
	store.FormStore
	form model.Form
}

func (s derivedFormStore) GetForm(context.Context, common.ID, string) (*model.Form, error) {
	return &s.form, nil
}

type advancedPlanStore struct {
	store.PlanStore
}

func (advancedPlanStore) GetPlanFeaturesForGuild(context.Context, common.ID) (model.PlanFeatures, error) {
	return model.PlanFeatures{MaxTemplateOps: 1000, AdvancedActionTypes: true}, nil
}

// channelRest is a roleRest that also has the channel 4 of guild 6.
type channelRest struct {
	*roleRest
	sent int
}

func (r *channelRest) GetChannel(snowflake.ID, ...rest.RequestOpt) (discord.Channel, error) {
	var channel discord.GuildTextChannel
	if err := json.Unmarshal([]byte(`{"id":"4","type":0,"guild_id":"6","name":"c"}`), &channel); err != nil {
		return nil, err
	}
	return channel, nil
}

func (r *channelRest) CreateMessage(snowflake.ID, discord.MessageCreate, ...rest.RequestOpt) (*discord.Message, error) {
	r.sent++
	return &discord.Message{ID: 900}, nil
}

// adminPerms may manage role 50 and send to other channels.
func adminPerms() *actions.ActionDerivedPermissions {
	return &actions.ActionDerivedPermissions{
		UserID:           10,
		GuildPermissions: uint64(discord.PermissionManageRoles | discord.PermissionManageWebhooks),
		AllowedRoleIDs:   []common.ID{50},
	}
}

// giveRole is a saved message with a button "give" that gives role 50.
const giveRole = `{"content":"x","components":[{"type":1,"components":[{"type":2,"style":1,"label":"Get","action_set_id":"give"}]}],
	"actions":{"give":{"actions":[{"type":3,"target_id":"50"}]}}}`

// linkTo is a saved message with a button "next" that replies with another saved message.
func linkTo(id string) string {
	return fmt.Sprintf(`{"content":"x","components":[{"type":1,"components":[{"type":2,"style":1,"label":"Next","action_set_id":"next"}]}],
		"actions":{"next":{"actions":[{"type":5,"target_id":%q}]}}}`, id)
}

type borrowFixture struct {
	handler *ActionHandler
	sets    memoryActionSets
	rest    *channelRest
}

func newBorrowFixture(parent actions.Action, saved map[string]model.SavedMessage) *borrowFixture {
	set := actions.ActionSet{Actions: []actions.Action{parent}}
	sets := memoryActionSets{sets: map[string]model.MessageActionSet{
		"parent": {SetID: "parent", Actions: set, DerivedPermissions: adminPerms()},
	}}
	messages := savedMessages{messages: saved}
	r := &channelRest{roleRest: &roleRest{}}
	guildState := guildstate.New(r)

	return &borrowFixture{
		handler: &ActionHandler{
			actionSetStore:     sets,
			savedMessageStore:  messages,
			planStore:          advancedPlanStore{},
			parser:             parser.New(nil, sets, messages, guildState),
			guildState:         guildState,
			customCommandStore: derivedCommandStore{command: model.CustomCommand{Actions: set, DerivedPermissions: adminPerms()}},
			formStore:          derivedFormStore{form: model.Form{ID: "f", Actions: set, DerivedPermissions: adminPerms()}},
		},
		sets: sets,
		rest: r,
	}
}

const borrowInteraction = `{"id":"1","application_id":"2","token":"t","version":1,"guild_id":"6",
	"channel":{"id":"4","type":0,"guild_id":"6","name":"c"},"member":{"user":{"id":"7","username":"u"},"roles":[],"permissions":"0"},`

func (f *borrowFixture) run(t *testing.T, rawRest string) *fakeRest {
	t.Helper()
	i, fake := newTestInteraction(mustInteraction(t, borrowInteraction+rawRest))
	f.rest.fakeRest = fake
	if err := f.handler.HandleActionInteraction(f.rest, i); err != nil {
		t.Fatal(err)
	}
	return fake
}

func (f *borrowFixture) click(t *testing.T, setID string) *fakeRest {
	t.Helper()
	return f.run(t, `"type":3,"data":{"component_type":2,"custom_id":"action:`+setID+`"},"message":{"id":"3","channel_id":"4"}}`)
}

func (f *borrowFixture) command(t *testing.T) *fakeRest {
	t.Helper()
	return f.run(t, `"type":2,"data":{"id":"5","name":"cmd","type":1}}`)
}

func (f *borrowFixture) submitForm(t *testing.T) *fakeRest {
	t.Helper()
	return f.run(t, `"type":5,"data":{"custom_id":"`+actions.FormCustomIDPrefix+`f","components":[]}}`)
}

// The saved message was changed by someone who isn't recorded as being allowed to give the role.
func TestSavedMessageCannotBorrowRoles(t *testing.T) {
	variants := []struct {
		name   string
		action actions.Action
	}{
		{"response", actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "a"}},
		{"edit", actions.Action{Type: actions.ActionTypeSavedMessageEdit, TargetID: "a"}},
		{"send to channel", actions.Action{Type: actions.ActionTypeSavedMessageChannel, TargetID: "a", ChannelID: "4"}},
	}
	entries := []struct {
		name string
		run  func(*borrowFixture, *testing.T)
	}{
		{"button", func(f *borrowFixture, t *testing.T) { f.click(t, "parent") }},
		{"command", func(f *borrowFixture, t *testing.T) { f.command(t) }},
		{"form", func(f *borrowFixture, t *testing.T) { f.submitForm(t) }},
	}

	for _, variant := range variants {
		for _, entry := range entries {
			// Only a component's message can be edited.
			if variant.name == "edit" && entry.name != "button" {
				continue
			}
			t.Run(entry.name+" "+variant.name, func(t *testing.T) {
				f := newBorrowFixture(variant.action, map[string]model.SavedMessage{"a": {Data: []byte(giveRole)}})

				entry.run(f, t)
				if _, ok := f.sets.sets["give"]; !ok {
					t.Fatal("the saved message's button wasn't registered")
				}
				f.click(t, "give")

				if len(f.rest.added) != 0 {
					t.Fatalf("the saved message borrowed the parent's permissions and added %v", f.rest.added)
				}
			})
		}
	}
}

func TestNestedSavedMessageCannotBorrowRoles(t *testing.T) {
	f := newBorrowFixture(
		actions.Action{Type: actions.ActionTypeSavedMessageResponse, TargetID: "a"},
		map[string]model.SavedMessage{"a": {Data: []byte(linkTo("b"))}, "b": {Data: []byte(giveRole)}},
	)

	f.click(t, "parent")
	f.click(t, "next")
	f.click(t, "give")

	if added := f.rest.added; !slices.Equal(added, nil) {
		t.Fatalf("a nested saved message borrowed permissions and added %v", added)
	}
}
