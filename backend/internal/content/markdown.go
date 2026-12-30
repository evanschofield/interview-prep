package content

import (
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/backend/internal/store"
)

// LessonSection is the text below one heading. The first one is the text before any heading.
type LessonSection struct {
	Title, Anchor, Body string
}

var (
	fence     = regexp.MustCompile("(?ms)^```([a-z]*)[^\n]*\n.*?^```[ \t]*\n?")
	mdLink    = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	listMark  = regexp.MustCompile(`(?m)^[ \t]*(?:[-*+]|\d+\.|>|#{1,6})[ \t]+`)
	tableRule = regexp.MustCompile(`(?m)^\|?[-:| ]+\|[-:| ]*$`)
	marks     = strings.NewReplacer("**", "", "`", "", "*", "", "|", " ")
	fenceLine = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)")
	heading   = regexp.MustCompile(`^ {0,3}#{1,6}(?:[ \t]+(.*?))??(?:[ \t]+#+)?[ \t]*\n?$`)
	notAnchor = regexp.MustCompile(`[^\p{L}\p{N}\s-]`)
)

// anchor returns the ID of a heading before numbering. It follows rehypeHeadings in frontend/src/design/markdownPlugins.ts,
// because search results link to the IDs that the lesson page sets.
func anchor(heading string) string {
	return strings.Join(strings.Fields(notAnchor.ReplaceAllString(strings.ToLower(heading), "")), "-")
}

// Sections splits a lesson at its headings, ignoring lines inside code blocks. A repeated heading gets "-1", "-2" and
// so on added to its anchor.
func (l *Lesson) Sections() []LessonSection {
	out := []LessonSection{{}}
	used := map[string]int{}
	fenceMark := ""
	var body strings.Builder
	flush := func() {
		out[len(out)-1].Body = strings.TrimSpace(body.String())
		body.Reset()
	}
	for line := range strings.Lines(l.Body) {
		if m := fenceLine.FindStringSubmatch(line); m != nil {
			switch {
			case fenceMark == "":
				fenceMark = m[1]
			case strings.HasPrefix(m[1], fenceMark) && strings.TrimSpace(m[2]) == "":
				fenceMark = "" // Only a fence of the same kind, at least as long and without text, ends a block.
			}
		} else if m := heading.FindStringSubmatch(line); m != nil && fenceMark == "" {
			flush()
			title := html.UnescapeString(mdLink.ReplaceAllString(m[1], "$1"))
			id := anchor(title)
			count := used[id]
			used[id]++
			if count > 0 {
				id += "-" + strconv.Itoa(count)
			}
			out = append(out, LessonSection{Title: plain(title), Anchor: id})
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

// Docs returns the entries to index. They hold only what an unsolved page already shows: no solutions, hidden tests,
// tutor notes, rubrics or rapid fire questions.
func (l *Library) Docs() []store.Doc {
	var docs []store.Doc
	for _, lesson := range l.Lessons {
		for i, s := range lesson.Sections() {
			if i == 0 {
				docs = append(docs, store.Doc{Kind: "lesson", Slug: lesson.Slug, Title: lesson.Title, Body: lesson.Summary + " " + plain(s.Body)})
			} else if s.Anchor != "" {
				docs = append(docs, store.Doc{Kind: "term", Slug: lesson.Slug, Anchor: s.Anchor, Title: lesson.Title + ": " + s.Title, Body: plain(s.Body)})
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
