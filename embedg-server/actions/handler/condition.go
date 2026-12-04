package handler

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/guildstate"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// permissionCheckFailure is the default response of a Check Permissions action that doesn't pass,
// or "" when it passes.
func permissionCheckFailure(interaction discord.Interaction, action actions.Action) (string, error) {
	member := interaction.Member()
	if member == nil {
		return "", userErr("This can only be used in a server.")
	}

	rawPerms, _ := strconv.ParseInt(action.Permissions, 10, 64)
	if !hasPermissions(member.Permissions, discord.Permissions(rawPerms)) {
		return "You don't have the required permissions to use this component or command.", nil
	}
	for _, roleID := range action.RoleIDs {
		id, err := snowflake.Parse(roleID)
		if err != nil {
			continue
		}
		if !slices.Contains(member.RoleIDs, id) {
			return "You don't have the required roles to use this component or command.", nil
		}
	}
	return "", nil
}

// checkConditionsFailure is the default response of a Check Conditions action that doesn't pass,
// or "" when it passes.
func (m *ActionHandler) checkConditionsFailure(
	interaction discord.Interaction,
	action actions.Action,
	users inputUsers,
	templates *template.TemplateContext,
) (string, error) {
	if interaction.Member() == nil {
		return "", userErr("This can only be used in a server.")
	}
	// Saving rejects a check without conditions, which would let everyone through.
	if len(action.Conditions) == 0 {
		return "", userErr("This check has no conditions. Ask a server admin to add one.")
	}

	for _, c := range action.Conditions {
		failure, err := m.conditionFailure(interaction, c, users, templates)
		if err != nil || failure != "" {
			return failure, err
		}
	}
	return "", nil
}

// conditionFailure is the default response when the condition doesn't pass, or "" when it does. A
// condition on picked members fails when none were picked, like a form field that was left empty or
// a mentionable select where only roles were picked, so it can't be passed by picking no one.
func (m *ActionHandler) conditionFailure(
	interaction discord.Interaction,
	c actions.Condition,
	users inputUsers,
	templates *template.TemplateContext,
) (string, error) {
	if c.Type == actions.ConditionTypeCompare {
		text, err := templates.ParseAndExecute(c.Text)
		if err != nil {
			return "", templateErr(err)
		}
		value, err := templates.ParseAndExecute(c.Value)
		if err != nil {
			return "", templateErr(err)
		}
		if !compare(text, c.Operator, value) {
			return "You don't meet the conditions to use this.", nil
		}
		return "", nil
	}

	targets, err := users.targets(interaction, c.User)
	if err != nil {
		return "", err
	}
	if len(targets) == 0 {
		return "Pick a member to use this.", nil
	}
	invoker := interaction.Member()
	self := c.User.IsInvoker()

	switch c.Type {
	case actions.ConditionTypeHasPermissions:
		perms, err := actions.ParsePermissions(c.Permissions)
		if err != nil {
			return "", userErr("This check has invalid permissions configured.")
		}
		for _, t := range targets {
			switch {
			case hasPermissions(t.permissions, perms):
			case self:
				return "You don't have the permissions to use this.", nil
			default:
				return fmt.Sprintf("%s doesn't have the permissions this needs.", discord.UserMention(t.id)), nil
			}
		}
	case actions.ConditionTypeHasRoles:
		roleIDs, err := conditionRoles(c)
		if err != nil {
			return "", err
		}
		for _, t := range targets {
			for _, roleID := range roleIDs {
				switch {
				case slices.Contains(t.roles, roleID):
				case self:
					return fmt.Sprintf("You need %s to use this.", discord.RoleMention(roleID)), nil
				default:
					return fmt.Sprintf("%s needs %s for this.", discord.UserMention(t.id), discord.RoleMention(roleID)), nil
				}
			}
		}
	case actions.ConditionTypeLacksRoles:
		roleIDs, err := conditionRoles(c)
		if err != nil {
			return "", err
		}
		for _, t := range targets {
			for _, roleID := range roleIDs {
				switch {
				case !slices.Contains(t.roles, roleID):
				case self:
					return fmt.Sprintf("You can't use this while you have %s.", discord.RoleMention(roleID)), nil
				default:
					return fmt.Sprintf("This can't be used on %s while they have %s.", discord.UserMention(t.id), discord.RoleMention(roleID)), nil
				}
			}
		}
	case actions.ConditionTypeNotSelf:
		for _, t := range targets {
			if t.id == invoker.User.ID {
				return "You can't use this on yourself.", nil
			}
		}
	case actions.ConditionTypeOutranks:
		state, err := m.guildState.Guild(context.TODO(), *interaction.GuildID())
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return "", userErr("The bot can't see this server.")
			}
			return "", fmt.Errorf("failed to get guild: %w", err)
		}
		user := actionTarget{id: invoker.User.ID, roles: invoker.RoleIDs}
		for _, t := range targets {
			if !outranks(state, user, t) {
				return "You can only use this on members whose highest role is below yours.", nil
			}
		}
	default:
		return "", userErr("This check has a condition Embed Generator doesn't support. Ask a server admin to change it.")
	}
	return "", nil
}

func conditionRoles(c actions.Condition) ([]snowflake.ID, error) {
	ids := make([]snowflake.ID, len(c.RoleIDs))
	for i, raw := range c.RoleIDs {
		id, err := snowflake.Parse(raw)
		if err != nil {
			return nil, userErr("This check has an invalid role configured.")
		}
		ids[i] = id
	}
	return ids, nil
}

func hasPermissions(have, want discord.Permissions) bool {
	return have.Has(discord.PermissionAdministrator) || have.Has(want)
}

// compare compares text to value, ignoring case and the spaces around either.
func compare(text string, op actions.CompareOperator, value string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	value = strings.ToLower(strings.TrimSpace(value))
	switch op {
	case actions.CompareOperatorEquals:
		return text == value
	case actions.CompareOperatorNotEquals:
		return text != value
	case actions.CompareOperatorContains:
		return strings.Contains(text, value)
	}
	return false
}

// outranks is whether a is above b in the server, as Discord ranks members for moderation. The
// owner is above everyone. Otherwise the highest role decides.
func outranks(state *guildstate.State, a, b actionTarget) bool {
	if b.id == state.Guild.OwnerID {
		return false
	}
	if a.id == state.Guild.OwnerID {
		return true
	}
	return guildstate.RoleBelow(state.HighestRole(b.roles), state.HighestRole(a.roles))
}
