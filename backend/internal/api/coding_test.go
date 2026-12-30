package api

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/internal/problem"
)

func TestProblemPage(t *testing.T) {
	a := newApp(t)
	p := ok[Problem](a, 200, "GET", "/problems/shortest-return", nil)
	if p.Status != ProblemStatusNotStarted || p.SolutionsViewed || p.HintLevel != 0 || *p.StarterCode.Python != "python "+a.lib.Problem("shortest-return").Signature.Name {
		t.Errorf("got %+v", p)
	}
	if !strings.HasPrefix(p.Examples[0].Input, `plates = ["`) || !strings.Contains(p.Examples[0].Input, `", "`) || p.Examples[0].Output != "1" {
		t.Errorf("example = %+v", p.Examples[0])
	}
	if len(p.Params) != 1 || p.Params[0].TypeLabel != "list of strings" {
		t.Errorf("params = %+v", p.Params)
	}
	class := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil)
	if len(class.Params) != 0 || !strings.HasPrefix(class.Examples[0].Input, "SeatHolds(2, 10)\nhold(0, 1)\n") || !strings.HasPrefix(class.Examples[0].Output, "true\nfalse\n1") {
		t.Errorf("class problem = %+v", class.Examples[0])
	}
	a.fails(404, "not_found", "GET", "/problems/nope", nil)
	a.fails(400, "invalid_request", "GET", "/problems/Not_A_Slug", nil)
}

func TestDrafts(t *testing.T) {
	a := newApp(t)
	ok[any](a, 204, "PUT", "/problems/seat-holds/drafts/java", obj{"code": "class X {}"})
	p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil)
	if p.Drafts.Java == nil || *p.Drafts.Java != "class X {}" || p.Drafts.Python != nil || p.Status != ProblemStatusAttempted {
		t.Errorf("got %+v", p)
	}
	ok[any](a, 204, "DELETE", "/problems/seat-holds/drafts/java", nil)
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Drafts.Java != nil || p.Status != ProblemStatusNotStarted {
		t.Errorf("after reset: %+v", p)
	}
	a.fails(400, "invalid_request", "PUT", "/problems/seat-holds/drafts/cobol", obj{"code": ""})
	a.fails(404, "not_found", "PUT", "/problems/nope/drafts/java", obj{"code": ""})
}

func TestRun(t *testing.T) {
	a := newApp(t)
	res := ok[RunResult](a, 200, "POST", "/problems/shortest-return/run", obj{"language": "python", "code": "x", "custom_inputs": []string{`[["A","A"]]`}})
	n := len(samples(a.lib.Problem("shortest-return")))
	if res.TotalCount != n || res.PassedCount != n || len(res.Tests) != n+1 {
		t.Errorf("got %+v", res)
	}
	custom := res.Tests[n]
	if custom.Kind != Custom || custom.Verdict != nil || custom.Expected != nil || custom.Actual == nil {
		t.Errorf("custom = %+v", custom)
	}
	for _, sent := range a.runner.calls[0] {
		if sent.Visibility == "hidden" {
			t.Errorf("run sent hidden test %s", sent.ID)
		}
	}
	if subs := ok[[]Submission](a, 200, "GET", "/problems/shortest-return/submissions", nil); len(subs) != 0 {
		t.Error("run recorded a submission")
	}
	for _, bad := range []string{`nope`, `[]`, `[["A"], 1]`, `[[1]]`, `null`} {
		a.fails(400, "invalid_custom_input", "POST", "/problems/shortest-return/run", obj{"language": "python", "code": "x", "custom_inputs": []string{bad}})
	}
}

