package api

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/backend/internal/store"
	"github.com/evanschofield/interview-prep/internal/problem"
)

var languages = []Language{Python, Java, Cpp, Javascript, Typescript}

func byLanguage(code map[string]string) CodeByLanguage {
	at := func(l Language) *string {
		if c, ok := code[string(l)]; ok {
			return &c
		}
		return nil
	}
	return CodeByLanguage{Python: at(Python), Java: at(Java), Cpp: at(Cpp), Javascript: at(Javascript), Typescript: at(Typescript)}
}

func (s *Server) findProblem(slug string) (*problem.Problem, error) {
	if p := s.Content.Problem(slug); p != nil {
		return p, nil
	}
	return nil, notFound("problem")
}

// problemState returns the stored state, which is all zero for a problem that was never opened.
func (s *Server) problemState(ctx context.Context, id string) (store.ProblemState, error) {
	state, err := s.Store.GetProblemState(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return state, err
}

func status(solved, attempted bool) ProblemStatus {
	switch {
	case solved:
		return ProblemStatusSolved
	case attempted:
		return ProblemStatusAttempted
	}
	return ProblemStatusNotStarted
}

type problemStates struct {
	byID      map[string]store.ProblemState
	attempted map[string]bool
}

func (s *Server) problemStates(ctx context.Context) (problemStates, error) {
	states, err := s.Store.ListProblemStates(ctx)
	if err != nil {
		return problemStates{}, err
	}
	attempted, err := s.Store.ListAttemptedProblems(ctx)
	if err != nil {
		return problemStates{}, err
	}
	out := problemStates{byID: make(map[string]store.ProblemState, len(states)), attempted: make(map[string]bool, len(attempted))}
	for _, st := range states {
		out.byID[st.ProblemID] = st
	}
	for _, id := range attempted {
		out.attempted[id] = true
	}
	return out, nil
}

func (p problemStates) status(id string) ProblemStatus {
	return status(p.byID[id].SolvedAt.Valid, p.attempted[id])
}

// ListProblems implements ServerInterface.
func (s *Server) ListProblems(w http.ResponseWriter, r *http.Request) {
	states, err := s.problemStates(r.Context())
	out := make([]ProblemSummary, len(s.Content.Problems))
	for i, p := range s.Content.Problems {
		out[i] = ProblemSummary{
			Slug: p.Slug, Title: p.Title, Difficulty: Difficulty(p.Difficulty), Topics: p.Topics, Bank: Bank(p.Source.Bank),
			Status: ProblemSummaryStatus(states.status(p.ID)), SolutionsViewed: states.byID[p.ID].SolutionsRevealedAt.Valid,
		}
	}
	s.reply(w, r, out, err)
}

// GetProblem implements ServerInterface.
func (s *Server) GetProblem(w http.ResponseWriter, r *http.Request, slug Slug) {
	out, err := s.problemPage(r.Context(), slug)
	s.reply(w, r, out, err)
}

func (s *Server) problemPage(ctx context.Context, slug string) (*Problem, error) {
	p, err := s.findProblem(slug)
	if err != nil {
		return nil, err
	}
	if err := s.Store.MarkProblemOpened(ctx, store.MarkProblemOpenedParams{ProblemID: p.ID, LastOpenedAt: nullInt(s.now())}); err != nil {
		return nil, err
	}
	state, err := s.problemState(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	attempted, err := s.Store.IsProblemAttempted(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	rows, err := s.Store.ListDrafts(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	drafts := map[string]string{}
	for _, d := range rows {
		drafts[d.Language] = d.Code
	}
	starters := map[string]string{}
	if s.StarterCode != nil {
		for _, l := range languages {
			if starters[string(l)], err = s.StarterCode(p.Signature, string(l)); err != nil {
				return nil, fmt.Errorf("starter code for %s in %s: %w", p.ID, l, err)
			}
		}
	}
	out := &Problem{
		Slug: p.Slug, Title: p.Title, Difficulty: Difficulty(p.Difficulty), Topics: p.Topics, Bank: Bank(p.Source.Bank),
		Status: status(state.SolvedAt.Valid, attempted.Bool), SolutionsViewed: state.SolutionsRevealedAt.Valid,
		Statement: p.Statement, Constraints: p.Constraints, HintLevel: int(state.HintLevel),
		StarterCode: byLanguage(starters), Drafts: byLanguage(drafts),
		SolutionLanguages: []Language{}, Examples: []exampleView{}, Params: []paramView{},
	}
	tests := map[string]problem.Test{}
	for _, t := range p.Tests {
		tests[t.ID] = t
	}
	for _, e := range p.Examples {
		input, output := showTest(p.Signature, tests[e.TestID])
		out.Examples = append(out.Examples, exampleView{TestId: e.TestID, Input: input, Output: output, Explanation: optional(e.Explanation)})
	}
	for _, param := range p.Signature.Params {
		out.Params = append(out.Params, paramView{Name: param.Name, TypeLabel: typeLabel(param.Type)})
	}
	for _, l := range languages {
		for _, sol := range p.Solutions {
			if sol.Code[string(l)] != "" {
				out.SolutionLanguages = append(out.SolutionLanguages, l)
				break
			}
		}
	}
	return out, nil
}

func nullInt(v int64) sql.NullInt64 { return sql.NullInt64{Int64: v, Valid: true} }

// SaveDraft implements ServerInterface.
func (s *Server) SaveDraft(w http.ResponseWriter, r *http.Request, slug Slug, language Language) {
	p, err := s.findProblem(slug)
	body, bodyErr := decode[SaveDraftJSONBody](r)
	if err = cmp.Or(err, bodyErr); err == nil {
		err = s.Store.UpsertDraft(r.Context(), store.UpsertDraftParams{
			ProblemID: p.ID, Language: string(language), Code: body.Code, UpdatedAt: s.now(),
		})
	}
	s.finish(w, r, http.StatusNoContent, err)
}

// ResetDraft implements ServerInterface.
func (s *Server) ResetDraft(w http.ResponseWriter, r *http.Request, slug Slug, language Language) {
	p, err := s.findProblem(slug)
	if err == nil {
		err = s.Store.DeleteDraft(r.Context(), store.DeleteDraftParams{ProblemID: p.ID, Language: string(language)})
	}
	s.finish(w, r, http.StatusNoContent, err)
}

// RunCode implements ServerInterface.
func (s *Server) RunCode(w http.ResponseWriter, r *http.Request, slug Slug) {
	slow(w)
	out, err := s.run(r, slug)
	s.reply(w, r, out, err)
}

func (s *Server) run(r *http.Request, slug string) (*RunResult, error) {
	p, err := s.findProblem(slug)
	if err != nil {
		return nil, err
	}
	body, err := decode[RunRequest](r)
	if err != nil {
		return nil, err
	}
	tests := samples(p)
	for i, text := range body.CustomInputs {
		t, err := customTest(p.Signature, text)
		if err != nil {
			return nil, badRequest("invalid_custom_input", fmt.Sprintf("Custom input %d: %v.", i+1, err))
		}
		t.ID = fmt.Sprintf("custom-%d", i+1)
		tests = append(tests, t)
	}
	result, err := s.runTests(r.Context(), p, string(body.Language), body.Code, tests)
	if err != nil {
		return nil, err
	}
	return runResult(tests, result), nil
}

func samples(p *problem.Problem) []problem.Test {
	var out []problem.Test
	for _, t := range p.Tests {
		if t.Visibility == "sample" {
			out = append(out, t)
		}
	}
	return out
}

// customTest parses a custom input: a JSON array with one value per parameter, or for a class
// {"constructor_args": [...], "calls": [{"method": "...", "args": [...]}]}.
func customTest(sig problem.Signature, text string) (problem.Test, error) {
	t := problem.Test{Visibility: "custom"}
	if sig.Kind != "class" {
		if err := json.Unmarshal([]byte(text), &t.Args); err != nil {
			return t, errors.New("enter a JSON list with one value per parameter")
		}
		_, err := problem.EncodeArgs(sig.Params, t.Args)
		return t, err
	}
	var in struct {
		ConstructorArgs []json.RawMessage `json:"constructor_args"`
		Calls           []problem.Call    `json:"calls"`
	}
	if err := json.Unmarshal([]byte(text), &in); err != nil {
		return t, errors.New("enter a JSON object with constructor_args and calls")
	}
	if _, err := problem.EncodeArgs(sig.Constructor, in.ConstructorArgs); err != nil {
		return t, fmt.Errorf("constructor: %w", err)
	}
	if len(in.Calls) == 0 || len(in.Calls) > 1000 {
		return t, errors.New("enter 1 to 1000 calls")
	}
	methods := map[string]problem.Method{}
	for _, m := range sig.Methods {
		methods[m.Name] = m
	}
	for i := range in.Calls {
		m, ok := methods[in.Calls[i].Method]
		if !ok {
			return t, fmt.Errorf("call %d has an unknown method", i+1)
		}
		if _, err := problem.EncodeArgs(m.Params, in.Calls[i].Args); err != nil {
			return t, fmt.Errorf("call %d: %w", i+1, err)
		}
		in.Calls[i].Expected = nil
	}
	t.ConstructorArgs, t.Calls = in.ConstructorArgs, in.Calls
	return t, nil
}

// runTests runs code and hides what a hidden test would give away. The result is also kept for the tutor.
func (s *Server) runTests(ctx context.Context, p *problem.Problem, language, code string, tests []problem.Test) (execution.Result, error) {
	// The sandbox counts bytes, and the contract counts characters.
	if len(code) > 1<<16 {
		return execution.Result{}, badRequest("code_too_large", "The code is larger than 64 KiB.")
	}
	epoch := s.currentEpoch()
	runCtx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	result, err := s.Runner.RunTests(runCtx, p, language, code, tests)
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if err != nil {
		// The message may quote the program, so only the type is logged.
		s.log.Warn("sandbox failed", "problem", p.ID, "error_type", fmt.Sprintf("%T", err))
		return result, errSandbox
	}
	result = hideTests(tests, result)
	return result, s.ifCurrent(epoch, func() error {
		s.runs.set(p.ID, language, result)
		return nil
	})
}

// hideTests keeps the details of samples, custom inputs and the first failing hidden test. It adds tests that didn't run.
func hideTests(tests []problem.Test, result execution.Result) execution.Result {
	out := result
	out.Tests = make([]execution.TestResult, len(tests))
	shown := false
	for i, t := range tests {
		res := execution.TestResult{Verdict: execution.VerdictNotRun}
		if i < len(result.Tests) {
			res = result.Tests[i]
		}
		res.ID = t.ID
		if t.Visibility == "hidden" {
			failed := res.Verdict != execution.VerdictAccepted && res.Verdict != execution.VerdictNotRun
			if !failed || shown {
				res = execution.TestResult{ID: t.ID, Verdict: res.Verdict, TimeMS: res.TimeMS}
			}
			shown = shown || failed
		}
		out.Tests[i] = res
	}
	return out
}

func runResult(tests []problem.Test, result execution.Result) *RunResult {
	out := &RunResult{Verdict: Verdict(result.Verdict), Tests: []TestResult{}}
	if len(result.Diagnostics) > 0 {
		out.Diagnostics = &[]diagnosticView{}
		for _, d := range result.Diagnostics {
			*out.Diagnostics = append(*out.Diagnostics, diagnosticView{Line: optional(d.Line), Column: optional(d.Column), Message: d.Message})
		}
	}
	for i, t := range tests {
		res := result.Tests[i]
		if t.Visibility != "custom" {
			out.TotalCount++
			if res.Verdict == execution.VerdictAccepted {
				out.PassedCount++
			}
		}
		if result.Verdict != execution.VerdictCompileError {
			out.Tests = append(out.Tests, testResult(t.Visibility, res))
		}
	}
	return out
}

func testResult(kind string, res execution.TestResult) TestResult {
	out := TestResult{Id: res.ID, Kind: TestResultKind(kind)}
	if res.Verdict == execution.VerdictInternalError {
		res.Verdict = execution.VerdictNotRun // The contract has internal_error for the whole run only.
	}
	if res.Verdict != "" {
		out.Verdict = ptr(TestResultVerdict(res.Verdict))
	}
	if res.Verdict == execution.VerdictNotRun {
		return out
	}
	out.TimeMs = ptr(float32(res.TimeMS))
	if res.Input == "" && kind == "hidden" {
		return out
	}
	out.Input, out.Stdout = &res.Input, &res.Stdout
	if res.StdoutTruncated {
		out.StdoutTruncated = ptr(true)
	}
	// An empty string is a possible output, so these depend on the outcome and not on the value.
	if kind != "custom" {
		out.Expected = &res.Expected
	}
	if res.Verdict == "" || res.Verdict == execution.VerdictAccepted || res.Verdict == execution.VerdictWrongAnswer {
		out.Actual = &res.Actual
	}
	if res.ErrorMessage != "" {
		out.Error = &errorView{Line: optional(res.ErrorLine), Message: res.ErrorMessage, Trace: optional(res.ErrorTrace)}
	}
	return out
}

// SubmitCode implements ServerInterface.
func (s *Server) SubmitCode(w http.ResponseWriter, r *http.Request, slug Slug) {
	slow(w)
	out, err := s.submit(r, slug)
	s.reply(w, r, out, err)
}

type submitResponse struct {
	Submission Submission `json:"submission"`
	Result     *RunResult `json:"result"`
}

func (s *Server) submit(r *http.Request, slug string) (*submitResponse, error) {
	p, err := s.findProblem(slug)
	if err != nil {
		return nil, err
	}
	body, err := decode[CodeRequest](r)
	if err != nil {
		return nil, err
	}
	epoch := s.currentEpoch()
	result, err := s.runTests(r.Context(), p, string(body.Language), body.Code, p.Tests)
	if err != nil {
		return nil, err
	}
	out := runResult(p.Tests, result)
	total := 0.0
	for _, t := range result.Tests {
		total += t.TimeMS
	}
	row := store.InsertSubmissionParams{
		ProblemID: p.ID, Language: string(body.Language), Code: body.Code, Verdict: string(result.Verdict),
		PassedCount: int64(out.PassedCount), TotalCount: int64(out.TotalCount), CreatedAt: s.now(),
	}
	if len(out.Tests) > 0 {
		row.RuntimeMs = nullInt(int64(math.Round(total)))
	}
	var id int64
	err = s.ifCurrent(epoch, func() error {
		// A submission that finished is worth keeping even if the browser has just left.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Second)
		defer cancel()
		return s.Store.Tx(ctx, func(q *store.Queries) (err error) {
			if id, err = q.InsertSubmission(ctx, row); err != nil {
				return err
			}
			// Solving unlocks the solutions for the tutor, so the count is checked as well as the verdict.
			if result.Verdict == execution.VerdictAccepted && out.PassedCount == out.TotalCount {
				return q.MarkProblemSolved(ctx, store.MarkProblemSolvedParams{ProblemID: p.ID, SolvedAt: nullInt(row.CreatedAt)})
			}
			return nil
		})
	})
	return &submitResponse{Result: out, Submission: submission(store.Submission{
		ID: id, Language: row.Language, Code: row.Code, Verdict: row.Verdict, PassedCount: row.PassedCount,
		TotalCount: row.TotalCount, RuntimeMs: row.RuntimeMs, CreatedAt: row.CreatedAt,
	})}, err
}

func submission(row store.Submission) Submission {
	out := Submission{
		Id: int(row.ID), Language: Language(row.Language), Code: row.Code, Verdict: Verdict(row.Verdict),
		PassedCount: int(row.PassedCount), TotalCount: int(row.TotalCount), CreatedAt: row.CreatedAt,
	}
	if row.RuntimeMs.Valid {
		out.RuntimeMs = ptr(int(row.RuntimeMs.Int64))
	}
	return out
}

// ListSubmissions implements ServerInterface.
func (s *Server) ListSubmissions(w http.ResponseWriter, r *http.Request, slug Slug) {
	p, err := s.findProblem(slug)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	rows, err := s.Store.ListSubmissions(r.Context(), p.ID)
	out := make([]Submission, len(rows))
	for i, row := range rows {
		out[i] = submission(row)
	}
	s.reply(w, r, out, err)
}

// GetSolutions implements ServerInterface.
func (s *Server) GetSolutions(w http.ResponseWriter, r *http.Request, slug Slug) {
	out, err := s.solutions(r.Context(), slug)
	s.reply(w, r, out, err)
}

func (s *Server) solutions(ctx context.Context, slug string) ([]Solution, error) {
	p, err := s.findProblem(slug)
	if err != nil {
		return nil, err
	}
	state, err := s.problemState(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if !state.SolutionsRevealedAt.Valid {
		return nil, &apiError{http.StatusForbidden, "solutions_locked", "Confirm that you want to view the solutions first."}
	}
	out := make([]Solution, len(p.Solutions))
	for i, sol := range p.Solutions {
		out[i] = Solution{
			Name: sol.Name, Explanation: sol.Explanation, TimeComplexity: sol.TimeComplexity,
			SpaceComplexity: sol.SpaceComplexity, TradeOffs: sol.TradeOffs, Code: byLanguage(sol.Code),
		}
	}
	return out, nil
}

// RevealSolutions implements ServerInterface.
func (s *Server) RevealSolutions(w http.ResponseWriter, r *http.Request, slug Slug) {
	p, err := s.findProblem(slug)
	if err == nil {
		err = s.Store.MarkSolutionsRevealed(r.Context(), store.MarkSolutionsRevealedParams{ProblemID: p.ID, SolutionsRevealedAt: nullInt(s.now())})
	}
	s.finish(w, r, http.StatusNoContent, err)
}

// RunSnippet implements ServerInterface.
func (s *Server) RunSnippet(w http.ResponseWriter, r *http.Request) {
	slow(w)
	out, err := s.snippet(r)
	s.reply(w, r, out, err)
}

func (s *Server) snippet(r *http.Request) (*SnippetResult, error) {
	body, err := decode[CodeRequest](r)
	if err != nil {
		return nil, err
	}
	if len(body.Code) > 1<<16 {
		return nil, badRequest("code_too_large", "The code is larger than 64 KiB.")
	}
	ctx, cancel := context.WithTimeout(r.Context(), runTimeout)
	defer cancel()
	res, err := s.Runner.RunSnippet(ctx, string(body.Language), body.Code)
	if r.Context().Err() != nil {
		return nil, r.Context().Err()
	}
	if err != nil {
		s.log.Warn("sandbox failed", "error_type", fmt.Sprintf("%T", err))
		return nil, errSandbox
	}
	return &SnippetResult{Status: SnippetResultStatus(res.Status), Stdout: res.Stdout, Stderr: res.Stderr, TimeMs: ptr(float32(res.TimeMS))}, nil
}

// lastRuns remembers the latest result for recently used problems, so that the tutor can refer to it.
type lastRuns struct {
	mu   sync.Mutex
	runs map[string]lastRun
}

type lastRun struct {
	language string
	result   execution.Result
	at       time.Time
}

func (l *lastRuns) set(problemID, language string, result execution.Result) {
	const maxRuns = 16
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.runs == nil {
		l.runs = map[string]lastRun{}
	}
	if _, ok := l.runs[problemID]; !ok && len(l.runs) >= maxRuns {
		oldest := ""
		for id, run := range l.runs {
			if oldest == "" || run.at.Before(l.runs[oldest].at) {
				oldest = id
			}
		}
		delete(l.runs, oldest)
	}
	l.runs[problemID] = lastRun{language, result, time.Now()}
}

func (l *lastRuns) get(problemID, language string) *execution.Result {
	l.mu.Lock()
	defer l.mu.Unlock()
	if run, ok := l.runs[problemID]; ok && run.language == language {
		return &run.result
	}
	return nil
}

func (l *lastRuns) clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.runs = nil
}
