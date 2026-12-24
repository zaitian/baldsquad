// Package searchtext contains helpers shared by the SQLite FTS5 index and the
// search handlers: CJK-friendly text segmentation, FTS5 match query building and
// result highlighting.
package searchtext

import (
	"html"
	"sort"
	"strings"
	"unicode"
)

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}

// Segment inserts spaces around CJK characters so that SQLite's unicode61
// tokenizer indexes every CJK character as its own token while keeping ASCII
// words intact. Queries are segmented the same way so multi-character Chinese
// phrases still match as FTS5 phrase queries.
func Segment(text string) string {
	var b strings.Builder
	b.Grow(len(text) + len(text)/2)
	pendingSpace := false
	writeSpace := func() {
		if b.Len() > 0 {
			pendingSpace = true
		}
	}
	writeRune := func(r rune) {
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteRune(r)
	}
	for _, r := range text {
		switch {
		case unicode.IsSpace(r) || unicode.IsControl(r):
			writeSpace()
		case isCJK(r):
			writeSpace()
			writeRune(r)
			writeSpace()
		default:
			writeRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func quoteToken(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// BuildMatchQuery converts a user query into an FTS5 MATCH expression. Each
// ASCII word becomes a prefix query and each CJK run becomes an exact phrase of
// single-character tokens. Returns an empty string when nothing searchable
// remains.
func BuildMatchQuery(q string) string {
	var parts []string
	for _, field := range strings.Fields(q) {
		var asciiRun []rune
		var cjkRun []rune
		flushASCII := func() {
			if len(asciiRun) == 0 {
				return
			}
			token := strings.ToLower(string(asciiRun))
			asciiRun = asciiRun[:0]
			parts = append(parts, quoteToken(token)+"*")
		}
		flushCJK := func() {
			if len(cjkRun) == 0 {
				return
			}
			seq := make([]string, len(cjkRun))
			for i, r := range cjkRun {
				seq[i] = string(r)
			}
			cjkRun = cjkRun[:0]
			parts = append(parts, quoteToken(strings.Join(seq, " ")))
		}
		for _, r := range field {
			switch {
			case isCJK(r):
				flushASCII()
				cjkRun = append(cjkRun, r)
			case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
				flushCJK()
				asciiRun = append(asciiRun, unicode.ToLower(r))
			default:
				flushASCII()
				flushCJK()
			}
		}
		flushASCII()
		flushCJK()
	}
	return strings.Join(parts, " ")
}

// Terms extracts the lowercase terms used for highlighting, longest first.
func Terms(q string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for _, field := range strings.Fields(q) {
		var cur []rune
		var curCJK bool
		flush := func() {
			if len(cur) == 0 {
				return
			}
			term := strings.ToLower(string(cur))
			cur = cur[:0]
			if term != "" && !seen[term] {
				seen[term] = true
				out = append(out, term)
			}
		}
		for _, r := range field {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
				flush()
				continue
			}
			cjk := isCJK(r)
			if len(cur) > 0 && cjk != curCJK {
				flush()
			}
			curCJK = cjk
			cur = append(cur, r)
		}
		flush()
	}
	sort.SliceStable(out, func(i, j int) bool {
		return len([]rune(out[i])) > len([]rune(out[j]))
	})
	return out
}

func matchAt(haystack []rune, pos int, needle []rune) bool {
	if len(needle) == 0 || pos+len(needle) > len(haystack) {
		return false
	}
	for i, r := range needle {
		if haystack[pos+i] != r {
			return false
		}
	}
	return true
}

// Highlight HTML-escapes text and wraps query matches in <mark> tags.
func Highlight(text, query string) string {
	if text == "" {
		return ""
	}
	terms := Terms(query)
	if len(terms) == 0 {
		return html.EscapeString(text)
	}
	runes := []rune(text)
	lower := make([]rune, len(runes))
	for i, r := range runes {
		lower[i] = unicode.ToLower(r)
	}
	termRunes := make([][]rune, len(terms))
	for i, t := range terms {
		termRunes[i] = []rune(t)
	}
	matched := make([]bool, len(runes))
	for i := 0; i < len(runes); {
		hit := false
		for _, term := range termRunes {
			if matchAt(lower, i, term) {
				for j := i; j < i+len(term); j++ {
					matched[j] = true
				}
				i += len(term)
				hit = true
				break
			}
		}
		if !hit {
			i++
		}
	}
	var b strings.Builder
	inMark := false
	for i, r := range runes {
		switch {
		case matched[i] && !inMark:
			b.WriteString(`<mark class="search-mark">`)
			inMark = true
		case !matched[i] && inMark:
			b.WriteString(`</mark>`)
			inMark = false
		}
		b.WriteString(html.EscapeString(string(r)))
	}
	if inMark {
		b.WriteString(`</mark>`)
	}
	return b.String()
}
