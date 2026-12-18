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
