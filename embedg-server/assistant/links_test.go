package assistant

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestReader is a Jina that answers every link with its entry in answers, by path.
func newTestReader(t *testing.T, apiKey string, answers map[string]func(w http.ResponseWriter)) *LinkReader {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); apiKey != "" && got != "Bearer "+apiKey || apiKey == "" && got != "" {
			t.Errorf("Authorization = %q", got)
		}
		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		path := body.URL[strings.LastIndex(body.URL, "/"):]
		answer, ok := answers[path]
		if !ok {
			t.Fatalf("unexpected link %q", body.URL)
		}
		answer(w)
	}))
	t.Cleanup(server.Close)
	return &LinkReader{client: server.Client(), baseURL: server.URL, apiKey: apiKey}
}

func jinaAnswer(status int, body string) func(w http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestReadPages(t *testing.T) {
	r := newTestReader(t, "", map[string]func(w http.ResponseWriter){
		"/docs":     jinaAnswer(200, `{"code":200,"data":{"title":"Docs","content":"# Help\n\nUse /help.","httpStatus":200}}`),
		"/untitled": jinaAnswer(200, `{"code":200,"data":{"title":"","content":"# Rules\n\nBe nice."}}`),
		"/missing":  jinaAnswer(200, `{"code":200,"data":{"title":"Not found","content":"Oops","httpStatus":404}}`),
		"/empty":    jinaAnswer(200, `{"code":200,"data":{"title":"App","content":"  "}}`),
		"/blocked":  jinaAnswer(403, `{"data":null,"code":403,"name":"AbuseAlleviationError","message":"blocked"}`),
		"/limited":  jinaAnswer(429, `{"data":null,"code":429}`),
		"/broken":   jinaAnswer(502, `<html>Bad gateway</html>`),
	})

	tests := []struct {
		path, title, text, err string
	}{
		{path: "/docs", title: "Docs", text: "# Help\n\nUse /help."},
		{path: "/untitled", title: "Rules", text: "# Rules\n\nBe nice."},
		{path: "/missing", err: "error 404"},
		{path: "/empty", err: "no text"},
		{path: "/blocked", err: "couldn't be read."},
		{path: "/limited", err: "Too many links"},
		{path: "/broken", err: "couldn't be read right now"},
	}
	for _, tt := range tests {
		pages := r.ReadPages(context.Background(), []string{"https://example.com" + tt.path})
		if len(pages) != 1 {
			t.Fatalf("%s: got %d pages", tt.path, len(pages))
		}
		p := pages[0]
		if tt.err != "" {
			if !strings.Contains(p.Error, tt.err) {
				t.Errorf("%s: error = %q, want %q", tt.path, p.Error, tt.err)
			}
			continue
		}
		if p.Error != "" || p.Title != tt.title || p.Text != tt.text {
			t.Errorf("%s: got %+v", tt.path, p)
		}
	}
}

func TestReadPagesSendsAPIKey(t *testing.T) {
	r := newTestReader(t, "secret", map[string]func(w http.ResponseWriter){
		"/docs": jinaAnswer(200, `{"code":200,"data":{"title":"Docs","content":"Text"}}`),
	})
	pages := r.ReadPages(context.Background(), []string{"https://example.com/docs"})
	if len(pages) != 1 || pages[0].Error != "" {
		t.Errorf("got %+v", pages)
	}
}

func TestReadPagesCutsLongPages(t *testing.T) {
	long := strings.Repeat("word ", maxPageText)
	body, _ := json.Marshal(map[string]any{"data": map[string]any{"title": "Long", "content": long}})
	r := newTestReader(t, "", map[string]func(w http.ResponseWriter){
		"/long": jinaAnswer(200, string(body)),
	})
	pages := r.ReadPages(context.Background(), []string{"https://example.com/long"})
	if len(pages) != 1 || len(pages[0].Text) > maxPageText+100 || !strings.HasSuffix(pages[0].Text, "cut off.]") {
		t.Errorf("page wasn't cut: %d bytes", len(pages[0].Text))
	}
}
