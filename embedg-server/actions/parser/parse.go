package parser

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/disgoorg/disgo/discord"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type ActionParser struct {
	accessManager     *access.AccessManager
	actionSetStore    store.MessageActionSetStore
	savedMessageStore store.SavedMessageStore
	guildState        *guildstate.Provider
}

func New(
	accessManager *access.AccessManager,
	actionSetStore store.MessageActionSetStore,
	savedMessageStore store.SavedMessageStore,
	guildState *guildstate.Provider,
) *ActionParser {
	return &ActionParser{
		accessManager:     accessManager,
		actionSetStore:    actionSetStore,
		savedMessageStore: savedMessageStore,
		guildState:        guildState,
	}
}

// ErrInteractiveNotAllowed is returned for buttons with actions and select menus when they aren't
// allowed.
var ErrInteractiveNotAllowed = errors.New("buttons with actions and select menus need the bot to handle them")

// ParseMessageComponents turns the components into what Discord takes. Without allowInteractive,
// buttons with actions and select menus are refused, as only the bot can handle them.
func (m *ActionParser) ParseMessageComponents(data []actions.ComponentWithActions, allowInteractive bool) ([]discord.LayoutComponent, error) {
	components := make([]discord.LayoutComponent, 0, len(data))

	for _, component := range data {
		parsed, err := m.ParseMessageComponent(component, allowInteractive)
		if err != nil {
			return nil, err
		}

		// Convert to LayoutComponent
		if layoutComp, ok := parsed.(discord.LayoutComponent); ok {
			components = append(components, layoutComp)
		} else {
			return nil, fmt.Errorf("component type %T cannot be used as LayoutComponent", parsed)
		}
	}

	return components, nil
}

