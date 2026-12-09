package variables

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
)

func run(t *testing.T, target string, handler func(c *fiber.Ctx) error) ([]byte, error) {
	t.Helper()

	var handlerErr error
	app := fiber.New()
	app.All("/", func(c *fiber.Ctx) error {
		c.Locals("session", (*session.Session)(nil))
		handlerErr = handler(c)
		return nil
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	return body, handlerErr
}

func TestGetVariables(t *testing.T) {
	h := New(nil, nil)
	body, err := run(t, "/?scope=command", h.HandleGetVariables)
	if err != nil {
		t.Fatal(err)
	}
	var resp wire.GetVariablesResponseWire
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, v := range resp.Data.Variables {
		names[v.Name] = true
	}
	if !names["user"] || !names["args"] || names["form"] {
		t.Fatalf("variables %v", names)
	}
	if len(resp.Data.Functions) == 0 {
		t.Fatal("no functions")
	}

	if _, err := run(t, "/?scope=dm", h.HandleGetVariables); err == nil {
		t.Fatal("want an error for an unknown scope")
	}
}

func preview(t *testing.T, req wire.VariablesPreviewRequestWire) (wire.VariablesPreviewWire, error) {
	t.Helper()
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	body, err := run(t, "/", func(c *fiber.Ctx) error { return New(nil, nil).HandlePreviewVariables(c, req) })
	if err != nil {
		return wire.VariablesPreviewWire{}, err
	}
	var resp wire.VariablesPreviewResponseWire
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatal(err)
	}
	return resp.Data, nil
}

// Without a server, the variables show as their names in brackets.
func TestPreviewWithoutServer(t *testing.T) {
	got, err := preview(t, wire.VariablesPreviewRequestWire{
		Scope: "command",
		Texts: []string{"Hi {user.mention}, {reason}", "no placeholders"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Texts) != 2 || len(got.Texts[0]) != 2 || len(got.Texts[1]) != 0 {
		t.Fatalf("got %+v", got)
	}
	mention, reason := got.Texts[0][0], got.Texts[0][1]
	if mention.Value.String != "[user.mention]" || mention.Start != 3 || mention.End != 17 {
		t.Fatalf("mention %+v", mention)
	}
	if reason.Value.Valid || reason.Reason != "unknown" || reason.Detail != "reason" {
		t.Fatalf("reason %+v", reason)
	}
}

func TestPreviewWebhook(t *testing.T) {
	got, err := preview(t, wire.VariablesPreviewRequestWire{
		Scope:   "webhook",
		GuildID: common.NullID{ID: 1, Valid: true},
		Texts:   []string{"{server.name}"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if p := got.Texts[0][0]; p.Value.Valid || p.Reason != "unavailable" {
		t.Fatalf("got %+v", p)
	}
}

func TestPreviewServerNeedsLogin(t *testing.T) {
	_, err := preview(t, wire.VariablesPreviewRequestWire{
		Scope:   "message",
		GuildID: common.NullID{ID: 1, Valid: true},
		Texts:   []string{"{server.name}"},
	})
	var wireErr *wire.Error
	if !errors.As(err, &wireErr) || wireErr.Status != http.StatusUnauthorized {
		t.Fatalf("err = %v", err)
	}
}

func convert(t *testing.T, req wire.VariablesConvertRequestWire) wire.VariablesConvertWire {
	t.Helper()
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	body, err := run(t, "/", func(c *fiber.Ctx) error { return New(nil, nil).HandleConvertVariables(c, req) })
	if err != nil {
		t.Fatal(err)
	}
	var resp wire.VariablesConvertResponseWire
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatal(err)
	}
	return resp.Data
}

func TestConvertVariables(t *testing.T) {
	got := convert(t, wire.VariablesConvertRequestWire{Message: json.RawMessage(`{"content":"Hi {{ .User }}"}`)})
	if !got.Convertible || string(got.Message) != `{"content":"Hi {user.mention}","variables":"expr"}` || string(got.ActionSet) != "null" {
		t.Fatalf("message %+v", got)
	}

	got = convert(t, wire.VariablesConvertRequestWire{ActionSet: json.RawMessage(`{"actions":[{"type":1,"text":"{{ .Form.reason }}"}]}`)})
	if !got.Convertible || string(got.ActionSet) != `{"actions":[{"text":"{form.reason}","type":1}],"variables":"expr"}` {
		t.Fatalf("action set %+v", got)
	}

	got = convert(t, wire.VariablesConvertRequestWire{Message: json.RawMessage(`{"content":"{{ if .User }}x{{ end }}"}`)})
	if got.Convertible || string(got.Message) != "null" {
		t.Fatalf("not convertible %+v", got)
	}

	if err := (wire.VariablesConvertRequestWire{}).Validate(); err == nil {
		t.Fatal("want an error without message or action_set")
	}
}
