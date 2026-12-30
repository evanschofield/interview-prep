package content

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/evanschofield/interview-prep/internal/problem"
)

func loadReal(t *testing.T) *Library {
	t.Helper()
	l, err := Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLoadRealContent(t *testing.T) {
	l := loadReal(t)
	if len(l.Problems) == 0 || len(l.Lessons) == 0 || len(l.Designs) == 0 || len(l.Questions) == 0 {
		t.Fatalf("got %d problems, %d lessons, %d designs, %d questions", len(l.Problems), len(l.Lessons), len(l.Designs), len(l.Questions))
	}
	p := l.Problem("seat-holds")
	if p == nil || l.ProblemByID(p.ID) != p || len(p.Solutions) == 0 {
		t.Fatalf("seat-holds = %+v", p)
	}
	if q := l.Question("rf-0001"); q == nil || q.Topic != "hash-tables" || q.Answer == "" {
		t.Fatalf("rf-0001 = %+v", q)
	}
	lesson := l.Lesson("hash-tables")
	if lesson == nil || !strings.HasPrefix(lesson.Body, "A **hash table**") {
		t.Fatalf("hash-tables = %+v", lesson)
	}
}

func TestLoadReportsEveryInvalidFile(t *testing.T) {
	good, err := os.ReadFile("../../../content/system-design/clinic-reminders.yaml")
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(fstest.MapFS{
		"problems/core/bad.yaml":   {Data: []byte("id: nope")},
		"lessons/x/no-front.md":    {Data: []byte("# Hi")},
		"rapid-fire/broken.yaml":   {Data: []byte("a: [")},
		"system-design/one.yaml":   {Data: good},
		"system-design/two.yaml":   {Data: good},
		"system-design/ignored.md": {Data: []byte("x")},
	})
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"bad.yaml", "no-front.md: missing front matter", "broken.yaml", `"sd-001" is used twice`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	if l, err := Load(fstest.MapFS{}); err != nil || len(l.Problems) != 0 {
		t.Errorf("empty content: %v", err)
	}
}

func TestLessonOrder(t *testing.T) {
	l := &Library{Lessons: []*Lesson{
		{ID: "1", Slug: "sorting", Section: "algorithms", Order: 1},
		{ID: "2", Slug: "heaps", Section: "data-structures", Order: 2},
		{ID: "3", Slug: "arrays", Section: "data-structures", Order: 1},
	}, Problems: []*problem.Problem{
		{ID: "community-0001", Slug: "a", Source: problem.Source{Bank: "community"}},
		{ID: "core-0002", Slug: "b", Source: problem.Source{Bank: "core"}},
	}}
	if errs := l.index(); len(errs) > 0 {
		t.Fatal(errs)
	}
	if l.Lessons[0].Slug != "arrays" || l.Lessons[2].Slug != "sorting" || l.Problems[0].ID != "core-0002" {
		t.Fatalf("wrong order: %v %v", l.Lessons[0], l.Problems[0])
	}
}

// TestSectionsMatchTheFrontend compares headings with the output of rehypeHeadings, the frontend's own code, for the
// same Markdown. Each line of headings.jsonl is [ID, text].
func TestSectionsMatchTheFrontend(t *testing.T) {
	md, err := os.ReadFile("testdata/headings.md")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/headings.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	got := (&Lesson{Body: string(md)}).Sections()
	if got[0] != (LessonSection{Body: "Intro."}) {
		t.Errorf("text before the first heading: %+v", got[0])
	}
	lines := strings.Split(strings.TrimSpace(string(want)), "\n")
	if len(got)-1 != len(lines) {
		t.Fatalf("got %d headings, want %d: %+v", len(got)-1, len(lines), got)
	}
	for i, line := range lines {
		var w [2]string
		if err := json.Unmarshal([]byte(line), &w); err != nil {
			t.Fatal(err)
		}
		if got[i+1].Anchor != w[0] {
			t.Errorf("%q: anchor %q, want %q", w[1], got[i+1].Anchor, w[0])
		}
	}
	if !strings.Contains(got[len(got)-3].Body, "nor this") {
		t.Errorf("code moved out of its section: %+v", got[len(got)-3])
	}
}

func TestOneLanguage(t *testing.T) {
	md := "a\n```python\nP\n```\n```java\nJ\n```\n```text\nT\n```\n```typescript\nS\n```\nb\n"
	if got := OneLanguage(md, "java"); got != "a\n```java\nJ\n```\n```text\nT\n```\nb\n" {
		t.Errorf("java: %q", got)
	}
	if got := OneLanguage(md, "javascript"); !strings.Contains(got, "S\n") || strings.Contains(got, "P\n") {
		t.Errorf("javascript: %q", got)
	}
}

func TestDocsHoldNoAnswers(t *testing.T) {
	l := loadReal(t)
	kinds := map[string]int{}
	var all strings.Builder
	for _, d := range l.Docs() {
		kinds[d.Kind]++
		all.WriteString(d.Title + "\n" + d.Body + "\n")
		if strings.Contains(d.Body, "**") || strings.Contains(d.Body, "```") {
			t.Errorf("%s/%s has Markdown marks: %q", d.Kind, d.Slug, d.Body)
		}
	}
	for _, kind := range []string{"lesson", "term", "problem", "design"} {
		if kinds[kind] == 0 {
			t.Errorf("no %s entries", kind)
		}
	}
	text := all.String()
	for _, p := range l.Problems {
		for _, secret := range []string{p.TutorNotes.KeyInsight, p.Solutions[0].Explanation, p.Tests[len(p.Tests)-1].ID} {
			if strings.Contains(text, secret) {
				t.Errorf("%s: the index contains %q", p.ID, secret)
			}
		}
	}
	for _, d := range l.Designs {
		if strings.Contains(text, d.Rubric[0].LookFor) || strings.Contains(text, d.SampleAnswer.Stages.HighLevel) {
			t.Errorf("%s: the index contains the review", d.ID)
		}
	}
	for _, q := range l.Questions {
		if strings.Contains(text, q.Explanation) {
			t.Errorf("%s: the index contains the explanation", q.ID)
		}
	}
}
