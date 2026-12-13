package assistant

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Page is a web page the user linked in their prompt, as the model reads it.
type Page struct {
	URL   string
	Title string
	// Text is the readable text of the page, with headings, lists and code kept as Markdown.
	Text string
	// Error says why the page couldn't be read, or is empty if it could.
	Error string
}

const (
	// maxLinks is how many links of a prompt are read.
	maxLinks = 3
	// maxPageText is how much of a page's text the model gets, so a long page doesn't use up
	// the input of the others.
	maxPageText = 15_000
)

var linkPattern = regexp.MustCompile(`https?://[^\s<>"'` + "`" + `]+`)

// FindLinks returns the first links in text, without duplicates. Links that start with http:// are
// read over HTTPS, as only HTTPS can be read.
func FindLinks(text string) []string {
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
		if rest, ok := strings.CutPrefix(link, "http://"); ok {
			link = "https://" + rest
		}
		if len(link) <= len("https://") || slices.Contains(links, link) {
			continue
		}
		links = append(links, link)
		if len(links) == maxLinks {
			break
		}
	}
	return links
}

// skippedElements hold no text worth reading, or only the page's navigation around it.
var skippedElements = map[atom.Atom]bool{
	atom.Script:   true,
	atom.Style:    true,
	atom.Noscript: true,
	atom.Template: true,
	atom.Svg:      true,
	atom.Iframe:   true,
	atom.Form:     true,
	atom.Button:   true,
	atom.Nav:      true,
	atom.Aside:    true,
	atom.Footer:   true,
	atom.Header:   true,
	atom.Dialog:   true,
}

// blockElements start on a new line.
var blockElements = map[atom.Atom]bool{
	atom.P: true, atom.Div: true, atom.Section: true, atom.Article: true, atom.Main: true,
	atom.Ul: true, atom.Ol: true, atom.Dl: true, atom.Dt: true, atom.Dd: true,
	atom.Table: true, atom.Tr: true, atom.Blockquote: true, atom.Details: true, atom.Summary: true,
	atom.Figure: true, atom.Figcaption: true, atom.Hr: true,
}

// extractHTML reads the title and the readable text of an HTML page.
func extractHTML(body []byte) (title string, text string) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return "", ""
	}

	var titleNode, mainNode, articleNode, bodyNode *html.Node
	var ogTitle string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.DataAtom {
		case atom.Title:
			if titleNode == nil {
				titleNode = n
			}
		case atom.Meta:
			if ogTitle == "" && attr(n, "property") == "og:title" {
				ogTitle = attr(n, "content")
			}
		case atom.Main:
			if mainNode == nil {
				mainNode = n
			}
		case atom.Article:
			if articleNode == nil {
				articleNode = n
			}
		case atom.Body:
			bodyNode = n
		}
	}

	if titleNode != nil {
		title = strings.TrimSpace(collapseSpaces(nodeText(titleNode)))
	}
	if title == "" {
		title = strings.TrimSpace(collapseSpaces(ogTitle))
	}

	// Docs keep their content in main or article, next to menus that aren't always marked as
	// such.
	root := bodyNode
	if articleNode != nil {
		root = articleNode
	}
	if mainNode != nil {
		root = mainNode
	}
	if root == nil {
		return title, ""
	}

	w := &textWriter{}
	w.walk(root)
	return title, w.String()
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool {
		return strings.EqualFold(a.Key, key)
	})
}

func nodeText(n *html.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == html.TextNode {
			b.WriteString(d.Data)
		}
	}
	return b.String()
}

// textWriter writes the text of HTML as Markdown, with headings, list items and code blocks on
// their own lines.
type textWriter struct {
	b strings.Builder
	// pending is the line break to write before the next text.
	pending string
	// listDepth is how deep the current list item is nested.
	listDepth int
}

func (w *textWriter) String() string {
	return strings.TrimSpace(w.b.String())
}

func (w *textWriter) breakLine(lines int) {
	if w.b.Len() == 0 {
		return
	}
	if br := strings.Repeat("\n", lines); len(br) > len(w.pending) {
		w.pending = br
	}
}

func (w *textWriter) write(s string) {
	if s == "" {
		return
	}
	if w.pending != "" {
		w.b.WriteString(w.pending)
		w.pending = ""
	}
	w.b.WriteString(s)
}

func (w *textWriter) writeInline(s string) {
	s = collapseSpaces(s)
	if s == "" || s == " " {
		// Keeps words of neighboring elements apart.
		if s == " " && w.pending == "" && w.b.Len() > 0 && !strings.HasSuffix(w.b.String(), " ") {
			w.b.WriteString(" ")
		}
		return
	}
	// A line doesn't start with a space.
	if w.pending != "" || w.b.Len() == 0 || strings.HasSuffix(w.b.String(), "\n") {
		s = strings.TrimLeft(s, " ")
	}
	w.write(s)
}

func (w *textWriter) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		w.writeInline(n.Data)
		return
	case html.ElementNode:
	default:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.walk(c)
		}
		return
	}

	if skippedElements[n.DataAtom] || hasAttr(n, "hidden") || attr(n, "aria-hidden") == "true" {
		return
	}

	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		w.breakLine(2)
		level := int(n.Data[1] - '0')
		if heading := collapseSpaces(strings.TrimSpace(nodeText(n))); heading != "" {
			w.write(strings.Repeat("#", level) + " " + heading)
		}
		w.breakLine(2)
		return
	case atom.Pre:
		w.breakLine(2)
		if code := strings.Trim(nodeText(n), "\n"); strings.TrimSpace(code) != "" {
			w.write("```\n" + code + "\n```")
		}
		w.breakLine(2)
		return
	case atom.Br:
		w.breakLine(1)
		return
	case atom.Img:
		if alt := collapseSpaces(attr(n, "alt")); strings.TrimSpace(alt) != "" {
			w.writeInline(" " + alt + " ")
		}
		return
	case atom.Li:
		w.breakLine(1)
		w.write(strings.Repeat("  ", max(w.listDepth-1, 0)) + "- ")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.walk(c)
		}
		w.breakLine(1)
		return
	case atom.Ul, atom.Ol:
		w.breakLine(2)
		w.listDepth++
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.walk(c)
		}
		w.listDepth--
		w.breakLine(2)
		return
	case atom.Td, atom.Th:
		w.writeInline(" ")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.walk(c)
		}
		w.writeInline(" | ")
		return
	case atom.Code:
		if code := collapseSpaces(nodeText(n)); strings.TrimSpace(code) != "" {
			w.writeInline("`" + strings.TrimSpace(code) + "`")
		}
		return
	}

	block := blockElements[n.DataAtom]
	if block {
		w.breakLine(2)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		w.walk(c)
	}
	if block {
		w.breakLine(2)
	}
}

var spaces = regexp.MustCompile(`\s+`)

func collapseSpaces(s string) string {
	return spaces.ReplaceAllString(s, " ")
}

// extractPlain reads text and Markdown files as they are.
func extractPlain(body []byte) string {
	return strings.TrimSpace(strings.ReplaceAll(string(body), "\r\n", "\n"))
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