func (m *ActionParser) ParseMessageComponent(data actions.ComponentWithActions, allowInteractive bool) (discord.Component, error) {
	if !allowInteractive && data.Interactive() {
		return nil, ErrInteractiveNotAllowed
	}

	switch data.Type {
	case discord.ComponentTypeActionRow:
		ar := discord.ActionRowComponent{
			ID:         data.ID,
			Components: make([]discord.ActionRowSubComponent, 0, len(data.Components)),
		}

		hasMenu, hasSelect := false, false
		for _, component := range data.Components {
			parsed, err := m.ParseMessageComponent(component, allowInteractive)
			if err != nil {
				return nil, err
			}

			if subComp, ok := parsed.(discord.ActionRowSubComponent); ok {
				ar.Components = append(ar.Components, subComp)
			} else {
				return nil, fmt.Errorf("component type %T cannot be used as ActionRowSubComponent", parsed)
			}

			switch parsed.(type) {
			case discord.OverflowMenuComponent:
				hasMenu = true
			case discord.ButtonComponent:
			default:
				hasSelect = true
			}
		}
		if hasMenu && hasSelect {
			return nil, errors.New("an overflow menu can only be in a row with buttons")
		}

		return ar, nil
	case discord.ComponentTypeButton:
		if data.Style == discord.ButtonStyleLink {
			return discord.ButtonComponent{
				Label:    data.Label,
				Style:    data.Style,
				Disabled: data.Disabled,
				URL:      data.URL,
				Emoji:    data.Emoji,
			}, nil
		} else {
			return discord.ButtonComponent{
				CustomID: "action:" + data.ActionSetID,
				Label:    data.Label,
				Style:    data.Style,
				Disabled: data.Disabled,
				Emoji:    data.Emoji,
			}, nil
		}
	case discord.ComponentTypeStringSelectMenu:
		options := make([]discord.StringSelectMenuOption, len(data.Options))
		for x, option := range data.Options {
			options[x] = discord.StringSelectMenuOption{
				Label:       option.Label,
				Value:       "action:" + option.ActionSetID,
				Description: option.Description,
				Default:     option.Default,
				Emoji:       option.Emoji,
			}
		}

		customID := actions.SelectMenuCustomIDPrefix
		if data.ResetSelection {
			customID = actions.ResetSelectMenuCustomIDPrefix
		}

		return discord.StringSelectMenuComponent{
			CustomID:    customID + common.InternalID(),
			Placeholder: data.Placeholder,
			MinValues:   data.MinValues,
			MaxValues:   data.MaxValues,
			Options:     options,
			Disabled:    data.Disabled,
		}, nil
	case discord.ComponentTypeUserSelectMenu, discord.ComponentTypeRoleSelectMenu,
		discord.ComponentTypeMentionableSelectMenu, discord.ComponentTypeChannelSelectMenu:
		return parseEntitySelect(data)
	case discord.ComponentTypeSection:
		se := discord.SectionComponent{
			Components: make([]discord.SectionSubComponent, 0, len(data.Components)),
		}

		for _, component := range data.Components {
			parsed, err := m.ParseMessageComponent(component, allowInteractive)
			if err != nil {
				return nil, err
			}

			if sectionSubComp, ok := parsed.(discord.SectionSubComponent); ok {
				se.Components = append(se.Components, sectionSubComp)
			} else {
				return nil, fmt.Errorf("component type %T cannot be used as SectionSubComponent", parsed)
			}
		}

		if data.Accessory != nil {
			parsed, err := m.ParseMessageComponent(*data.Accessory, allowInteractive)
			if err != nil {
				return nil, err
			}
			if sectionAccessoryComp, ok := parsed.(discord.SectionAccessoryComponent); ok {
				se.Accessory = sectionAccessoryComp
			} else {
				return nil, fmt.Errorf("component type %T cannot be used as SectionAccessoryComponent", parsed)
			}
		}

		return se, nil
	case discord.ComponentTypeTextDisplay:
		return discord.TextDisplayComponent{
			Content: data.Content,
		}, nil
	case discord.ComponentTypeThumbnail:
		if data.Media == nil {
			return nil, errors.New("media is required for thumbnail component")
		}
		if data.Size < int(discord.ThumbnailSizeLargeResponsive) || data.Size > int(discord.ThumbnailSizeSmall) {
			return nil, fmt.Errorf("invalid thumbnail size %d", data.Size)
		}

		return discord.ThumbnailComponent{
			Media:       discord.UnfurledMediaItem{URL: data.Media.URL},
			Description: data.Description,
			Spoiler:     data.Spoiler,
			Size:        discord.ThumbnailSize(data.Size),
		}, nil
	case discord.ComponentTypeMediaGallery:
		items := make([]discord.MediaGalleryItem, len(data.Items))
		for x, item := range data.Items {
			items[x] = discord.MediaGalleryItem{
				Media:       discord.UnfurledMediaItem{URL: item.Media.URL},
				Description: item.Description,
				Spoiler:     item.Spoiler,
			}
		}

		return discord.MediaGalleryComponent{
			Items: items,
		}, nil
	case discord.ComponentTypeFile:
		if data.File == nil {
			return nil, errors.New("file is required for file component")
		}

		return discord.FileComponent{
			File:    discord.UnfurledMediaItem{URL: data.File.URL},
			Spoiler: data.Spoiler,
		}, nil
	case discord.ComponentTypeSeparator:
		return discord.SeparatorComponent{
			// Passed through as a pointer so that an explicit false isn't lost,
			// Discord defaults the divider to true when it's missing.
			Divider: data.Divider,
			Spacing: discord.SeparatorSpacingSize(data.Spacing),
		}, nil
	case discord.ComponentTypeContainer:
		c := discord.ContainerComponent{
			Components:  make([]discord.ContainerSubComponent, 0, len(data.Components)),
			AccentColor: data.AccentColor,
			Spoiler:     data.Spoiler,
		}

		for _, component := range data.Components {
			parsed, err := m.ParseMessageComponent(component, allowInteractive)
			if err != nil {
				return nil, err
			}

			if containerSubComp, ok := parsed.(discord.ContainerSubComponent); ok {
				c.Components = append(c.Components, containerSubComp)
			} else {
				return nil, fmt.Errorf("component type %T cannot be used as ContainerSubComponent", parsed)
			}
		}

		return c, nil
	case discord.ComponentTypeCollapsible:
		return m.parseCollapsible(data, allowInteractive)
	case discord.ComponentTypeOverflowMenu:
		return parseOverflowMenu(data, allowInteractive)
	default:
		return nil, errors.New("invalid component type")
	}
}

