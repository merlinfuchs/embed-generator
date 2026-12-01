package filecache

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/model"
)

type fakeStore struct {
	mu        sync.Mutex
	files     map[string]model.File
	err       error
	downloads atomic.Int32
	// block makes downloads wait until it's closed.
	block chan struct{}
}

func newFakeStore() *fakeStore {
	return &fakeStore{files: map[string]model.File{}}
}

func (f *fakeStore) UploadFile(_ context.Context, file model.File) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.files[file.FileName] = file
	return nil
}

func (f *fakeStore) UploadFileIfNotExists(ctx context.Context, file model.File) error {
	return f.UploadFile(ctx, file)
}

func (f *fakeStore) DownloadFile(_ context.Context, name string) (*model.File, error) {
	f.downloads.Add(1)
	if f.block != nil {
		<-f.block
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	file, ok := f.files[name]
	if !ok {
		return nil, nil
	}
	return &file, nil
}

func newTestCache(t *testing.T, s *fakeStore, maxSize int64) (*Cache, string) {
	t.Helper()
	dir := t.TempDir()
	c, err := New(s, dir, maxSize)
	if err != nil {
		t.Fatal(err)
	}
	return c, dir
}

func TestDownloadServesCopyWhileStoreIsDown(t *testing.T) {
	s := newFakeStore()
	s.files["a.png"] = model.File{FileName: "a.png", ContentType: "image/png", Body: []byte("png")}
	c, _ := newTestCache(t, s, 1<<20)

	if _, err := c.DownloadFile(context.Background(), "a.png"); err != nil {
		t.Fatal(err)
	}

	s.err = errors.New("Service is unable to handle request.")
	file, err := c.DownloadFile(context.Background(), "a.png")
	if err != nil {
		t.Fatalf("DownloadFile() error = %v, want the cached copy", err)
	}
	if file.ContentType != "image/png" || string(file.Body) != "png" {
		t.Errorf("DownloadFile() = %q %q, want image/png png", file.ContentType, file.Body)
	}
	if got := s.downloads.Load(); got != 1 {
		t.Errorf("store downloads = %d, want 1", got)
	}
}

func TestDownloadMissAndError(t *testing.T) {
	s := newFakeStore()
	c, dir := newTestCache(t, s, 1<<20)

	file, err := c.DownloadFile(context.Background(), "missing.png")
	if err != nil || file != nil {
		t.Errorf("DownloadFile(missing) = %v, %v, want nil, nil", file, err)
	}

	s.err = errors.New("down")
	if _, err := c.DownloadFile(context.Background(), "other.png"); err == nil {
		t.Error("DownloadFile() while the store is down and nothing is cached = nil error")
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("cache has %d files after misses, want 0", len(entries))
	}
}

func TestUploadIsCached(t *testing.T) {
	s := newFakeStore()
	c, _ := newTestCache(t, s, 1<<20)

	err := c.UploadFileIfNotExists(context.Background(), model.File{FileName: "b.webp", ContentType: "image/webp", Body: []byte("webp")})
	if err != nil {
		t.Fatal(err)
	}

	s.err = errors.New("down")
	file, err := c.DownloadFile(context.Background(), "b.webp")
	if err != nil || string(file.Body) != "webp" {
		t.Errorf("DownloadFile() = %v, %v, want the uploaded file", file, err)
	}
}

func TestFailedUploadIsNotCached(t *testing.T) {
	s := newFakeStore()
	s.err = errors.New("down")
	c, dir := newTestCache(t, s, 1<<20)

	if err := c.UploadFile(context.Background(), model.File{FileName: "c.png", Body: []byte("x")}); err == nil {
		t.Error("UploadFile() = nil error while the store is down")
	}
	if _, err := os.Stat(filepath.Join(dir, "c.png")); !os.IsNotExist(err) {
		t.Error("a failed upload was cached")
	}
}

func TestUnsafeNamesBypassCache(t *testing.T) {
	s := newFakeStore()
	s.files["../x"] = model.File{FileName: "../x", Body: []byte("x")}
	s.files[".hidden"] = model.File{FileName: ".hidden", Body: []byte("x")}
	c, dir := newTestCache(t, s, 1<<20)

	for _, name := range []string{"../x", ".hidden", "a/b", ""} {
		c.DownloadFile(context.Background(), name)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("cache has %d files, want unsafe names left out", len(entries))
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "x")); !os.IsNotExist(err) {
		t.Error("a file was written outside the cache directory")
	}
}

