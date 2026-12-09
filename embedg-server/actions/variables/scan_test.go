package variables

import (
	"strings"
	"testing"
)

func TestScan(t *testing.T) {
	type seg struct {
		text        string
		placeholder bool
	}

	for _, c := range []struct {
		text string
		want []seg
	}{
		{"", nil},
		{"hello", []seg{{"hello", false}}},
		{"{user}", []seg{{"user", true}}},
		{"Hi {user.mention}!", []seg{{"Hi ", false}, {"user.mention", true}, {"!", false}}},
		{"{a}{b}", []seg{{"a", true}, {"b", true}}},
		{"{_x}", []seg{{"_x", true}}},
		{`{user.name + "}"}`, []seg{{`user.name + "}"`, true}}},
		{`{x + '}'}`, []seg{{`x + '}'`, true}}},
		{"{x + `}`}", []seg{{"x + `}`", true}}},
		{`{x + "\"}"}`, []seg{{`x + "\"}"`, true}}},
		{`{f({"a": 1})}`, []seg{{`f({"a": 1})`, true}}},
		{`\{user}`, []seg{{"{user}", false}}},
		{`a \{b} {c}`, []seg{{"a {b} ", false}, {"c", true}}},
		{`\\{user}`, []seg{{`\{user}`, false}}},
		{`\x`, []seg{{`\x`, false}}},
		{`{"a": 1}`, []seg{{`{"a": 1}`, false}}},
		{"{ x }", []seg{{"{ x }", false}}},
		{"{}", []seg{{"{}", false}}},
		{"{1}", []seg{{"{1}", false}}},
		{"{#if x}", []seg{{"{#if x}", false}}},
		{"{/if}", []seg{{"{/if}", false}}},
		{"{{ .User.Mention }}", []seg{{"{{ .User.Mention }}", false}}},
		{"{user", []seg{{"{user", false}}},
		{"{user\n}", []seg{{"{user\n}", false}}},
		{`{x + "}`, []seg{{`{x + "}`, false}}},
		{"{a} {b\nc} {d}", []seg{{"a", true}, {" {b\nc} ", false}, {"d", true}}},
		{"{ä}", []seg{{"{ä}", false}}},
	} {
		var got []seg
		for _, s := range Scan(c.text) {
			got = append(got, seg{s.Text, s.Placeholder})
		}
		if len(got) != len(c.want) {
			t.Errorf("Scan(%q) = %+v, want %+v", c.text, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("Scan(%q) = %+v, want %+v", c.text, got, c.want)
				break
			}
		}
	}
}

func FuzzScan(f *testing.F) {
	for _, seed := range []string{"Hi {user.mention}!", `{a + "}"} \{b}`, "{{x}}", "{a\n}", "{x + `y`}"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		segments := Scan(text)

		end := 0
		for _, s := range segments {
			if s.Start != end {
				t.Fatalf("segment %+v starts at %d, the one before ended at %d", s, s.Start, end)
			}
			end = s.End

			raw := text[s.Start:s.End]
			if s.Placeholder {
				if raw != s.Source() {
					t.Fatalf("placeholder %q was written as %q", s.Source(), raw)
				}
				if strings.Contains(s.Text, "\n") {
					t.Fatalf("placeholder %q spans lines", s.Text)
				}
				if !isPlaceholderStart(s.Text[0]) {
					t.Fatalf("placeholder %q doesn't start with a letter", s.Text)
				}
			} else if strings.ReplaceAll(raw, `\{`, "{") != s.Text {
				t.Fatalf("literal %q was written as %q", s.Text, raw)
			}
		}
		if end != len(text) {
			t.Fatalf("segments end at %d of %d", end, len(text))
		}
	})
}

func TestEscape(t *testing.T) {
	for _, text := range []string{"", "plain", "{user} and {x}", `\{user}`, `a\\{b}`, `{{ .User }}`, "{ x } {} {1}", `\`} {
		var got string
		for _, s := range Scan(Escape(text)) {
			if s.Placeholder {
				t.Fatalf("%q has placeholder %q after escaping", text, s.Text)
			}
			got += s.Text
		}
		if got != text {
			t.Fatalf("%q reads as %q after escaping", text, got)
		}
	}
}
