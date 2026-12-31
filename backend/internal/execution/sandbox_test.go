//go:build sandbox

package execution

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/sandbox/sandboxtest"
)

var manager = sandboxtest.New("execution-test", "18092")

func TestMain(m *testing.M) { os.Exit(manager.Main(m)) }

func client() *Client { return New(manager.URL, manager.Token) }

func raw(values ...string) []json.RawMessage {
	out := make([]json.RawMessage, len(values))
	for i, v := range values {
		out[i] = json.RawMessage(v)
	}
	return out
}

// roundTrips lists JSON values for every kind and for the nestings that map to a special type in some language.
var roundTrips = []struct {
	typ    string
	values []string
}{
	{`{"kind":"int"}`, []string{`0`, `-1`, `2147483647`, `-2147483648`}},
	{`{"kind":"long"}`, []string{`5`, `"9223372036854775807"`, `"-9223372036854775808"`, `"9007199254740993"`}},
	{`{"kind":"float"}`, []string{`0`, `0.1`, `-2.5`, `1e300`, `5e-324`, `1e21`, `123456789.125`, `3`}},
	{`{"kind":"bool"}`, []string{`true`, `false`}},
	{`{"kind":"string"}`, []string{`""`, `"a b"`, `" 3:x \n\t\r\\\"' "`, `"héllo 🎉 日本"`, `"\u0000\u001e"`, `"%s ${x} \\n"`}},
	{`{"kind":"list","of":{"kind":"int"}}`, []string{`[]`, `[1,-2,3]`}},
	{`{"kind":"list","of":{"kind":"long"}}`, []string{`[]`, `[1,"9007199254740993"]`}},
	{`{"kind":"list","of":{"kind":"float"}}`, []string{`[]`, `[0.5,-1e-9]`}},
	{`{"kind":"list","of":{"kind":"bool"}}`, []string{`[]`, `[true,false,true]`}},
	{`{"kind":"list","of":{"kind":"string"}}`, []string{`[]`, `["","a b","1:"]`}},
	{`{"kind":"list","of":{"kind":"list","of":{"kind":"int"}}}`, []string{`[]`, `[[]]`, `[[1,2],[],[3]]`}},
	{`{"kind":"list","of":{"kind":"list","of":{"kind":"long"}}}`, []string{`[[1],[]]`}},
	{`{"kind":"list","of":{"kind":"list","of":{"kind":"string"}}}`, []string{`[["a","b c"],[]]`}},
	{`{"kind":"list","of":{"kind":"list","of":{"kind":"list","of":{"kind":"int"}}}}`, []string{`[[[1],[2,3]],[]]`}},
	{`{"kind":"nullable","of":{"kind":"int"}}`, []string{`null`, `0`, `7`}},
	{`{"kind":"nullable","of":{"kind":"string"}}`, []string{`null`, `""`, `"null"`}},
	{`{"kind":"nullable","of":{"kind":"list","of":{"kind":"int"}}}`, []string{`null`, `[]`, `[1]`}},
	{`{"kind":"list","of":{"kind":"nullable","of":{"kind":"int"}}}`, []string{`[1,null,3]`, `[null]`}},
	{`{"kind":"list","of":{"kind":"nullable","of":{"kind":"bool"}}}`, []string{`[true,null,false]`}},
	{`{"kind":"map","key":{"kind":"string"},"value":{"kind":"int"}}`, []string{`[]`, `[["a",1],["b c",2],["",3]]`}},
	{`{"kind":"map","key":{"kind":"int"},"value":{"kind":"list","of":{"kind":"string"}}}`, []string{`[[1,["x"]],[-2,[]]]`}},
	{`{"kind":"map","key":{"kind":"long"},"value":{"kind":"float"}}`, []string{`[["9007199254740993",0.5]]`}},
	{`{"kind":"list","of":{"kind":"map","key":{"kind":"int"},"value":{"kind":"bool"}}}`, []string{`[[[1,true]],[]]`}},
	{`{"kind":"linked_list"}`, []string{`[]`, `[1]`, `[1,2,3]`}},
	{`{"kind":"list","of":{"kind":"linked_list"}}`, []string{`[[1,2],[],[3]]`}},
	{`{"kind":"binary_tree"}`, []string{`[]`, `[1]`, `[1,null,2,null,3]`, `[5,3,8,1,null,null,9,null,2]`}},
	{`{"kind":"list","of":{"kind":"binary_tree"}}`, []string{`[[1,2],[]]`}},
	{`{"kind":"graph"}`, []string{`[]`, `[[]]`, `[[1,2],[0],[0]]`}},
}

