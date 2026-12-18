package assistant

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

func TestCleanUpSharedActionSets(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{
		"components": [{"type": 1, "components": [
			{"type": 2, "style": 1, "action_set_id": "a"},
			{"type": 2, "style": 5, "url": "https://example.com", "action_set_id": "a"},
			{"type": 2, "style": 1, "action_set_id": "a"}
		]}, {"type": 1, "components": [
			{"type": 3, "options": [{"action_set_id": "a_2"}, {"action_set_id": "a"}]}
		]}],
		"actions": {"a": {"actions": [{"type": 1, "text": "hi"}]}, "a_2": {"actions": []}}
	}`), &msg)

	cleanUp(msg)

	var ids []string
	walkComponents(msg, func(c map[string]any, _ string) {
		for _, owner := range actionSetOwners(c) {
			ids = append(ids, owner["action_set_id"].(string))
		}
	})
	// Link buttons have no action set, and "a_2" is taken.
	if want := []string{"a", "a_3", "a_2", "a_4"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	sets := msg["actions"].(map[string]any)
	if !reflect.DeepEqual(sets["a_3"], sets["a"]) || !reflect.DeepEqual(sets["a_4"], sets["a"]) {
		t.Errorf("actions = %v", sets)
	}
	// A copy, so changing one doesn't change the other.
	sets["a_3"].(map[string]any)["actions"] = nil
	if sets["a"].(map[string]any)["actions"] == nil {
		t.Error("shared action set was changed")
	}
}

func TestCleanUpSectionsWithoutAccessory(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{"components": [{"type": 17, "components": [
		{"type": 9, "components": [{"type": 10, "content": "a"}, {"type": 10, "content": "b"}]},
		{"type": 9, "components": [{"type": 10, "content": "c"}], "accessory": {"type": 11, "media": {"url": ""}}},
		{"type": 9, "components": [{"type": 10, "content": "d"}], "accessory": {"type": 11, "media": {"url": "https://example.com/a.png"}}}
	]}]}`), &msg)

	cleanUp(msg)

	container := msg["components"].([]any)[0].(map[string]any)
	got, _ := json.Marshal(container["components"])
	want := `[{"content":"a\nb","type":10},{"content":"c","type":10},` +
		`{"accessory":{"media":{"url":"https://example.com/a.png"},"type":11},"components":[{"content":"d","type":10}],"type":9}]`
	if string(got) != want {
		t.Errorf("components = %s", got)
	}
}

func TestCheck(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{
		"flags": 32768,
		"components": [{"type": 13, "file": {"url": "attachment://a.png"}}, {"type": 9, "accessory": {"type": 2, "style": 1}}],
		"actions": {
			"b": {"actions": [{"type": 2, "target_id": "2"}, {"type": 3, "target_id": "99"}, {"type": 7, "message": {"content": "Thanks!"}}]},
			"a": {"actions": [{"type": 1, "text": "hi"}, {"type": 5, "target_id": "made_up"}, {"type": 10, "role_ids": ["2", "4", "98"]}, {"type": 4, "target_id": "4"}]}
		}
	}`), &msg)

	guild := testGuild
	guild.Features = model.PlanFeatures{MaxActionsPerComponent: 3}
	// A response with a message of its own names no saved message to look for.
	want := []string{
		"actions.a: The plan allows 3 actions per button or option, not 4.",
		`Action 2 of action set "a" uses saved message made_up, which the server doesn't have. Use one from the list, or remove the action and ask the user.`,
		`Action 3 of action set "a" uses role 98, which the server doesn't have. Use one from the list, or remove the action and ask the user.`,
		`Action 4 of action set "a" gives or takes the managed role 4, which isn't possible. Use another role or remove the action.`,
		`Action 2 of action set "b" uses role 99, which the server doesn't have. Use one from the list, or remove the action and ask the user.`,
	}
	if issues := check(msg, guild); !reflect.DeepEqual(issues, want) {
		t.Errorf("issues = %#v", issues)
	}

	// Without the bot there are no roles to check against.
	guild.HasBot = false
	if issues := check(msg, guild); len(issues) != 1 {
		t.Errorf("issues = %v", issues)
	}
}

