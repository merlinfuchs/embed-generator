package handler

import (
	"slices"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

// pickedSelection is what was picked in a user, role, mentionable or channel select, nil when
// nothing was.
func pickedSelection(data discord.ComponentInteractionData) *selection {
	var mentions, ids []string
	add := func(values []snowflake.ID, mention func(snowflake.ID) string) {
		for _, id := range values {
			mentions = append(mentions, mention(id))
			ids = append(ids, id.String())
		}
	}

	switch d := data.(type) {
	case discord.UserSelectMenuInteractionData:
		add(d.Values, discord.UserMention)
	case discord.RoleSelectMenuInteractionData:
		add(d.Values, discord.RoleMention)
	case discord.ChannelSelectMenuInteractionData:
		add(d.Values, discord.ChannelMention)
	case discord.MentionableSelectMenuInteractionData:
		// Users and roles are only told apart in the resolved data.
		add(d.Values, func(id snowflake.ID) string {
			if _, ok := d.Resolved.Roles[id]; ok {
				return discord.RoleMention(id)
			}
			return discord.UserMention(id)
		})
	}

	if len(ids) == 0 {
		return nil
	}
	return &selection{mentions: strings.Join(mentions, " "), ids: strings.Join(ids, " ")}
}

// renameSelect is a copy of the components where the user, role, mentionable or channel select with
// the custom ID has a new one. Those can be in action rows, also inside containers and collapsibles.
func renameSelect(components []discord.LayoutComponent, customID string, newCustomID string) []discord.LayoutComponent {
	res := slices.Clone(components)
	for i, component := range res {
		switch c := component.(type) {
		case discord.ActionRowComponent:
			res[i] = renameSelectInRow(c, customID, newCustomID)
		case discord.ContainerComponent:
			c.Components = slices.Clone(c.Components)
			for j, sub := range c.Components {
				switch sub := sub.(type) {
				case discord.ActionRowComponent:
					c.Components[j] = renameSelectInRow(sub, customID, newCustomID)
				case discord.CollapsibleComponent:
					c.Components[j] = renameSelectInCollapsible(sub, customID, newCustomID)
				}
			}
			res[i] = c
		case discord.CollapsibleComponent:
			res[i] = renameSelectInCollapsible(c, customID, newCustomID)
		}
	}
	return res
}

func renameSelectInCollapsible(c discord.CollapsibleComponent, customID string, newCustomID string) discord.CollapsibleComponent {
	c.Items = slices.Clone(c.Items)
	for i, item := range c.Items {
		item.Components = slices.Clone(item.Components)
		for j, sub := range item.Components {
			if row, ok := sub.(discord.ActionRowComponent); ok {
				item.Components[j] = renameSelectInRow(row, customID, newCustomID)
			}
		}
		c.Items[i] = item
	}
	return c
}

func renameSelectInRow(row discord.ActionRowComponent, customID string, newCustomID string) discord.ActionRowComponent {
	row.Components = slices.Clone(row.Components)
	for i, component := range row.Components {
		if ic, ok := component.(discord.InteractiveComponent); !ok || ic.GetCustomID() != customID {
			continue
		}
		switch c := component.(type) {
		case discord.UserSelectMenuComponent:
			row.Components[i] = c.WithCustomID(newCustomID)
		case discord.RoleSelectMenuComponent:
			row.Components[i] = c.WithCustomID(newCustomID)
		case discord.MentionableSelectMenuComponent:
			row.Components[i] = c.WithCustomID(newCustomID)
		case discord.ChannelSelectMenuComponent:
			row.Components[i] = c.WithCustomID(newCustomID)
		}
	}
	return row
}
