package execution

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

func parse[T any](t *testing.T, s string) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestComparators(t *testing.T) {
	const (
		ints  = `{"kind":"list","of":{"kind":"int"}}`
		lists = `{"kind":"list","of":` + ints + `}`
		table = `{"kind":"map","key":{"kind":"string"},"value":{"kind":"float"}}`
	)
	tests := []struct {
		name, comparator, typ, expected, actual string
		want                                    bool
	}{
		{"exact", `{"kind":"exact"}`, ints, `[1,2]`, "2 1 2", true},
		{"exact keeps order", `{"kind":"exact"}`, ints, `[1,2]`, "2 2 1", false},
		{"exact int from float", `{"kind":"exact"}`, `{"kind":"int"}`, `3`, "3.0", true},
		{"exact int with fraction", `{"kind":"exact"}`, `{"kind":"int"}`, `3`, "3.5", false},
		{"exact large long", `{"kind":"exact"}`, `{"kind":"long"}`, `"9007199254740993"`, "9007199254740992", false},
		{"exact negative zero", `{"kind":"exact"}`, `{"kind":"float"}`, `0`, "-0", true},
		{"exact string isn't number", `{"kind":"exact"}`, `{"kind":"list","of":{"kind":"string"}}`, `["a,b"]`, "1 3:a b", false},
		{"map order", `{"kind":"exact"}`, table, `[["a",1],["b",2]]`, "2 1:b 2 1:a 1", true},
		{"map repeated key", `{"kind":"exact"}`, table, `[["a",1],["b",2]]`, "2 1:a 1 1:a 1", false},
		{"unordered", `{"kind":"unordered","depth":1}`, lists, `[[1,2],[3]]`, "2 1 3 2 1 2", true},
		{"unordered depth 1 keeps inner order", `{"kind":"unordered","depth":1}`, lists, `[[1,2],[3]]`, "2 1 3 2 2 1", false},
		{"unordered depth 2", `{"kind":"unordered","depth":2}`, lists, `[[1,2],[3]]`, "2 1 3 2 2 1", true},
		{"unordered counts repeats", `{"kind":"unordered","depth":1}`, ints, `[1,1,2]`, "3 1 2 2", false},
		{"float absolute", `{"kind":"float","tolerance":0.001}`, `{"kind":"float"}`, `0`, "0.0009", true},
		{"float relative", `{"kind":"float","tolerance":0.001}`, `{"kind":"float"}`, `1000000`, "1000500", true},
		{"float too far", `{"kind":"float","tolerance":0.001}`, `{"kind":"float"}`, `1`, "1.01", false},
		{"float nan", `{"kind":"float","tolerance":0.001}`, `{"kind":"float"}`, `1`, "nan", false},
		{"float inf", `{"kind":"float","tolerance":0.001}`, `{"kind":"float"}`, `1`, "inf", false},
		{"float in map", `{"kind":"float","tolerance":0.001}`, table, `[["a",1],["b",2]]`, "2 1:b 2.0001 1:a 1", true},
		{"garbage", `{"kind":"exact"}`, ints, `[1,2]`, "hello", false},
		{"empty", `{"kind":"exact"}`, ints, `[]`, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &problem.Problem{
				Signature:  problem.Signature{Kind: "function", Name: "f", Returns: parse[problem.Type](t, tt.typ)},
				Comparator: parse[problem.Comparator](t, tt.comparator),
			}
			compare, err := newComparator(p)
			if err != nil {
				t.Fatal(err)
			}
			r, err := judge(p, problem.Test{ID: "a", Expected: json.RawMessage(tt.expected)}, protocol.Test{Status: "ok", Output: tt.actual}, compare)
			if err != nil || (r.Verdict == VerdictAccepted) != tt.want {
				t.Errorf("got %+v, %v", r, err)
			}
		})
	}
}

