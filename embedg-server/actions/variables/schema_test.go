package variables

import (
	"slices"
	"strings"
	"testing"
)

// paths are the paths of every variable and field, like user.mention.
func paths(vars []Variable, prefix string) []string {
	var res []string
	for _, v := range vars {
		path := strings.TrimPrefix(prefix+"."+v.Name, ".")
		res = append(res, path)
		res = append(res, paths(v.Fields, path)...)
	}
	return res
}

func TestVariablesFor(t *testing.T) {
	tests := []struct {
		scope  Scope
		has    []string
		hasNot []string
		typeOf map[string]string
		descOf map[string]string
	}{
		{
			scope:  ScopeWebhook,
			hasNot: []string{"server", "user"},
		},
		{
			scope:  ScopeMessage,
			has:    []string{"server.id", "server.name", "server.member_count", "server.created", "channel.mention", "channel.topic"},
			hasNot: []string{"user", "member", "args", "selected"},
		},
		{
			scope: ScopeComponent,
			has: []string{
				"user.mention", "user.display_name", "user.created_relative", "user.roles.name", "user.roles.color",
				"member.nick", "selected", "selected_ids",
			},
			hasNot: []string{"command", "args", "form"},
			typeOf: map[string]string{"user.roles": "list", "user.bot": "boolean", "user.joined_at": "number", "user": "object"},
			descOf: map[string]string{"user": "The member who used the button or select menu"},
		},
		{
			scope:  ScopeCommand,
			has:    []string{"command.mention", "args"},
			hasNot: []string{"form", "selected"},
			descOf: map[string]string{"user": "The member who used the command"},
		},
		{
			scope:  ScopeForm,
			has:    []string{"form", "form_ids", "user.id"},
			hasNot: []string{"command", "args"},
		},
	}
	for _, tt := range tests {
		t.Run(string(tt.scope), func(t *testing.T) {
			vars := VariablesFor(tt.scope)
			got := paths(vars, "")
			for _, p := range tt.has {
				if !slices.Contains(got, p) {
					t.Errorf("missing %s in %v", p, got)
				}
			}
			for _, p := range tt.hasNot {
				if slices.ContainsFunc(got, func(g string) bool { return g == p || strings.HasPrefix(g, p+".") }) {
					t.Errorf("has %s", p)
				}
			}
			for p, want := range tt.typeOf {
				if v := find(vars, p); v == nil || v.Type != want {
					t.Errorf("%s: type %+v, want %s", p, v, want)
				}
			}
			for p, want := range tt.descOf {
				if v := find(vars, p); v == nil || v.Desc != want {
					t.Errorf("%s: description %+v, want %q", p, v, want)
				}
			}
		})
	}
}

func find(vars []Variable, path string) *Variable {
	name, rest, _ := strings.Cut(path, ".")
	for i := range vars {
		if vars[i].Name != name {
			continue
		}
		if rest == "" {
			return &vars[i]
		}
		return find(vars[i].Fields, rest)
	}
	return nil
}

// Every field the picker suggests resolves, so the list can't drift from the envs.
func TestVariablesForResolve(t *testing.T) {
	c := commandContext(t)
	for _, p := range paths(VariablesFor(ScopeCommand), "") {
		// Their fields depend on the command, and the rest needs the server fetched.
		if p == "args" || strings.HasPrefix(p, "server.") || strings.HasPrefix(p, "user.roles") || strings.HasPrefix(p, "member.roles") {
			continue
		}
		if _, err := Eval(p, c.env); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestParseScope(t *testing.T) {
	if s, err := ParseScope("command"); err != nil || s != ScopeCommand {
		t.Fatalf("got %q, %v", s, err)
	}
	if _, err := ParseScope("dm"); err == nil {
		t.Fatal("want an error")
	}
}
