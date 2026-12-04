package actions

import (
	"fmt"
	"slices"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

// UserSource is where an action takes the member it acts on from.
type UserSource string

const (
	// UserSourceInvoker is whoever used the component, command or form.
	UserSourceInvoker UserSource = "invoker"
	// UserSourceOption is the member given in a user or mentionable option of a command.
	UserSourceOption UserSource = "option"
	// UserSourceFormField is the members picked in a user or mentionable field of a form.
	UserSourceFormField UserSource = "form_field"
	// UserSourceSelected is the members picked in a user or mentionable select.
	UserSourceSelected UserSource = "selected"
)

// UserRef names the member an action acts on.
type UserRef struct {
	Source UserSource `json:"source"`
	// Name is the name of the command option or the key of the form field.
	Name string `json:"name,omitempty"`
}

// MaxActionTargets is how many members one action can act on at once, when a select or a form
// field picks more than one.
const MaxActionTargets = 10

// IsInvoker is whether the ref names whoever used the component, command or form, which no ref
// does too.
func (r *UserRef) IsInvoker() bool {
	return r == nil || r.Source == UserSourceInvoker
}

// TargetsOthers is whether the action can act on someone other than whoever used it.
func (a Action) TargetsOthers() bool {
	return !a.User.IsInvoker()
}

// UserInputs is what the actions of a set can take members from besides whoever used them.
type UserInputs struct {
	// Options are the names of a command's user and mentionable options.
	Options []string
	// Fields are the keys of a form's user and mentionable fields.
	Fields []string
	// Select is whether the set belongs to a user or mentionable select.
	Select bool
	// Restricted is whether only members with some permissions can use the set, like a command with
	// Who can use it permissions.
	Restricted bool
}

// FormUserInputs is what the actions of a form with the fields can take members from.
func FormUserInputs(fields []FormField) UserInputs {
	var in UserInputs
	for _, f := range fields {
		if f.Type == FormFieldTypeUser || f.Type == FormFieldTypeMentionable {
			in.Fields = append(in.Fields, f.Key)
		}
	}
	return in
}

// ValidateUserTargets checks that every action that names the member it acts on can act on one,
// and takes it from something the set has.
func ValidateUserTargets(set ActionSet, in UserInputs) error {
	for i, a := range set.Actions {
		if a.User == nil {
			continue
		}
		pos := i + 1

		switch a.Type {
		case ActionTypeToggleRole, ActionTypeAddRole, ActionTypeRemoveRole:
		default:
			return fmt.Errorf("action %d can only act on whoever uses it", pos)
		}

		switch a.User.Source {
		case UserSourceInvoker:
			if a.User.Name != "" {
				return fmt.Errorf("action %d acts on whoever uses it, which doesn't take a name", pos)
			}
		case UserSourceOption:
			if !slices.Contains(in.Options, a.User.Name) {
				return fmt.Errorf("action %d gives the role to the option %q, which isn't a user option of this command", pos, a.User.Name)
			}
		case UserSourceFormField:
			if !slices.Contains(in.Fields, a.User.Name) {
				return fmt.Errorf("action %d gives the role to the field %q, which isn't a user field of this form", pos, a.User.Name)
			}
		case UserSourceSelected:
			if a.User.Name != "" {
				return fmt.Errorf("action %d acts on who was picked, which doesn't take a name", pos)
			}
			if !in.Select {
				return fmt.Errorf("action %d gives the role to who was picked, which only a user select menu can do", pos)
			}
		default:
			return fmt.Errorf("action %d has an unknown member to act on", pos)
		}

		// Without a check, anyone who can use the set could change the role for anyone else, like
		// taking a staff role away or giving out a muted role.
		if a.TargetsOthers() && !in.Restricted && !limitedBefore(set.Actions[:i]) {
			// Only commands have options to take a member from.
			if len(in.Options) != 0 {
				return fmt.Errorf("action %d changes the role for other members, so it needs a Check Permissions action above it that requires a permission or role, or permissions under Who can use it", pos)
			}
			return fmt.Errorf("action %d changes the role for other members, so it needs a Check Permissions action above it that requires a permission or role", pos)
		}
	}
	return nil
}

// limitedBefore is whether one of the actions is a Check Permissions action that requires something
// of whoever uses the set. One that requires nothing lets everyone through.
func limitedBefore(actions []Action) bool {
	for _, a := range actions {
		if a.Type == ActionTypePermissionCheck && permissionCheckLimits(a) {
			return true
		}
	}
	return false
}

// permissionCheckLimits is whether a Check Permissions action requires a permission or role. Its
// handler reads permissions that don't parse as none and skips role IDs that don't parse, so only
// values that parse count.
func permissionCheckLimits(a Action) bool {
	if _, err := ParsePermissions(a.Permissions); err == nil {
		return true
	}
	for _, id := range a.RoleIDs {
		if _, err := snowflake.Parse(id); err == nil {
			return true
		}
	}
	return false
}

// UserSelectActionSets is the IDs of the action sets that belong to user and mentionable selects
// in the components.
func UserSelectActionSets(components []ComponentWithActions) map[string]bool {
	res := make(map[string]bool)
	var walk func([]ComponentWithActions)
	walk = func(cs []ComponentWithActions) {
		for _, c := range cs {
			if (c.Type == discord.ComponentTypeUserSelectMenu || c.Type == discord.ComponentTypeMentionableSelectMenu) && c.ActionSetID != "" {
				res[c.ActionSetID] = true
			}
			walk(c.Components)
			if c.Accessory != nil {
				walk([]ComponentWithActions{*c.Accessory})
			}
		}
	}
	walk(components)
	return res
}