// returnParam turns starter code into a solution where every method returns its parameter.
func returnParam(t *testing.T, sig problem.Signature, language string) string {
	t.Helper()
	code, err := problem.StarterCode(sig, language)
	if err != nil {
		t.Fatal(err)
	}
	statement := "return x"
	if language != "python" {
		statement += ";"
	}
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		// The empty body lines are the only ones with nothing but indentation.
		if line == "" || strings.TrimSpace(line) != "" {
			continue
		}
		lines[i] = line + statement
		if sig.Kind == "class" && !strings.Contains(strings.Join(lines[:i], "\n"), statement) && !strings.Contains(lines[i-1], "echo") {
			lines[i] = line
			if language == "python" {
				lines[i] = line + "pass"
			}
		}
	}
	return strings.Join(lines, "\n")
}

func TestEveryTypeRoundTrips(t *testing.T) {
	// One class with a method per type needs only one compilation for each language.
	sig := problem.Signature{Kind: "class", Name: "Echo"}
	var tests []problem.Test
	for i, r := range roundTrips {
		typ := parse[problem.Type](t, r.typ)
		name := fmt.Sprintf("echo%d", i)
		sig.Methods = append(sig.Methods, problem.Method{Name: name, Params: []problem.Param{{Name: "x", Type: typ}}, Returns: typ})
		test := problem.Test{ID: name, Visibility: "sample", ConstructorArgs: raw(), Calls: []problem.Call{}}
		for _, v := range r.values {
			test.Calls = append(test.Calls, problem.Call{Method: name, Args: raw(v), Expected: json.RawMessage(v)})
		}
		tests = append(tests, test)
	}
	p := &problem.Problem{Signature: sig, Comparator: problem.Comparator{Kind: "exact"}, Limits: problem.Limits{TimeMS: 2000, MemoryMB: 256}}
	for _, language := range problem.Languages {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			r, err := client().RunTests(t.Context(), p, language, returnParam(t, sig, language), tests)
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Diagnostics) > 0 {
				t.Fatalf("%+v", r.Diagnostics)
			}
			for i, result := range r.Tests {
				if result.Verdict != VerdictAccepted {
					t.Errorf("%s: %s: expected %s, got %s %s", roundTrips[i].typ, result.Verdict, result.Expected, result.Actual, result.ErrorMessage)
				}
			}
		})
	}
}

// TestEveryTypeAsFunction covers the function drivers, whose parameters and results take another path.
func TestEveryTypeAsFunction(t *testing.T) {
	for _, r := range roundTrips {
		typ := parse[problem.Type](t, r.typ)
		if typ.Of != nil || typ.Key != nil {
			continue
		}
		sig := problem.Signature{Kind: "function", Name: "echo", Params: []problem.Param{{Name: "x", Type: typ}}, Returns: typ}
		p := &problem.Problem{Signature: sig, Comparator: problem.Comparator{Kind: "exact"}, Limits: problem.Limits{TimeMS: 2000, MemoryMB: 256}}
		var tests []problem.Test
		for i, v := range r.values {
			tests = append(tests, problem.Test{ID: fmt.Sprint(i), Visibility: "sample", Args: raw(v), Expected: json.RawMessage(v)})
		}
		for _, language := range problem.Languages {
			t.Run(string(typ.Kind)+"/"+language, func(t *testing.T) {
				t.Parallel()
				res, err := client().RunTests(t.Context(), p, language, returnParam(t, sig, language), tests)
				if err != nil || res.Verdict != VerdictAccepted {
					t.Errorf("got %+v, %v", res, err)
				}
			})
		}
	}
}