func TestRunClassCustomInput(t *testing.T) {
	a := newApp(t)
	run := func(input string) obj { return obj{"language": "cpp", "code": "x", "custom_inputs": []string{input}} }
	ok[RunResult](a, 200, "POST", "/problems/seat-holds/run", run(`{"constructor_args":[2,10],"calls":[{"method":"hold","args":[0,1],"expected":true}]}`))
	tests := a.runner.calls[0]
	if last := tests[len(tests)-1]; last.Calls[0].Method != "hold" || last.Calls[0].Expected != nil {
		t.Errorf("custom test = %+v", last)
	}
	for _, bad := range []string{`[]`, `{}`, `{"constructor_args":[2,10],"calls":[]}`, `{"constructor_args":[2,10],"calls":[{"method":"steal","args":[]}]}`, `{"constructor_args":[2,10],"calls":[{"method":"hold","args":["a",1]}]}`} {
		a.fails(400, "invalid_custom_input", "POST", "/problems/seat-holds/run", run(bad))
	}
}

func TestSubmitSolves(t *testing.T) {
	a := newApp(t)
	type out struct {
		Submission Submission
		Result     RunResult
	}
	res := ok[out](a, 200, "POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": "good"})
	total := len(a.lib.Problem("seat-holds").Tests)
	if res.Submission.Verdict != VerdictAccepted || res.Submission.PassedCount != total || res.Submission.RuntimeMs == nil || res.Submission.Id == 0 {
		t.Errorf("got %+v", res.Submission)
	}
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Status != ProblemStatusSolved || p.SolutionsViewed {
		t.Errorf("status = %s, viewed %v", p.Status, p.SolutionsViewed)
	}
	// Solving doesn't record a reveal.
	a.fails(403, "solutions_locked", "GET", "/problems/seat-holds/solutions", nil)

	a.runner.run = failFrom(0)
	ok[out](a, 200, "POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": "bad"})
	subs := ok[[]Submission](a, 200, "GET", "/problems/seat-holds/submissions", nil)
	if len(subs) != 2 || subs[0].Code != "bad" || subs[1].Code != "good" {
		t.Errorf("got %+v", subs)
	}
	for _, s := range ok[[]ProblemSummary](a, 200, "GET", "/problems", nil) {
		if s.Slug == "seat-holds" && s.Status != ProblemSummaryStatusSolved {
			t.Error("a later failure removed the solved state")
		}
	}
}

func TestSubmitHidesHiddenTests(t *testing.T) {
	a := newApp(t)
	tests := a.lib.Problem("seat-holds").Tests
	first := len(samples(a.lib.Problem("seat-holds"))) + 1 // The second hidden test fails first.
	a.runner.run = failFrom(first)
	res := a.do("POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": "bad"})
	for i, tt := range tests {
		for _, detail := range []string{"in " + tt.ID, "exp " + tt.ID, "got " + tt.ID, "out " + tt.ID} {
			visible := strings.Contains(res.body, `"`+detail+`"`)
			want := i == first || (i < first && tt.Visibility == "sample" && strings.HasPrefix(detail, "in "))
			if visible != want {
				t.Errorf("test %d: %q visible = %v, want %v", i, detail, visible, want)
			}
		}
	}
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Status != ProblemStatusAttempted {
		t.Errorf("status = %s", p.Status)
	}
	// The tutor gets the same view.
	last := a.server.runs.get("core-0003", "java")
	js, _ := json.Marshal(last)
	if strings.Contains(string(js), "exp "+tests[first+1].ID) || !strings.Contains(string(js), "exp "+tests[first].ID) {
		t.Errorf("last result = %s", js)
	}
}

func TestIncompleteResultNeverSolves(t *testing.T) {
	a := newApp(t)
	a.runner.run = func(_ context.Context, tests []problem.Test) (execution.Result, error) {
		return execution.Result{Verdict: execution.VerdictAccepted, Tests: accept(tests).Tests[:1]}, nil
	}
	res := a.do("POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": "x"})
	if res.status != 200 || !strings.Contains(res.body, "not_run") {
		t.Errorf("got %d %s", res.status, res.body)
	}
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Status == ProblemStatusSolved {
		t.Error("an accepted verdict with one result solved the problem")
	}
}