func TestConcurrentDownloadsShareOne(t *testing.T) {
	s := newFakeStore()
	s.files["d.png"] = model.File{FileName: "d.png", ContentType: "image/png", Body: []byte("png")}
	s.block = make(chan struct{})
	c, _ := newTestCache(t, s, 1<<20)

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.DownloadFile(context.Background(), "d.png")
		}()
	}
	// Give the requests time to queue up behind the first download.
	time.Sleep(50 * time.Millisecond)
	close(s.block)
	wg.Wait()

	if got := s.downloads.Load(); got != 1 {
		t.Errorf("store downloads = %d, want 1", got)
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	s := newFakeStore()
	// Each file is the 5 byte header "95 x\n" and 95 bytes of content.
	c, dir := newTestCache(t, s, 1000)
	body := make([]byte, 95)

	old := time.Now().Add(-48 * time.Hour)
	for i, name := range []string{"f0", "f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8"} {
		c.put(model.File{FileName: name, ContentType: "x", Body: body})
		at := old.Add(time.Duration(i) * time.Hour)
		os.Chtimes(filepath.Join(dir, name), at, at)
	}

	c.put(model.File{FileName: "f9", ContentType: "x", Body: body})
	c.put(model.File{FileName: "f10", ContentType: "x", Body: body})
	waitForEviction(t, c)

	if _, err := os.Stat(filepath.Join(dir, "f0")); !os.IsNotExist(err) {
		t.Error("the oldest file was kept")
	}
	if _, err := os.Stat(filepath.Join(dir, "f10")); err != nil {
		t.Error("the newest file was evicted")
	}
	if got := c.size.Load(); got > 900 {
		t.Errorf("size after eviction = %d, want at most 900", got)
	}
}

func TestNewCountsExistingFilesAndRemovesTemp(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "e.png"), []byte("3 image/png\npng"), 0o640)
	os.WriteFile(filepath.Join(dir, tempPrefix+"123"), []byte("half"), 0o640)

	c, err := New(newFakeStore(), dir, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if file := c.get("e.png"); file == nil || file.ContentType != "image/png" || string(file.Body) != "png" {
		t.Errorf("get(e.png) = %+v, want the existing file", file)
	}
	if got := c.size.Load(); got != int64(len("3 image/png\npng")) {
		t.Errorf("size = %d, want the existing file", got)
	}
	if _, err := os.Stat(filepath.Join(dir, tempPrefix+"123")); !os.IsNotExist(err) {
		t.Error("the leftover temp file was kept")
	}
}

func waitForEviction(t *testing.T, c *Cache) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for c.evicting.Load() || c.size.Load() > c.maxSize {
		if time.Now().After(deadline) {
			t.Fatal("eviction didn't finish")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestBrokenFileIsReplaced(t *testing.T) {
	s := newFakeStore()
	s.files["g.png"] = model.File{FileName: "g.png", ContentType: "image/png", Body: []byte("full image")}
	c, dir := newTestCache(t, s, 1<<20)

	// What a crash in the middle of a write can leave behind.
	path := filepath.Join(dir, "g.png")
	os.WriteFile(path, []byte("10 image/png\nfull"), 0o640)

	file, err := c.DownloadFile(context.Background(), "g.png")
	if err != nil || string(file.Body) != "full image" {
		t.Fatalf("DownloadFile() = %v, %v, want the image from the store", file, err)
	}
	if data, _ := os.ReadFile(path); string(data) != "10 image/png\nfull image" {
		t.Errorf("cached file = %q, want it written again", data)
	}
}
