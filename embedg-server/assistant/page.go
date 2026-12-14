package assistant

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Page is a web page the user linked in their prompt, as the model reads it.
type Page struct {
	URL   string
	Title string
	// Text is the readable text of the page as Markdown.
	Text string
	// Error says why the page couldn't be read, or is empty if it could.
	Error string
}

const (
	// maxLinks is how many pages are read for a prompt.
	maxLinks = 3
	// maxPageText is how much of a page's text the model gets, so a long page doesn't use up
	// the input of the others.
	maxPageText = 15_000
)

var linkPattern = regexp.MustCompile(`https?://[^\s<>"'` + "`" + `]+`)

// findLinks returns the links in text, without duplicates.
func findLinks(text string) []string {
	var links []string
	for _, link := range linkPattern.FindAllString(text, -1) {
		// Punctuation after a link usually ends the sentence, unless the link opened the bracket.
		for len(link) > 0 {
			last := link[len(link)-1]
			if strings.IndexByte(".,;:!?'\"*_~", last) >= 0 ||
				(last == ')' && strings.Count(link, "(") < strings.Count(link, ")")) ||
				(last == ']' && strings.Count(link, "[") < strings.Count(link, "]")) ||
				(last == '>') {
				link = link[:len(link)-1]
				continue
			}
			break
		}
		if strings.HasSuffix(link, "://") || slices.Contains(links, link) {
			continue
		}
		links = append(links, link)
	}
	return links
}

// firstHeading is the text of the first Markdown heading, which is the title of most text and
// Markdown files, or empty without one.
func firstHeading(text string) string {
	for line := range strings.Lines(text) {
		if heading, ok := strings.CutPrefix(line, "# "); ok {
			return strings.TrimSpace(heading)
		}
	}
	return ""
}

// truncateText cuts text to at most limit bytes at a line or word break, without splitting a
// character.
func truncateText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := text[:limit]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	if i := strings.LastIndexAny(cut, "\n "); i > limit/2 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut) + "\n\n[The rest of the page was cut off.]"
}

// truncateTitle cuts a title to at most limit bytes, without splitting a character.
func truncateTitle(title string, limit int) string {
	if len(title) <= limit {
		return title
	}
	cut := title[:limit]
	for len(cut) > 0 && !utf8.RuneStart(title[len(cut)]) {
		cut = cut[:len(cut)-1]
	}
	return strings.TrimSpace(cut) + "…"
}
