package wire

import (
	"testing"

	"gopkg.in/guregu/null.v4"
)

func TestParseCommandPermissions(t *testing.T) {
	tests := []struct {
		raw   null.String
		want  null.Int
		valid bool
	}{
		{raw: null.String{}, want: null.Int{}, valid: true},
		// Manage Roles
		{raw: null.StringFrom("268435456"), want: null.IntFrom(268435456), valid: true},
		// Administrator and Moderate Members
		{raw: null.StringFrom("1099511627784"), want: null.IntFrom(1099511627784), valid: true},
		// Discord reads none as only admins, which the editor doesn't offer.
		{raw: null.StringFrom("0"), valid: false},
		{raw: null.StringFrom(""), valid: false},
		{raw: null.StringFrom("-8"), valid: false},
		{raw: null.StringFrom("manage_roles"), valid: false},
		{raw: null.StringFrom("9223372036854775808"), valid: false},
	}

	for _, tt := range tests {
		got, err := ParseCommandPermissions(tt.raw)
		if tt.valid != (err == nil) {
			t.Errorf("ParseCommandPermissions(%v): want valid %v, got error %v", tt.raw, tt.valid, err)
			continue
		}
		if tt.valid && got != tt.want {
			t.Errorf("ParseCommandPermissions(%v) = %v, want %v", tt.raw, got, tt.want)
		}
		if tt.valid && CommandPermissionsWire(got) != tt.raw {
			t.Errorf("CommandPermissionsWire(%v) = %v, want %v", got, CommandPermissionsWire(got), tt.raw)
		}
	}
}

func TestCustomCommandRequestValidatesPermissions(t *testing.T) {
	req := CustomCommandUpdateRequestWire{
		Name:                     "give",
		Description:              "Give a role",
		DefaultMemberPermissions: null.StringFrom("268435456"),
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("want a command with permissions to be valid, got %v", err)
	}

	req.DefaultMemberPermissions = null.StringFrom("0")
	if err := req.Validate(); err == nil {
		t.Fatal("want a command with no permissions picked to be rejected")
	}
}

func TestCustomCommandRequestValidatesNames(t *testing.T) {
	param := func(name string) CustomCommandParameterWire {
		return CustomCommandParameterWire{Name: name, Description: "A parameter", Type: 3}
	}

	tests := []struct {
		name   string
		params []CustomCommandParameterWire
		valid  bool
	}{
		{"ban", nil, true},
		{"mod ban user", []CustomCommandParameterWire{param("user"), param("reason")}, true},
		{"Mod Ban", []CustomCommandParameterWire{param("user")}, true},
		{"mod ban ", nil, true},
		{"ban", []CustomCommandParameterWire{param("User")}, false},
		{"a b c d", nil, false},
		{"mod  ban", nil, false},
		{"ban!", nil, false},
		{"ban", []CustomCommandParameterWire{param("user id")}, false},
		{"ban", []CustomCommandParameterWire{param("user"), param("user")}, false},
	}
	for _, tt := range tests {
		req := CustomCommandCreateRequestWire{Name: tt.name, Description: "A command", Parameters: tt.params}
		// The same order as WithRequestBodyValidated and the handlers.
		if err := req.Validate(); (err == nil) != tt.valid {
			t.Errorf("%q %v: want valid %v, got %v", tt.name, tt.params, tt.valid, err)
		}
	}
}
