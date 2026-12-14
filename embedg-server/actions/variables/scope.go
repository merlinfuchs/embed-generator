package variables

import (
	"fmt"
	"slices"
)

// Scope is where a text is sent from, which decides the variables it can use.
type Scope string

const (
	// ScopeWebhook is a message sent through a webhook, which fills in no variables.
	ScopeWebhook Scope = "webhook"
	// ScopeMessage is a message sent to a channel by the bot, now or as a scheduled or sticky
	// message.
	ScopeMessage Scope = "message"
	// ScopeComponent is the response of a button or select menu.
	ScopeComponent Scope = "component"
	// ScopeCommand is the response of a custom command.
	ScopeCommand Scope = "command"
	// ScopeForm is the response of a submitted form.
	ScopeForm Scope = "form"
)

var scopes = []Scope{ScopeWebhook, ScopeMessage, ScopeComponent, ScopeCommand, ScopeForm}

func ParseScope(s string) (Scope, error) {
	if slices.Contains(scopes, Scope(s)) {
		return Scope(s), nil
	}
	return "", fmt.Errorf("unknown scope %q", s)
}

// variable is a top-level variable and the scopes that have it. value is a sample of the env, for
// its fields.
type variable struct {
	name   string
	desc   map[Scope]string
	value  any
	scopes []Scope
}

var userDesc = map[Scope]string{
	ScopeComponent: "The member who used the button or select menu",
	ScopeCommand:   "The member who used the command",
	ScopeForm:      "The member who submitted the form",
}

var memberDesc = map[Scope]string{
	ScopeComponent: "Same as user",
	ScopeCommand:   "Same as user",
	ScopeForm:      "Same as user",
}

var serverDesc = map[Scope]string{
	ScopeMessage:   "The server the message is sent to",
	ScopeComponent: "The server the button or select menu is in",
	ScopeCommand:   "The server the command was used in",
	ScopeForm:      "The server the form was submitted in",
}

var channelDesc = map[Scope]string{
	ScopeMessage:   "The channel the message is sent to",
	ScopeComponent: "The channel the button or select menu is in",
	ScopeCommand:   "The channel the command was used in",
	ScopeForm:      "The channel the form was submitted in",
}

var topLevel = []variable{
	{name: "user", desc: userDesc, value: UserEnv{}, scopes: []Scope{ScopeComponent, ScopeCommand, ScopeForm}},
	{name: "member", desc: memberDesc, value: UserEnv{}, scopes: []Scope{ScopeComponent, ScopeCommand, ScopeForm}},
	{name: "server", desc: serverDesc, value: ServerEnv{}, scopes: []Scope{ScopeMessage, ScopeComponent, ScopeCommand, ScopeForm}},
	{name: "channel", desc: channelDesc, value: ChannelEnv{}, scopes: []Scope{ScopeMessage, ScopeComponent, ScopeCommand, ScopeForm}},
	{name: "command", desc: map[Scope]string{ScopeCommand: "The command that was used"}, value: CommandEnv{}, scopes: []Scope{ScopeCommand}},
	{
		name:   "args",
		desc:   map[Scope]string{ScopeCommand: "The options of the command by name, like args.reason"},
		value:  map[string]any{},
		scopes: []Scope{ScopeCommand},
	},
	{
		name:   "form",
		desc:   map[Scope]string{ScopeForm: "The answers by the variable name of their field, like form.reason"},
		value:  map[string]string{},
		scopes: []Scope{ScopeForm},
	},
	{
		name:   "form_ids",
		desc:   map[Scope]string{ScopeForm: "The IDs of what was picked in select fields, separated by spaces"},
		value:  map[string]string{},
		scopes: []Scope{ScopeForm},
	},
	{
		name:   "selected",
		desc:   map[Scope]string{ScopeComponent: "The mentions of what was picked in a user, role, or channel select, separated by spaces"},
		value:  "",
		scopes: []Scope{ScopeComponent},
	},
	{
		name:   "selected_ids",
		desc:   map[Scope]string{ScopeComponent: "The IDs of what was picked in a user, role, or channel select, separated by spaces"},
		value:  "",
		scopes: []Scope{ScopeComponent},
	},
}

func lookupVariable(name string) (variable, bool) {
	for _, v := range topLevel {
		if v.name == name {
			return v, true
		}
	}
	return variable{}, false
}

// Function is a function that expressions can call, for the editor.
type Function struct {
	Name      string `json:"name"`
	Signature string `json:"signature"`
	Desc      string `json:"description"`
}

// Functions are ours and the expr builtins worth suggesting. expr has many more.
var Functions = []Function{
	{"now", "now()", "The current time, shown in the reader's timezone"},
	{"discordTimestamp", `discordTimestamp(time, "R")`, "A time or Unix timestamp as a Discord timestamp. Styles are t, T, d, D, f, F, and R"},
	{"formatTime", `formatTime(time, "D MMMM YYYY", "Europe/Berlin")`, "A time as text in a pattern like YYYY-MM-DD, with an optional timezone"},
	{"date", `date("2026-12-24")`, "A time from a date written as text"},
	{"randInt", "randInt(1, 6)", "A random whole number from the first to the second, both included"},
	{"upper", "upper(text)", "The text in upper case"},
	{"lower", "lower(text)", "The text in lower case"},
	{"len", "len(list)", "The number of items, or of characters in a text"},
	{"join", `join(list, ", ")`, "The items as one text, with the separator between them"},
	{"map", "map(list, .name)", "Each item turned into what comes after the comma, like its name"},
	{"filter", "filter(list, .name != \"\")", "The items that match the condition"},
}
