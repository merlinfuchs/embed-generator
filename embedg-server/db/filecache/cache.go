// Package filecache keeps a copy of the files of another file store on disk, so they can be
// served while that store is down or slow. File names are a hash of the content, see
// store.FileStore, so a copy never goes stale and is only deleted to make room.
package filecache

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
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
	// The download a request starts is shared with every request for the same file, so one
	// client going away doesn't cancel it for the others.
	downloadTimeout = 30 * time.Second
)

// Only plain file names are cached, so a name from a URL can't point outside the directory.
var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,254}$`)

// Cache wraps a file store. Uploads that only add a file and downloads go through the cache,
// UploadFile replaces a file and passes straight through.
type Cache struct {
	store.FileStore
	dir     string
	maxSize int64

	size     atomic.Int64
	evicting atomic.Bool
	group    singleflight.Group
}

// New caches the files of fileStore in dir, using up to maxSize bytes.
func New(fileStore store.FileStore, dir string, maxSize int64) (*Cache, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}

	// Left behind by writes that didn't finish.
	temps, err := filepath.Glob(filepath.Join(dir, tempPrefix+"*"))
	if err != nil {
		return nil, err
	}
	for _, temp := range temps {
		os.Remove(temp)
	}

	c := &Cache{FileStore: fileStore, dir: dir, maxSize: maxSize}
	// Counts what's on disk and trims it if the limit was lowered. Nothing writes yet, so the
	// count can replace the counter.
	total, _ := c.evict()
	c.size.Store(total)
	return c, nil
}

func (c *Cache) UploadFileIfNotExists(ctx context.Context, file model.File) error {
	if err := c.FileStore.UploadFileIfNotExists(ctx, file); err != nil {
		return err
	}
	c.put(file)
	return nil
}

// DownloadFile serves the file from disk if it's there, and otherwise downloads it once for all
// requests that want it at the same time and keeps a copy.
func (c *Cache) DownloadFile(ctx context.Context, fileName string) (*model.File, error) {
	if !validName.MatchString(fileName) {
		return c.FileStore.DownloadFile(ctx, fileName)
	}

	if file := c.get(fileName); file != nil {
		return file, nil
	}

	res, err, _ := c.group.Do(fileName, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), downloadTimeout)
		defer cancel()

		file, err := c.FileStore.DownloadFile(ctx, fileName)
		if err == nil && file != nil {
			c.put(*file)
		}
		return file, err
	})
	if err != nil {
		return nil, err
	}
	return res.(*model.File), nil
}

// A cached file starts with a line of the content's length and type, like "1234 image/png",
// followed by the content. The length catches files that a crash cut short.
func (c *Cache) get(fileName string) *model.File {
	path := filepath.Join(c.dir, fileName)
	f, err := os.Open(path)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Warn("Failed to read cached file", slog.String("file", fileName), slog.Any("error", err))
		}
		return nil
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil
	}
	data := make([]byte, info.Size())
	if _, err := io.ReadFull(f, data); err != nil {
		slog.Warn("Failed to read cached file", slog.String("file", fileName), slog.Any("error", err))
		return nil
	}

	header, body, _ := bytes.Cut(data, []byte("\n"))
	length, contentType, _ := strings.Cut(string(header), " ")
	if n, err := strconv.Atoi(length); err != nil || n != len(body) {
		// Downloaded again on this miss and written back, which put skips while this is there.
		os.Remove(path)
		return nil
	}

	if time.Since(info.ModTime()) > touchInterval {
		now := time.Now()
		os.Chtimes(path, now, now)
	}

	return &model.File{FileName: fileName, ContentType: contentType, Body: body}
}

func (c *Cache) put(file model.File) {
	if !validName.MatchString(file.FileName) || strings.ContainsAny(file.ContentType, "\r\n") {
		return
	}
	header := fmt.Sprintf("%d %s\n", len(file.Body), file.ContentType)
	size := int64(len(header) + len(file.Body))
	if size > c.maxSize/10 {
		return
	}

	path := filepath.Join(c.dir, file.FileName)
	if _, err := os.Stat(path); err == nil {
		return
	}
	if err := c.writeFile(path, header, file.Body); err != nil {
		slog.Warn("Failed to cache file", slog.String("file", file.FileName), slog.Any("error", err))
		return
	}

	if c.size.Add(size) > c.maxSize && c.evicting.CompareAndSwap(false, true) {
		go func() {
			defer c.evicting.Store(false)
			// Only what it removed, since files can be added while it runs.
			_, removed := c.evict()
			c.size.Add(-removed)
		}()
	}
}

// writeFile writes next to the final name, syncs and renames into place, so neither a reader nor
// a crash leaves half a file under the name.
func (c *Cache) writeFile(path, header string, body []byte) error {
	tmp, err := os.CreateTemp(c.dir, tempPrefix+"*")
	if err != nil {
		return err
	}
	// Does nothing once the rename moved the file.
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(header); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// evict counts the cached files and, if they're over the limit, deletes the least recently used
// down to 90% of it so it doesn't run again on the next file. It returns the bytes left and the
// bytes it removed.
func (c *Cache) evict() (total, removed int64) {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		slog.Warn("Failed to list cached files", slog.Any("error", err))
		return c.size.Load(), 0
	}

	type cached struct {
		name    string
		size    int64
		modTime time.Time
	}
	files := make([]cached, 0, len(entries))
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

	if total > c.maxSize {
		sort.Slice(files, func(i, j int) bool { return files[i].modTime.Before(files[j].modTime) })
		target := c.maxSize * 9 / 10
		for _, f := range files {
			if total <= target {
				break
			}
			if err := os.Remove(filepath.Join(c.dir, f.name)); err == nil || os.IsNotExist(err) {
				total -= f.size
				removed += f.size
			}
		}
	}
	return total, removed
}