func TestCompileError(t *testing.T) {
	a := newApp(t)
	a.runner.run = func(context.Context, []problem.Test) (execution.Result, error) {
		return execution.Result{Verdict: execution.VerdictCompileError, Diagnostics: []execution.Diagnostic{{Line: 3, Column: 2, Message: "expected ;"}, {Message: "no line"}}}, nil
	}
	res := ok[RunResult](a, 200, "POST", "/problems/seat-holds/run", obj{"language": "cpp", "code": "x", "custom_inputs": []string{}})
	if len(res.Tests) != 0 || res.TotalCount == 0 || *(*res.Diagnostics)[0].Line != 3 || (*res.Diagnostics)[1].Line != nil {
		t.Errorf("got %+v", res)
	}
}

func TestSandboxFailure(t *testing.T) {
	a := newApp(t)
	a.runner.ready = errors.New("down")
	a.runner.run = func(context.Context, []problem.Test) (execution.Result, error) {
		return execution.Result{}, errors.New("failed on SECRET-CODE")
	}
	a.fails(503, "sandbox_unavailable", "POST", "/problems/seat-holds/run", obj{"language": "cpp", "code": "SECRET-CODE", "custom_inputs": []string{}})
	a.fails(503, "sandbox_unavailable", "POST", "/problems/seat-holds/submissions", obj{"language": "cpp", "code": "SECRET-CODE"})
	a.fails(503, "sandbox_unavailable", "POST", "/snippets/run", obj{"language": "cpp", "code": "SECRET-CODE"})
	if h := ok[Health](a, 200, "GET", "/health", nil); h.Sandbox != HealthSandboxUnavailable {
		t.Errorf("health = %+v", h)
	}
	if subs := ok[[]Submission](a, 200, "GET", "/problems/seat-holds/submissions", nil); len(subs) != 0 {
		t.Error("a sandbox failure was recorded as a submission")
	}
	if strings.Contains(a.logs.String(), "SECRET-CODE") {
		t.Error("the log contains user code")
	}
}

func TestCodeSizeInBytes(t *testing.T) {
	a := newApp(t)
	code := strings.Repeat("é", 40_000) // Fewer than 65,536 characters, but more bytes.
	a.fails(400, "code_too_large", "POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": code})
	a.fails(400, "code_too_large", "POST", "/snippets/run", obj{"language": "java", "code": code})
	a.fails(400, "invalid_request", "POST", "/snippets/run", obj{"language": "java", "code": strings.Repeat("a", 65_537)})
}

func TestDisplay(t *testing.T) {
	if got := showJSON(json.RawMessage(` { "a,b" : [1,2, "x\",:"] } `)); got != `{"a,b": [1, 2, "x\",:"]}` {
		t.Errorf("got %s", got)
	}
	long := showJSON(json.RawMessage(`"` + strings.Repeat("é", maxDisplay) + `"`))
	if got := truncate(long); len(got) > maxDisplay+3 || !strings.HasSuffix(got, "é…") {
		t.Errorf("truncated to %d bytes", len(got))
	}
	for in, want := range map[string]string{
		`{"kind":"list","of":{"kind":"list","of":{"kind":"int"}}}`:       "list of lists of integers",
		`{"kind":"nullable","of":{"kind":"float"}}`:                      "number or null",
		`{"kind":"map","key":{"kind":"string"},"value":{"kind":"bool"}}`: "list of [key, value] pairs, with string keys and true or false values",
		`{"kind":"list","of":{"kind":"nullable","of":{"kind":"int"}}}`:   "list of values (integer or null)",
		`{"kind":"graph"}`: "graph, as one list of neighbors per node",
	} {
		var typ problem.Type
		if err := json.Unmarshal([]byte(in), &typ); err != nil {
			t.Fatal(err)
		}
		if got := typeLabel(typ); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
	for _, topic := range topicOrder {
		if topicLabels[topic] == "" {
			t.Errorf("no label for %s", topic)
		}
	}
}
