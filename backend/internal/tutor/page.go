package tutor

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/evanschofield/interview-prep/internal/problem"
)

// AppGuide is the page text for general pages. It tells the tutor what the app can do.
const AppGuide = `Practice lists coding problems with filters for difficulty, topic and status. A problem page has an editor for Python, Java, C++, JavaScript and TypeScript. Run checks the sample tests and custom input. Submit also runs hidden tests. Help Me gives one hint at a time, and each request for more help goes one level deeper. View solutions asks for confirmation first.
Learn has lessons on data structures, algorithms, system design and core computer science, with runnable examples and self-checks.
System design has exercises with a workspace for notes and a diagram. After finishing, the learner sees a sample answer and a rubric, and can ask for feedback on the notes.
Rapid fire has quick questions by topic. Missed questions come back later.
Home shows recent work and progress. Settings has the editor options, the tutor model, and buttons to export or delete data.
Everything runs on this computer. Code, notes and conversations stay on it.`

// ProblemPage builds the page of an unsolved problem from its content. The caller adds code and results, and calls
// Unlock only when stored state says that the problem is solved or its solutions were revealed.
//
// Body is exactly the statement, because highlight positions refer to it. Examples, constraints and the signature go
// into Related.
func ProblemPage(p *problem.Problem) Page {
	page := Page{Type: "problem", ID: p.Slug, Title: p.Title, Body: p.Statement, Notes: &p.TutorNotes}
	tests := map[string]problem.Test{}
	for _, t := range p.Tests {
		if t.Visibility == "sample" {
			tests[t.ID] = t
		}
	}
	for _, e := range p.Examples {
		t, ok := tests[e.TestID]
		if !ok {
			continue
		}
		page.Related = append(page.Related, "Example "+e.TestID+": "+exampleText(p.Signature, t)+" "+e.Explanation)
	}
	for _, c := range p.Constraints {
		page.Related = append(page.Related, "Constraint: "+c)
	}
	return page
}

// Unlock adds the solutions to a page.
func Unlock(page Page, solutions []problem.Solution) Page {
	page.Unlocked = true
	page.Solutions = solutions
	return page
}

func exampleText(s problem.Signature, t problem.Test) string {
	if s.Kind == "class" {
		var calls []string
		for _, c := range t.Calls {
			calls = append(calls, fmt.Sprintf("%s(%s) returns %s", c.Method, joinRaw(c.Args), c.Expected))
		}
		return fmt.Sprintf("%s(%s); %s.", s.Name, joinRaw(t.ConstructorArgs), strings.Join(calls, "; "))
	}
	var args []string
	for i, a := range t.Args {
		if i < len(s.Params) {
			args = append(args, s.Params[i].Name+" = "+string(a))
		}
	}
	return fmt.Sprintf("%s gives %s.", strings.Join(args, ", "), t.Expected)
}

func joinRaw(values []json.RawMessage) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = string(v)
	}
	return strings.Join(parts, ", ")
}
