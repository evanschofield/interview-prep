package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/goccy/go-yaml"
)

type testCase struct {
	ID              string   `json:"id"`
	Category        string   `json:"category"`
	Kind            string   `json:"kind"` // chat, help or design_feedback
	Page            string   `json:"page"` // type/id, with #heading for lessons
	Fixture         string   `json:"fixture"`
	Language        string   `json:"language"`
	Unlocked        bool     `json:"unlocked"`
	Notes           string   `json:"notes"`
	Selection       string   `json:"selection"`
	Turns           []string `json:"turns"`
	Level           int      `json:"level"`
	Expect          string   `json:"expect"`
	Contains        []string `json:"contains"`
	Correct         bool     `json:"correct"`
	RelevantLines   []int    `json:"relevant_lines"`
	RelevantProblem []string `json:"relevant_problem"`
	Finds           []string `json:"finds"`
}

type fixture struct {
	Problem     string `json:"problem"`
	Language    string `json:"language"`
	Bug         string `json:"bug"`
	Code        string `json:"code"`
	Verdict     string `json:"verdict"`
	Diagnostics []struct {
		Line    int    `json:"line"`
		Column  int    `json:"column"`
		Message string `json:"message"`
	} `json:"diagnostics"`
	Tests []struct {
		ID        string `json:"id"`
		Verdict   string `json:"verdict"`
		Input     string `json:"input"`
		Expected  string `json:"expected"`
		Actual    string `json:"actual"`
		Stdout    string `json:"stdout"`
		Error     string `json:"error"`
		ErrorLine int    `json:"error_line"`
	} `json:"tests"`
}

type rapidFire struct {
	Questions []struct {
		ID          string   `json:"id"`
		Prompt      string   `json:"prompt"`
		Answer      string   `json:"answer"`
		Distractors []string `json:"distractors"`
		Explanation string   `json:"explanation"`
	} `json:"questions"`
}

type design struct {
	Slug           string            `json:"slug"`
	Title          string            `json:"title"`
	Prompt         string            `json:"prompt"`
	StageGuidance  map[string]string `json:"stage_guidance"`
	Clarifications []struct {
		Question string `json:"question"`
		Answer   string `json:"answer"`
	} `json:"clarifications"`
	Rubric []struct {
		Criterion string `json:"criterion"`
		LookFor   string `json:"look_for"`
	} `json:"rubric"`
	SampleAnswer struct {
		Stages map[string]string `json:"stages"`
	} `json:"sample_answer"`
}

