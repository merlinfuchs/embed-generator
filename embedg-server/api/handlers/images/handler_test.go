package images

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

type failingFileStore struct{}

func (failingFileStore) UploadFile(context.Context, model.File) error            { return nil }
func (failingFileStore) UploadFileIfNotExists(context.Context, model.File) error { return nil }
func (failingFileStore) DownloadFile(context.Context, string) (*model.File, error) {
	return nil, fmt.Errorf("%w: Service is unable to handle request.", store.ErrUnavailable)
}

func TestDownloadImageWhileStorageIsDown(t *testing.T) {
	h := New(ImagesHandlerConfig{AppPublicURL: "https://message.style"}, nil, failingFileStore{}, nil, nil)

	var handlerErr error
	app := fiber.New()
	app.Get("/cdn/images/:imageKey", func(c *fiber.Ctx) error {
		handlerErr = h.HandleDownloadImage(c)
		return nil
	})

	res, err := app.Test(httptest.NewRequest("GET", "/cdn/images/abc.png", nil))
	if err != nil {
		t.Fatal(err)
	}

	var wireErr *wire.Error
	if !errors.As(handlerErr, &wireErr) || wireErr.Status != fiber.StatusServiceUnavailable {
		t.Fatalf("error = %v, want a 503", handlerErr)
	}
	if got := res.Header.Get("Retry-After"); got != downloadRetryAfter {
		t.Errorf("Retry-After = %q, want %q", got, downloadRetryAfter)
	}
	if got := res.Header.Get("Cache-Control"); got != "" {
		t.Errorf("Cache-Control = %q, want none so the error isn't cached", got)
	}
}

func TestFailureLogCountsEveryFailure(t *testing.T) {
	var mu sync.Mutex
	var logged []int
	l := &failureLog{interval: 20 * time.Millisecond, log: func(failures int, _ error) {
		mu.Lock()
		defer mu.Unlock()
		logged = append(logged, failures)
	}}

	for range 5 {
		l.record(errors.New("down"))
	}
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	total := 0
	for _, n := range logged {
		total += n
	}
	if len(logged) != 2 || logged[0] != 1 || total != 5 {
		t.Errorf("logged %v, want the first failure right away and the other 4 in one line", logged)
	}
}

func TestImageExtensions(t *testing.T) {
	tests := []struct {
		name string
		body string
		ext  string
	}{
		{"png", "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR", ".png"},
		{"jpeg", "\xff\xd8\xff\xe0\x00\x10JFIF", ".jpg"},
		{"gif", "GIF89a\x01\x00\x01\x00", ".gif"},
		{"webp", "RIFF\x24\x00\x00\x00WEBPVP8 ", ".webp"},
		{"avif", "\x00\x00\x00\x1cftypavif\x00\x00\x00\x00avifmif1miaf", ".avif"},
		{"animated avif", "\x00\x00\x00\x1cftypavis\x00\x00\x00\x00avismsf1miaf", ".avif"},
		{"heic", "\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic", ""},
		{"svg", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`, ""},
		{"html", "<!DOCTYPE html><html><script>alert(1)</script></html>", ""},
		{"bmp", "BM\x00\x00\x00\x00\x00\x00\x00\x00", ""},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if ext := imageExtensions[sniffImageType([]byte(tt.body))]; ext != tt.ext {
				t.Fatalf("got %q, want %q", ext, tt.ext)
			}
		})
	}
}
