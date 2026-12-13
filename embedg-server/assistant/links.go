package assistant

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/merlinfuchs/embed-generator/embedg-server/actions/forward"
)

const (
	linkUserAgent = "EmbedGenerator-Assistant (https://message.style)"
	// maxPageBytes is how much of a page is downloaded. Docs pages are rarely bigger, and the
	// text that's left of them is cut further.
	maxPageBytes = 2 << 20
	// maxRedirects is how many redirects are followed for a link.
	maxRedirects = 3
	// readLinksTimeout bounds reading all links of a prompt, so the model has time to answer.
	readLinksTimeout = 20 * time.Second
)

// LinkReader reads the web pages that users link in their prompts.
type LinkReader struct {
	// client only connects to public addresses and doesn't follow redirects, which are checked
	// and followed here.
	client      *http.Client
	validateURL func(string) error
}

func NewLinkReader(client *http.Client) *LinkReader {
	return &LinkReader{client: client, validateURL: forward.ValidateURL}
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

func (r *LinkReader) readLink(ctx context.Context, link string) Page {
	page := Page{URL: link}

	resp, err := r.get(ctx, link)
	if err != nil {
		page.Error = err.Error()
		return page
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes))
	if err != nil {
		slog.Info("Failed to read linked page", slog.String("url", link), slog.Any("error", err))
		page.Error = "The page couldn't be downloaded."
		return page
	}

	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	switch {
	case mediaType == "text/html" || mediaType == "application/xhtml+xml":
		page.Title, page.Text = extractHTML(body)
	case strings.HasPrefix(mediaType, "text/"):
		page.Text = extractPlain(body)
	default:
		page.Error = "The link isn't a web page or text file."
		return page
	}

	page.Text = strings.ToValidUTF8(page.Text, "")
	page.Title = strings.ToValidUTF8(page.Title, "")
	if page.Title == "" {
		page.Title = firstHeading(page.Text)
	}
	page.Title = truncateText(page.Title, 200)
	if page.Text == "" {
		// Pages built in the browser have no text until their scripts run.
		page.Error = "The page has no text that can be read without running it in a browser."
		return page
	}
	page.Text = truncateText(page.Text, maxPageText)
	return page
}

// get requests link and follows its redirects, checking every URL first.
func (r *LinkReader) get(ctx context.Context, link string) (*http.Response, error) {
	for range maxRedirects + 1 {
		if err := r.validateURL(link); err != nil {
			return nil, fmt.Errorf("The link can't be read: %s.", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
		if err != nil {
			return nil, errors.New("The link isn't valid.")
		}
		req.Header.Set("User-Agent", linkUserAgent)
		req.Header.Set("Accept", "text/html,text/plain,text/markdown;q=0.9,*/*;q=0.1")

		resp, err := r.client.Do(req)
		if err != nil {
			slog.Info("Failed to get linked page", slog.String("url", link), slog.Any("error", err))
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, errors.New("The page took too long to load.")
			}
			return nil, errors.New("The page couldn't be reached.")
		}

		switch {
		case resp.StatusCode >= 300 && resp.StatusCode < 400:
			resp.Body.Close()
			next, err := url.Parse(resp.Header.Get("Location"))
			if err != nil || resp.Header.Get("Location") == "" {
				return nil, errors.New("The page redirects somewhere that isn't valid.")
			}
			link = req.URL.ResolveReference(next).String()
			continue
		case resp.StatusCode >= 400:
			resp.Body.Close()
			return nil, fmt.Errorf("The page answered with error %d.", resp.StatusCode)
		}
		return resp, nil
	}
	return nil, errors.New("The page redirects too often.")
}