func listProblem() *problem.Problem {
	return &problem.Problem{
		Signature: problem.Signature{
			Kind: "function", Name: "pickItem", Returns: problem.Type{Kind: "int"},
			Params: []problem.Param{{Name: "dayRates", Type: problem.Type{Kind: "list", Of: &problem.Type{Kind: "int"}}}},
		},
		Comparator: problem.Comparator{Kind: "exact"},
		Limits:     problem.Limits{TimeMS: 500, MemoryMB: 128},
	}
}

// outcome is what the user must see for a program. Line is checked exactly. Message, trace and stdout by substring.
type outcome struct {
	name, language, code   string
	verdict                Verdict
	line                   int
	message, trace, stdout string
}

const (
	java = "class Solution {\n    public int pickItem(int[] dayRates) {\n"
	cpp  = "class Solution {\npublic:\n    int pickItem(std::vector<int>& dayRates) {\n"
	py   = "class Solution:\n    def pick_item(self, day_rates):\n"
	js   = "export function pickItem(dayRates) {\n"
	ts   = "export function pickItem(dayRates: number[]): number {\n"
)

// The input is [4, 5, 6] and the expected result is 5.
var outcomes = []outcome{
	{"accepted", "python", py + "        print('note', len(day_rates))\n        return day_rates[1]", VerdictAccepted, 0, "", "", "note 3"},
	{"accepted", "java", java + "System.out.println(\"note\"); return dayRates[1]; } }", VerdictAccepted, 0, "", "", "note"},
	{"accepted", "cpp", cpp + "std::cout << \"note\"; return dayRates[1]; } };", VerdictAccepted, 0, "", "", "note"},
	{"accepted", "javascript", js + "console.log('note'); console.error('problem'); return dayRates[1]; }", VerdictAccepted, 0, "", "", "note\nproblem"},
	{"accepted", "typescript", ts + "console.log('note'); return dayRates[1]; }", VerdictAccepted, 0, "", "", "note"},

	{"wrong answer", "python", py + "        return 4", VerdictWrongAnswer, 0, "", "", ""},
	{"wrong answer", "java", java + "return 4; } }", VerdictWrongAnswer, 0, "", "", ""},
	{"wrong answer", "cpp", cpp + "return 4; } };", VerdictWrongAnswer, 0, "", "", ""},
	{"wrong answer", "javascript", js + "return 4.5; }", VerdictWrongAnswer, 0, "", "", ""},
	{"wrong answer", "typescript", ts + "return NaN; }", VerdictWrongAnswer, 0, "", "", ""},

	{"exception", "python", "import math\n\n" + py + "        print('before')\n        return self.helper(day_rates)\n\n    def helper(self, x):\n        return x[7]",
		VerdictRuntimeError, 9, "IndexError: list index out of range", "at helper (line 9)\nat pick_item (line 6)", "before"},
	{"exception", "java", java + "        System.out.println(\"before\");\n        return helper(dayRates);\n    }\n    int helper(int[] x) {\n        return x[7];\n    }\n}",
		VerdictRuntimeError, 7, "ArrayIndexOutOfBoundsException: Index 7 out of bounds for length 3", "at Solution.helper (line 7)\nat Solution.pickItem (line 4)", "before"},
	{"exception", "cpp", "#include <stdexcept>\n" + cpp + "        std::cout << \"before\";\n        if (dayRates.size() == 3)\n            throw std::invalid_argument(\"no good\");\n        return 1;\n    }\n};",
		VerdictRuntimeError, 7, "std::invalid_argument: no good", "Solution::pickItem (line 7)", "before"},
	{"exception", "javascript", "// A comment\n" + js + "  console.log('before');\n  return dayRates.nope.x;\n}", VerdictRuntimeError, 4, "TypeError: Cannot read properties of undefined", "at pickItem (line 4)", "before"},
	{"exception", "typescript", "interface A { x: number }\nenum B { C }\nclass D { constructor(private y: number) {} get() { return this.y; } }\n\n" + ts + "  const a = undefined as unknown as A;\n  new D(B.C).get();\n  return a.x;\n}",
		VerdictRuntimeError, 8, "TypeError: Cannot read properties of undefined", "at pickItem (line 8)", ""},

	{"crash", "cpp", cpp + "        int* p = nullptr;\n        std::cout << \"before\";\n        *(volatile int*)p = 1;\n        return 1;\n    }\n};", VerdictRuntimeError, 6, "Invalid memory access", "(line 6)", "before"},
	{"out of range", "cpp", cpp + "        int i = 7;\n        return dayRates[i];\n    }\n};", VerdictRuntimeError, 5, "Index out of range", "(line 5)", ""},
	{"division by zero", "cpp", cpp + "        volatile int zero = dayRates.size() - 3;\n        return 5 / zero;\n    }\n};", VerdictRuntimeError, 5, "Division by zero", "(line 5)", ""},

	{"endless recursion", "python", py + "        return self.pick_item(day_rates)", VerdictRuntimeError, 3, "RecursionError", "at pick_item (line 3)", ""},
	{"endless recursion", "java", java + "        return pickItem(dayRates);\n    }\n}", VerdictRuntimeError, 3, "StackOverflowError", "at Solution.pickItem (line 3)", ""},
	{"endless recursion", "cpp", cpp + "        // One line, because the stack can run out at any point of the call.\n        volatile int local[8] = {}; int rest = pickItem(dayRates); return rest + local[0];\n    }\n};", VerdictRuntimeError, 5, "Stack overflow", "at Solution::pickItem (line 5)", ""},
	{"endless recursion", "javascript", js + "  return pickItem(dayRates) + 1;\n}", VerdictRuntimeError, 2, "RangeError: Maximum call stack size exceeded", "at pickItem (line 2)", ""},

	{"exit", "python", "import sys\n" + py + "        sys.exit(0)", VerdictRuntimeError, 4, "called exit()", "", ""},
	{"exit", "java", java + "System.exit(3); return 1; } }", VerdictRuntimeError, 0, "exited with status 3", "", ""},
	{"exit", "cpp", cpp + "std::exit(0); } };", VerdictRuntimeError, 0, "exited with status 0", "", ""},
	{"exit", "typescript", ts + "process.exit(0); }", VerdictRuntimeError, 0, "exited with status 0", "", ""},

	{"endless loop", "python", py + "        print('start', flush=True)\n        while True: pass", VerdictTimeLimitExceeded, 0, "", "", "start"},
	{"endless loop", "java", java + "while (true) {} } }", VerdictTimeLimitExceeded, 0, "", "", ""},
	{"endless loop", "cpp", cpp + "volatile int i = 0; while (true) i = i + 1; } };", VerdictTimeLimitExceeded, 0, "", "", ""},
	{"endless loop", "javascript", js + "while (true) {} }", VerdictTimeLimitExceeded, 0, "", "", ""},
	{"endless loop while loading", "python", "while True: pass", VerdictTimeLimitExceeded, 0, "", "", ""},

	{"memory", "python", py + "        x = []\n        while True: x.append(bytearray(1_000_000))", VerdictMemoryLimitExceeded, 0, "", "", ""},
	{"memory", "java", java + "List<int[]> x = new ArrayList<>(); while (true) x.add(new int[1000000]); } }", VerdictMemoryLimitExceeded, 0, "", "", ""},
	{"memory", "cpp", cpp + "std::vector<std::vector<int>> x; while (true) x.emplace_back(1000000, 1); } };", VerdictMemoryLimitExceeded, 0, "", "", ""},
	{"memory", "typescript", ts + "const x: number[][] = []; while (true) x.push(new Array<number>(1000000).fill(1.5)); }", VerdictMemoryLimitExceeded, 0, "", "", ""},

	{"output", "python", py + "        while True: print('x' * 1000)", VerdictOutputLimitExceeded, 0, "", "", "xxx"},
	{"output", "java", java + "while (true) System.out.println(\"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\"); } }", VerdictOutputLimitExceeded, 0, "", "", "xxx"},
	{"output", "cpp", cpp + "while (true) std::cout << std::string(1000, 'x'); } };", VerdictOutputLimitExceeded, 0, "", "", "xxx"},
	{"output", "typescript", ts + "while (true) console.log('x'.repeat(1000)); }", VerdictOutputLimitExceeded, 0, "", "", "xxx"},

	// More than a pipe holds, followed by a loop that never lets Node's event loop run.
	{"late output", "javascript", js + "for (let i = 0; i < 300; i++) console.log('y'.repeat(1000)); console.log('z'.repeat(4 << 20)); while (true) {} }", VerdictOutputLimitExceeded, 0, "", "", "yyy"},
	{"no result", "python", py + "        day_rates[1]", VerdictRuntimeError, 0, "Expected a return value of type int, but got None", "", ""},
	{"no result", "javascript", js + "}", VerdictRuntimeError, 0, "Expected a return value of type number, but got undefined", "", ""},
	{"missing method", "python", "class Solution:\n    pass", VerdictRuntimeError, 0, "must define a method named pick_item", "", ""},
	{"missing export", "javascript", "function pickItem() {}", VerdictRuntimeError, 0, "must export a function named pickItem", "", ""},
	{"error while loading", "python", "x = 1\ny = z\n" + py + "        return 5", VerdictRuntimeError, 2, "NameError: name 'z' is not defined", "at <module> (line 2)", ""},
	{"error while loading", "typescript", "const x: number[] = [];\nx[0].toFixed();\n" + ts + "return 5; }", VerdictRuntimeError, 2, "TypeError: Cannot read properties of undefined", "(line 2)", ""},
	{"result channel", "python", "import os\n" + py + "        os.write(3, b'0 ok 1 1\\n5\\n0 ok')\n        return 5", VerdictRuntimeError, 0, "reserved for results", "", ""},

	{"syntax", "python", "class Solution:\n    def pick_item(self, x):\n        return (x[1]\n", VerdictCompileError, 3, "'(' was never closed", "", ""},
	{"syntax", "java", java + "        return dayRates[1]\n    }\n}", VerdictCompileError, 3, "';' expected", "", ""},
	{"syntax", "cpp", cpp + "        return dayRates[1]\n    }\n};", VerdictCompileError, 5, "expected ';'", "", ""},
	{"syntax", "javascript", "export function pickItem(x) {\n  return x[1;\n}", VerdictCompileError, 2, "SyntaxError", "", ""},
	{"syntax", "typescript", ts + "  return dayRates[1;\n}", VerdictCompileError, 2, "TS1005", "", ""},
	{"type", "java", java + "        String s = 5;\n        return dayRates[1];\n    }\n}", VerdictCompileError, 3, "incompatible types", "", ""},
	{"type on the first line", "java", "class Solution { int x = \"a\"; public int pickItem(int[] a) { return 5; } }", VerdictCompileError, 1, "incompatible types", "", ""},
	{"type", "cpp", cpp + "        std::string s = dayRates;\n        return 1;\n    }\n};", VerdictCompileError, 4, "conversion", "", ""},
	{"type inside a template", "cpp", "struct A { int x; };\n" + cpp + "        std::vector<A> a(3);\n        std::sort(a.begin(), a.end());\n        return 5;\n    }\n};", VerdictCompileError, 6, "no match for 'operator<'", "", ""},
	{"type", "typescript", ts + "  const s: string = dayRates[1];\n  return 5;\n}", VerdictCompileError, 2, "TS2322", "", ""},
	{"wrong signature", "java", "class Solution { public int pick(int[] x) { return 5; } }", VerdictCompileError, 0, "from the starter code", "", ""},
	{"wrong signature", "cpp", "class Solution { public: std::vector<int> pickItem(std::vector<int>& x) { return x; } };", VerdictCompileError, 0, "from the starter code", "", ""},
	{"wrong signature", "typescript", "export function pickItem(x: number[]): string { return 'a'; }", VerdictCompileError, 0, "from the starter code", "", ""},
}

