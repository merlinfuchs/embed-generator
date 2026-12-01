package actions

import (
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func TestValidateUserTargets(t *testing.T) {
	in := UserInputs{Options: []string{"member"}, Fields: []string{"who"}}
	role := func(ref *UserRef) ActionSet {
		return ActionSet{Actions: []Action{{Type: ActionTypeAddRole, TargetID: "1", User: ref}}}
	}

	tests := []struct {
		name    string
		set     ActionSet
		in      UserInputs
		wantErr string
	}{
		{name: "no target", set: role(nil), in: in},
		{name: "invoker", set: role(&UserRef{Source: UserSourceInvoker}), in: in},
		{name: "option", set: role(&UserRef{Source: UserSourceOption, Name: "member"}), in: in},
		{name: "form field", set: role(&UserRef{Source: UserSourceFormField, Name: "who"}), in: in},
		{name: "selected", set: role(&UserRef{Source: UserSourceSelected}), in: UserInputs{Select: true}},
		{
			name:    "unknown option",
			set:     role(&UserRef{Source: UserSourceOption, Name: "other"}),
			in:      in,
			wantErr: `the option "other", which isn't a user option`,
		},
		{
			name:    "option on a form",
			set:     role(&UserRef{Source: UserSourceOption, Name: "member"}),
			in:      UserInputs{Fields: []string{"member"}},
			wantErr: "isn't a user option",
		},
		{
			name:    "unknown field",
			set:     role(&UserRef{Source: UserSourceFormField, Name: "other"}),
			in:      in,
			wantErr: "isn't a user field",
		},
		{
			name:    "selected on a button",
			set:     role(&UserRef{Source: UserSourceSelected}),
			in:      in,
			wantErr: "only a user select menu",
		},
		{
			name:    "invoker with a name",
			set:     role(&UserRef{Source: UserSourceInvoker, Name: "member"}),
			in:      in,
			wantErr: "doesn't take a name",
		},
		{
			name:    "unknown source",
			set:     role(&UserRef{Source: "everyone"}),
			in:      in,
			wantErr: "unknown member",
		},
		{
			name: "DM to someone else",
			set: ActionSet{Actions: []Action{
				{Type: ActionTypeTextDM, Text: "hi", User: &UserRef{Source: UserSourceOption, Name: "member"}},
			}},
			in:      in,
			wantErr: "action 1 can only act on whoever uses it",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUserTargets(tt.set, tt.in)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("want valid, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestUserSelectActionSets(t *testing.T) {
	components := []ComponentWithActions{
		{Type: discord.ComponentTypeActionRow, Components: []ComponentWithActions{
			{Type: discord.ComponentTypeButton, ActionSetID: "button"},
			{Type: discord.ComponentTypeRoleSelectMenu, ActionSetID: "roles"},
		}},
		{Type: discord.ComponentTypeContainer, Components: []ComponentWithActions{
			{Type: discord.ComponentTypeActionRow, Components: []ComponentWithActions{
				{Type: discord.ComponentTypeUserSelectMenu, ActionSetID: "users"},
			}},
			{Type: discord.ComponentTypeActionRow, Components: []ComponentWithActions{
				{Type: discord.ComponentTypeMentionableSelectMenu, ActionSetID: "mentionables"},
			}},
		}},
	}

	got := UserSelectActionSets(components)
	if len(got) != 2 || !got["users"] || !got["mentionables"] {
		t.Fatalf("want the user and mentionable selects, got %v", got)
	}
}

func TestFormUserInputs(t *testing.T) {
	got := FormUserInputs([]FormField{
		{Key: "name"},
		{Key: "who", Type: FormFieldTypeUser},
		{Key: "role", Type: FormFieldTypeRole},
		{Key: "anyone", Type: FormFieldTypeMentionable},
	})
	if strings.Join(got.Fields, ",") != "who,anyone" {
		t.Fatalf("want the user and mentionable fields, got %v", got.Fields)
	}
}
