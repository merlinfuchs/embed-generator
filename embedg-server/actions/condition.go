package actions

import (
	"fmt"

	"github.com/disgoorg/snowflake/v2"
)

// ConditionType is what a condition of a Check Conditions action checks.
type ConditionType string

const (
	// ConditionTypeHasPermissions passes when the member has all of Permissions.
	ConditionTypeHasPermissions ConditionType = "has_permissions"
	// ConditionTypeHasRoles passes when the member has all of RoleIDs.
	ConditionTypeHasRoles ConditionType = "has_roles"
	// ConditionTypeLacksRoles passes when the member has none of RoleIDs.
	ConditionTypeLacksRoles ConditionType = "lacks_roles"
	// ConditionTypeNotSelf passes when the member isn't whoever used the component, command or form.
	ConditionTypeNotSelf ConditionType = "not_self"
	// ConditionTypeOutranks passes when the highest role of whoever used it is above the member's.
	ConditionTypeOutranks ConditionType = "outranks"
	// ConditionTypeCompare passes when Text compares to Value by Operator, after filling in the
	// template variables of both.
	ConditionTypeCompare ConditionType = "compare"
)

// CompareOperator is how a compare condition compares its text to its value. All of them ignore
// case and the spaces around either.
type CompareOperator string

const (
	CompareOperatorEquals    CompareOperator = "equals"
	CompareOperatorNotEquals CompareOperator = "not_equals"
	CompareOperatorContains  CompareOperator = "contains"
)

const (
	// MaxConditions is how many conditions one Check Conditions action can have.
	MaxConditions = 10
	// MaxConditionRoles is how many roles one condition can name.
	MaxConditionRoles = 25
	// MaxConditionTextLength is how long the text and value of a compare condition can be.
	MaxConditionTextLength = 2000
)

// Condition is something a Check Conditions action checks. The action stops the ones after it unless
// all of its conditions pass.
type Condition struct {
	Type ConditionType `json:"type"`
	// User is the member the condition checks. Without it, it checks whoever used the component,
	// command or form.
	User        *UserRef        `json:"user,omitempty"`
	Permissions string          `json:"permissions,omitempty"`
	RoleIDs     []string        `json:"role_ids,omitempty"`
	Text        string          `json:"text,omitempty"`
	Operator    CompareOperator `json:"operator,omitempty"`
	Value       string          `json:"value,omitempty"`
}

// Premium is whether the condition needs a plan with advanced action types.
func (c Condition) Premium() bool {
	return c.Type == ConditionTypeOutranks || c.Type == ConditionTypeCompare
}

// limitsWhoCanUse is whether the condition requires something of whoever uses the set, or keeps them
// from acting on target when they don't rank above it.
func (c Condition) limitsWhoCanUse(target *UserRef) bool {
	switch c.Type {
	case ConditionTypeHasPermissions, ConditionTypeHasRoles:
		return c.User.IsInvoker()
	case ConditionTypeOutranks:
		return c.User != nil && target != nil && *c.User == *target
	}
	return false
}

// validateConditions checks the conditions of every action in the set, taking the members they
// check from in.
func validateConditions(set ActionSet, in UserInputs) error {
	for i, a := range set.Actions {
		pos := i + 1
		if a.Type != ActionTypeCheckConditions {
			if len(a.Conditions) != 0 {
				return fmt.Errorf("action %d can't have conditions", pos)
			}
			continue
		}
		if len(a.Conditions) == 0 {
			return fmt.Errorf("action %d needs at least one condition", pos)
		}
		if (a.Permissions != "" && a.Permissions != "0") || len(a.RoleIDs) != 0 {
			return fmt.Errorf("action %d checks conditions, which don't take required permissions or roles", pos)
		}
		if len(a.Conditions) > MaxConditions {
			return fmt.Errorf("action %d has more than %d conditions", pos, MaxConditions)
		}
		for j, c := range a.Conditions {
			if err := validateCondition(c, in); err != nil {
				return fmt.Errorf("condition %d of action %d %w", j+1, pos, err)
			}
		}
	}
	return nil
}

// validateCondition checks one condition. Its errors continue a sentence that names the condition.
func validateCondition(c Condition, in UserInputs) error {
	if c.User != nil {
		if err := validateUserRef(*c.User, in); err != nil {
			return err
		}
	}

	switch c.Type {
	case ConditionTypeHasPermissions:
		if _, err := ParsePermissions(c.Permissions); err != nil {
			return err
		}
	case ConditionTypeHasRoles, ConditionTypeLacksRoles:
		if len(c.RoleIDs) == 0 {
			return fmt.Errorf("needs at least one role")
		}
		if len(c.RoleIDs) > MaxConditionRoles {
			return fmt.Errorf("has more than %d roles", MaxConditionRoles)
		}
		for _, id := range c.RoleIDs {
			if _, err := snowflake.Parse(id); err != nil {
				return fmt.Errorf("has an invalid role %q", id)
			}
		}
	case ConditionTypeNotSelf, ConditionTypeOutranks:
		if c.User.IsInvoker() {
			return fmt.Errorf("has to check a member from a command option, form field, or user select")
		}
	case ConditionTypeCompare:
		if c.User != nil {
			return fmt.Errorf("compares text, which doesn't take a member")
		}
		switch c.Operator {
		case CompareOperatorEquals, CompareOperatorNotEquals, CompareOperatorContains:
		default:
			return fmt.Errorf("has an unknown comparison %q", c.Operator)
		}
		if c.Text == "" {
			return fmt.Errorf("needs text to compare")
		}
		// Every text contains an empty one, so the condition would always pass.
		if c.Operator == CompareOperatorContains && c.Value == "" {
			return fmt.Errorf("needs a value to look for")
		}
		if len(c.Text) > MaxConditionTextLength || len(c.Value) > MaxConditionTextLength {
			return fmt.Errorf("compares text longer than %d characters", MaxConditionTextLength)
		}
	default:
		return fmt.Errorf("has an unknown type %q", c.Type)
	}
	return nil
}
