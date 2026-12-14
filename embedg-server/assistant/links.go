package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	jinaReaderURL = "https://r.jina.ai/"
	// readLinksTimeout bounds reading all links of a prompt, so the model has time to answer.
	readLinksTimeout = 20 * time.Second
	// pageLoadSeconds is how long Jina waits for a page to load, which leaves it time to answer
	// within readLinksTimeout.
	pageLoadSeconds = 15
	// maxReaderResponseBytes is how much of Jina's answer is read. Pages are cut to maxPageText
	// after, this only stops huge pages from filling memory.
	maxReaderResponseBytes = 4 << 20
)

// LinkReader reads the web pages that users link in their prompts with Jina Reader. Jina loads
// them in a browser on its own servers, so pages built by scripts can be read too, and returns
// their text as Markdown. Links never reach this server's network.
type LinkReader struct {
	client  *http.Client
	baseURL string
	// apiKey is optional. Without one, Jina allows 20 requests a minute per IP and refuses some
	// domains it has seen abused.
	apiKey string
}

func NewLinkReader(apiKey string) *LinkReader {
	return &LinkReader{client: &http.Client{}, baseURL: jinaReaderURL, apiKey: apiKey}
}

// ReadLinks reads the links in text at the same time. Pages that can't be read have an Error
// rather than failing the prompt, so the model can tell the user.
func (r *LinkReader) ReadLinks(ctx context.Context, text string) []Page {
	links := FindLinks(text)
	if len(links) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, readLinksTimeout)
	defer cancel()

	pages := make([]Page, len(links))
	var wg sync.WaitGroup
	for i, link := range links {
		wg.Go(func() {
			pages[i] = r.readLink(ctx, link)
		})
	}
	wg.Wait()
	return pages
}

// readerResponse is Jina's answer. Data is null when it couldn't read the page.
type readerResponse struct {
	Data *struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		// HTTPStatus is what the page answered with. Jina still returns its text on errors.
		HTTPStatus int `json:"httpStatus"`
	} `json:"data"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (r *LinkReader) readLink(ctx context.Context, link string) Page {
	page := Page{URL: link}

	res, status, err := r.request(ctx, link)
	if err != nil {
		slog.Info("Failed to read linked page", slog.String("url", link), slog.Any("error", err))
		if errors.Is(err, context.DeadlineExceeded) {
			page.Error = "The page took too long to load."
		} else {
			page.Error = "The page couldn't be read right now."
		}
		return page
	}

	switch {
	case status == http.StatusTooManyRequests:
		page.Error = "Too many links were read in the last minute. Try again in a minute."
		return page
	case status != http.StatusOK || res.Data == nil:
		slog.Info("Jina couldn't read linked page",
			slog.String("url", link),
			slog.Int("status", status),
			slog.String("name", res.Name),
			slog.String("message", res.Message),
		)
		page.Error = "The page couldn't be read."
		return page
	case res.Data.HTTPStatus >= 400:
		page.Error = fmt.Sprintf("The page answered with error %d.", res.Data.HTTPStatus)
		return page
	}

	page.Text = strings.TrimSpace(strings.ToValidUTF8(res.Data.Content, ""))
	page.Title = strings.TrimSpace(strings.ToValidUTF8(res.Data.Title, ""))
	if page.Title == "" {
		page.Title = firstHeading(page.Text)
	}
	page.Title = truncateText(page.Title, 200)
	if page.Text == "" {
		page.Error = "The page has no text that can be read."
		return page
	}
	page.Text = truncateText(page.Text, maxPageText)
	return page
}

// request asks Jina to read link, and returns its answer and HTTP status.
func (r *LinkReader) request(ctx context.Context, link string) (*readerResponse, int, error) {
	body, err := json.Marshal(map[string]string{"url": link})
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Timeout", strconv.Itoa(pageLoadSeconds))
	req.Header.Set("X-Retain-Images", "none")
	req.Header.Set("X-Remove-Selector", "nav, aside, footer")
	if r.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+r.apiKey)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	var res readerResponse
	if resp.StatusCode == http.StatusTooManyRequests {
		return &res, resp.StatusCode, nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReaderResponseBytes)).Decode(&res); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to decode Jina response: %w", err)
	}
	return &res, resp.StatusCode, nil
}