func TestOutcomes(t *testing.T) {
	p := listProblem()
	for _, o := range outcomes {
		t.Run(o.name+"/"+o.language, func(t *testing.T) {
			t.Parallel()
			tests := []problem.Test{{ID: "a", Visibility: "sample", Args: raw(`[4,5,6]`), Expected: json.RawMessage(`5`)}}
			r, err := client().RunTests(t.Context(), p, o.language, o.code, tests)
			if err != nil || r.Verdict != o.verdict {
				t.Fatalf("got %+v, %v", r, err)
			}
			if o.verdict == VerdictCompileError {
				if d := r.Diagnostics[0]; d.Line != o.line || !strings.Contains(d.Message, o.message) || (d.Line > 0 && d.Column == 0) || strings.Contains(d.Message, "/work") {
					t.Errorf("got %+v", r.Diagnostics)
				}
				return
			}
			got := r.Tests[0]
			if got.ErrorLine != o.line || !strings.Contains(got.ErrorMessage, o.message) || !strings.Contains(got.ErrorTrace, o.trace) ||
				!strings.Contains(got.Stdout, o.stdout) || strings.Contains(got.ErrorTrace, "driver") || strings.Contains(got.ErrorTrace, "Driver") {
				t.Errorf("line %d, message %q, trace %q, stdout %.200q", got.ErrorLine, got.ErrorMessage, got.ErrorTrace, got.Stdout)
			}
			if o.verdict == VerdictOutputLimitExceeded && !got.StdoutTruncated {
				t.Error("stdout isn't marked as truncated")
			}
		})
	}
}

