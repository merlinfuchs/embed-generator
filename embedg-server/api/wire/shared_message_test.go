package wire

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSharedMessageCreateRequestValidate(t *testing.T) {
	tests := []struct {
		name string
		data string
		ok   bool
	}{
		{"valid message", `{"content":"hello"}`, true},
		{"valid embed", `{"embeds":[{"title":"t","description":"d"}]}`, true},
		{"empty", ``, false},
		{"bare string", `"not a message"`, false},
		{"number", `12345`, false},
		{"array", `[1,2,3]`, false},
		{"null", `null`, false},
		{"wrong field type", `{"content":123}`, false},
		{"too large", `{"content":"` + strings.Repeat("x", MaxSharedMessageDataBytes) + `"}`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data json.RawMessage
			if tt.data != "" {
				data = json.RawMessage(tt.data)
			}
			err := SharedMessageCreateRequestWire{Data: data}.Validate()
			if (err == nil) != tt.ok {
				t.Fatalf("Validate() ok = %v, want %v (err: %v)", err == nil, tt.ok, err)
			}
		})
	}
}
