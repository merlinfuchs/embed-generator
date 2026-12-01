package images

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/merlinfuchs/embed-generator/embedg-server/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/handlers"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/session"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/wire"
	"github.com/merlinfuchs/embed-generator/embedg-server/common"
	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
)

// The image types uploads accept, with the extension of the stored file.
// SVG is left out because it can carry scripts.
var imageExtensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
	"image/avif": ".avif",
}

// sniffImageType is http.DetectContentType plus AVIF, which it doesn't know.
// "avis" is the brand of animated AVIF.
func sniffImageType(body []byte) string {
	if len(body) >= 12 && string(body[4:8]) == "ftyp" {
		if brand := string(body[8:12]); brand == "avif" || brand == "avis" {
			return "image/avif"
		}
	}
	return http.DetectContentType(body)
}

type ImagesHandlerConfig struct {
	AppPublicURL string
	CDNPublicURL string
}

type ImagesHandler struct {
	config     ImagesHandlerConfig
	imageStore store.ImageStore
	fileStore  store.FileStore
	am         *access.AccessManager
	planStore  store.PlanStore

	downloadFailures failureLog
}

// downloadRetryAfter is how long a client is asked to wait after a download failed, in seconds.
const downloadRetryAfter = "30"

// failureLog logs downloads that failed because the object storage is unavailable at most once
// per interval with how many there were, so an outage doesn't log every request. The first
// failure logs right away, and the ones after it are counted and logged when the interval ends.
type failureLog struct {
	mu       sync.Mutex
	count    int
	lastErr  error
	waiting  bool
	interval time.Duration
	// log is slog by default, tests replace it.
	log func(failures int, err error)
}

func (l *failureLog) record(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.waiting {
		l.count++
		l.lastErr = err
		return
	}
	l.write(1, err)
	l.waiting = true
	time.AfterFunc(l.every(), l.flush)
}

func (l *failureLog) flush() {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.count == 0 {
		l.waiting = false
		return
	}
	l.write(l.count, l.lastErr)
	l.count = 0
	time.AfterFunc(l.every(), l.flush)
}

func (l *failureLog) every() time.Duration {
	if l.interval == 0 {
		return time.Minute
	}
	return l.interval
}

func (l *failureLog) write(failures int, err error) {
	if l.log != nil {
		l.log(failures, err)
		return
	}
	slog.Warn("Failed to download images from the object storage", slog.Int("failures", failures), slog.Any("error", err))
}

func New(config ImagesHandlerConfig, imageStore store.ImageStore, fileStore store.FileStore, am *access.AccessManager, planStore store.PlanStore) *ImagesHandler {
	return &ImagesHandler{
		config:     config,
		imageStore: imageStore,
		fileStore:  fileStore,
		am:         am,
		planStore:  planStore,
	}
}

