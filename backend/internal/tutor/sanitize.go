package tutor

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// dataTag delimits untrusted text in prompts. Its name doesn't occur in ordinary code or prose.
const dataTag = "page_data"

var (
	// Tokenizers read these as special tokens even inside a message, for the Gemma and Qwen families and common relatives.
	controlTokens = regexp.MustCompile(`(?i)<(\|[^<>\n]{0,40}>|[a-z0-9_/]{1,40}\|>|/?(?:bos|eos|s|pad|unk|mask|think|start_of_turn|end_of_turn|start_of_image|end_of_image|tool_call|tool_response|unused\d+)>)`)
	dataTags      = regexp.MustCompile(`(?i)page_(data)`)
)

// stripInvisible removes characters that hide text from the user or from filters, and normalizes line breaks.
func stripInvisible(s string) string {
	s = strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if hidden(r) {
			return -1
		}
		return r
	}, s)
}

// hidden covers control characters, zero-width and direction marks, Unicode tags and variation selectors.
func hidden(r rune) bool {
	if r == '\n' || r == '\t' {
		return false
	}
	return unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Variation_Selector, r)
}

// neutralize prepares untrusted text for a prompt. Apart from our own tag name, it changes only invisible characters and
// the space after a "<", so that quotes from the model can still be found in the original.
func neutralize(s string) string {
	s = dataTags.ReplaceAllString(stripInvisible(s), "page-$1")
	// One replacement can create another match, such as in "<<|x|>", so this repeats until nothing changes.
	for range 4 {
		next := controlTokens.ReplaceAllString(s, "< $1")
		if next == s {
			break
		}
		s = next
	}
	return s
}

// section wraps untrusted text in delimiters.
func section(name, text string) string {
	return "<" + dataTag + ` name="` + name + "\">\n" + strings.TrimRight(neutralize(text), "\n") + "\n</" + dataTag + ">\n"
}

// fold prepares text for checks. It maps look-alike forms, such as full-width letters, to ordinary ones.
func fold(s string) string {
	return strings.ToLower(norm.NFKC.String(stripInvisible(s)))
}

// estimateTokens is deliberately high, because a prompt that doesn't fit fails completely.
func estimateTokens(s string) int {
	ascii, other := 0, 0
	for _, r := range s {
		if r < utf8.RuneSelf {
			ascii++
		} else {
			other++
		}
	}
	return ascii/3 + other + 1
}

// clip shortens text to about maxTokens by removing its middle, because the start and end of code and logs matter most.
func clip(s string, maxTokens int) string {
	if estimateTokens(s) <= maxTokens {
		return s
	}
	runes := []rune(s)
	// Every rune costs at most one token by the estimate. Shrink until it fits.
	keep := min(len(runes), maxTokens*3)
	for keep > 0 {
		head, tail := string(runes[:keep*2/3]), string(runes[len(runes)-keep/3:])
		short := head + "\n[... shortened ...]\n" + tail
		if estimateTokens(short) <= maxTokens {
			return short
		}
		keep = keep * 9 / 10
	}
	return ""
}
