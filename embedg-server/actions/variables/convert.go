package variables

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/botlabs-gg/yagpdb/v2/lib/template/parse"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
)

// ErrNotConvertible is returned for legacy templates that use more than fields with a known
// counterpart, like if, range, functions or variables. They stay on the legacy engine.
var ErrNotConvertible = errors.New("the template can't be converted")

// ConvertLegacy rewrites a text with Go templates, like {{ .Interaction.User.Mention }}, into one
// with variables, like {user.mention}, that sends the same. Text in single braces is escaped, so
// {user} written for another bot stays as it is.
func ConvertLegacy(text string) (string, error) {
	if !strings.Contains(text, "{{") {
		return Escape(text), nil
	}

	// Without funcs, a template that calls a function fails to parse, which is what we want.
	trees, err := parse.Parse("convert", text, "{{", "}}")
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNotConvertible, err)
	}
	if len(trees) != 1 {
		return "", fmt.Errorf("%w: it defines templates", ErrNotConvertible)
	}
	tree := trees["convert"]
	if tree == nil || tree.Root == nil {
		return "", fmt.Errorf("%w: it defines templates", ErrNotConvertible)
	}

	var b strings.Builder
	for _, node := range tree.Root.Nodes {
		switch n := node.(type) {
		case *parse.TextNode:
			b.WriteString(Escape(string(n.Text)))
		case *parse.ActionNode:
			expr, err := convertAction(n)
			if err != nil {
				return "", err
			}
			// A backslash right before it would make the placeholder an escaped brace, and
			// there's no way to write a literal backslash there.
			if strings.HasSuffix(b.String(), `\`) {
				return "", fmt.Errorf("%w: a backslash comes right before %s", ErrNotConvertible, n)
			}
			b.WriteString("{" + expr + "}")
		default:
			return "", fmt.Errorf("%w: %s", ErrNotConvertible, node)
		}
	}
	return b.String(), nil
}

func convertAction(n *parse.ActionNode) (string, error) {
	pipe := n.Pipe
	if pipe == nil || len(pipe.Decl) != 0 || len(pipe.Cmds) != 1 || len(pipe.Cmds[0].Args) != 1 {
		return "", fmt.Errorf("%w: %s", ErrNotConvertible, n)
	}
	field, ok := pipe.Cmds[0].Args[0].(*parse.FieldNode)
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotConvertible, n)
	}
	expr, ok := convertPath(field.Ident)
	if !ok {
		return "", fmt.Errorf("%w: unknown field %s", ErrNotConvertible, field)
	}
	return expr, nil
}

// The fields of the legacy data whose counterpart prints the same. Fields that print differently,
// like .Member.JoinedAt (a Go time against a Unix timestamp) or .User.GlobalName (empty against
// the username without one), have no entry. An empty key is the object on its own.
var (
	legacyUserFields = map[string]string{
		"":              "mention",
		"ID":            "id",
		"Username":      "username",
		"Discriminator": "discriminator",
		"Mention":       "mention",
		"AvatarURL":     "avatar_url",
		"BannerURL":     "banner_url",
		"Nick":          "nick",
	}
	// The legacy name and mention only have the command, the new ones also its subcommand.
	legacyCommandFields = map[string]string{
		"ID": "id",
	}
	legacyServerFields = map[string]string{
		"":            "",
		"ID":          "id",
		"Name":        "name",
		"Description": "description",
		"IconURL":     "icon_url",
		"BannerURL":   "banner_url",
		"MemberCount": "member_count",
		"BoostCount":  "boost_count",
		"BoostLevel":  "boost_level",
	}
	legacyChannelFields = map[string]string{
		"":        "mention",
		"ID":      "id",
		"Name":    "name",
		"Mention": "mention",
		"Topic":   "topic",
	}
	// The options of a command are strings, numbers and booleans, or users, roles and channels
	// whose mention and ID print the same.
	legacyArgFields = map[string]string{
		"":        "",
		"ID":      "id",
		"Mention": "mention",
	}
)

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func convertPath(path []string) (string, bool) {
	if len(path) == 0 {
		return "", false
	}
	root, rest := path[0], path[1:]
	if root == "Interaction" && len(rest) > 0 {
		switch rest[0] {
		case "User", "Member", "Command":
			root, rest = rest[0], rest[1:]
		}
	}

	switch root {
	case "User", "Member":
		// Name is the nickname, then the display name, which the old engine picked in Go.
		if len(rest) == 1 && rest[0] == "Name" {
			v := strings.ToLower(root)
			return fmt.Sprintf(`%s.nick != "" ? %s.nick : %s.display_name`, v, v, v), true
		}
		return field(strings.ToLower(root), legacyUserFields, rest)
	case "Command":
		if len(rest) > 0 && (rest[0] == "Args" || rest[0] == "Options") {
			return arg(rest[1:])
		}
		return field("command", legacyCommandFields, rest)
	case "Args":
		return arg(rest)
	case "Server", "Guild":
		return field("server", legacyServerFields, rest)
	case "Channel":
		return field("channel", legacyChannelFields, rest)
	case "Form", "FormIDs":
		if len(rest) != 1 {
			return "", false
		}
		v := "form"
		if root == "FormIDs" {
			v = "form_ids"
		}
		return key(v, rest[0]), true
	case "Selected", "SelectedIDs":
		if len(rest) != 0 {
			return "", false
		}
		if root == "Selected" {
			return "selected", true
		}
		return "selected_ids", true
	}
	return "", false
}

func field(variable string, fields map[string]string, rest []string) (string, bool) {
	name := ""
	if len(rest) == 1 {
		name = rest[0]
	} else if len(rest) > 1 {
		return "", false
	}
	f, ok := fields[name]
	if !ok {
		return "", false
	}
	if f == "" {
		return variable, true
	}
	return variable + "." + f, true
}

func arg(rest []string) (string, bool) {
	if len(rest) == 0 {
		return "", false
	}
	return field(key("args", rest[0]), legacyArgFields, rest[1:])
}

func key(variable string, name string) string {
	if identifier.MatchString(name) {
		return variable + "." + name
	}
	return fmt.Sprintf("%s[%q]", variable, name)
}

type converter func(string) (string, error)

func convertMessage(m *actions.MessageWithActions, convert converter) error {
	if err := m.RenderText(convert); err != nil {
		return err
	}
	for id, set := range m.Actions {
		if err := convertActionSet(&set, convert); err != nil {
			return err
		}
		m.Actions[id] = set
	}
	m.Variables = actions.VariablesExpr
	return nil
}

func convertActionSet(set *actions.ActionSet, convert converter) error {
	for i := range set.Actions {
		action := &set.Actions[i]

		var err error
		if textIsFilledIn(action.Type) {
			if action.Text, err = convert(action.Text); err != nil {
				return err
			}
		}
		for j := range action.Conditions {
			c := &action.Conditions[j]
			if c.Text, err = convert(c.Text); err != nil {
				return err
			}
			if c.Value, err = convert(c.Value); err != nil {
				return err
			}
		}
		// An inline response follows the set's engine, so it's converted with it.
		if action.Message != nil {
			if err := convertMessage(action.Message, convert); err != nil {
				return err
			}
		}
	}
	set.Variables = actions.VariablesExpr
	return nil
}

// textIsFilledIn is whether the text of an action has its variables filled in, see the handler.
// Others, like the URL of Send Answers to URL or the error of a check, are sent as written.
func textIsFilledIn(t actions.ActionType) bool {
	switch t {
	case actions.ActionTypeTextResponse, actions.ActionTypeTextDM, actions.ActionTypeTextEdit, actions.ActionTypeTextChannel:
		return true
	}
	return false
}

// ConvertLegacyMessageJSON converts every text of a message that uses the legacy engine, and the
// actions of its components, and switches it to the new engine. It takes stored JSON, like the
// data of a saved message, and fails with ErrNotConvertible when anything can't be converted.
// It changes the texts in place, so fields the server doesn't know, like the editor's,
// are kept. ok is false when the message already uses the new engine.
func ConvertLegacyMessageJSON(raw []byte) (res []byte, ok bool, err error) {
	return convertJSON[actions.MessageWithActions](raw, func(m *actions.MessageWithActions) bool {
		return m.Variables == actions.VariablesExpr
	}, convertMessage, setMessageVariables)
}

// ConvertLegacyActionSetJSON is ConvertLegacyMessageJSON for the actions of a command, form or
// component. ok is false when the set already uses the new engine.
func ConvertLegacyActionSetJSON(raw []byte) (res []byte, ok bool, err error) {
	return convertJSON[actions.ActionSet](raw, func(s *actions.ActionSet) bool {
		return s.Variables == actions.VariablesExpr
	}, convertActionSet, setActionSetVariables)
}

func convertJSON[T any](
	raw []byte,
	done func(*T) bool,
	convert func(*T, converter) error,
	setVariables func(map[string]any),
) ([]byte, bool, error) {
	var typed T
	if err := json.Unmarshal(raw, &typed); err != nil {
		return nil, false, err
	}
	if done(&typed) {
		return raw, false, nil
	}

	// Converting the typed value tells which strings are texts and what they become.
	texts := map[string]string{}
	err := convert(&typed, func(text string) (string, error) {
		res, err := ConvertLegacy(text)
		if err != nil {
			return "", err
		}
		texts[text] = res
		return res, nil
	})
	if err != nil {
		return nil, false, err
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return nil, false, err
	}
	obj, isObj := replaceTexts(generic, texts).(map[string]any)
	if !isObj {
		return nil, false, fmt.Errorf("%w: not an object", ErrNotConvertible)
	}
	setVariables(obj)

	res, err := json.Marshal(obj)
	if err != nil {
		return nil, false, err
	}

	// The result has to read as the converted value, or a string that was replaced wasn't a text.
	want, err := json.Marshal(typed)
	if err != nil {
		return nil, false, err
	}
	var check T
	if err := json.Unmarshal(res, &check); err != nil {
		return nil, false, err
	}
	got, err := json.Marshal(check)
	if err != nil {
		return nil, false, err
	}
	if !bytes.Equal(got, want) {
		return nil, false, fmt.Errorf("%w: a text also appears outside of texts", ErrNotConvertible)
	}
	return res, true, nil
}

func replaceTexts(v any, texts map[string]string) any {
	switch v := v.(type) {
	case string:
		if res, ok := texts[v]; ok {
			return res
		}
		return v
	case []any:
		for i := range v {
			v[i] = replaceTexts(v[i], texts)
		}
		return v
	case map[string]any:
		for k := range v {
			v[k] = replaceTexts(v[k], texts)
		}
		return v
	}
	return v
}

func setMessageVariables(m map[string]any) {
	m["variables"] = string(actions.VariablesExpr)
	if sets, ok := m["actions"].(map[string]any); ok {
		for _, set := range sets {
			if set, ok := set.(map[string]any); ok {
				setActionSetVariables(set)
			}
		}
	}
}

func setActionSetVariables(set map[string]any) {
	set["variables"] = string(actions.VariablesExpr)
	list, _ := set["actions"].([]any)
	for _, action := range list {
		action, ok := action.(map[string]any)
		if !ok {
			continue
		}
		if message, ok := action["message"].(map[string]any); ok {
			setMessageVariables(message)
		}
	}
}