func TestCustomChecker(t *testing.T) {
	RegisterChecker("test-divisor", func(c Check) bool {
		n, _ := c.Args[0].(json.Number).Int64()
		d, _ := c.Actual.(json.Number).Int64()
		return n%d == 0 // A zero panics, which must count as wrong.
	})
	defer delete(checkers, "test-divisor")
	p := &problem.Problem{
		Signature: problem.Signature{
			Kind: "function", Name: "divisor", Returns: problem.Type{Kind: "int"},
			Params: []problem.Param{{Name: "n", Type: problem.Type{Kind: "int"}}},
		},
		Comparator: problem.Comparator{Kind: "custom", Name: "test-divisor"},
	}
	compare, err := newComparator(p)
	if err != nil {
		t.Fatal(err)
	}
	test := problem.Test{ID: "a", Args: []json.RawMessage{json.RawMessage(`12`)}, Expected: json.RawMessage(`2`)}
	for output, want := range map[string]Verdict{"3": VerdictAccepted, "5": VerdictWrongAnswer, "0": VerdictWrongAnswer} {
		if r, err := judge(p, test, protocol.Test{Status: "ok", Output: output}, compare); err != nil || r.Verdict != want {
			t.Errorf("%s: %+v, %v", output, r, err)
		}
	}
	p.Comparator.Name = "nope"
	if _, err := newComparator(p); err == nil {
		t.Error("unknown checker was accepted")
	}
}

func TestDiagnostics(t *testing.T) {
	tests := []struct {
		name, language, output string
		want                   []Diagnostic
	}{
		{"python", "python", "solution.py:3:9: error: SyntaxError: '(' was never closed\n", []Diagnostic{{3, 9, "SyntaxError: '(' was never closed"}}},
		{"typescript", "typescript", "solution.ts(5,10): error TS2322: Type 'string' is bad.\n  Because of this.\ndriver.ts(9,1): error TS1: x\n",
			[]Diagnostic{{5, 10, "TS2322: Type 'string' is bad.\n  Because of this."}}},
		{"typescript signature", "typescript", "driver.ts(9,1): error TS2339: Property 'f' does not exist.\n", []Diagnostic{{0, 0, signatureMessage + "\nTS2339: Property 'f' does not exist."}}},
		{"java", "java", "Solution.java:4: error: cannot find symbol\n        foo();\n        ^\n  symbol:   method foo()\n  location: class Solution\n1 error\n",
			[]Diagnostic{{4, 9, "cannot find symbol\nsymbol:   method foo()\nlocation: class Solution"}}},
		{"java first line", "java", "Solution.java:1: error: ';' expected\n" + protocol.JavaPreamble + "int x\n" + strings.Repeat(" ", len(protocol.JavaPreamble)+5) + "^\n",
			[]Diagnostic{{1, 6, "';' expected"}}},
		{"cpp", "cpp", "solution.cpp: In member function 'int Solution::f()':\nsolution.cpp:7:3: error: expected ';' before 'x'\ndriver.cpp:3:1: error: y\n",
			[]Diagnostic{{7, 3, "expected ';' before 'x'"}}},
		{"cpp library", "cpp", "In file included from /usr/include/x:1:\nsolution.cpp:9:12:   required from here\n/usr/local/include/c++/15.3.0/bits/stl_algo.h:1:2: error: no match for 'operator<'\n",
			[]Diagnostic{{9, 12, "no match for 'operator<'"}}},
		{"javascript", "javascript", "solution.js:2\n  let let = 1;\n      ^^^\n\nSyntaxError: let is disallowed\n    at x\n", []Diagnostic{{2, 7, "SyntaxError: let is disallowed"}}},
		{"other", "cpp", "The compiler ran out of memory.\n", []Diagnostic{{0, 0, "The compiler ran out of memory."}}},
	}
	for _, tt := range tests {
		if got := diagnostics(tt.language, tt.output); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %+v", tt.name, got)
		}
	}
}

func TestSplitError(t *testing.T) {
	f, rest := splitError("debug\n\n\x1eerror 7\nValueError: bad\nsecond line\n\x1e\nat f (line 7)\n")
	if f.line != 7 || f.message != "ValueError: bad\nsecond line" || f.trace != "at f (line 7)" || rest != "debug\n" {
		t.Errorf("got %+v and %q", f, rest)
	}
	if f, rest := splitError("plain"); f != (failure{}) || rest != "plain" {
		t.Errorf("got %+v and %q", f, rest)
	}
}

