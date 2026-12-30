// Package execution runs user code through sandbox-manager and judges the results.
//
// The types in this file are the contract with the API and tutor packages. Changing them needs the lead's approval.
package execution

import (
	"context"

	"github.com/evanschofield/interview-prep/internal/problem"
)

// Verdict is an outcome from the API contract, such as "accepted" or "wrong_answer".
type Verdict string

// Verdicts for a run or a test. VerdictNotRun applies to tests only.
const (
	VerdictAccepted            Verdict = "accepted"
	VerdictWrongAnswer         Verdict = "wrong_answer"
	VerdictCompileError        Verdict = "compile_error"
	VerdictRuntimeError        Verdict = "runtime_error"
	VerdictTimeLimitExceeded   Verdict = "time_limit_exceeded"
	VerdictMemoryLimitExceeded Verdict = "memory_limit_exceeded"
	VerdictOutputLimitExceeded Verdict = "output_limit_exceeded"
	VerdictInternalError       Verdict = "internal_error"
	VerdictNotRun              Verdict = "not_run"
)

// Diagnostic is a compile or type error on the user's own line. Line is 0 when unknown.
type Diagnostic struct {
	Line    int
	Column  int
	Message string
}

// TestResult is the judged outcome of one test. Values are formatted for display.
// Verdict is empty for a custom input that ran, because it has no expected output.
type TestResult struct {
	ID              string
	Verdict         Verdict
	TimeMS          float64
	Input           string
	Expected        string
	Actual          string
	Stdout          string
	StdoutTruncated bool
	ErrorMessage    string
	ErrorLine       int
	ErrorTrace      string
}

// Result is the judged outcome of one run. Tests has one entry per requested test, in order.
type Result struct {
	Verdict     Verdict
	Diagnostics []Diagnostic
	Tests       []TestResult
}

// SnippetResult is the output of a lesson example. Status is "ok" or a failure verdict.
type SnippetResult struct {
	Status string
	Stdout string
	Stderr string
	TimeMS float64
}

// Runner runs code. Errors mean that the sandbox failed, never that the user's code did.
type Runner interface {
	// RunTests runs code against tests, which may be samples, hidden tests or custom inputs without an expected value.
	RunTests(ctx context.Context, p *problem.Problem, language, code string, tests []problem.Test) (Result, error)
	// RunSnippet runs a complete program without input.
	RunSnippet(ctx context.Context, language, code string) (SnippetResult, error)
	// Ready returns nil when the sandbox can accept work.
	Ready(ctx context.Context) error
}
