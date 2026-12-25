package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"unicode/utf8"
)

// A component embed replaces the standard link preview with a Components V2
// layout that Discord reads from the page:
// https://discord.com/developers/docs/link-previews/component-embeds
//
// It is a read-only subset of message components: no select menus, no files,
// link buttons and link menu items only, and no keys beyond the ones listed
// per type. Discord
// drops the whole payload when it sees anything else, so what goes into the
// page is built from these structs rather than from the bytes a client sent.
type ComponentEmbed struct {
	Component ComponentEmbedComponent `json:"component"`
}

type ComponentEmbedComponent struct {
	Type int `json:"type"`

	// Action row, section and container.
	Components []ComponentEmbedComponent `json:"components,omitempty"`

	// Button and menu item.
	Style    int                  `json:"style,omitempty"`
	Label    string               `json:"label,omitempty"`
	URL      string               `json:"url,omitempty"`
	Emoji    *ComponentEmbedEmoji `json:"emoji,omitempty"`
	Disabled bool                 `json:"disabled,omitempty"`

	// Section.
	Accessory *ComponentEmbedComponent `json:"accessory,omitempty"`

	// Text display.
	Content string `json:"content,omitempty"`

	// Thumbnail, and the description of a menu item.
	Media       *ComponentEmbedMedia `json:"media,omitempty"`
	Description string               `json:"description,omitempty"`
	Spoiler     bool                 `json:"spoiler,omitempty"`
	Size        int                  `json:"size,omitempty"`

	// Media gallery and collapsible.
	Items []ComponentEmbedItem `json:"items,omitempty"`

	// Overflow menu.
	Groups []ComponentEmbedMenuGroup `json:"groups,omitempty"`

	// Separator.
	Divider *bool `json:"divider,omitempty"`
	Spacing int   `json:"spacing,omitempty"`

	// Container.
	AccentColor *int `json:"accent_color,omitempty"`
}

// ComponentEmbedItem is an item of a media gallery or of a collapsible. Both
// use the "items" key, so one struct holds the fields of either and each is
// checked against the keys its parent allows.
type ComponentEmbedItem struct {
	// Media gallery item.
	Media   *ComponentEmbedMedia `json:"media,omitempty"`
	Spoiler bool                 `json:"spoiler,omitempty"`

	// Both.
	Description string `json:"description,omitempty"`

	// Collapsible item.
	Label      string                    `json:"label,omitempty"`
	Expanded   bool                      `json:"expanded,omitempty"`
	Components []ComponentEmbedComponent `json:"components,omitempty"`
}

type ComponentEmbedMenuGroup struct {
	Label      string                    `json:"label,omitempty"`
	Components []ComponentEmbedComponent `json:"components"`
}

type ComponentEmbedMedia struct {
	URL string `json:"url"`
}

type ComponentEmbedEmoji struct {
	ID       string `json:"id,omitempty"`
	Name     string `json:"name,omitempty"`
	Animated bool   `json:"animated,omitempty"`
}

const (
	componentEmbedMaxComponents = 40
	componentEmbedMaxURLLength  = 2048
	// Discord allows 8 items in an overflow menu, across all its groups.
	componentEmbedMaxMenuItems = 8
	// Discord drops payloads over 3,000 bytes as they appear in the page,
	// escape sequences like \u003c counted at full length.
	componentEmbedMaxBytes = 3000
	// What a client may send before it is parsed. Whitespace makes it larger
	// than the payload that ends up in the page.
	componentEmbedMaxInputBytes = 16 * 1024
)

// ComponentEmbedAttribution ends the component embed of every link created
// without a paid plan. Whoever posts a link can hide its URL behind an
// invisible masked link, and the preview then looks like their own message,
// which is how fake Nitro gifts were made with it.
const ComponentEmbedAttribution = "-# Link preview from [message.style](https://message.style)"

const componentEmbedAttributionText = "Link preview from message.style"

// WithAttribution returns the embed with ComponentEmbedAttribution as the last
// component of its container.
func (e ComponentEmbed) WithAttribution() ComponentEmbed {
	e.Component.Components = append(slices.Clip(e.Component.Components), ComponentEmbedComponent{
		Type:    10,
		Content: ComponentEmbedAttribution,
	})
	return e
}

