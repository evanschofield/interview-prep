package tutor

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/evanschofield/interview-prep/internal/problem"
)

// ProblemPage builds the page of an unsolved problem from its content, without code and results. The caller calls Unlock
// only when stored state says that the problem is solved or its solutions were revealed.
func ProblemPage(p *problem.Problem) Page {
	// Body is exactly the statement, because highlight positions refer to it.
	return Page{Type: "problem", ID: p.Slug, Title: p.Title, Body: p.Statement, Constraints: p.Constraints, Notes: &p.TutorNotes, Related: Examples(p)}
}

// Examples describes the examples that the statement shows, for Page.Related. They come only from sample tests.
func Examples(p *problem.Problem) []string {
	tests := map[string]problem.Test{}
	for _, t := range p.Tests {
		if t.Visibility == "sample" {
			tests[t.ID] = t
		}
	}
	var out []string
	for _, e := range p.Examples {
		if t, ok := tests[e.TestID]; ok {
			out = append(out, "Example "+e.TestID+": "+exampleText(p.Signature, t)+" "+e.Explanation)
		}
	}
	return out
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
