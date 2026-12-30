package tutor

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
)

// modelHint mirrors schemas/tutor-response.schema.json.
type modelHint struct {
	Message    string           `json:"message"`
	Question   string           `json:"question"`
	HintLevel  int              `json:"hint_level"`
	Highlights []modelHighlight `json:"highlights"`
}

type modelHighlight struct {
	Target   string `json:"target"`
	Quote    string `json:"quote"`
	Line     *int   `json:"line"`
	Category string `json:"category"`
	Note     string `json:"note"`
}

const maxHighlights = 3

var linePrefix = regexp.MustCompile(`(?m)^\s*\d+\s*[|:]\s?`)

// resolveHighlights keeps the highlights whose quote exists in the text that it names, and finds their positions.
func resolveHighlights(raw []modelHighlight, statement, code string) []Highlight {
	valid := []Highlight{}
	for _, h := range raw {
		source, minimum := statement, 4
		if h.Target == "code" {
			source, minimum = code, 2
		} else if h.Target != "problem" {
			continue
		}
		if h.Category != "clue" && h.Category != "mistake" && h.Category != "consider" {
			continue
		}
		if h.Target == "problem" && h.Category == "mistake" {
			h.Category = "clue" // the statement is never the learner's mistake
		}
		line := 0
		if h.Line != nil {
			line = *h.Line
		}
		start, end, ok := locate(source, h.Quote, line, h.Target == "problem", minimum)
		if !ok && h.Target == "code" {
			start, end, ok = locate(source, linePrefix.ReplaceAllString(h.Quote, ""), line, false, minimum)
		}
		if !ok || overlaps(valid, h.Target, utf16Len(source[:start]), utf16Len(source[:end])) {
			continue
		}
		valid = append(valid, Highlight{
			Target: h.Target, Start: utf16Len(source[:start]), End: utf16Len(source[:end]),
			Quote: source[start:end], Category: h.Category, Note: strings.TrimSpace(h.Note),
		})
		if len(valid) == maxHighlights {
			break
		}
	}
	return valid
}

func overlaps(existing []Highlight, target string, start, end int) bool {
	for _, h := range existing {
		if h.Target == target && start < h.End && h.Start < end {
			return true
		}
	}
	return false
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// locate finds quote in source and returns byte offsets. An exact match wins. Otherwise it ignores whitespace, invisible
// characters and, in the statement, Markdown marks, because models often drop those. When a quote occurs more than once,
// the occurrence closest to line wins, or the first one without a line.
func locate(source, quote string, line int, markdown bool, minimum int) (start, end int, ok bool) {
	quote = strings.TrimSpace(quote)
	folded, _ := squash(quote, markdown)
	if len(folded) < minimum {
		return 0, 0, false
	}
	var spans [][2]int
	for from := 0; ; {
		i := strings.Index(source[from:], quote)
		if i < 0 {
			break
		}
		spans = append(spans, [2]int{from + i, from + i + len(quote)})
		from += i + len(quote)
	}
	if len(spans) == 0 {
		text, offsets := squash(source, markdown)
		for i := 0; i+len(folded) <= len(text); i++ {
			if string(text[i:i+len(folded)]) != string(folded) {
				continue
			}
			last := i + len(folded) - 1
			spans = append(spans, [2]int{offsets[i][0], offsets[last][1]})
			i = last
		}
	}
	best, bestDistance := -1, 0
	for i, span := range spans {
		distance := 0
		if line > 0 {
			distance = abs(strings.Count(source[:span[0]], "\n") + 1 - line)
		}
		if best < 0 || distance < bestDistance {
			best, bestDistance = i, distance
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	return spans[best][0], spans[best][1], true
}

// squash drops characters that don't matter for matching and returns the byte range of every rune that it keeps.
func squash(s string, markdown bool) ([]rune, [][2]int) {
	var runes []rune
	var offsets [][2]int
	for i, r := range s {
		if unicode.IsSpace(r) || hidden(r) || markdown && (r == '`' || r == '*') {
			continue
		}
		switch r {
		case '\u2018', '\u2019':
			r = '\''
		case '\u201c', '\u201d':
			r = '"'
		}
		runes = append(runes, r)
		offsets = append(offsets, [2]int{i, i + runeSize(s, i)})
	}
	return runes, offsets
}

func runeSize(s string, i int) int {
	for size := 1; ; size++ {
		if i+size >= len(s) || s[i+size]&0xC0 != 0x80 {
			return size
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