// ParseComponentEmbed reads a payload from a client and returns it only if
// Discord would accept it, with the attribution added if it's set. The
// attribution isn't part of the returned embed, it's added when the page is
// rendered.
func ParseComponentEmbed(raw []byte, attribution bool) (*ComponentEmbed, error) {
	if len(raw) > componentEmbedMaxInputBytes {
		return nil, fmt.Errorf("component embed is larger than %d bytes", componentEmbedMaxInputBytes)
	}

	var embed ComponentEmbed
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&embed); err != nil {
		return nil, fmt.Errorf("invalid component embed: %w", err)
	}

	if err := validateComponentEmbed(embed); err != nil {
		return nil, err
	}
	if attribution {
		if err := validateComponentEmbed(embed.WithAttribution()); err != nil {
			return nil, fmt.Errorf("%w, with one spot taken by the %q line", err, componentEmbedAttributionText)
		}
	}

	return &embed, nil
}

func validateComponentEmbed(embed ComponentEmbed) error {
	count := 0
	if err := validateComponentEmbedComponent(embed.Component, []int{17}, &count); err != nil {
		return err
	}

	// json.Marshal escapes the same characters the page does, so this is the
	// size Discord sees.
	payload, err := json.Marshal(embed)
	if err != nil {
		return err
	}
	if len(payload) > componentEmbedMaxBytes {
		return fmt.Errorf("component embed is %d bytes, Discord allows at most %d", len(payload), componentEmbedMaxBytes)
	}
	return nil
}

// What a component may hold: how many children and of which types. A type
// missing from its parent's list invalidates the payload.
var componentEmbedChildren = map[int]struct {
	min, max int
	types    []int
	what     string
}{
	17: {1, 10, []int{1, 9, 10, 12, 14, 24}, "container must have between 1 and 10 components"},
	1:  {1, 5, []int{2, 25}, "button row must have between 1 and 5 buttons and overflow menus"},
	9:  {1, 3, []int{10}, "section must have between 1 and 3 text displays"},
}

var componentEmbedAccessoryTypes = []int{2, 11, 25}

// What a collapsible item holds: what a container holds, except another
// collapsible.
var componentEmbedCollapsibleItemTypes = []int{1, 9, 10, 12, 14}

// The keys each component type may carry. Discord drops a payload that holds
// anything else, so a field belonging to another type is rejected rather than
// silently dropped when the payload is written out again.
var componentEmbedFields = map[int][]string{
	1:  {"components"},
	2:  {"style", "label", "url", "emoji", "disabled"},
	9:  {"components", "accessory"},
	10: {"content"},
	11: {"media", "description", "spoiler", "size"},
	12: {"items"},
	14: {"divider", "spacing"},
	17: {"components", "accent_color", "spoiler"},
	24: {"items"},
	25: {"groups"},
	26: {"style", "label", "url", "emoji", "disabled", "description"},
}

