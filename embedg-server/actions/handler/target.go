package handler

import (
	"fmt"
	"slices"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

// actionTarget is a member a role action acts on or a condition checks.
type actionTarget struct {
	id          snowflake.ID
	roles       []snowflake.ID
	permissions discord.Permissions
}

// inputUsers are the members an interaction names besides whoever used it. Discord sends them
// along with their roles and permissions, so no request is needed to look them up.
type inputUsers struct {
	members map[snowflake.ID]discord.ResolvedMember
	// options are the members given in the user and mentionable options of a command, nil for
	// anything else.
	options map[string]snowflake.ID
	// fields are the members picked in the user and mentionable fields of a form, nil for anything
	// else.
	fields map[string][]snowflake.ID
	// selected are the members picked in a user or mentionable select.
	selected []snowflake.ID
	isSelect bool
}

func commandInputUsers(data discord.SlashCommandInteractionData) inputUsers {
	in := inputUsers{members: data.Resolved.Members, options: make(map[string]snowflake.ID)}
	for name, option := range data.Options {
		switch option.Type {
		case discord.ApplicationCommandOptionTypeUser, discord.ApplicationCommandOptionTypeMentionable:
			if ids := memberIDs([]snowflake.ID{option.Snowflake()}, data.Resolved.Roles); len(ids) != 0 {
				in.options[name] = ids[0]
			}
		}
	}
	return in
}

func formInputUsers(fields []actions.FormField, data discord.ModalSubmitInteractionData) inputUsers {
	in := inputUsers{members: data.Resolved.Members, fields: make(map[string][]snowflake.ID)}
	for _, field := range fields {
		if field.Type != actions.FormFieldTypeUser && field.Type != actions.FormFieldTypeMentionable {
			continue
		}
		in.fields[field.Key] = memberIDs(modalSelectIDs(data, field), data.Resolved.Roles)
	}
	return in
}

func selectInputUsers(data discord.ComponentInteractionData) inputUsers {
	switch d := data.(type) {
	case discord.UserSelectMenuInteractionData:
		return inputUsers{members: d.Resolved.Members, selected: d.Values, isSelect: true}
	case discord.MentionableSelectMenuInteractionData:
		return inputUsers{members: d.Resolved.Members, selected: memberIDs(d.Values, d.Resolved.Roles), isSelect: true}
	}
	return inputUsers{}
}

// memberIDs is the IDs without the roles among them, which mentionable options, fields and selects
// can pick too.
func memberIDs(ids []snowflake.ID, roles map[snowflake.ID]discord.Role) []snowflake.ID {
	res := []snowflake.ID{}
	for _, id := range ids {
		if _, isRole := roles[id]; !isRole {
			res = append(res, id)
		}
	}
	return res
}

// targets is the members an action acts on or a condition checks. It's empty when a form field
// that isn't required was left empty, which skips the action.
func (in inputUsers) targets(interaction discord.Interaction, ref *actions.UserRef) ([]actionTarget, error) {
	if ref.IsInvoker() {
		member := interaction.Member()
		if member == nil {
			return nil, userErr("This can only be used in a server.")
		}
		return []actionTarget{{id: member.User.ID, roles: member.RoleIDs, permissions: member.Permissions}}, nil
	}

	var ids []snowflake.ID
	switch ref.Source {
	case actions.UserSourceOption:
		if in.options == nil {
			return nil, userErr("This takes the member from a command option, so only a command can run it.")
		}
		id, ok := in.options[ref.Name]
		if !ok {
			return nil, userErr("The option %s has to name a member of this server.", ref.Name)
		}
		ids = []snowflake.ID{id}
	case actions.UserSourceFormField:
		if in.fields == nil {
			return nil, userErr("This takes the member from a form field, so only a form can run it.")
		}
		picked, ok := in.fields[ref.Name]
		if !ok {
			return nil, userErr("The form doesn't have the field %s anymore.", ref.Name)
		}
		ids = picked
	case actions.UserSourceSelected:
		if !in.isSelect {
			return nil, userErr("This takes who was picked, so only a user select menu can run it.")
		}
		ids = in.selected
	default:
		return nil, userErr("This action is set up with a member Embed Generator doesn't support. Ask a server admin to change it.")
	}

	if len(ids) > actions.MaxActionTargets {
		return nil, userErr("Up to %d members can be picked at a time.", actions.MaxActionTargets)
	}

	targets := make([]actionTarget, 0, len(ids))
	for _, id := range ids {
		member, ok := in.members[id]
		if !ok {
			return nil, userErr("<@%s> isn't a member of this server.", id)
		}
		targets = append(targets, actionTarget{id: id, roles: member.RoleIDs, permissions: member.Permissions})
	}
	return targets, nil
}

// runRoleAction toggles, adds or removes the action's roles for the members it acts on. A toggle
// flips each role on its own, so a member can get one role and lose another.
func runRoleAction(
	restClient rest.Rest,
	i Interaction,
	action actions.Action,
	derivedPerms *actions.ActionDerivedPermissions,
	users inputUsers,
) error {
	interaction := i.Interaction()

	verb := "toggle"
	switch action.Type {
	case actions.ActionTypeAddRole:
		verb = "assign"
	case actions.ActionTypeRemoveRole:
		verb = "remove"
	}

	targets, err := users.targets(interaction, action.User)
	if err != nil {
		return err
	}
	roleIDs, err := actionRoles(action, derivedPerms, verb)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil
	}

	guildID := *interaction.GuildID()
	changes := make([]roleChange, len(roleIDs))
	for r, roleID := range roleIDs {
		changes[r].roleID = roleID
		for _, target := range targets {
			has := slices.Contains(target.roles, roleID)
			remove := action.Type == actions.ActionTypeRemoveRole ||
				(action.Type == actions.ActionTypeToggleRole && has)
			if remove {
				if err := restClient.RemoveMemberRole(guildID, target.id, roleID); err != nil {
					return roleErr(err, roleID)
				}
				changes[r].removed = append(changes[r].removed, target.id)
			} else {
				if err := restClient.AddMemberRole(guildID, target.id, roleID); err != nil {
					return roleErr(err, roleID)
				}
				changes[r].added = append(changes[r].added, target.id)
			}
		}
	}

	if !action.DisableDefaultResponse {
		i.Respond(discord.MessageCreate{
			Content: roleResponse(changes, action.TargetsOthers()),
			Flags:   discord.MessageFlagEphemeral,
		})
	}
	return nil
}

