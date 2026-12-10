package variables

import (
	"errors"
	"testing"
)

func TestConvertLegacy(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"", ""},
		{"Hello", "Hello"},
		{"{{ .Interaction.User.Mention }}", "{user.mention}"},
		{"Hi {{.User}}!", "Hi {user.mention}!"},
		{"{{.Interaction.User.ID}}", "{user.id}"},
		{"{{ .User.Name }}", `{user.nick != "" ? user.nick : user.display_name}`},
		{"{{ .Member.Nick }}", "{member.nick}"},
		{"{{ .Server }} {{ .Guild.Name }} {{ .Server.MemberCount }}", "{server} {server.name} {server.member_count}"},
		{"{{ .Channel }} {{ .Channel.Name }}", "{channel.mention} {channel.name}"},
		{"{{ .Command.ID }}", "{command.id}"},
		{"{{ .Args.reason }} {{ .Interaction.Command.Args.target.ID }}", "{args.reason} {args.target.id}"},
		{"{{ .Form.reason }} {{ .FormIDs.who }}", "{form.reason} {form_ids.who}"},
		{"{{ .Selected }} {{ .SelectedIDs }}", "{selected} {selected_ids}"},
		{"a  {{- .User -}}  b", "a{user.mention}b"},
		// Text in single braces keeps sending as it is.
		{"{user} said {{ .User }}", `\{user} said {user.mention}`},
		{`\{x} {1} { y }`, `\\{x} {1} { y }`},
		{"{{/* note */}}x", "x"},
	}
	for _, c := range cases {
		got, err := ConvertLegacy(c.text)
		if err != nil {
			t.Errorf("ConvertLegacy(%q): %v", c.text, err)
			continue
		}
		if got != c.want {
			t.Errorf("ConvertLegacy(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

func TestConvertLegacyFails(t *testing.T) {
	for _, text := range []string{
		"{{ if .User }}x{{ end }}",
		"{{ range .Member.Roles }}{{ . }}{{ end }}",
		"{{ $x := .User }}{{ $x }}",
		"{{ upper .User.Name }}",
		"{{ .User.Name | upper }}",
		"{{ .Member.JoinedAt }}",
		"{{ .Command.Name }}",
		"{{ .Interaction.Command }}",
		`C:\{{ .User.ID }}`,
		"{{ .User.GlobalName }}",
		"{{ .Nope }}",
		"{{ .Form }}",
		"{{ProfileName}}",
		"{{ .User",
		`{{ define "x" }}y{{ end }}`,
	} {
		if _, err := ConvertLegacy(text); !errors.Is(err, ErrNotConvertible) {
			t.Errorf("ConvertLegacy(%q) = %v, want ErrNotConvertible", text, err)
		}
	}
}

// The converted text sends the same as the old template, see the engine's own tests for the values.
func TestConvertLegacyRoundTrip(t *testing.T) {
	converted, err := ConvertLegacy(`{reason} by {{ .Selected }}`)
	if err != nil {
		t.Fatal(err)
	}
	ctx := NewContext(NewSelectProvider("<@1>", "1"))
	got, err := ctx.ParseAndExecute(converted)
	if err != nil {
		t.Fatal(err)
	}
	if got != "{reason} by <@1>" {
		t.Fatalf("got %q", got)
	}
}

func TestConvertLegacyMessageJSON(t *testing.T) {
	raw := []byte(`{"content":"Hi {{ .User }}","thread_name":"kept","embeds":[{"title":"{x}","color":3037183}],"actions":{"a":{"actions":[{"type":1,"text":"{{ .User.ID }}","editor_only":1}]}}}`)
	res, ok, err := ConvertLegacyMessageJSON(raw)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	want := `{"actions":{"a":{"actions":[{"editor_only":1,"text":"{user.id}","type":1}],"variables":"expr"}},"content":"Hi {user.mention}","embeds":[{"color":3037183,"title":"\\{x}"}],"thread_name":"kept","variables":"expr"}`
	if string(res) != want {
		t.Fatalf("got  %s\nwant %s", res, want)
	}

	if _, ok, err := ConvertLegacyMessageJSON(res); ok || err != nil {
		t.Fatalf("converted twice: %v %v", ok, err)
	}
	if _, _, err := ConvertLegacyMessageJSON([]byte(`{"content":"{{ if .User }}x{{ end }}"}`)); !errors.Is(err, ErrNotConvertible) {
		t.Fatalf("err = %v", err)
	}
}

func TestConvertLegacyActionSetJSON(t *testing.T) {
	// The URL of type 14 is sent as written, so it stays as it is.
	res, ok, err := ConvertLegacyActionSetJSON([]byte(`{"actions":[{"type":1,"text":"{{ .Args.x }}","conditions":[{"text":"{{ .Channel.ID }}","value":"1"}]},{"type":5,"message":{"content":"{{ .Server }}"}},{"type":14,"text":"https://x/{id}"}]}`))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	want := `{"actions":[{"conditions":[{"text":"{channel.id}","value":"1"}],"text":"{args.x}","type":1},{"message":{"content":"{server}","variables":"expr"},"type":5},{"text":"https://x/{id}","type":14}],"variables":"expr"}`
	if string(res) != want {
		t.Fatalf("got  %s\nwant %s", res, want)
	}
}
