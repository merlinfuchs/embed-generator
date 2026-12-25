package custom_bots

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"gopkg.in/guregu/null.v4"
)

func testCommand(name string, perms null.Int) model.CustomCommand {
	return model.CustomCommand{
		Name:                     name,
		Description:              "description",
		Parameters:               json.RawMessage("[]"),
		DefaultMemberPermissions: perms,
	}
}

func TestCommandsToPayloadPermissions(t *testing.T) {
	err, payload := commandsToPayload([]model.CustomCommand{
		testCommand("open", null.Int{}),
		testCommand("mod ban", null.IntFrom(4)),
		testCommand("mod kick", null.IntFrom(4)),
	})
	if err != nil {
		t.Fatalf("commandsToPayload: %v", err)
	}
	if len(payload) != 2 {
		t.Fatalf("want 2 top-level commands, got %d", len(payload))
	}
	if payload[0].DefaultMemberPermissions != nil {
		t.Errorf("want /open usable by everyone, got permissions %d", *payload[0].DefaultMemberPermissions)
	}
	if p := payload[1].DefaultMemberPermissions; p == nil || *p != 4 {
		t.Errorf("want /mod to need permissions 4, got %v", p)
	}
}

func TestCommandsToPayloadPermissionConflict(t *testing.T) {
	for _, second := range []null.Int{null.IntFrom(2), {}} {
		err, _ := commandsToPayload([]model.CustomCommand{
			testCommand("mod ban", null.IntFrom(4)),
			testCommand("mod kick", second),
		})
		var conflict *PermissionConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("want a permission conflict for %v, got %v", second, err)
		}
		if conflict.FirstName != "mod ban" || conflict.SecondName != "mod kick" {
			t.Errorf("want the conflict between mod ban and mod kick, got %+v", conflict)
		}
	}
}

func TestCommandUserInputs(t *testing.T) {
	got := commandUserInputs([]wire.CustomCommandParameterWire{
		{Name: "text", Type: 3},
		{Name: "member", Type: 6},
		{Name: "role", Type: 8},
		{Name: "anyone", Type: 9},
	}, true)
	if !got.Restricted {
		t.Errorf("want a restricted command")
	}
	if len(got.Options) != 2 || got.Options[0] != "member" || got.Options[1] != "anyone" {
		t.Fatalf("want the user and mentionable options, got %v", got.Options)
	}
}

func TestCommandsToPayloadCommandWithSubcommands(t *testing.T) {
	for _, names := range [][]string{{"mod", "mod ban"}, {"mod ban", "mod"}} {
		err, _ := commandsToPayload([]model.CustomCommand{
			testCommand(names[0], null.Int{}),
			testCommand(names[1], null.Int{}),
		})
		var collision *NameCollisionError
		if !errors.As(err, &collision) {
			t.Errorf("want a name collision for %v, got %v", names, err)
		}
	}
}
