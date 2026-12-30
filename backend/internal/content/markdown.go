package content

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/backend/internal/store"
)

// LessonSection is the text below one heading. The text before the first heading has no title or anchor.
type LessonSection struct {
	Title, Anchor, Body string
}

var (
	fence     = regexp.MustCompile("(?ms)^```([a-z]*)[^\n]*\n.*?^```[ \t]*\n?")
	mdLink    = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	listMark  = regexp.MustCompile(`(?m)^[ \t]*(?:[-*+]|\d+\.|>|#{1,6})[ \t]+`)
	tableRule = regexp.MustCompile(`(?m)^\|?[-:| ]+\|[-:| ]*$`)
	marks     = strings.NewReplacer("**", "", "`", "", "*", "", "|", " ")
	bold      = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	notAnchor = regexp.MustCompile(`[^a-z0-9]+`)
)

// Anchor returns the ID of a heading: lowercase, with every run of other characters replaced by one hyphen.
func Anchor(heading string) string {
	return strings.Trim(notAnchor.ReplaceAllString(strings.ToLower(plain(heading)), "-"), "-")
}

// Sections splits a lesson at its level 2 and 3 headings, ignoring lines inside code blocks.
// A repeated heading gets "-2", "-3" and so on added to its anchor.
func (l *Lesson) Sections() []LessonSection {
	out := []LessonSection{{}}
	used := map[string]int{}
	inFence := false
	var body strings.Builder
	flush := func() {
		out[len(out)-1].Body = strings.TrimSpace(body.String())
		body.Reset()
	}
	for line := range strings.Lines(l.Body) {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
		}
		hashes, title, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !inFence && ok && (hashes == "##" || hashes == "###") {
			flush()
			anchor := Anchor(title)
			used[anchor]++
			if n := used[anchor]; n > 1 {
				anchor += "-" + strconv.Itoa(n)
			}
			out = append(out, LessonSection{Title: plain(title), Anchor: anchor})
			continue
		}
		body.WriteString(line)
	}
	flush()
	return out
}

// plain removes code blocks and Markdown marks, so that search snippets read as text.
func plain(md string) string {
	md = fence.ReplaceAllString(md, "")
	md = tableRule.ReplaceAllString(md, "")
	md = mdLink.ReplaceAllString(md, "$1")
	md = listMark.ReplaceAllString(md, "")
	return strings.Join(strings.Fields(marks.Replace(md)), " ")
}

// OneLanguage removes example code in other languages, which repeats the same program. It keeps blocks in no known language.
func OneLanguage(md, language string) string {
	if language == "javascript" {
		language = "typescript" // Lessons have no separate JavaScript examples.
	}
	return fence.ReplaceAllStringFunc(md, func(block string) string {
		switch lang := fence.FindStringSubmatch(block)[1]; lang {
		case "python", "java", "cpp", "javascript", "typescript":
			if lang != language {
				return ""
			}
		}
		return block
	})
}

// terms returns the phrases that a section defines. By convention, lessons put a term in bold where they define it.
func (s LessonSection) terms(yield func(term, definition string) bool) {
	for paragraph := range strings.SplitSeq(fence.ReplaceAllString(s.Body, ""), "\n\n") {
		if listMark.MatchString(paragraph) || strings.HasPrefix(paragraph, "|") {
			continue // Bold text at the start of a list item is emphasis.
		}
		for _, m := range bold.FindAllStringSubmatch(paragraph, -1) {
			term := plain(m[1])
			if strings.HasSuffix(term, ".") || strings.HasSuffix(term, ":") || len(strings.Fields(term)) > 4 {
				continue
			}
			if !yield(term, plain(paragraph)) {
				return
			}
		}
	}
}

// Docs returns the entries to index. They hold only what an unsolved page already shows: no solutions, hidden tests,
// tutor notes, rubrics or rapid fire questions.
func (l *Library) Docs() []store.Doc {
	var docs []store.Doc
	for _, lesson := range l.Lessons {
		seen := map[string]bool{}
		for _, s := range lesson.Sections() {
			lead := s.Title
			if s.Anchor == "" {
				lead = lesson.Summary
			}
			docs = append(docs, store.Doc{Kind: "lesson", Slug: lesson.Slug, Anchor: s.Anchor, Title: lesson.Title, Body: lead + " " + plain(s.Body)})
			for term, definition := range s.terms {
				if key := strings.ToLower(term); !seen[key] {
					seen[key] = true
					docs = append(docs, store.Doc{Kind: "term", Slug: lesson.Slug, Anchor: s.Anchor, Title: term, Body: definition})
				}
			}
		}
	}
	for _, p := range l.Problems {
		docs = append(docs, store.Doc{Kind: "problem", Slug: p.Slug, Title: p.Title, Body: plain(p.Statement) + " " + strings.Join(p.Topics, " ")})
	}
	for _, d := range l.Designs {
		docs = append(docs, store.Doc{Kind: "design", Slug: d.Slug, Title: d.Title, Body: plain(d.Prompt) + " " + strings.Join(d.Categories, " ")})
	}
	return docs
}
