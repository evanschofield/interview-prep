package main

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRepositoryContentIsValid(t *testing.T) {
	r, err := checkContent(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.Problems {
		t.Error(p)
	}
	if r.Counts["problem"] == 0 || r.Counts["lesson"] == 0 {
		t.Errorf("content is missing: %v", r.Counts)
	}
}

func TestMistakesAreReported(t *testing.T) {
	const front = "---\nid: lesson-900\nslug: x\ntitle: Test lesson\nsection: foundations\norder: 1\nsummary: A summary that is long enough.\nminutes: 5\nhas_code: true\nrelated_lessons: [gone]\nrelated_problems: []\nrapid_fire_topics: []\nself_check:\n  - {question: What is this about, answer: Nothing}\n  - {question: What is that about, answer: Nothing}\n---\n"
	tests := []struct{ name, file, data, want string }{
		{"missing front matter", "lessons/foundations/x.md", "hello", "missing front matter"},
		{"broken link", "lessons/foundations/x.md", front, `missing lesson "gone"`},
		{"missing language", "lessons/foundations/x.md", front + "```python\npass\n```\n", "no java block"},
		{"raw HTML", "lessons/foundations/x.md", front + "<script>x</script>", "raw HTML"},
		{"wrong section", "lessons/algorithms/x.md", front, "must be in lessons/foundations"},
		{"schema", "problems/core/x.yaml", "id: core-0001", "missing propert"},
		{"answer among options", "rapid-fire/trees.yaml", "topic: trees\nquestions:\n  - {id: rf-9000, format: complexity, difficulty: easy, prompt: How slow is this, answer: O(n), distractors: [o(n), O(1), O(n^2)], explanation: Because it visits every item., lesson: gone}\n", "equals the answer"},
		{"stray file", "notes.txt", "", "unexpected file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := checkContent(fstest.MapFS{tt.file: {Data: []byte(tt.data)}})
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(r.Problems, "\n"); !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want it to contain %q", got, tt.want)
			}
		})
	}
}