// Discord's limits for an overflow menu.
const (
	maxOverflowMenuItems      = 8
	maxOverflowMenuLabelLen   = 80
	maxMenuItemDescriptionLen = 100
	maxMenuItemURLLen         = 512
)

// parseOverflowMenu builds an overflow menu. Its items run action sets like buttons do, or open a
// link.
func parseOverflowMenu(data actions.ComponentWithActions, allowInteractive bool) (discord.Component, error) {
	if len(data.Groups) < 1 || len(data.Groups) > maxOverflowMenuItems {
		return nil, fmt.Errorf("an overflow menu needs between 1 and %d groups", maxOverflowMenuItems)
	}

	menu := discord.OverflowMenuComponent{
		ID:     data.ID,
		Groups: make([]discord.OverflowMenuGroup, 0, len(data.Groups)),
	}
	items := 0
	for i, group := range data.Groups {
		if utf8.RuneCountInString(group.Label) > maxOverflowMenuLabelLen {
			return nil, fmt.Errorf("the label of group %d of an overflow menu can't be longer than %d characters", i+1, maxOverflowMenuLabelLen)
		}
		if len(group.Components) == 0 {
			return nil, fmt.Errorf("group %d of an overflow menu has no items", i+1)
		}

		g := discord.OverflowMenuGroup{
			Label:      group.Label,
			Components: make([]discord.MenuActionItemComponent, 0, len(group.Components)),
		}
		for _, item := range group.Components {
			items++
			parsed, err := parseMenuActionItem(item, allowInteractive)
			if err != nil {
				return nil, err
			}
			g.Components = append(g.Components, parsed)
		}
		menu.Groups = append(menu.Groups, g)
	}
	if items > maxOverflowMenuItems {
		return nil, fmt.Errorf("an overflow menu can have at most %d items", maxOverflowMenuItems)
	}
	return menu, nil
}

func parseMenuActionItem(data actions.ComponentWithActions, allowInteractive bool) (discord.MenuActionItemComponent, error) {
	if data.Type != discord.ComponentTypeMenuActionItem {
		return discord.MenuActionItemComponent{}, fmt.Errorf("component type %d cannot be used in an overflow menu", data.Type)
	}
	if !allowInteractive && data.Interactive() {
		return discord.MenuActionItemComponent{}, ErrInteractiveNotAllowed
	}

	style := discord.MenuActionItemStyle(data.Style)
	if style == 0 {
		style = discord.MenuActionItemStyleDefault
	}
	if style < discord.MenuActionItemStyleDefault || style > discord.MenuActionItemStyleLink {
		return discord.MenuActionItemComponent{}, fmt.Errorf("invalid menu item style %d", data.Style)
	}
	if n := utf8.RuneCountInString(data.Label); n < 1 || n > maxOverflowMenuLabelLen {
		return discord.MenuActionItemComponent{}, fmt.Errorf("the label of a menu item must be between 1 and %d characters long", maxOverflowMenuLabelLen)
	}
	if utf8.RuneCountInString(data.Description) > maxMenuItemDescriptionLen {
		return discord.MenuActionItemComponent{}, fmt.Errorf("the description of a menu item can't be longer than %d characters", maxMenuItemDescriptionLen)
	}

	item := discord.MenuActionItemComponent{
		Label:       data.Label,
		Style:       style,
		Description: data.Description,
		Emoji:       data.Emoji,
		Disabled:    data.Disabled,
	}
	if style == discord.MenuActionItemStyleLink {
		if data.URL == "" || len(data.URL) > maxMenuItemURLLen {
			return discord.MenuActionItemComponent{}, fmt.Errorf("a link menu item needs a URL of up to %d characters", maxMenuItemURLLen)
		}
		item.URL = data.URL
	} else {
		item.CustomID = "action:" + data.ActionSetID
	}
	return item, nil
}

