package assistant

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestLinkReader(server *httptest.Server) *LinkReader {
	// The test server is on loopback, which the real client refuses. Like it, this one doesn't
	// follow redirects.
	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &LinkReader{client: client, validateURL: func(string) error { return nil }}
}

func TestReadLinks(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<title>Docs</title><main><h1>Help</h1><p>Use /help.</p></main>`))
	})
	mux.HandleFunc("/old", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/loop", http.StatusFound)
	})
	mux.HandleFunc("/image", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte{0x89, 'P', 'N', 'G'})
	})
	mux.HandleFunc("/app", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<body><div id="root"></div><script>render()</script></body>`))
	})
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	r := newTestLinkReader(server)

	tests := []struct {
		path, title, text, err string
	}{
		{path: "/docs", title: "Docs", text: "# Help\n\nUse /help."},
		{path: "/old", title: "Docs", text: "# Help\n\nUse /help."},
		{path: "/missing", err: "error 404"},
		{path: "/loop", err: "redirects too often"},
		{path: "/image", err: "isn't a web page"},
		{path: "/app", err: "running it in a browser"},
	}
	for _, tt := range tests {
		pages := r.ReadLinks(context.Background(), "Read "+server.URL+tt.path)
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

func TestReadLinksRefusesURLs(t *testing.T) {
	r := NewLinkReader(http.DefaultClient)
	pages := r.ReadLinks(context.Background(), "https://127.0.0.1/admin")
	if len(pages) != 1 || !strings.Contains(pages[0].Error, "can't be read") {
		t.Errorf("got %+v", pages)
	}
}