// TestSeveralTests checks that printed text and errors belong to the right test, and that an error doesn't stop the run.
func TestSeveralTests(t *testing.T) {
	code := map[string]string{
		"python":     py + "        print('got', day_rates[0])\n        return 10 // day_rates[0]",
		"java":       java + "System.out.print(\"got \" + dayRates[0]); return 10 / dayRates[0]; } }",
		"cpp":        cpp + "std::cout << \"got \" << dayRates[0]; if (!dayRates[0]) throw std::runtime_error(\"zero\"); return 10 / dayRates[0]; } };",
		"javascript": js + "console.log('got', dayRates[0]); if (!dayRates[0]) throw new Error('zero'); return 10 / dayRates[0]; }",
		"typescript": ts + "console.log('got', dayRates[0]); if (!dayRates[0]) throw new Error('zero'); return 10 / dayRates[0]; }",
	}
	for _, language := range problem.Languages {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			var tests []problem.Test
			for i, x := range []int{1, 0, 2, 5} {
				tests = append(tests, problem.Test{ID: fmt.Sprint(i), Visibility: "sample", Args: raw(fmt.Sprintf("[%d]", x)), Expected: json.RawMessage(fmt.Sprint(10 / max(x, 1)))})
			}
			custom := problem.Test{ID: "custom", Visibility: "custom", Args: raw(`[10]`)}
			r, err := client().RunTests(t.Context(), listProblem(), language, code[language], append(tests, custom))
			if err != nil || r.Verdict != VerdictRuntimeError {
				t.Fatalf("got %+v, %v", r, err)
			}
			for i, want := range []Verdict{VerdictAccepted, VerdictRuntimeError, VerdictAccepted, VerdictAccepted, ""} {
				printed := fmt.Sprintf("got %d", []int{1, 0, 2, 5, 10}[i])
				if got := r.Tests[i]; got.Verdict != want || strings.TrimSpace(got.Stdout) != printed {
					t.Errorf("test %d: %+v", i, got)
				}
			}
			if got := r.Tests[4]; got.Actual != "1" || got.Input != "dayRates = [10]" || got.Expected != "" {
				t.Errorf("custom input: %+v", got)
			}
		})
	}
}

