package execution

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

// maxShownBytes limits each displayed input, expected and actual value.
const maxShownBytes = 4000

// Check is what a custom checker sees. Values have the form that problem.Decode returns, and Actual is untrusted.
// For a class problem, Args is empty, and Expected and Actual are []any with one item per call in Test.Calls.
type Check struct {
	Test             problem.Test
	Args             []any
	Expected, Actual any
}

// checkers holds the custom checkers that problems can name in comparator.name.
var checkers = map[string]func(Check) bool{}

// RegisterChecker adds a custom checker for problems with several valid answers. Call it from an init function.
// It panics if the name is taken.
func RegisterChecker(name string, check func(Check) bool) {
	if _, taken := checkers[name]; taken {
		panic("checker " + name + " is registered twice")
	}
	checkers[name] = check
}

// HasChecker reports whether a custom checker with this name exists.
func HasChecker(name string) bool { return checkers[name] != nil }

type comparator func(sig problem.Signature, t problem.Test, expected, actual any) (bool, error)

func newComparator(p *problem.Problem) (comparator, error) {
	c := p.Comparator
	// Values of a class are compared one call at a time, so that depth means the depth within one result.
	each := func(equal func(a, b any) bool) comparator {
		return func(sig problem.Signature, _ problem.Test, expected, actual any) (bool, error) {
			if sig.Kind != "class" {
				return equal(expected, actual), nil
			}
			e, a := expected.([]any), actual.([]any)
			return slices.EqualFunc(e, a, equal), nil
		}
	}
	switch c.Kind {
	case "exact":
		return each(func(e, a any) bool { return canonical(e, 0) == canonical(a, 0) }), nil
	case "unordered":
		return each(func(e, a any) bool { return canonical(e, c.Depth) == canonical(a, c.Depth) }), nil
	case "float":
		return each(func(e, a any) bool { return near(e, a, c.Tolerance) }), nil
	case "custom":
		check, ok := checkers[c.Name]
		if !ok {
			return nil, fmt.Errorf("unknown checker %q", c.Name)
		}
		return func(sig problem.Signature, t problem.Test, expected, actual any) (ok bool, err error) {
			args, err := decodedArgs(sig, t)
			if err != nil {
				return false, err
			}
			defer func() {
				// A checker can trip over an output it didn't foresee. Such an output isn't a valid answer.
				if recover() != nil {
					ok = false
				}
			}()
			return check(Check{Test: t, Args: args, Expected: expected, Actual: actual}), nil
		}, nil
	default:
		return nil, fmt.Errorf("unknown comparator %q", c.Kind)
	}
}

func decodedArgs(sig problem.Signature, t problem.Test) ([]any, error) {
	raw := t.Args
	if t.Generator != nil {
		var err error
		if raw, err = problem.Generate(*t.Generator); err != nil {
			return nil, err
		}
	}
	args := make([]any, len(raw))
	for i, r := range raw {
		var err error
		if args[i], err = problem.DecodeJSON(sig.Params[i].Type, r); err != nil {
			return nil, err
		}
	}
	return args, nil
}

// canonical returns a text that is equal for equal values. The order of maps never matters, and the order of lists
// doesn't matter in the outer levels given by depth.
func canonical(v any, depth int) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case json.Number:
		return canonicalNumber(x.String())
	case string:
		return strconv.Quote(x)
	case []any:
		items := make([]string, len(x))
		for i, item := range x {
			items[i] = canonical(item, depth-1)
		}
		if depth > 0 {
			slices.Sort(items)
		}
		return "[" + strings.Join(items, ",") + "]"
	case []problem.Pair:
		items := make([]string, len(x))
		for i, pair := range x {
			items[i] = canonical(pair.Key, 0) + ":" + canonical(pair.Value, depth-1)
		}
		slices.Sort(items)
		return "{" + strings.Join(items, ",") + "}"
	default:
		return fmt.Sprint(x)
	}
}