func echoProblem() *problem.Problem {
	number := problem.Type{Kind: "int"}
	return &problem.Problem{
		Signature:  problem.Signature{Kind: "function", Name: "echo", Params: []problem.Param{{Name: "x", Type: number}}, Returns: number},
		Comparator: problem.Comparator{Kind: "exact"}, Limits: problem.Limits{TimeMS: 1000, MemoryMB: 256},
	}
}

func echoTest(id, visibility, expected string) problem.Test {
	return problem.Test{ID: id, Visibility: visibility, Args: []json.RawMessage{json.RawMessage(`1`)}, Expected: json.RawMessage(expected)}
}

// TestHiddenTestsStayHidden checks that the client shows only the first hidden test that fails.
func TestHiddenTestsStayHidden(t *testing.T) {
	var got protocol.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("missing token")
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		if strings.Contains(string(body), "777") {
			t.Error("an expected output was sent to the sandbox")
		}
		res := protocol.Response{Status: "ok"}
		for range 5 {
			res.Tests = append(res.Tests, protocol.Test{Status: "ok", Output: "1", Stdout: "printed"})
		}
		res.Tests = append(res.Tests, protocol.Test{Status: "time_limit_exceeded"})
		_ = json.NewEncoder(w).Encode(res)
	}))
	defer server.Close()
	tests := []problem.Test{
		echoTest("sample", "sample", "1"), echoTest("custom", "custom", ""), echoTest("passes", "hidden", "1"),
		echoTest("first", "hidden", "777"), echoTest("second", "hidden", "777"), echoTest("slow", "hidden", "777"), echoTest("after", "hidden", "777"),
	}
	r, err := New(server.URL, "secret").RunTests(t.Context(), echoProblem(), "python", "code", tests)
	if err != nil || r.Verdict != VerdictWrongAnswer {
		t.Fatalf("got %+v, %v", r, err)
	}
	want := []TestResult{
		{ID: "sample", Verdict: VerdictAccepted, Input: "x = 1", Expected: "1", Actual: "1", Stdout: "printed"},
		{ID: "custom", Input: "x = 1", Actual: "1", Stdout: "printed"},
		{ID: "passes", Verdict: VerdictAccepted},
		{ID: "first", Verdict: VerdictWrongAnswer, Input: "x = 1", Expected: "777", Actual: "1", Stdout: "printed"},
		{ID: "second", Verdict: VerdictWrongAnswer},
		{ID: "slow", Verdict: VerdictTimeLimitExceeded},
		{ID: "after", Verdict: VerdictNotRun},
	}
	if !reflect.DeepEqual(r.Tests, want) {
		t.Errorf("got %+v", r.Tests)
	}
	if got.Limits.TimeMS != 4000 || got.Limits.MemoryMB != 256 || len(got.Inputs) != 7 {
		t.Errorf("request %+v", got.Limits)
	}
}

func TestSandboxFailures(t *testing.T) {
	status, body := http.StatusOK, `{"status":"internal_error"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer server.Close()
	c := New(server.URL+"/", "secret")
	run := func() (Result, error) {
		return c.RunTests(t.Context(), echoProblem(), "python", "code", []problem.Test{echoTest("a", "sample", "1")})
	}
	for _, text := range []string{body, `{"status":"ok"}`, `{"status":"weird"}`, `{"status":"ok","tests":[{},{}]}`, `not json`, `{"status":"ok","tests":[{"status":"accepted"}]}`} {
		body = text
		if r, err := run(); err == nil || r.Verdict != VerdictInternalError {
			t.Errorf("%s: %+v, %v", text, r, err)
		}
	}
	status = http.StatusTooManyRequests
	if _, err := run(); err != ErrBusy { //nolint:errorlint // The exact value is the contract.
		t.Errorf("error = %v", err)
	}
	if c.Ready(t.Context()) == nil {
		t.Error("a busy sandbox is ready")
	}
}

func TestBatches(t *testing.T) {
	small := make([]string, 450)
	if a, b := batchEnd(small, 0), batchEnd(small, 400); a != 200 || b != 450 {
		t.Errorf("got %d and %d", a, b)
	}
	large := strings.Repeat("a", 10<<20)
	if got := batchEnd([]string{large, large}, 0); got != 1 {
		t.Errorf("got %d", got)
	}
}