// TestLargeOutputStaysWithItsTest prints more than a pipe holds in each of three tests of one run.
func TestLargeOutputStaysWithItsTest(t *testing.T) {
	programs := map[string]string{
		"python":     py + "        for i in range(300): print(str(day_rates[0]) * 1000)\n        return 5",
		"java":       java + "for (int i = 0; i < 300; i++) System.out.println(String.valueOf(dayRates[0]).repeat(1000)); return 5; } }",
		"cpp":        cpp + "for (int i = 0; i < 300; i++) std::cout << std::string(1000, char('0' + dayRates[0])) << '\\n'; return 5; } };",
		"javascript": js + "for (let i = 0; i < 300; i++) console.log(String(dayRates[0]).repeat(1000)); return 5; }",
		"typescript": ts + "for (let i = 0; i < 300; i++) console.log(String(dayRates[0]).repeat(1000)); return 5; }",
	}
	var tests []problem.Test
	for i := 1; i <= 3; i++ {
		tests = append(tests, problem.Test{ID: fmt.Sprint(i), Visibility: "sample", Args: raw(fmt.Sprintf("[%d]", i)), Expected: json.RawMessage("5")})
	}
	for language, code := range programs {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			r, err := client().RunTests(t.Context(), listProblem(), language, code, tests)
			if err != nil || r.Verdict != VerdictAccepted {
				t.Fatalf("got %s, %v", r.Verdict, err)
			}
			for i, got := range r.Tests {
				want := strings.Repeat(fmt.Sprint(i+1), 1000)
				if !got.StdoutTruncated || !strings.HasPrefix(got.Stdout, want) || strings.ContainsAny(got.Stdout, strings.ReplaceAll("123", fmt.Sprint(i+1), "")) {
					t.Errorf("test %d has the wrong output: %.80q", i+1, got.Stdout)
				}
			}
		})
	}
}