func canonicalNumber(text string) string {
	if _, err := strconv.ParseInt(text, 10, 64); err == nil {
		return strings.TrimPrefix(strings.Replace(text, "-0", "0", 1), "+")
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return text
	}
	// A whole number has the same text whether a program returned 3 or 3.0.
	if f == math.Trunc(f) && math.Abs(f) < 1<<63 {
		i, _ := big.NewFloat(f).Int(nil)
		return i.String()
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// near compares numbers with a tolerance and everything else exactly.
func near(e, a any, tolerance float64) bool {
	switch x := e.(type) {
	case json.Number:
		y, ok := a.(json.Number)
		if !ok {
			return false
		}
		if canonicalNumber(x.String()) == canonicalNumber(y.String()) {
			return true
		}
		want, err1 := x.Float64()
		got, err2 := y.Float64()
		if err1 != nil || err2 != nil || math.IsInf(got, 0) {
			return false
		}
		difference := math.Abs(want - got)
		return difference <= tolerance || difference <= tolerance*math.Abs(want)
	case []any:
		y, ok := a.([]any)
		return ok && slices.EqualFunc(x, y, func(p, q any) bool { return near(p, q, tolerance) })
	case []problem.Pair:
		y, ok := a.([]problem.Pair)
		if !ok || len(x) != len(y) {
			return false
		}
		values := make(map[string]any, len(y))
		for _, pair := range y {
			values[canonical(pair.Key, 0)] = pair.Value
		}
		for _, pair := range x {
			value, found := values[canonical(pair.Key, 0)]
			if !found || !near(pair.Value, value, tolerance) {
				return false
			}
		}
		return true
	default:
		return canonical(e, 0) == canonical(a, 0)
	}
}

// judge turns one raw result into a verdict and fills every field. The caller hides what the user must not see.
func judge(p *problem.Problem, t problem.Test, raw protocol.Test, compare comparator) (TestResult, error) {
	r := TestResult{ID: t.ID, TimeMS: raw.TimeMS, StdoutTruncated: raw.StdoutTruncated}
	expected, known, err := problem.ExpectedValue(p.Signature, t)
	if err != nil {
		return r, err
	}
	if r.Input, err = problem.FormatInput(p.Signature, t, maxShownBytes); err != nil {
		return r, err
	}
	if known {
		r.Expected = problem.FormatResult(p.Signature, expected, maxShownBytes)
	}
	failure, stderr := splitError(raw.Stderr)
	r.Stdout = joinOutput(raw.Stdout, stderr)

	switch raw.Status {
	case protocol.StatusOK:
	case protocol.StatusRuntimeError:
		r.Verdict = VerdictRuntimeError
		r.ErrorMessage, r.ErrorLine, r.ErrorTrace = failure.message, failure.line, failure.trace
		if r.ErrorMessage == "" {
			r.ErrorMessage = "The program ended unexpectedly."
		}
		return r, nil
	case protocol.StatusTimeLimitExceeded, protocol.StatusMemoryLimitExceeded, protocol.StatusOutputLimitExceeded:
		r.Verdict = Verdict(raw.Status)
		return r, nil
	default:
		return r, fmt.Errorf("the sandbox returned an unknown test status %.40q", raw.Status)
	}

	var actual any
	if p.Signature.Kind == "class" {
		actual, err = problem.DecodeCalls(p.Signature, t.Calls, raw.Output)
	} else {
		actual, err = problem.Decode(p.Signature.Returns, raw.Output)
	}
	if err != nil {
		// Only a program that writes to the result channel itself gets here.
		r.Verdict = VerdictWrongAnswer
		r.Actual = "(not a valid value)"
		return r, nil
	}
	r.Actual = problem.FormatResult(p.Signature, actual, maxShownBytes)
	if !known {
		return r, nil
	}
	ok, err := compare(p.Signature, t, expected, actual)
	if err != nil {
		return r, err
	}
	r.Verdict = VerdictWrongAnswer
	if ok {
		r.Verdict = VerdictAccepted
	}
	return r, nil
}

type failure struct {
	message, trace string
	line           int
}

// splitError separates the error block of a driver from what the user's program wrote to stderr.
func splitError(stderr string) (failure, string) {
	start := strings.LastIndex(stderr, protocol.ErrorMark+"error ")
	if start < 0 {
		return failure{}, stderr
	}
	before := strings.TrimSuffix(stderr[:start], "\n")
	head, rest, _ := strings.Cut(stderr[start+len(protocol.ErrorMark+"error "):], "\n")
	message, trace, _ := strings.Cut(rest, "\n"+protocol.ErrorMark+"\n")
	line, err := strconv.Atoi(head)
	if err != nil || line < 0 {
		line = 0
	}
	return failure{message: strings.TrimSpace(message), trace: strings.TrimSpace(trace), line: line}, before
}

func joinOutput(stdout, stderr string) string {
	if strings.TrimSpace(stderr) == "" {
		return stdout
	}
	if stdout != "" && !strings.HasSuffix(stdout, "\n") {
		stdout += "\n"
	}
	return stdout + stderr
}
