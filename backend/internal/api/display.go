package api

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/evanschofield/interview-prep/internal/problem"
)

// maxDisplay bounds one displayed value, because a sample test can have a generated input.
const maxDisplay = 4000

// showJSON writes a value on one line, with a space after each comma and colon.
func showJSON(raw json.RawMessage) string {
	var compact bytes.Buffer
	if json.Compact(&compact, raw) != nil {
		return ""
	}
	var b strings.Builder
	inString, escaped := false, false
	for _, c := range compact.Bytes() {
		b.WriteByte(c)
		switch {
		case escaped:
			escaped = false
		case inString && c == '\\':
			escaped = true
		case c == '"':
			inString = !inString
		case !inString && (c == ',' || c == ':'):
			b.WriteByte(' ')
		}
	}
	return b.String()
}

func truncate(s string) string {
	if len(s) <= maxDisplay {
		return s
	}
	return strings.ToValidUTF8(s[:maxDisplay], "") + "…"
}

func showArgs(args []json.RawMessage) string {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = showJSON(a)
	}
	return strings.Join(parts, ", ")
}

// showTest formats the input and expected output of a test: one "name = value" line per argument, or one line per call.
func showTest(sig problem.Signature, t problem.Test) (input, output string) {
	if sig.Kind == "class" {
		in := []string{sig.Name + "(" + showArgs(t.ConstructorArgs) + ")"}
		var out []string
		for _, c := range t.Calls {
			in = append(in, c.Method+"("+showArgs(c.Args)+")")
			out = append(out, showJSON(c.Expected))
		}
		return truncate(strings.Join(in, "\n")), truncate(strings.Join(out, "\n"))
	}
	args := t.Args
	if t.Generator != nil {
		args, _ = problem.Generate(*t.Generator) // tools/content-check has run every generator.
	}
	var in []string
	for i, a := range args[:min(len(args), len(sig.Params))] {
		in = append(in, sig.Params[i].Name+" = "+showJSON(a))
	}
	return truncate(strings.Join(in, "\n")), truncate(showJSON(t.Expected))
}

// typeLabel describes the JSON that a custom input field takes.
func typeLabel(t problem.Type) string {
	switch t.Kind {
	case problem.KindInt:
		return "integer"
	case problem.KindLong:
		return "64-bit integer"
	case problem.KindFloat:
		return "number"
	case problem.KindBool:
		return "true or false"
	case problem.KindString:
		return "string"
	case problem.KindList:
		return "list of " + plural(*t.Of)
	case problem.KindMap:
		return "list of [key, value] pairs, with " + typeLabel(*t.Key) + " keys and " + typeLabel(*t.Value) + " values"
	case problem.KindNullable:
		return typeLabel(*t.Of) + " or null"
	case problem.KindLinkedList:
		return "linked list, as a list of integers"
	case problem.KindBinaryTree:
		return "binary tree, as a level-order list with null for a missing child"
	case problem.KindGraph:
		return "graph, as one list of neighbors per node"
	}
	return string(t.Kind)
}

func plural(t problem.Type) string {
	switch t.Kind {
	case problem.KindInt, problem.KindLong, problem.KindFloat, problem.KindString:
		return typeLabel(t) + "s"
	case problem.KindBool:
		return "true or false values"
	case problem.KindList:
		return "lists of " + plural(*t.Of)
	}
	return "values (" + typeLabel(t) + ")"
}

// topicLabels name the topics in a sentence such as "1 of 9 graph problems".
var topicLabels = map[string]string{
	"arrays-hashing": "array and hashing", "two-pointers": "two-pointer", "sliding-window": "sliding window", "stacks": "stack",
	"binary-search": "binary search", "linked-lists": "linked list", "trees": "tree", "tries": "trie", "heaps": "heap",
	"intervals": "interval", "greedy": "greedy", "backtracking": "backtracking", "graphs": "graph", "advanced-graphs": "advanced graph",
	"dp-1d": "1-D dynamic programming", "dp-2d": "2-D dynamic programming", "bit-manipulation": "bit manipulation",
	"math-geometry": "math and geometry", "class-design": "class design",
}

// topicOrder is the order in which to learn topics. It breaks ties when suggesting a problem.
var topicOrder = []string{
	"arrays-hashing", "two-pointers", "sliding-window", "stacks", "binary-search", "linked-lists", "trees", "heaps", "intervals",
	"greedy", "backtracking", "graphs", "class-design", "tries", "dp-1d", "bit-manipulation", "math-geometry", "dp-2d", "advanced-graphs",
}
