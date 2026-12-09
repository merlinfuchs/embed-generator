package variables

import "strings"

// Segment is a part of a text: either literal text or the expression of a placeholder.
type Segment struct {
	// Text is the literal text, with escapes removed, or the expression between the braces.
	Text string
	// Placeholder is set if Text is an expression.
	Placeholder bool
	// Start and End are the byte offsets of the segment in the scanned text, including the
	// braces of a placeholder and the backslashes of escapes.
	Start, End int
}

// Source returns the placeholder as it was written, which is what is sent if it doesn't resolve.
func (s Segment) Source() string {
	if !s.Placeholder {
		return s.Text
	}
	return "{" + s.Text + "}"
}

// Scan splits text into literal text and placeholders. A placeholder starts at a { directly
// followed by a letter or _ and ends at the matching } on the same line. Braces inside quoted
// strings don't count, so {"}" + user.name} is one placeholder. \{ is a literal {. Everything
// else is text, which keeps text like {"a": 1}, { x }, {} and the {{ }} of Go templates as is.
func Scan(text string) []Segment {
	var segments []Segment
	var literal strings.Builder
	literalStart := 0

	flush := func(end int) {
		if literal.Len() > 0 {
			segments = append(segments, Segment{Text: literal.String(), Start: literalStart, End: end})
			literal.Reset()
		}
	}

	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) && text[i+1] == '{' {
			literal.WriteByte('{')
			i += 2
			continue
		}

		if text[i] == '{' && i+1 < len(text) && isPlaceholderStart(text[i+1]) {
			if end, ok := closingBrace(text, i); ok {
				flush(i)
				segments = append(segments, Segment{
					Text:        text[i+1 : end],
					Placeholder: true,
					Start:       i,
					End:         end + 1,
				})
				i = end + 1
				literalStart = i
				continue
			}
		}

		literal.WriteByte(text[i])
		i++
	}
	flush(len(text))

	return segments
}

// Escape puts a backslash in front of every brace Scan would read differently from plain text: a
// { followed by a letter would start a placeholder, and \{ would lose its backslash. The result
// is sent exactly as text is.
func Escape(text string) string {
	if !strings.Contains(text, "{") {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] == '{' && ((i+1 < len(text) && isPlaceholderStart(text[i+1])) || (i > 0 && text[i-1] == '\\')) {
			b.WriteByte('\\')
		}
		b.WriteByte(text[i])
	}
	return b.String()
}

func isPlaceholderStart(c byte) bool {
	return c == '_' || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// closingBrace returns the index of the } that closes the { at start, if it is on the same line.
func closingBrace(text string, start int) (int, bool) {
	depth := 0
	for i := start; i < len(text); i++ {
		switch c := text[i]; c {
		case '\n':
			return 0, false
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i, true
			}
		case '"', '\'', '`':
			end, ok := closingQuote(text, i)
			if !ok {
				return 0, false
			}
			i = end
		}
	}
	return 0, false
}

// closingQuote returns the index of the quote that ends the string starting at start. Backslashes
// escape the next character, except in backtick strings, which expr reads raw.
func closingQuote(text string, start int) (int, bool) {
	quote := text[start]
	for i := start + 1; i < len(text); i++ {
		switch text[i] {
		case '\n':
			return 0, false
		case '\\':
			if quote != '`' {
				i++
			}
		case quote:
			return i, true
		}
	}
	return 0, false
}