func (h *ImagesHandler) HandleUploadImage(c *fiber.Ctx) error {
	session := c.Locals("session").(*session.Session)

	rawGuildID := c.Query("guild_id")
	var guildID common.ID

	if rawGuildID != "" {
		var err error
		guildID, err = common.ParseID(c.Query("guild_id"))
		if err != nil {
			return handlers.BadRequest("invalid_guild_id", "Invalid guild ID")
		}

		if err := h.am.CheckGuildAccessForRequest(c, guildID, model.CapabilitySendMessages); err != nil {
			return err
		}
	}

	file, err := c.FormFile("file")
	if err != nil {
		return fmt.Errorf("could not get file from form: %w", err)
	}

	// If guildID is empty, this will be the default max upload size
	features, err := h.planStore.GetPlanFeaturesForGuild(c.UserContext(), guildID)
	if err != nil {
		return fmt.Errorf("could not get plan features: %w", err)
	}

	if file.Size > int64(features.MaxImageUploadSize) {
		if !features.IsPremium {
			return handlers.Forbidden("file_too_large", "File too large, consider upgrading to Premium.")
		}
		return handlers.BadRequest("file_too_large", "File too large")
	}

	buffer, err := file.Open()
	if err != nil {
		return fmt.Errorf("could not open file: %w", err)
	}
	defer buffer.Close()

	body, err := io.ReadAll(buffer)
	if err != nil {
		return fmt.Errorf("could not read file: %w", err)
	}

	// The Content-Type the browser sends can be anything, so check the bytes.
	contentType := sniffImageType(body)
	extension, ok := imageExtensions[contentType]
	if !ok {
		return handlers.BadRequest("invalid_file_type", "This file type isn't supported. Upload a PNG, JPEG, GIF, WebP, or AVIF image.")
	}

	fileHash := common.HashBytes(body)
	fileKey := fileHash + extension

	err = h.fileStore.UploadFileIfNotExists(c.UserContext(), model.File{
		FileName:    fileKey,
		ContentType: contentType,
		Body:        body,
	})
	if err != nil {
		slog.Error("Failed to upload image", slog.String("file_key", fileKey), slog.Any("error", err))
		return handlers.ServiceUnavailable("storage_unavailable", "Our image storage isn't responding right now. Try again in a few minutes.")
	}

	image, err := h.imageStore.CreateImage(c.UserContext(), model.Image{
		ID:     common.InternalID(),
		UserID: session.UserID,
		GuildID: common.NullID{
			Valid: guildID != 0,
			ID:    guildID,
		},
		FileName:        file.Filename,
		FileHash:        fileHash,
		FileSize:        len(body),
		FileContentType: contentType,
		S3Key:           fileKey,
	})
	if err != nil {
		return fmt.Errorf("could not insert image: %w", err)
	}

	return c.JSON(wire.UploadImageResponseWire{
		Success: true,
		Data:    h.imageToWire(image),
	})
}

func (h *ImagesHandler) HandleGetImage(c *fiber.Ctx) error {
	image, err := h.imageStore.GetImage(c.UserContext(), c.Params("imageID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handlers.NotFound("unknown_image", "Unknown image")
		}
		return fmt.Errorf("could not get image: %w", err)
	}

	return c.JSON(wire.GetImageResponseWire{
		Success: true,
		Data:    h.imageToWire(image),
	})
}

func (h *ImagesHandler) HandleDownloadImage(c *fiber.Ctx) error {
	referer := c.Get("Referer")
	if referer != "" {
		refererURL, err := url.Parse(referer)
		if err != nil {
			return fmt.Errorf("could not parse referer: %w", err)
		}

		appURL, err := url.Parse(h.config.AppPublicURL)
		if err != nil {
			return fmt.Errorf("could not parse app url: %w", err)
		}

		if refererURL.Host != appURL.Host {
			return handlers.Forbidden("invalid_referer", "Invalid referer")
		}
	}

	file, err := h.fileStore.DownloadFile(c.UserContext(), c.Params("imageKey"))
	if errors.Is(err, store.ErrUnavailable) {
		h.downloadFailures.record(err)
		c.Set("Retry-After", downloadRetryAfter)
		return handlers.ServiceUnavailable("image_unavailable", "The image can't be loaded right now. Try again in a minute.")
	}
	if err != nil {
		return fmt.Errorf("could not download image: %w", err)
	}

	if file == nil {
		return handlers.NotFound("unknown_image", "Unknown image")
	}

	c.Set("Content-Type", file.ContentType)
	c.Set("Content-Disposition", "inline")
	// The key is a hash of the content, so it never changes. Only set here so errors aren't cached.
	c.Set("Cache-Control", "public, max-age=31536000, immutable")

	// Add security headers to prevent XSS and other attacks
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("X-Frame-Options", "DENY")
	c.Set("Content-Security-Policy", "default-src 'none'")

	return c.Send(file.Body)
}

func (h *ImagesHandler) imageToWire(image *model.Image) wire.ImageWire {
	return wire.ImageWire{
		ID:       image.ID,
		UserID:   image.UserID,
		GuildID:  image.GuildID,
		FileName: image.FileName,
		FileSize: image.FileSize,
		CDNURL:   h.config.CDNPublicURL + "/images/" + image.S3Key,
	}
}