// Discord's limits for a collapsible.
const (
	maxCollapsibleItems       = 10
	maxCollapsibleItemTextLen = 100
)

// parseCollapsible builds a collapsible. It can't be inside another one, which the component types
// of its items enforce.
func (m *ActionParser) parseCollapsible(data actions.ComponentWithActions, allowInteractive bool) (discord.Component, error) {
	if len(data.Items) < 1 || len(data.Items) > maxCollapsibleItems {
		return nil, fmt.Errorf("a collapsible needs between 1 and %d items", maxCollapsibleItems)
	}

	c := discord.CollapsibleComponent{
		ID:    data.ID,
		Items: make([]discord.CollapsibleItem, 0, len(data.Items)),
	}
	for i, item := range data.Items {
		if n := utf8.RuneCountInString(item.Label); n < 1 || n > maxCollapsibleItemTextLen {
			return nil, fmt.Errorf("the label of collapsible item %d must be between 1 and %d characters long", i+1, maxCollapsibleItemTextLen)
		}
		if utf8.RuneCountInString(item.Description) > maxCollapsibleItemTextLen {
			return nil, fmt.Errorf("the description of collapsible item %d can't be longer than %d characters", i+1, maxCollapsibleItemTextLen)
		}
		if len(item.Components) == 0 {
			return nil, fmt.Errorf("collapsible item %d has no components", i+1)
		}

		components := make([]discord.CollapsibleSubComponent, 0, len(item.Components))
		for _, component := range item.Components {
			parsed, err := m.ParseMessageComponent(component, allowInteractive)
			if err != nil {
				return nil, err
			}
			sub, ok := parsed.(discord.CollapsibleSubComponent)
			if !ok {
				return nil, fmt.Errorf("component type %T cannot be used inside a collapsible", parsed)
			}
			components = append(components, sub)
		}

		c.Items = append(c.Items, discord.CollapsibleItem{
			Label:       item.Label,
			Description: item.Description,
			Components:  components,
			Expanded:    item.Expanded,
		})
	}
	return c, nil
}

// parseEntitySelect builds a user, role, mentionable or channel select.
func parseEntitySelect(data actions.ComponentWithActions) (discord.Component, error) {
	// The colon separates the action set ID from the reset marker and the nonce.
	if strings.Contains(data.ActionSetID, ":") {
		return nil, fmt.Errorf("action set ID %q can't contain a colon", data.ActionSetID)
	}
	// The custom ID has to stay within Discord's 100 characters once a reset adds the longest nonce.
	if len(actions.EntitySelectCustomID(data.ActionSetID, true, strings.Repeat("z", 13))) > 100 {
		return nil, fmt.Errorf("action set ID %q is too long", data.ActionSetID)
	}

	customID := actions.EntitySelectCustomID(data.ActionSetID, data.ResetSelection, "")

	switch data.Type {
	case discord.ComponentTypeRoleSelectMenu:
		return discord.RoleSelectMenuComponent{
			CustomID:    customID,
			Placeholder: data.Placeholder,
			MinValues:   data.MinValues,
			MaxValues:   data.MaxValues,
			Disabled:    data.Disabled,
		}, nil
	case discord.ComponentTypeMentionableSelectMenu:
		return discord.MentionableSelectMenuComponent{
			CustomID:    customID,
			Placeholder: data.Placeholder,
			MinValues:   data.MinValues,
			MaxValues:   data.MaxValues,
			Disabled:    data.Disabled,
		}, nil
	case discord.ComponentTypeChannelSelectMenu:
		return discord.ChannelSelectMenuComponent{
			CustomID:    customID,
			Placeholder: data.Placeholder,
			MinValues:   data.MinValues,
			MaxValues:   data.MaxValues,
			Disabled:    data.Disabled,
		}, nil
	default:
		return discord.UserSelectMenuComponent{
			CustomID:    customID,
			Placeholder: data.Placeholder,
			MinValues:   data.MinValues,
			MaxValues:   data.MaxValues,
			Disabled:    data.Disabled,
		}, nil
	}
}

