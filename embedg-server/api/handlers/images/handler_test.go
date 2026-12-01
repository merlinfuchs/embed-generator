package images

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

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