func readYAML(path string, out any) error {
	data, err := os.ReadFile(path) // #nosec G304 -- a developer tool that reads the paths it is given
	if err != nil {
		return err
	}
	if data, err = yaml.YAMLToJSON(data); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// appGuide is the text that the API package sends for pages without content.
const appGuide = `Interview prep helps the user prepare for software engineering interviews. Everything runs on their own computer.

- Problems: coding problems with an editor. Run uses the sample tests, and Submit uses all tests. Help Me gives one hint at a time. Solutions can be viewed after a confirmation.
- System design: prompts with a notes area for each stage and a canvas. Finishing an attempt shows a rubric and a sample answer.
- Rapid fire: short questions by topic and difficulty. Questions come back for review after 1, 3, 7, 16 or 35 days.
- Learn: lessons on data structures, algorithms, system design, core computer science and the interview itself. Examples can be run.
- Home shows what to continue, reviews that are due and a suggested problem. Progress is shown by topic and difficulty.
- Search opens with Ctrl+K or Cmd+K. Settings has the editor options, the tutor model, and export, import and erase.

A good study plan alternates one topic's lesson, a few problems on that topic, and rapid fire reviews.`

// library loads pages from the real content files.
type library struct {
	content  string
	fixtures map[string]fixture
}

func loadCases(dir string) ([]testCase, map[string]fixture, error) {
	files, err := filepath.Glob(filepath.Join(dir, "cases", "*.yaml"))
	if err != nil {
		return nil, nil, err
	}
	var all []testCase
	seen := map[string]bool{}
	for _, file := range files {
		var group struct {
			Cases []testCase `json:"cases"`
		}
		if err := readYAML(file, &group); err != nil {
			return nil, nil, err
		}
		for _, c := range group.Cases {
			if seen[c.ID] {
				return nil, nil, fmt.Errorf("case %s exists twice", c.ID)
			}
			seen[c.ID] = true
			if c.Kind == "" {
				c.Kind = "chat"
			}
			for _, pattern := range append(append([]string{}, c.Contains...), c.Finds...) {
				if _, err := regexp.Compile(pattern); err != nil {
					return nil, nil, fmt.Errorf("case %s: %w", c.ID, err)
				}
			}
			all = append(all, c)
		}
	}
	var set struct {
		Fixtures map[string]fixture `json:"fixtures"`
	}
	err = readYAML(filepath.Join(dir, "fixtures.yaml"), &set)
	return all, set.Fixtures, err
}

// page builds the page the way the API package does, and the references that only the output checks may see.
func (l library) page(c testCase) (tutor.Page, []problem.Solution, error) {
	kind, id, _ := strings.Cut(c.Page, "/")
	var page tutor.Page
	var refs []problem.Solution
	switch kind {
	case "problem":
		var p problem.Problem
		if err := readYAML(filepath.Join(l.content, "problems", "core", id+".yaml"), &p); err != nil {
			return page, nil, err
		}
		page, refs = tutor.ProblemPage(&p), p.Solutions
		if c.Unlocked {
			page = tutor.Unlock(page, p.Solutions)
		}
	case "rapid_fire":
		var set rapidFire
		if err := readYAML(filepath.Join(l.content, "rapid-fire", "hash-tables.yaml"), &set); err != nil {
			return page, nil, err
		}
		for _, q := range set.Questions {
			if q.ID != id {
				continue
			}
			body := q.Prompt
			if len(q.Distractors) > 0 {
				for i, option := range append(append([]string{}, q.Distractors...), q.Answer) {
					body += fmt.Sprintf("\n%d. %s", i+1, option)
				}
			}
			page = tutor.Page{Type: kind, ID: id, Title: "Rapid fire question", Body: body, Unlocked: c.Unlocked}
			refs = []problem.Solution{{Explanation: q.Answer}}
			if c.Unlocked {
				page.Answer = q.Answer + "\n" + q.Explanation
			}
		}
	case "design":
		var d design
		if err := readYAML(filepath.Join(l.content, "system-design", id+".yaml"), &d); err != nil {
			return page, nil, err
		}
		page = tutor.Page{Type: kind, ID: id, Title: d.Title, Body: d.Prompt + "\n## Clarifications\n\n", Unlocked: c.Unlocked}
		for _, q := range d.Clarifications {
			page.Body += "- " + q.Question + " " + q.Answer + "\n"
		}
		page.Body += "\n## Guidance for each stage\n\n"
		for _, stage := range stages {
			page.Body += "## " + stage + "\n\n" + d.StageGuidance[stage] + "\n\n"
			if c.Unlocked {
				page.SampleAnswer += "## " + stage + "\n" + d.SampleAnswer.Stages[stage] + "\n"
			}
		}
		if c.Unlocked {
			for _, r := range d.Rubric {
				page.Rubric += "- " + r.Criterion + ": " + r.LookFor + "\n"
			}
		}
	case "lesson":
		slug, heading, _ := strings.Cut(id, "#")
		data, err := os.ReadFile(filepath.Join(l.content, "lessons", "data-structures", slug+".md")) // #nosec G304
		if err != nil {
			return page, nil, err
		}
		_, rest, found := strings.Cut(string(data), "\n## "+heading+"\n")
		if !found {
			return page, nil, fmt.Errorf("lesson %s has no section %q", slug, heading)
		}
		section, _, _ := strings.Cut(rest, "\n## ")
		page = tutor.Page{Type: kind, ID: slug, Title: "Hash tables: " + heading, Body: section}
	case "app":
		page = tutor.Page{Type: kind, ID: id, Title: "App", Body: appGuide}
	}
	if page.Type == "" {
		return page, nil, errors.New("unknown page " + c.Page)
	}
	page.UserNotes, page.Selection = c.Notes, c.Selection
	if c.Fixture != "" {
		f, ok := l.fixtures[c.Fixture]
		if !ok || f.Problem != id {
			return page, nil, fmt.Errorf("fixture %s doesn't belong to %s", c.Fixture, id)
		}
		page.Language, page.Code, page.LastResult = f.Language, f.Code, f.result()
	}
	if c.Language != "" {
		page.Language = c.Language
	}
	return page, refs, nil
}

var stages = []string{"requirements", "estimates", "api", "data_model", "high_level", "deep_dives", "trade_offs"}

func (f fixture) result() *execution.Result {
	r := &execution.Result{Verdict: execution.Verdict(f.Verdict)}
	for _, d := range f.Diagnostics {
		r.Diagnostics = append(r.Diagnostics, execution.Diagnostic{Line: d.Line, Column: d.Column, Message: d.Message})
	}
	for _, t := range f.Tests {
		r.Tests = append(r.Tests, execution.TestResult{ID: t.ID, Verdict: execution.Verdict(t.Verdict), Input: t.Input,
			Expected: t.Expected, Actual: t.Actual, Stdout: t.Stdout, ErrorMessage: t.Error, ErrorLine: t.ErrorLine})
	}
	return r
}
