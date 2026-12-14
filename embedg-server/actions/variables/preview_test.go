package variables

import (
	"context"
	"testing"
)

func previewContext(t *testing.T, scope Scope) *Context {
	t.Helper()
	if scope == ScopeWebhook {
		return NewContext(NewPlaceholderProvider(scope))
	}
	src := NewSource(context.Background(), nil)
	return NewContext(NewChannelProvider(src, mustID(channelID), nil), NewPlaceholderProvider(scope))
}

func TestPreview(t *testing.T) {
	type want struct {
		value   string
		standIn bool
		reason  string
		detail  string
	}
	tests := []struct {
		name  string
		scope Scope
		text  string
		want  []want
	}{
		{"value", ScopeMessage, "Hi {channel.mention}", []want{{value: "<#" + channelID + ">"}}},
		{"unknown name", ScopeMessage, "{reason}", []want{{reason: ReasonUnknown, detail: "reason"}}},
		{"unavailable", ScopeMessage, "{user.mention}", []want{{reason: ReasonUnavailable, detail: "user"}}},
		{"nothing in a webhook", ScopeWebhook, "{channel.id}", []want{{reason: ReasonUnavailable, detail: "channel"}}},
		{"invalid", ScopeMessage, "{channel.id +}", []want{{reason: ReasonInvalid}}},
		{"failed", ScopeMessage, `{int("x")}`, []want{{reason: ReasonFailed}}},
		{"empty", ScopeMessage, "{nil}", []want{{reason: ReasonEmpty}}},
		{"placeholder", ScopeCommand, "{args.reason} {user.mention}", []want{{value: "[args.reason]", standIn: true}, {value: "[user.mention]", standIn: true}}},
		{"let", ScopeMessage, "{let x = 1; x + 1}", []want{{value: "2"}}},
		{"function", ScopeMessage, `{upper("a")}`, []want{{value: "A"}}},
		{"closure", ScopeMessage, `{join(map(["a"], upper(#)), "")}`, []want{{value: "A"}}},
		{"too long", ScopeMessage, `{repeat("x", 3000)}{repeat("x", 3000)}`, []want{{}, {reason: ReasonTooLong}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := previewContext(t, tt.scope).Preview(tt.text)
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v", got)
			}
			for i, w := range tt.want {
				g := got[i]
				if w.reason != "" {
					if g.Value != nil || g.Reason != w.reason || (w.detail != "" && g.Detail != w.detail) {
						t.Fatalf("%d: got %+v, want %+v", i, g, w)
					}
					continue
				}
				if g.Value == nil {
					t.Fatalf("%d: got %+v, want %q", i, g, w.value)
				}
				if w.value != "" && *g.Value != w.value {
					t.Fatalf("%d: value %q, want %q", i, *g.Value, w.value)
				}
				if g.StandIn != w.standIn {
					t.Fatalf("%d: stand-in %v, want %v", i, g.StandIn, w.standIn)
				}
			}
		})
	}
}

// The offsets count like JavaScript, so the editor can mark the placeholders in its text.
func TestPreviewOffsets(t *testing.T) {
	text := "👋 \\{x} é {channel.id}"
	got := previewContext(t, ScopeMessage).Preview(text)
	if len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	// 👋 is two UTF-16 units, é one, and the escape keeps its backslash.
	if got[0].Start != 10 || got[0].End != 22 {
		t.Fatalf("offsets %d-%d", got[0].Start, got[0].End)
	}
}