func TestCleanUpEmptyURLs(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{"avatar_url": "", "embeds": [{
		"title": "Hi", "url": "", "author": {"name": "", "icon_url": ""},
		"image": {"url": ""}, "thumbnail": {"url": "https://example.com/a.png"},
		"footer": {"text": "Bye", "icon_url": ""}
	}]}`), &msg)

	cleanUp(msg)

	want := `{"embeds":[{"footer":{"text":"Bye"},"thumbnail":{"url":"https://example.com/a.png"},"title":"Hi"}]}`
	if got, _ := json.Marshal(msg); string(got) != want {
		t.Errorf("message = %s", got)
	}
}

func TestCheckPlacement(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{"components": [
		{"type": 10, "content": "Not in a classic message"},
		{"type": 1, "components": [{"type": 10, "content": "Not in a row"}, {"type": 2, "style": 1}]}
	]}`), &msg)

	want := []string{
		"components.0: A component of type 10 can't be at the top of this message.",
		"components.1.components.0: A component of type 10 can't be in a component of type 1.",
	}
	if issues := checkPlacement(msg); !reflect.DeepEqual(issues, want) {
		t.Errorf("issues = %#v", issues)
	}

	msg["flags"] = float64(1 << 15)
	msg["components"] = []any{
		map[string]any{"type": float64(17), "components": []any{
			map[string]any{"type": float64(9), "components": []any{}, "accessory": map[string]any{"type": float64(10)}},
		}},
	}
	want = []string{"components.0.components.0.accessory: A component of type 10 can't be the accessory of a section."}
	if issues := checkPlacement(msg); !reflect.DeepEqual(issues, want) {
		t.Errorf("issues = %#v", issues)
	}
}

func TestCheckCollapsibles(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{"flags": 32768, "components": [
		{"type": 10, "content": "a"},
		{"type": 24, "items": [{"label": "a", "components": [
			{"type": 9, "components": [{"type": 10, "content": "b"}]},
			{"type": 1, "components": [{"type": 2, "style": 1, "action_set_id": "a"}]},
			{"type": 24, "items": []}
		]}]},
		{"type": 17, "components": [{"type": 24, "items": [{"label": "b", "components": [
			{"type": 1, "components": [{"type": 2, "style": 1, "action_set_id": "a"}]}
		]}]}]}
	], "actions": {"a": {"actions": []}}}`), &msg)

	cleanUp(msg)

	// The section without an accessory in the item is unwrapped, and the second button gets its own
	// action set.
	item := msg["components"].([]any)[1].(map[string]any)["items"].([]any)[0].(map[string]any)
	if got := typeOf(item["components"].([]any)[0].(map[string]any)); got != 10 {
		t.Errorf("type = %d, want 10", got)
	}
	var ids []string
	walkComponents(msg, func(c map[string]any, _ string) {
		for _, owner := range actionSetOwners(c) {
			ids = append(ids, owner["action_set_id"].(string))
		}
	})
	if want := []string{"a", "a_2"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}

	// Collapsibles can be at the top and in containers, but not in another collapsible.
	want := []string{"components.1.items.0.components.2: A component of type 24 can't be in a component of type 24."}
	if issues := checkPlacement(msg); !reflect.DeepEqual(issues, want) {
		t.Errorf("issues = %#v", issues)
	}
}

func TestCheckOverflowMenus(t *testing.T) {
	var msg map[string]any
	json.Unmarshal([]byte(`{"flags": 32768, "components": [
		{"type": 1, "components": [{"type": 2, "style": 1, "action_set_id": "a"}, {"type": 25, "groups": [
			{"components": [{"type": 26, "style": 1, "action_set_id": "a"}, {"type": 26, "style": 3, "url": "https://example.com"}]}
		]}]},
		{"type": 9, "components": [{"type": 10, "content": "a"}], "accessory": {"type": 25, "groups": [
			{"components": [{"type": 26, "style": 2, "action_set_id": "a"}, {"type": 10, "content": "b"}]}
		]}}
	], "actions": {"a": {"actions": []}}}`), &msg)

	cleanUp(msg)

	// Menu items that share an action set get their own, and link items have none.
	var ids []string
	walkComponents(msg, func(c map[string]any, _ string) {
		for _, owner := range actionSetOwners(c) {
			ids = append(ids, owner["action_set_id"].(string))
		}
	})
	if want := []string{"a", "a_2", "a_3"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}

	// Overflow menus can be in action rows and section accessories, and only hold menu items.
	want := []string{"components.1.accessory.groups.0.components.1: A component of type 10 can't be in a component of type 25."}
	if issues := checkPlacement(msg); !reflect.DeepEqual(issues, want) {
		t.Errorf("issues = %#v", issues)
	}
}
