package execution

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

// ErrBusy means that too many submissions are waiting. The user can try again shortly.
var ErrBusy = errors.New("the sandbox is busy")

const (
	snippetTimeMS   = 10_000
	snippetMemoryMB = 256
	// maxResponseBytes bounds what a broken manager could make the backend hold.
	maxResponseBytes = 256 << 20
)

// timeMultipliers are the defaults from docs/reference/driver-protocol.md. Four typical loops took 1.6 to 5.6 times as
// long as C++ in Java, 2.2 to 5.3 times in JavaScript and 8 to 60 times in Python. The factors are smaller on purpose:
// a limit leaves far more room than that for the intended solution, and larger factors would let slow algorithms pass.
var timeMultipliers = map[string]float64{"python": 4, "java": 2, "cpp": 1, "javascript": 2, "typescript": 2}

// Client runs code through sandbox-manager. It implements Runner and is safe for concurrent use.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

var _ Runner = (*Client)(nil)

// New returns a client for the manager at baseURL, such as http://sandbox-manager:8090.
func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		// Requests have no fixed timeout, because they can wait in a queue. The caller's context limits them.
		// The transport has no proxy, so that the token can't reach one.
		http: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 8, IdleConnTimeout: time.Minute}},
	}
}

// Ready returns nil when the sandbox can accept work.
func (c *Client) Ready(ctx context.Context) error {
	return c.call(ctx, http.MethodGet, "/v1/ready", nil, &struct{}{})
}

func (c *Client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("reach the sandbox: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	reader := io.LimitReader(res.Body, maxResponseBytes)
	if res.StatusCode == http.StatusTooManyRequests {
		return ErrBusy
	}
	if res.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(reader, 64<<10)).Decode(&e)
		return fmt.Errorf("sandbox returned status %d: %s", res.StatusCode, e.Error)
	}
	if err := json.NewDecoder(reader).Decode(out); err != nil {
		return fmt.Errorf("read the sandbox's response: %w", err)
	}
	return nil
}

func (c *Client) execute(ctx context.Context, r protocol.Request) (protocol.Response, error) {
	var out protocol.Response
	if err := r.Validate(); err != nil {
		return out, err
	}
	if err := c.call(ctx, http.MethodPost, "/v1/execute", r, &out); err != nil {
		return out, err
	}
	if out.Status == protocol.StatusInternalError {
		return out, errors.New("the sandbox failed to run the code")
	}
	if out.Status != protocol.StatusOK && out.Status != protocol.StatusCompileError {
		return out, fmt.Errorf("the sandbox returned an unknown status %.40q", out.Status)
	}
	if len(out.Tests) > len(r.Inputs) || (out.Status == protocol.StatusOK && len(out.Tests) == 0) {
		return out, errors.New("the sandbox returned the wrong number of results")
	}
	return out, nil
}

// RunSnippet runs a complete program without input. Compiler errors are in Stderr.
func (c *Client) RunSnippet(ctx context.Context, language, code string) (SnippetResult, error) {
	res, err := c.execute(ctx, protocol.Request{
		Language: language, Source: code, Inputs: []string{""},
		Limits: protocol.Limits{TimeMS: snippetTimeMS, MemoryMB: snippetMemoryMB},
	})
	if err != nil {
		return SnippetResult{Status: string(VerdictInternalError)}, err
	}
	if res.Status == protocol.StatusCompileError {
		return SnippetResult{Status: string(VerdictCompileError), Stderr: res.CompileOutput}, nil
	}
	t := res.Tests[0]
	return SnippetResult{Status: t.Status, Stdout: marked(t.Stdout, t.StdoutTruncated), Stderr: marked(t.Stderr, t.StderrTruncated), TimeMS: t.TimeMS}, nil
}

func marked(s string, truncated bool) string {
	if truncated {
		return s + "\n[output shortened]\n"
	}
	return s
}

