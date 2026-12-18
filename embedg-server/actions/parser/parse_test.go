package parser

import (
	"errors"
	"testing"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

func TestParseMessageComponentsWithoutInteractive(t *testing.T) {
	link := actions.ComponentWithActions{Type: discord.ComponentTypeButton, Style: discord.ButtonStyleLink, Label: "Rules", URL: "https://example.com"}
	action := actions.ComponentWithActions{Type: discord.ComponentTypeButton, Style: discord.ButtonStylePrimary, Label: "Role", ActionSetID: "a"}
	selectMenu := actions.ComponentWithActions{Type: discord.ComponentTypeStringSelectMenu}
	text := actions.ComponentWithActions{Type: discord.ComponentTypeTextDisplay, Content: "Hi"}

	row := func(c actions.ComponentWithActions) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeActionRow, Components: []actions.ComponentWithActions{c}}
	}
	section := func(accessory actions.ComponentWithActions) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeSection, Components: []actions.ComponentWithActions{text}, Accessory: &accessory}
	}
	container := func(c actions.ComponentWithActions) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeContainer, Components: []actions.ComponentWithActions{c}}
	}

	tests := []struct {
		name      string
		component actions.ComponentWithActions
		ok        bool
	}{
		{"link button", row(link), true},
		{"text in a container", container(text), true},
		{"link button beside a section", container(section(link)), true},
		{"button with actions", row(action), false},
		{"select menu", row(selectMenu), false},
		{"button with actions beside a section", container(section(action)), false},
	}

	m := &ActionParser{}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := m.ParseMessageComponents([]actions.ComponentWithActions{test.component}, false)
			if test.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !test.ok && !errors.Is(err, ErrInteractiveNotAllowed) {
				t.Fatalf("err = %v, want ErrInteractiveNotAllowed", err)
			}
		})
	}

	if _, err := m.ParseMessageComponents([]actions.ComponentWithActions{row(action)}, true); err != nil {
		t.Fatalf("with the bot: %v", err)
	}
}

