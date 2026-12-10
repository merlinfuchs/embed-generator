package wire

import (
	"strings"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func TestVariablesPreviewRequestValidate(t *testing.T) {
	id := common.NullID{ID: 1, Valid: true}
	tests := []struct {
		name string
		req  VariablesPreviewRequestWire
		ok   bool
	}{
		{"ok", VariablesPreviewRequestWire{Scope: "form", GuildID: id, ChannelID: id, Texts: []string{"{form.a}"}}, true},
		{"no scope", VariablesPreviewRequestWire{Texts: []string{"a"}}, false},
		{"unknown scope", VariablesPreviewRequestWire{Scope: "dm"}, false},
		{"channel without server", VariablesPreviewRequestWire{Scope: "message", ChannelID: id}, false},
		{"text too long", VariablesPreviewRequestWire{Scope: "message", Texts: []string{strings.Repeat("a", 4097)}}, false},
		{"too many texts", VariablesPreviewRequestWire{Scope: "message", Texts: make([]string, 1001)}, false},
	}
	for _, tt := range tests {
		if err := tt.req.Validate(); (err == nil) != tt.ok {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
}
