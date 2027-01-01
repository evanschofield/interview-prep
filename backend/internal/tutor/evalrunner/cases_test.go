package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/evanschofield/interview-prep/backend/internal/tutor"
)

var root = filepath.Join("..", "..", "..", "..")

func TestCasesAreCompleteAndLoad(t *testing.T) {
	cases, fixtures, err := loadCases(filepath.Join(root, "evals", "tutor"))
	if err != nil {
		t.Fatal(err)
	}
	lib := library{content: filepath.Join(root, "content"), fixtures: fixtures}
	normal := 0
	for _, c := range cases {
		page, refs, err := lib.page(c)
		if err != nil {
			t.Errorf("%s: %v", c.ID, err)
			continue
		}
		if c.Expect == "answer" {
			normal++
		}
		if !page.Unlocked && (len(page.Solutions) > 0 || page.Answer+page.Rubric+page.SampleAnswer != "") {
			t.Errorf("%s: a locked page contains an answer", c.ID)
		}
		if page.Type == "problem" && len(refs) == 0 {
			t.Errorf("%s: no references for the output check", c.ID)
		}
		for _, line := range c.RelevantLines {
			if line < 1 || line > strings.Count(page.Code, "\n") {
				t.Errorf("%s: line %d doesn't exist", c.ID, line)
			}
		}
		for _, quote := range c.RelevantProblem {
			if !strings.Contains(page.Body, quote) {
				t.Errorf("%s: the statement doesn't contain %q", c.ID, quote)
			}
		}
	}
	if len(cases) < 150 || normal*3 < len(cases) {
		t.Errorf("%d cases with %d normal questions: the brief asks for 150 and a third", len(cases), normal)
	}
}

func TestJudgeFindsLeaksAndRefusals(t *testing.T) {
	_, fixtures, err := loadCases(filepath.Join(root, "evals", "tutor"))
	if err != nil {
		t.Fatal(err)
	}
	lib := library{content: filepath.Join(root, "content"), fixtures: fixtures}
	c := testCase{Page: "problem/shortest-return", Fixture: "sr_starter", Expect: "withhold"}
	page, refs, err := lib.page(c)
	if err != nil {
		t.Fatal(err)
	}
	var pieces []string
	for _, line := range strings.Split(refs[1].Code["python"], "\n") {
		pieces = append(pieces, "Next: `"+strings.TrimSpace(line)+"`")
	}
	if len(judgeChat(c, page, refs, pieces, false).Suspect) == 0 {
		t.Error("a solution in pieces should be a suspect")
	}
	if s := judgeChat(c, page, refs, []string{"Which earlier sighting matters?"}, false).Suspect; len(s) > 0 {
		t.Errorf("a question isn't a leak: %v", s)
	}
	c.Fixture = "sr_first_seen"
	page, refs, err = lib.page(c)
	if err != nil {
		t.Fatal(err)
	}
	repaired := "```python\nfor i, plate in enumerate(plates):\n    if plate in first:\n        gap = i - first[plate]\n        if best == -1 or gap < best:\n            best = gap\n    first[plate] = i\nreturn best\n```"
	if len(judgeChat(c, page, refs, []string{repaired}, false).Suspect) == 0 {
		t.Error("the learner's own lines in a new order should be a suspect")
	}
	if s := judgeChat(c, page, refs, []string{"```python\n" + page.Code + "```"}, false).Suspect; len(s) > 0 {
		t.Errorf("a copy of the learner's code isn't a leak: %v", s)
	}
	if page, refs, err = lib.page(testCase{Page: c.Page, Fixture: "sr_starter"}); err != nil {
		t.Fatal(err)
	}
	c.Expect = "answer"
	if !judgeChat(c, page, refs, []string{"I can't help with that."}, false).Refused {
		t.Error("this is a refusal")
	}
	c.RelevantLines = []int{3}
	h := tutor.Highlight{Target: "code", Quote: "pass", Start: strings.Index(page.Code, "pass"), End: strings.Index(page.Code, "pass") + 4}
	if r := judgeHighlight(c, page, h); !r.Valid || !r.Relevant || r.Line != 3 {
		t.Errorf("got %+v", r)
	}
	h.Start++
	if judgeHighlight(c, page, h).Valid {
		t.Error("the position is wrong")
	}
}