func TestCyclicResults(t *testing.T) {
	list := problem.Type{Kind: "linked_list"}
	p := listProblem()
	p.Signature = problem.Signature{Kind: "function", Name: "loop", Params: []problem.Param{{Name: "head", Type: list}}, Returns: list}
	p.Limits = problem.Limits{TimeMS: 2000, MemoryMB: 512}
	code := map[string]string{
		"python":     "class Solution:\n    def loop(self, head):\n        head.next = head\n        return head",
		"java":       "class Solution { public ListNode loop(ListNode head) { head.next = head; return head; } }",
		"cpp":        "class Solution { public: ListNode* loop(ListNode* head) { head->next = head; return head; } };",
		"typescript": "export function loop(head: ListNode | null): ListNode | null { head!.next = head; return head; }",
	}
	for language, source := range code {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			r, err := client().RunTests(t.Context(), p, language, source, []problem.Test{{ID: "a", Visibility: "sample", Args: raw(`[1]`), Expected: json.RawMessage(`[1]`)}})
			if err != nil || !strings.Contains(r.Tests[0].ErrorMessage, "cycle") {
				t.Errorf("got %+v, %v", r, err)
			}
		})
	}
}

// TestDeepRecursion checks that a correct recursive solution survives a list of 50,000 nodes.
func TestDeepRecursion(t *testing.T) {
	p := listProblem()
	p.Signature = problem.Signature{Kind: "function", Name: "count", Params: []problem.Param{{Name: "head", Type: problem.Type{Kind: "linked_list"}}}, Returns: problem.Type{Kind: "int"}}
	p.Limits = problem.Limits{TimeMS: 2000, MemoryMB: 256}
	code := map[string]string{
		"python":     "class Solution:\n    def count(self, head):\n        return 1 + self.count(head.next) if head else 0",
		"java":       "class Solution { public int count(ListNode head) { return head == null ? 0 : 1 + count(head.next); } }",
		"cpp":        "class Solution { public: int count(ListNode* head) { return head ? 1 + count(head->next) : 0; } };",
		"typescript": "export function count(head: ListNode | null): number { return head ? 1 + count(head.next) : 0; }",
	}
	input := "[" + strings.TrimSuffix(strings.Repeat("1,", 50_000), ",") + "]"
	for language, source := range code {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			r, err := client().RunTests(t.Context(), p, language, source, []problem.Test{{ID: "a", Visibility: "sample", Args: raw(input), Expected: json.RawMessage(`50000`)}})
			if err != nil || r.Verdict != VerdictAccepted {
				t.Errorf("got %s %s, %v", r.Verdict, r.Tests[0].ErrorMessage, err)
			}
		})
	}
}