// roleChange is who a role action gave one of its roles to and took it from.
type roleChange struct {
	roleID         snowflake.ID
	added, removed []snowflake.ID
}

// roleResponse is the default response of a role action. One that acts on others says who.
func roleResponse(changes []roleChange, others bool) string {
	if !others {
		var added, removed []snowflake.ID
		for _, c := range changes {
			if len(c.added) != 0 {
				added = append(added, c.roleID)
			} else {
				removed = append(removed, c.roleID)
			}
		}
		var parts []string
		if len(added) != 0 {
			parts = append(parts, "Added "+roleList(added))
		}
		if len(removed) != 0 {
			parts = append(parts, "Removed "+roleList(removed))
		}
		// One role keeps the response it had before actions could have more.
		if len(changes) == 1 {
			return parts[0]
		}
		return strings.Join(parts, ". ") + "."
	}

	var parts []string
	for _, c := range changes {
		if len(c.added) != 0 {
			parts = append(parts, fmt.Sprintf("Added <@&%s> to %s.", c.roleID, userMentions(c.added)))
		}
		if len(c.removed) != 0 {
			parts = append(parts, fmt.Sprintf("Removed <@&%s> from %s.", c.roleID, userMentions(c.removed)))
		}
	}
	return strings.Join(parts, " ")
}

// roleList is "role <@&1>" for one role and "roles <@&1>, <@&2>" for more.
func roleList(ids []snowflake.ID) string {
	mentions := make([]string, len(ids))
	for i, id := range ids {
		mentions[i] = discord.RoleMention(id)
	}
	if len(ids) == 1 {
		return "role " + mentions[0]
	}
	return "roles " + strings.Join(mentions, ", ")
}

func userMentions(ids []snowflake.ID) string {
	mentions := make([]string, len(ids))
	for i, id := range ids {
		mentions[i] = discord.UserMention(id)
	}
	return strings.Join(mentions, ", ")
}