func validateComponentEmbedComponent(c ComponentEmbedComponent, allowedTypes []int, count *int) error {
	*count++
	if *count > componentEmbedMaxComponents {
		return fmt.Errorf("component embed has more than %d components", componentEmbedMaxComponents)
	}

	if !slices.Contains(allowedTypes, c.Type) {
		return fmt.Errorf("component type %d is not allowed here", c.Type)
	}

	if children, ok := componentEmbedChildren[c.Type]; ok {
		if len(c.Components) < children.min || len(c.Components) > children.max {
			return fmt.Errorf("%s", children.what)
		}
		for _, child := range c.Components {
			if err := validateComponentEmbedComponent(child, children.types, count); err != nil {
				return err
			}
		}
	}

	switch c.Type {
	case 17: // container
		if c.AccentColor != nil && (*c.AccentColor < 0 || *c.AccentColor > 0xFFFFFF) {
			return fmt.Errorf("accent color is out of range")
		}
	case 9: // section
		if c.Accessory == nil {
			return fmt.Errorf("section must have an accessory")
		}
		if err := validateComponentEmbedComponent(*c.Accessory, componentEmbedAccessoryTypes, count); err != nil {
			return err
		}
	case 2: // button
		if c.Style != 5 {
			return fmt.Errorf("component embeds only allow link buttons")
		}
		if err := validateComponentEmbedURL(c.URL); err != nil {
			return fmt.Errorf("button url: %w", err)
		}
		if c.Label == "" && c.Emoji == nil {
			return fmt.Errorf("button must have a label or an emoji")
		}
		if utf8.RuneCountInString(c.Label) > 80 {
			return fmt.Errorf("button label is longer than 80 characters")
		}
	case 10: // text display
		if c.Content == "" {
			return fmt.Errorf("text display must have content")
		}
	case 11: // thumbnail
		if c.Media == nil {
			return fmt.Errorf("thumbnail must have media")
		}
		if err := validateComponentEmbedURL(c.Media.URL); err != nil {
			return fmt.Errorf("thumbnail media: %w", err)
		}
		if c.Size < 0 || c.Size > 4 {
			return fmt.Errorf("thumbnail size %d is invalid", c.Size)
		}
	case 12: // media gallery
		if len(c.Items) == 0 || len(c.Items) > 10 {
			return fmt.Errorf("media gallery must have between 1 and 10 items")
		}
		for _, item := range c.Items {
			if item.Media == nil {
				return fmt.Errorf("media gallery item must have media")
			}
			if err := validateComponentEmbedURL(item.Media.URL); err != nil {
				return fmt.Errorf("media gallery item: %w", err)
			}
			if item.Label != "" || item.Expanded || len(item.Components) != 0 {
				return fmt.Errorf("media gallery item only allows media, description and spoiler")
			}
		}
	case 24: // collapsible
		if len(c.Items) == 0 || len(c.Items) > 10 {
			return fmt.Errorf("collapsible must have between 1 and 10 items")
		}
		for _, item := range c.Items {
			if item.Media != nil || item.Spoiler {
				return fmt.Errorf("collapsible item only allows label, description, expanded and components")
			}
			if item.Label == "" || utf8.RuneCountInString(item.Label) > 100 {
				return fmt.Errorf("collapsible item label must have between 1 and 100 characters")
			}
			if utf8.RuneCountInString(item.Description) > 100 {
				return fmt.Errorf("collapsible item description is longer than 100 characters")
			}
			if len(item.Components) == 0 || len(item.Components) > 10 {
				return fmt.Errorf("collapsible item must have between 1 and 10 components")
			}
			// The items themselves don't count toward the limit, only what's in them.
			for _, child := range item.Components {
				if err := validateComponentEmbedComponent(child, componentEmbedCollapsibleItemTypes, count); err != nil {
					return err
				}
			}
		}
	case 25: // overflow menu
		if len(c.Groups) == 0 {
			return fmt.Errorf("overflow menu must have at least 1 group")
		}
		items := 0
		for _, group := range c.Groups {
			if utf8.RuneCountInString(group.Label) > 80 {
				return fmt.Errorf("overflow menu group label is longer than 80 characters")
			}
			if len(group.Components) == 0 {
				return fmt.Errorf("overflow menu group must have at least 1 item")
			}
			items += len(group.Components)
			if items > componentEmbedMaxMenuItems {
				return fmt.Errorf("overflow menu can have at most %d items", componentEmbedMaxMenuItems)
			}
			for _, child := range group.Components {
				if err := validateComponentEmbedComponent(child, []int{26}, count); err != nil {
					return err
				}
			}
		}
	case 26: // menu item
		if c.Style != 3 {
			return fmt.Errorf("component embeds only allow link menu items")
		}
		if err := validateComponentEmbedURL(c.URL); err != nil {
			return fmt.Errorf("menu item url: %w", err)
		}
		if len(c.URL) > 512 {
			return fmt.Errorf("menu item url is longer than 512 characters")
		}
		if c.Label == "" || utf8.RuneCountInString(c.Label) > 80 {
			return fmt.Errorf("menu item label must have between 1 and 80 characters")
		}
		if utf8.RuneCountInString(c.Description) > 100 {
			return fmt.Errorf("menu item description is longer than 100 characters")
		}
	case 14: // separator
		if c.Spacing != 0 && c.Spacing != 1 && c.Spacing != 2 {
			return fmt.Errorf("separator spacing must be 1 or 2")
		}
	}

	return componentEmbedUnusedFields(c)
}

func componentEmbedUnusedFields(c ComponentEmbedComponent) error {
	allowed := componentEmbedFields[c.Type]

	for _, field := range [...]struct {
		name string
		set  bool
	}{
		{"components", len(c.Components) != 0},
		{"style", c.Style != 0},
		{"label", c.Label != ""},
		{"url", c.URL != ""},
		{"emoji", c.Emoji != nil},
		{"disabled", c.Disabled},
		{"accessory", c.Accessory != nil},
		{"content", c.Content != ""},
		{"media", c.Media != nil},
		{"description", c.Description != ""},
		{"spoiler", c.Spoiler},
		{"size", c.Size != 0},
		{"items", len(c.Items) != 0},
		{"divider", c.Divider != nil},
		{"spacing", c.Spacing != 0},
		{"accent_color", c.AccentColor != nil},
		{"groups", len(c.Groups) != 0},
	} {
		if field.set && !slices.Contains(allowed, field.name) {
			return fmt.Errorf("component type %d does not allow %q", c.Type, field.name)
		}
	}

	return nil
}

func validateComponentEmbedURL(rawURL string) error {
	if rawURL == "" {
		return fmt.Errorf("url is required")
	}
	if len(rawURL) > componentEmbedMaxURLLength {
		return fmt.Errorf("url is longer than %d characters", componentEmbedMaxURLLength)
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("url must be http or https")
	}

	return nil
}
