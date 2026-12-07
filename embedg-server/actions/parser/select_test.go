package parser

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

func TestEntitySelectRoundTrip(t *testing.T) {
	types := []discord.ComponentType{
		discord.ComponentTypeUserSelectMenu,
		discord.ComponentTypeRoleSelectMenu,
		discord.ComponentTypeMentionableSelectMenu,
		discord.ComponentTypeChannelSelectMenu,
	}
	m := &ActionParser{}

	for _, typ := range types {
		for _, reset := range []bool{false, true} {
			minValues := 0
			component := actions.ComponentWithActions{
				Type:           typ,
				Placeholder:    "Pick",
				MinValues:      &minValues,
				MaxValues:      3,
				Disabled:       true,
				ActionSetID:    "set",
				ResetSelection: reset,
			}
			row := []actions.ComponentWithActions{{Type: discord.ComponentTypeActionRow, Components: []actions.ComponentWithActions{component}}}

			if _, err := m.ParseMessageComponents(row, false); !errors.Is(err, ErrInteractiveNotAllowed) {
				t.Fatalf("type %d without the bot: err = %v", typ, err)
			}

			parsed, err := m.ParseMessageComponents(row, true)
			if err != nil {
				t.Fatalf("type %d: %v", typ, err)
			}

			// Through JSON, the way a message comes back from Discord.
			raw, err := json.Marshal(parsed[0])
			if err != nil {
				t.Fatal(err)
			}
			var back discord.ActionRowComponent
			if err := json.Unmarshal(raw, &back); err != nil {
				t.Fatal(err)
			}
			res, err := m.UnparseMessageComponents([]discord.LayoutComponent{back})
			if err != nil {
				t.Fatalf("type %d: %v", typ, err)
			}
			if got := res[0].Components[0]; !reflect.DeepEqual(got, component) {
				t.Fatalf("type %d: got %+v, want %+v, sent %s", typ, got, component, raw)
			}
		}
	}
}

func TestUnparseResetEntitySelect(t *testing.T) {
	res := unparseEntitySelect(discord.ComponentTypeUserSelectMenu, "action:entities:reset:set:abc", "", nil, 0, false)
	if res.ActionSetID != "set" || !res.ResetSelection {
		t.Fatalf("got %+v", res)
	}
}

func TestEntitySelectRejectsBadActionSetID(t *testing.T) {
	for _, id := range []string{"reset:a", "a:b", strings.Repeat("a", 70)} {
		_, err := parseEntitySelect(actions.ComponentWithActions{Type: discord.ComponentTypeUserSelectMenu, ActionSetID: id})
		if err == nil {
			t.Fatalf("action set ID %q was accepted", id)
		}
	}
}

func TestMultiSelectRoundTrip(t *testing.T) {
	m := &ActionParser{}

	for _, reset := range []bool{false, true} {
		minValues := 0
		component := actions.ComponentWithActions{
			Type:        discord.ComponentTypeStringSelectMenu,
			Placeholder: "Pick",
			MinValues:   &minValues,
			MaxValues:   2,
			Options: []actions.ComponentSelectOptionWithActions{
				{Label: "Red", ActionSetID: "red"},
				{Label: "Blue", ActionSetID: "blue"},
			},
			ActionSetID:    "set",
			ResetSelection: reset,
		}
		row := []actions.ComponentWithActions{{Type: discord.ComponentTypeActionRow, Components: []actions.ComponentWithActions{component}}}

		parsed, err := m.ParseMessageComponents(row, true)
		if err != nil {
			t.Fatal(err)
		}
		menu := parsed[0].(discord.ActionRowComponent).Components[0].(discord.StringSelectMenuComponent)
		if want := actions.MultiSelectCustomID("set", reset); menu.CustomID != want {
			t.Fatalf("custom ID = %q, want %q", menu.CustomID, want)
		}

		res, err := m.UnparseMessageComponents(parsed)
		if err != nil {
			t.Fatal(err)
		}
		if got := res[0].Components[0]; !reflect.DeepEqual(got, component) {
			t.Fatalf("got %+v, want %+v", got, component)
		}
	}
}

// A select menu that picks one option keeps running the actions of the option.
func TestSingleSelectKeepsOptionActions(t *testing.T) {
	m := &ActionParser{}
	parsed, err := m.ParseMessageComponent(actions.ComponentWithActions{
		Type:        discord.ComponentTypeStringSelectMenu,
		MaxValues:   1,
		Options:     []actions.ComponentSelectOptionWithActions{{Label: "Red", ActionSetID: "red"}},
		ActionSetID: "set",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	menu := parsed.(discord.StringSelectMenuComponent)
	if !strings.HasPrefix(menu.CustomID, actions.SelectMenuCustomIDPrefix) {
		t.Fatalf("custom ID = %q", menu.CustomID)
	}
}

func TestMultiSelectRejectsBadMenus(t *testing.T) {
	options := []actions.ComponentSelectOptionWithActions{{Label: "Red"}, {Label: "Blue"}}
	three, negative := 3, -1
	tests := map[string]actions.ComponentWithActions{
		"more picks than options":   {MaxValues: 3, ActionSetID: "set", Options: options},
		"min above max":             {MinValues: &three, MaxValues: 2, ActionSetID: "set", Options: options},
		"min above the default max": {MinValues: &three, Options: options},
		"negative min":              {MinValues: &negative, Options: options},
		"max above Discord's limit": {MaxValues: 26, ActionSetID: "set", Options: options},
		"negative max":              {MaxValues: -1, Options: options},
		"no action set":             {MaxValues: 2, Options: options},
		"colon in action set":       {MaxValues: 2, ActionSetID: "a:b", Options: options},
		"long action set":           {MaxValues: 2, ActionSetID: strings.Repeat("a", 90), Options: options},
	}
	m := &ActionParser{}
	for name, component := range tests {
		component.Type = discord.ComponentTypeStringSelectMenu
		if _, err := m.ParseMessageComponent(component, true); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}