func TestParseThumbnailSize(t *testing.T) {
	thumbnail := func(size int) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeThumbnail, Media: &actions.UnfurledMediaItem{URL: "https://example.com/a.png"}, Size: size}
	}

	m := &ActionParser{}
	parsed, err := m.ParseMessageComponent(thumbnail(int(discord.ThumbnailSizeSmall)), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := parsed.(discord.ThumbnailComponent).Size; got != discord.ThumbnailSizeSmall {
		t.Fatalf("size = %d, want %d", got, discord.ThumbnailSizeSmall)
	}

	unparsed, err := m.UnparseMessageComponent(parsed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if unparsed.Size != int(discord.ThumbnailSizeSmall) {
		t.Fatalf("unparsed size = %d, want %d", unparsed.Size, discord.ThumbnailSizeSmall)
	}

	for _, size := range []int{-1, 5} {
		if _, err := m.ParseMessageComponent(thumbnail(size), false); err == nil {
			t.Fatalf("size %d: want an error", size)
		}
	}
}

func TestParseCollapsible(t *testing.T) {
	text := actions.ComponentWithActions{Type: discord.ComponentTypeTextDisplay, Content: "Hi"}
	item := func(label string, components ...actions.ComponentWithActions) actions.ComponentItem {
		return actions.ComponentItem{Label: label, Components: components}
	}
	collapsible := func(items ...actions.ComponentItem) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeCollapsible, Items: items}
	}

	m := &ActionParser{}
	in := collapsible(
		actions.ComponentItem{Label: "Rules", Description: "Read first", Expanded: true, Components: []actions.ComponentWithActions{text}},
		item("FAQ", text, text),
	)
	parsed, err := m.ParseMessageComponents([]actions.ComponentWithActions{in}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c := parsed[0].(discord.CollapsibleComponent)
	if len(c.Items) != 2 || c.Items[0].Label != "Rules" || c.Items[0].Description != "Read first" || !c.Items[0].Expanded || len(c.Items[1].Components) != 2 {
		t.Fatalf("unexpected collapsible %+v", c)
	}

	unparsed, err := m.UnparseMessageComponent(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if unparsed.Type != discord.ComponentTypeCollapsible || len(unparsed.Items) != 2 || unparsed.Items[0].Label != "Rules" ||
		!unparsed.Items[0].Expanded || unparsed.Items[1].Components[1].Content != "Hi" {
		t.Fatalf("unexpected unparsed collapsible %+v", unparsed)
	}

	// A collapsible can be inside a container.
	container := actions.ComponentWithActions{Type: discord.ComponentTypeContainer, Components: []actions.ComponentWithActions{in}}
	if _, err := m.ParseMessageComponents([]actions.ComponentWithActions{container}, false); err != nil {
		t.Fatalf("collapsible in a container: %v", err)
	}

	eleven := make([]actions.ComponentItem, 11)
	for i := range eleven {
		eleven[i] = item("a", text)
	}
	invalid := map[string]actions.ComponentWithActions{
		"no items":         collapsible(),
		"11 items":         collapsible(eleven...),
		"no label":         collapsible(item("", text)),
		"long label":       collapsible(item(string(make([]rune, 101)), text)),
		"long description": collapsible(actions.ComponentItem{Label: "a", Description: string(make([]rune, 101)), Components: []actions.ComponentWithActions{text}}),
		"empty item":       collapsible(item("a")),
		"nested":           collapsible(item("a", collapsible(item("b", text)))),
		"in an action row": {Type: discord.ComponentTypeActionRow, Components: []actions.ComponentWithActions{in}},
	}
	for name, c := range invalid {
		if _, err := m.ParseMessageComponents([]actions.ComponentWithActions{c}, false); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestParseOverflowMenu(t *testing.T) {
	action := actions.ComponentWithActions{Type: discord.ComponentTypeMenuActionItem, Label: "Report", Style: 2, Description: "Tell the mods", ActionSetID: "a"}
	link := actions.ComponentWithActions{Type: discord.ComponentTypeMenuActionItem, Label: "Docs", Style: 3, URL: "https://message.style"}
	menu := func(groups ...actions.ComponentMenuGroup) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeOverflowMenu, Groups: groups}
	}
	group := func(label string, items ...actions.ComponentWithActions) actions.ComponentMenuGroup {
		return actions.ComponentMenuGroup{Label: label, Components: items}
	}
	row := func(cs ...actions.ComponentWithActions) actions.ComponentWithActions {
		return actions.ComponentWithActions{Type: discord.ComponentTypeActionRow, Components: cs}
	}

	m := &ActionParser{}
	in := menu(group("Moderation", action), group("", link))
	parsed, err := m.ParseMessageComponent(in, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	c := parsed.(discord.OverflowMenuComponent)
	if len(c.Groups) != 2 || c.Groups[0].Label != "Moderation" {
		t.Fatalf("unexpected menu %+v", c)
	}
	if item := c.Groups[0].Components[0]; item.CustomID != "action:a" || item.Style != discord.MenuActionItemStyleDanger || item.Description != "Tell the mods" {
		t.Fatalf("unexpected action item %+v", item)
	}
	if item := c.Groups[1].Components[0]; item.CustomID != "" || item.URL != "https://message.style" {
		t.Fatalf("unexpected link item %+v", item)
	}

	unparsed, err := m.UnparseMessageComponent(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if unparsed.Type != discord.ComponentTypeOverflowMenu || unparsed.Groups[0].Components[0].ActionSetID != "a" ||
		unparsed.Groups[0].Components[0].Style != 2 || unparsed.Groups[1].Components[0].URL != "https://message.style" {
		t.Fatalf("unexpected unparsed menu %+v", unparsed)
	}

	// A menu goes in a row with buttons or next to the text of a section.
	button := actions.ComponentWithActions{Type: discord.ComponentTypeButton, Style: discord.ButtonStylePrimary, Label: "a", ActionSetID: "b"}
	text := actions.ComponentWithActions{Type: discord.ComponentTypeTextDisplay, Content: "Hi"}
	section := actions.ComponentWithActions{Type: discord.ComponentTypeSection, Components: []actions.ComponentWithActions{text}, Accessory: &in}
	for name, c := range map[string]actions.ComponentWithActions{"row": row(button, in), "section": section} {
		if _, err := m.ParseMessageComponent(c, true); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	// Without the bot, only menus of links can be sent.
	if _, err := m.ParseMessageComponent(menu(group("", link)), false); err != nil {
		t.Errorf("link menu without the bot: %v", err)
	}
	if _, err := m.ParseMessageComponent(in, false); !errors.Is(err, ErrInteractiveNotAllowed) {
		t.Errorf("action menu without the bot: got %v", err)
	}

	nine := make([]actions.ComponentWithActions, 9)
	for i := range nine {
		nine[i] = action
	}
	long := action
	long.Label = string(make([]rune, 81))
	noURL := link
	noURL.URL = ""
	badStyle := action
	badStyle.Style = 4
	notAnItem := button
	invalid := map[string]actions.ComponentWithActions{
		"no groups":         menu(),
		"empty group":       menu(group("a")),
		"9 items":           menu(group("", nine[:5]...), group("", nine[5:]...)),
		"long label":        menu(group("", long)),
		"long group label":  menu(group(string(make([]rune, 81)), action)),
		"link without URL":  menu(group("", noURL)),
		"unknown style":     menu(group("", badStyle)),
		"button in a menu":  menu(group("", notAnItem)),
		"row with a select": row(in, actions.ComponentWithActions{Type: discord.ComponentTypeUserSelectMenu, ActionSetID: "c"}),
	}
	for name, c := range invalid {
		if _, err := m.ParseMessageComponent(c, true); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