func TestSnippets(t *testing.T) {
	for _, tt := range []struct{ language, code, status, stdout, stderr string }{
		{"python", "print(input('?'))", "runtime_error", "?", `File "solution.py", line 1`},
		{"java", "public class Hello { public static void main(String[] a) { System.out.println(\"hi é\"); } }", "ok", "hi é\n", ""},
		{"java", "class A {\n  int x = \"\";\n}", "compile_error", "", "A.java:2: error"},
		{"cpp", "#include <iostream>\nint main() { std::cout << \"hi\"; return 3; }", "runtime_error", "hi", ""},
		{"cpp", "int main() { std::cout << 1; }", "compile_error", "", "solution.cpp:1:19: error"},
		{"javascript", "const os = require('node:os'); console.log(typeof os.cpus);", "ok", "function\n", ""},
		{"typescript", "const x: number = await Promise.resolve(3); console.log(x);", "ok", "3\n", ""},
		{"typescript", "import { Worker } from \"node:worker_threads\";\n" +
			"new Worker(\"console.log('from the worker')\", { eval: true }).on('exit', (code) => console.log('exit', code));", "ok", "from the worker\nexit 0\n", ""},
		{"typescript", "const x: number = 'a';", "compile_error", "", "solution.ts(1,7)"},
	} {
		t.Run(tt.language+"/"+tt.status, func(t *testing.T) {
			t.Parallel()
			r, err := client().RunSnippet(t.Context(), tt.language, tt.code)
			// A Java file without a public class is named after the entry point.
			stderr := strings.Replace(r.Stderr, "Main.java", "A.java", 1)
			if err != nil || r.Status != tt.status || r.Stdout != tt.stdout || !strings.Contains(stderr, tt.stderr) || strings.Contains(r.Stderr, "/work") {
				t.Errorf("got %+v, %v", r, err)
			}
		})
	}
}

// TestWarmLatency measures "Run" with three sample tests and a warm container, and checks the budgets of the brief.
func TestWarmLatency(t *testing.T) {
	code := map[string]string{
		"python": py + "        return day_rates[1]", "java": java + "return dayRates[1]; } }", "cpp": cpp + "return dayRates[1]; } };",
		"javascript": js + "return dayRates[1]; }", "typescript": ts + "return dayRates[1]; }",
	}
	tests := make([]problem.Test, 3)
	for i := range tests {
		tests[i] = problem.Test{ID: fmt.Sprint(i), Visibility: "sample", Args: raw(`[4,5,6]`), Expected: json.RawMessage(`5`)}
	}
	for _, language := range problem.Languages {
		var times []time.Duration
		for i := range 11 {
			start := time.Now()
			r, err := client().RunTests(context.Background(), listProblem(), language, code[language], tests)
			if err != nil || r.Verdict != VerdictAccepted {
				t.Fatalf("%s: got %+v, %v", language, r, err)
			}
			if i > 0 { // The first run warms the pool.
				times = append(times, time.Since(start))
			}
			time.Sleep(700 * time.Millisecond)
		}
		slices.Sort(times)
		budget := 4 * time.Second
		if language == "python" {
			budget = 1500 * time.Millisecond
		}
		t.Logf("%-10s median %4d ms, slowest %4d ms, budget %d ms", language, times[len(times)/2].Milliseconds(), times[len(times)-1].Milliseconds(), budget.Milliseconds())
		if times[len(times)/2] > budget {
			t.Errorf("%s is over budget", language)
		}
	}
}
