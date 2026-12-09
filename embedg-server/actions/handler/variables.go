package handler

import (
	"fmt"

	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/template"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/variables"
)

// renderers fills in the variables of an interaction's texts with the engine each text was
// written for.
type renderers struct {
	legacy    *template.TemplateContext
	expr      *variables.Context
	exprSrc   variables.Source
	actionSet actions.Variables
}

// text fills in a text of the action set, like a text response or a condition.
func (r renderers) text(text string) (string, error) {
	if r.actionSet != actions.VariablesExpr {
		res, err := r.legacy.ParseAndExecute(text)
		if err != nil {
			return "", templateErr(err)
		}
		return res, nil
	}

	res, err := r.expr.ParseAndExecute(text)
	if err != nil {
		return "", variablesErr(err)
	}
	return res, r.exprErr()
}

// message fills in the texts of a message an action responds with. A message the action carries
// itself is part of the action set and uses its engine, a saved message uses its own.
func (r renderers) message(action actions.Action, m *actions.MessageWithActions) error {
	if action.Message != nil {
		m.Variables = r.actionSet
	}
	if m.Variables != actions.VariablesExpr {
		if err := r.legacy.ParseAndExecuteMessage(m); err != nil {
			return templateErr(err)
		}
		return nil
	}

	if err := r.expr.ParseAndExecuteMessage(m); err != nil {
		return variablesErr(err)
	}
	return r.exprErr()
}

// variablesErr is the error of a text that is too long, before or after filling in its
// variables. A variable that doesn't resolve isn't an error, it's sent as written.
func variablesErr(err error) error {
	return userErr("This response is too long after filling in its variables.\n```%s```", err)
}

// selection is what was picked in a user, role, mentionable or channel select, as mentions and
// IDs separated by spaces.
type selection struct {
	mentions string
	ids      string
}

func (s *selection) templateProvider() *template.SelectProvider {
	return template.NewSelectProvider(s.mentions, s.ids)
}

func (s *selection) variablesProvider() variables.Provider {
	return variables.NewSelectProvider(s.mentions, s.ids)
}

// exprErr is a lookup behind a placeholder that failed on our side, like Discord being
// unavailable. The response isn't sent with the placeholder as written then.
func (r renderers) exprErr() error {
	if err := r.exprSrc.Err(); err != nil {
		return fmt.Errorf("failed to fill in variables: %w", err)
	}
	return nil
}
