// Package filecache keeps a copy of the files of another file store on disk, so they can be
// served while that store is down or slow. File names are a hash of the content, so a copy never
// goes stale and is only deleted to make room.
package filecache

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
	"github.com/merlinfuchs/embed-generator/embedg-server/store"
	"golang.org/x/sync/singleflight"
)

const (
	tempPrefix = ".tmp-"
	// A hit only marks a file as used again after this long, so serving a popular image doesn't
	// write to the disk every time.
	touchInterval = time.Hour
	// Eviction deletes down to this share of the limit, so it doesn't run again on the next file.
	evictTarget = 0.9
	// The download a request starts is shared with every request for the same file, so one
	// client going away doesn't cancel it for the others.
	downloadTimeout = 30 * time.Second
)

// Only plain file names are cached, so a name from a URL can't point outside the directory.
var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,254}$`)

type Cache struct {
	store   store.FileStore
	dir     string
	maxSize int64

	size     atomic.Int64
	evicting atomic.Bool
	group    singleflight.Group
	evictMu  sync.Mutex
}

var _ store.FileStore = (*Cache)(nil)

// New caches the files of fileStore in dir, using up to maxSize bytes.
func New(fileStore store.FileStore, dir string, maxSize int64) (*Cache, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}

	c := &Cache{store: fileStore, dir: dir, maxSize: maxSize}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		// Left behind by a write that didn't finish.
		if strings.HasPrefix(entry.Name(), tempPrefix) {
			os.Remove(filepath.Join(dir, entry.Name()))
			continue
		}
		if info, err := entry.Info(); err == nil {
			c.size.Add(info.Size())
		}
	}
	c.evictIfFull()

	return c, nil
}

func (c *Cache) UploadFile(ctx context.Context, file model.File) error {
	if err := c.store.UploadFile(ctx, file); err != nil {
		return err
	}
	c.put(file)
	return nil
}

func (c *Cache) UploadFileIfNotExists(ctx context.Context, file model.File) error {
	if err := c.store.UploadFileIfNotExists(ctx, file); err != nil {
		return err
	}
	c.put(file)
	return nil
}

// DownloadFile serves the file from disk if it's there, and otherwise downloads it once for all
// requests that want it at the same time and keeps a copy.
func (c *Cache) DownloadFile(ctx context.Context, fileName string) (*model.File, error) {
	if !validName.MatchString(fileName) {
		return c.store.DownloadFile(ctx, fileName)
	}

	if file := c.get(fileName); file != nil {
		return file, nil
	}

	res, err, _ := c.group.Do(fileName, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), downloadTimeout)
		defer cancel()

		file, err := c.store.DownloadFile(ctx, fileName)
		if err == nil && file != nil {
			c.put(*file)
		}
		return file, err
	})
	if err != nil {
		return nil, err
	}

	file, _ := res.(*model.File)
	return file, nil
}

// A cached file is its content type on the first line, followed by the content.
func (c *Cache) get(fileName string) *model.File {
	path := filepath.Join(c.dir, fileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Warn("Failed to read cached file", slog.String("file", fileName), slog.Any("error", err))
		}
		return nil
	}

	contentType, body, ok := bytes.Cut(data, []byte("\n"))
	if !ok {
		os.Remove(path)
		return nil
	}

	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) > touchInterval {
		now := time.Now()
		os.Chtimes(path, now, now)
	}

	return &model.File{FileName: fileName, ContentType: string(contentType), Body: body}
}

func (c *Cache) put(file model.File) {
	if !validName.MatchString(file.FileName) || strings.ContainsAny(file.ContentType, "\r\n") {
		return
	}
	size := int64(len(file.ContentType) + 1 + len(file.Body))
	if size > c.maxSize/10 {
		return
	}

	path := filepath.Join(c.dir, file.FileName)
	if _, err := os.Stat(path); err == nil {
		return
	}

	// Written next to the final name and renamed into place, so a reader never sees half a file.
	tmp, err := os.CreateTemp(c.dir, tempPrefix+"*")
	if err != nil {
		slog.Warn("Failed to cache file", slog.String("file", file.FileName), slog.Any("error", err))
		return
	}
	_, err = tmp.WriteString(file.ContentType + "\n")
	if err == nil {
		_, err = tmp.Write(file.Body)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
		slog.Warn("Failed to cache file", slog.String("file", file.FileName), slog.Any("error", err))
		return
	}

	c.size.Add(size)
	c.evictIfFull()
}

// evictIfFull deletes the least recently used files in the background once the cache is over
// its limit.
func (c *Cache) evictIfFull() {
	if c.size.Load() <= c.maxSize || !c.evicting.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer c.evicting.Store(false)
		c.evict()
	}()
}

func (c *Cache) evict() {
	c.evictMu.Lock()
	defer c.evictMu.Unlock()

	entries, err := os.ReadDir(c.dir)
	if err != nil {
		slog.Warn("Failed to list cached files", slog.Any("error", err))
		return
	}

	type cached struct {
		name    string
		size    int64
		modTime time.Time
	}
	files := make([]cached, 0, len(entries))
	var total int64
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), tempPrefix) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, cached{entry.Name(), info.Size(), info.ModTime()})
		total += info.Size()
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modTime.Before(files[j].modTime) })

	target := int64(float64(c.maxSize) * evictTarget)
	for _, f := range files {
		if total <= target {
			break
		}
		if err := os.Remove(filepath.Join(c.dir, f.name)); err == nil || os.IsNotExist(err) {
			total -= f.size
		}
	}
	c.size.Store(total)
}
