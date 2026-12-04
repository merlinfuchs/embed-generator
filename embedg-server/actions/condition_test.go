package actions

import (
	"strings"
	"testing"
)

func TestValidateConditions(t *testing.T) {
	in := UserInputs{Options: []string{"member"}}
	option := &UserRef{Source: UserSourceOption, Name: "member"}
	check := func(conditions ...Condition) ActionSet {
		return ActionSet{Actions: []Action{{Type: ActionTypeCheckConditions, Conditions: conditions}}}
	}

	tests := []struct {
		name    string
		set     ActionSet
		wantErr string
	}{
		{name: "has permissions", set: check(Condition{Type: ConditionTypeHasPermissions, Permissions: "8192", User: option})},
		{name: "has roles", set: check(Condition{Type: ConditionTypeHasRoles, RoleIDs: []string{"1"}})},
		{name: "lacks roles", set: check(Condition{Type: ConditionTypeLacksRoles, RoleIDs: []string{"1"}, User: option})},
		{name: "not self", set: check(Condition{Type: ConditionTypeNotSelf, User: option})},
		{name: "outranks", set: check(Condition{Type: ConditionTypeOutranks, User: option})},
		{name: "compare", set: check(Condition{Type: ConditionTypeCompare, Text: "{{.User.ID}}", Operator: CompareOperatorEquals, Value: "1"})},
		{
			name:    "on another action",
			set:     ActionSet{Actions: []Action{{Type: ActionTypeTextResponse, Conditions: []Condition{{Type: ConditionTypeNotSelf, User: option}}}}},
			wantErr: "action 1 can't have conditions",
		},
		{
			name:    "on a Check Permissions action",
			set:     ActionSet{Actions: []Action{{Type: ActionTypePermissionCheck, Conditions: []Condition{{Type: ConditionTypeNotSelf, User: option}}}}},
			wantErr: "action 1 can't have conditions",
		},
		{
			name:    "no conditions",
			set:     check(),
			wantErr: "action 1 needs at least one condition",
		},
		{
			name: "required roles",
			set: ActionSet{Actions: []Action{{
				Type:       ActionTypeCheckConditions,
				RoleIDs:    []string{"1"},
				Conditions: []Condition{{Type: ConditionTypeHasRoles, RoleIDs: []string{"1"}}},
			}}},
			wantErr: "don't take required permissions or roles",
		},
		{
			name:    "too many",
			set:     check(make([]Condition, MaxConditions+1)...),
			wantErr: "more than 10 conditions",
		},
		{
			name:    "no permissions",
			set:     check(Condition{Type: ConditionTypeHasPermissions, Permissions: "0"}),
			wantErr: "condition 1 of action 1 needs at least one permission",
		},
		{
			name:    "unknown permissions",
			set:     check(Condition{Type: ConditionTypeHasPermissions, Permissions: "9223372036854775807"}),
			wantErr: "unknown permissions",
		},
		{
			name:    "no roles",
			set:     check(Condition{Type: ConditionTypeHasRoles}),
			wantErr: "needs at least one role",
		},
		{
			name:    "invalid role",
			set:     check(Condition{Type: ConditionTypeLacksRoles, RoleIDs: []string{"admin"}}),
			wantErr: `invalid role "admin"`,
		},
		{
			name:    "not self on the invoker",
			set:     check(Condition{Type: ConditionTypeNotSelf}),
			wantErr: "has to check a member",
		},
		{
			name:    "outranks on the invoker",
			set:     check(Condition{Type: ConditionTypeOutranks, User: &UserRef{Source: UserSourceInvoker}}),
			wantErr: "has to check a member",
		},
		{
			name:    "unknown option",
			set:     check(Condition{Type: ConditionTypeNotSelf, User: &UserRef{Source: UserSourceOption, Name: "other"}}),
			wantErr: `condition 1 of action 1 takes the member from the option "other"`,
		},
		{
			name:    "compare with a member",
			set:     check(Condition{Type: ConditionTypeCompare, Text: "a", Operator: CompareOperatorEquals, User: option}),
			wantErr: "doesn't take a member",
		},
		{
			name:    "unknown comparison",
			set:     check(Condition{Type: ConditionTypeCompare, Text: "a", Operator: "matches"}),
			wantErr: `unknown comparison "matches"`,
		},
		{
			name:    "no text",
			set:     check(Condition{Type: ConditionTypeCompare, Operator: CompareOperatorEquals}),
			wantErr: "needs text",
		},
		{
			name:    "contains nothing",
			set:     check(Condition{Type: ConditionTypeCompare, Text: "{{.User.ID}}", Operator: CompareOperatorContains}),
			wantErr: "needs a value to look for",
		},
		{name: "equals nothing", set: check(Condition{Type: ConditionTypeCompare, Text: "{{.User.ID}}", Operator: CompareOperatorEquals})},
		{
			name:    "long text",
			set:     check(Condition{Type: ConditionTypeCompare, Text: strings.Repeat("a", MaxConditionTextLength+1), Operator: CompareOperatorEquals}),
			wantErr: "longer than 2000",
		},
		{
			name:    "unknown type",
			set:     check(Condition{Type: "is_bot"}),
			wantErr: `unknown type "is_bot"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUserTargets(tt.set, in)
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