// RunTests runs code against tests and judges each result. When the sandbox fails, it returns an error together with
// a Result whose verdict is internal_error.
func (c *Client) RunTests(ctx context.Context, p *problem.Problem, language, code string, tests []problem.Test) (Result, error) {
	result, err := c.runTests(ctx, p, language, code, tests)
	if err != nil {
		return Result{Verdict: VerdictInternalError}, err
	}
	return result, nil
}

func (c *Client) runTests(ctx context.Context, p *problem.Problem, language, code string, tests []problem.Test) (Result, error) {
	if len(tests) == 0 {
		return Result{}, errors.New("no tests to run")
	}
	compare, err := newComparator(p)
	if err != nil {
		return Result{}, err
	}
	driver, err := problem.Driver(p.Signature, language)
	if err != nil {
		return Result{}, err
	}
	inputs := make([]string, len(tests))
	for i, t := range tests {
		if inputs[i], err = problem.EncodeInput(p.Signature, t); err != nil {
			return Result{}, fmt.Errorf("test %s: %w", t.ID, err)
		}
	}
	request := protocol.Request{Language: language, Source: code, Driver: driver, Limits: limits(p.Limits, language)}

	result := Result{Tests: make([]TestResult, len(tests))}
	for i, t := range tests {
		result.Tests[i] = TestResult{ID: t.ID, Verdict: VerdictNotRun}
	}
	shownHidden := false
	for start := 0; start < len(tests); {
		end := batchEnd(inputs, start)
		request.Inputs = inputs[start:end]
		res, err := c.execute(ctx, request)
		if err != nil {
			return Result{}, err
		}
		if res.Status == protocol.StatusCompileError {
			result.Verdict = VerdictCompileError
			result.Diagnostics = diagnostics(language, res.CompileOutput)
			return result, nil
		}
		for i, raw := range res.Tests {
			t := tests[start+i]
			r, err := judge(p, t, raw, compare)
			if err != nil {
				return Result{}, fmt.Errorf("test %s: %w", t.ID, err)
			}
			if t.Visibility == "hidden" {
				// The API shows one failed hidden test, so that the user can learn from it but can't collect them all.
				if r.Verdict == VerdictAccepted || shownHidden {
					r = TestResult{ID: r.ID, Verdict: r.Verdict, TimeMS: r.TimeMS}
				} else {
					shownHidden = true
				}
			}
			result.Tests[start+i] = r
		}
		if len(res.Tests) < end-start || stops(res.Tests[len(res.Tests)-1].Status) {
			break
		}
		start = end
	}
	result.Verdict = overall(result.Tests)
	return result, nil
}

// stops reports whether the runner ends the run after a test with this status.
func stops(status string) bool {
	return status != protocol.StatusOK && status != protocol.StatusRuntimeError
}

// batchEnd returns how many tests fit in one request, starting at start.
func batchEnd(inputs []string, start int) int {
	size := 0
	for i := start; i < len(inputs); i++ {
		size += len(inputs[i])
		if i > start && (i-start >= protocol.MaxInputs || size > protocol.MaxInputBytes) {
			return i
		}
	}
	return len(inputs)
}

func limits(l problem.Limits, language string) protocol.Limits {
	multiplier := timeMultipliers[language]
	if m, ok := l.TimeMultiplier[language]; ok {
		multiplier = m
	}
	ms := int(math.Round(float64(l.TimeMS) * multiplier))
	return protocol.Limits{
		TimeMS:   min(max(ms, protocol.MinTimeMS), protocol.MaxTimeMS),
		MemoryMB: min(max(l.MemoryMB, protocol.MinMemoryMB), protocol.MaxMemoryMB),
	}
}

// overall returns the first failure. Tests that didn't run always follow the failure that stopped them.
func overall(tests []TestResult) Verdict {
	for _, t := range tests {
		if t.Verdict != VerdictAccepted && t.Verdict != "" {
			return t.Verdict
		}
	}
	return VerdictAccepted
}