// unparseEntitySelect is the reverse of parseEntitySelect.
func unparseEntitySelect(t discord.ComponentType, customID string, placeholder string, minValues *int, maxValues int, disabled bool) actions.ComponentWithActions {
	actionSetID, reset, ok := actions.ParseEntitySelectCustomID(customID)
	if !ok {
		// A select that Embed Generator didn't send has no action set of its own.
		actionSetID = customID
	}

	return actions.ComponentWithActions{
		Type:           t,
		Disabled:       disabled,
		Placeholder:    placeholder,
		MinValues:      minValues,
		MaxValues:      maxValues,
		ActionSetID:    actionSetID,
		ResetSelection: reset,
	}
}

func (m *ActionParser) UnparseMessageComponents(data []discord.LayoutComponent) ([]actions.ComponentWithActions, error) {
	res := make([]actions.ComponentWithActions, 0, len(data))

	for _, comp := range data {
		parsed, err := m.UnparseMessageComponent(comp)
		if err != nil {
			return nil, err
		}
		res = append(res, parsed)
	}

	return res, nil
}

func (m *ActionParser) UnparseMessageComponent(data discord.Component) (actions.ComponentWithActions, error) {
	switch c := data.(type) {
	case discord.ActionRowComponent:
		ar := actions.ComponentWithActions{
			Type:       discord.ComponentTypeActionRow,
			Components: make([]actions.ComponentWithActions, 0, len(c.Components)),
		}

		for _, comp := range c.Components {
			parsed, err := m.UnparseMessageComponent(comp)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			ar.Components = append(ar.Components, parsed)
		}

		return ar, nil
	case discord.ButtonComponent:
		return actions.ComponentWithActions{
			Type:        discord.ComponentTypeButton,
			Disabled:    c.Disabled,
			Style:       c.Style,
			Label:       c.Label,
			Emoji:       c.Emoji,
			URL:         c.URL,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
		}, nil
	case discord.StringSelectMenuComponent:
		options := make([]actions.ComponentSelectOptionWithActions, 0, len(c.Options))
		for _, option := range c.Options {
			options = append(options, actions.ComponentSelectOptionWithActions{
				Label:       option.Label,
				Description: option.Description,
				Emoji:       option.Emoji,
				Default:     option.Default,
				ActionSetID: strings.TrimPrefix(option.Value, "action:"),
			})
		}

		return actions.ComponentWithActions{
			Type:           discord.ComponentTypeStringSelectMenu,
			Disabled:       c.Disabled,
			Placeholder:    c.Placeholder,
			MinValues:      c.MinValues,
			MaxValues:      c.MaxValues,
			Options:        options,
			ResetSelection: strings.HasPrefix(c.CustomID, actions.ResetSelectMenuCustomIDPrefix),
		}, nil
	case discord.UserSelectMenuComponent:
		return unparseEntitySelect(c.Type(), c.CustomID, c.Placeholder, c.MinValues, c.MaxValues, c.Disabled), nil
	case discord.RoleSelectMenuComponent:
		return unparseEntitySelect(c.Type(), c.CustomID, c.Placeholder, c.MinValues, c.MaxValues, c.Disabled), nil
	case discord.MentionableSelectMenuComponent:
		return unparseEntitySelect(c.Type(), c.CustomID, c.Placeholder, c.MinValues, c.MaxValues, c.Disabled), nil
	case discord.ChannelSelectMenuComponent:
		return unparseEntitySelect(c.Type(), c.CustomID, c.Placeholder, c.MinValues, c.MaxValues, c.Disabled), nil
	case discord.SectionComponent:
		se := actions.ComponentWithActions{
			Type:       discord.ComponentTypeSection,
			Components: make([]actions.ComponentWithActions, 0, len(c.Components)),
		}

		for _, comp := range c.Components {
			parsed, err := m.UnparseMessageComponent(comp)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			se.Components = append(se.Components, parsed)
		}

		if c.Accessory != nil {
			parsed, err := m.UnparseMessageComponent(c.Accessory)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			se.Accessory = &parsed
		}

		return se, nil
	case discord.TextDisplayComponent:
		return actions.ComponentWithActions{
			Type:    discord.ComponentTypeTextDisplay,
			Content: c.Content,
		}, nil
	case discord.ThumbnailComponent:
		return actions.ComponentWithActions{
			Type:        discord.ComponentTypeThumbnail,
			Media:       &actions.UnfurledMediaItem{URL: c.Media.URL},
			Description: c.Description,
			Spoiler:     c.Spoiler,
			Size:        int(c.Size),
		}, nil
	case discord.MediaGalleryComponent:
		items := make([]actions.ComponentItem, 0, len(c.Items))
		for _, item := range c.Items {
			items = append(items, actions.ComponentItem{
				Media:       actions.UnfurledMediaItem{URL: item.Media.URL},
				Description: item.Description,
				Spoiler:     item.Spoiler,
			})
		}

		return actions.ComponentWithActions{
			Type:  discord.ComponentTypeMediaGallery,
			Items: items,
		}, nil
	case discord.FileComponent:
		return actions.ComponentWithActions{
			Type:    discord.ComponentTypeFile,
			File:    &actions.UnfurledMediaItem{URL: c.File.URL},
			Spoiler: c.Spoiler,
		}, nil
	case discord.SeparatorComponent:
		return actions.ComponentWithActions{
			Type:    discord.ComponentTypeSeparator,
			Divider: c.Divider,
			Spacing: int(c.Spacing),
		}, nil
	case discord.ContainerComponent:
		components := make([]actions.ComponentWithActions, 0, len(c.Components))
		for _, comp := range c.Components {
			parsed, err := m.UnparseMessageComponent(comp)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			components = append(components, parsed)
		}

		return actions.ComponentWithActions{
			Type:        discord.ComponentTypeContainer,
			Components:  components,
			AccentColor: c.AccentColor,
			Spoiler:     c.Spoiler,
		}, nil
	case discord.OverflowMenuComponent:
		groups := make([]actions.ComponentMenuGroup, 0, len(c.Groups))
		for _, group := range c.Groups {
			items := make([]actions.ComponentWithActions, 0, len(group.Components))
			for _, item := range group.Components {
				items = append(items, actions.ComponentWithActions{
					Type:        discord.ComponentTypeMenuActionItem,
					Style:       discord.ButtonStyle(item.Style),
					Label:       item.Label,
					Description: item.Description,
					URL:         item.URL,
					Emoji:       item.Emoji,
					Disabled:    item.Disabled,
					ActionSetID: strings.TrimPrefix(item.CustomID, "action:"),
				})
			}
			groups = append(groups, actions.ComponentMenuGroup{Label: group.Label, Components: items})
		}

		return actions.ComponentWithActions{
			Type:   discord.ComponentTypeOverflowMenu,
			Groups: groups,
		}, nil
	case discord.CollapsibleComponent:
		items := make([]actions.ComponentItem, 0, len(c.Items))
		for _, item := range c.Items {
			components := make([]actions.ComponentWithActions, 0, len(item.Components))
			for _, comp := range item.Components {
				parsed, err := m.UnparseMessageComponent(comp)
				if err != nil {
					return actions.ComponentWithActions{}, err
				}
				components = append(components, parsed)
			}
			items = append(items, actions.ComponentItem{
				Label:       item.Label,
				Description: item.Description,
				Expanded:    item.Expanded,
				Components:  components,
			})
		}

		return actions.ComponentWithActions{
			Type:  discord.ComponentTypeCollapsible,
			Items: items,
		}, nil
	default:
		return actions.ComponentWithActions{}, fmt.Errorf("invalid component type: %T", c)
	}
}
