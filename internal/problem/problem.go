// Package problem defines the language-neutral problem model shared by the backend and the content tools.
package problem

import "encoding/json"

// Kind names a type in the language-neutral type system.
type Kind string

// Kinds supported in problem signatures.
const (
	KindInt        Kind = "int"
	KindLong       Kind = "long"
	KindFloat      Kind = "float"
	KindBool       Kind = "bool"
	KindString     Kind = "string"
	KindList       Kind = "list"
	KindMap        Kind = "map"
	KindNullable   Kind = "nullable"
	KindLinkedList Kind = "linked_list"
	KindBinaryTree Kind = "binary_tree"
	KindGraph      Kind = "graph"
	KindVoid       Kind = "void"
)

// Type is a node in a type expression.
type Type struct {
	Kind  Kind  `json:"kind"`
	Of    *Type `json:"of,omitempty"`
	Key   *Type `json:"key,omitempty"`
	Value *Type `json:"value,omitempty"`
}

// Param is a named, typed parameter.
type Param struct {
	Name string `json:"name"`
	Type Type   `json:"type"`
}

// Method is one operation of a class-design problem.
type Method struct {
	Name    string  `json:"name"`
	Params  []Param `json:"params"`
	Returns Type    `json:"returns"`
}

// Signature describes the function or class that the user implements.
type Signature struct {
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Params      []Param  `json:"params,omitempty"`
	Returns     Type     `json:"returns,omitzero"`
	Constructor []Param  `json:"constructor,omitempty"`
	Methods     []Method `json:"methods,omitempty"`
}

// Call is one step of a class-design test.
type Call struct {
	Method   string            `json:"method"`
	Args     []json.RawMessage `json:"args"`
	Expected json.RawMessage   `json:"expected"`
}

// GeneratorSpec names a registered input generator and its parameters.
type GeneratorSpec struct {
	Name   string          `json:"name"`
	Params json.RawMessage `json:"params"`
}

// Test is one test case. Exactly one of Args, Calls or Generator supplies the input.
type Test struct {
	ID              string            `json:"id"`
	Visibility      string            `json:"visibility"`
	Purpose         string            `json:"purpose,omitempty"`
	Args            []json.RawMessage `json:"args,omitempty"`
	Expected        json.RawMessage   `json:"expected,omitempty"`
	ConstructorArgs []json.RawMessage `json:"constructor_args,omitempty"`
	Calls           []Call            `json:"calls,omitempty"`
	Generator       *GeneratorSpec    `json:"generator,omitempty"`
}

// Example points at the sample test that the statement displays.
type Example struct {
	TestID      string `json:"test_id"`
	Explanation string `json:"explanation,omitempty"`
}

// Solution is one worked approach.
type Solution struct {
	Name            string            `json:"name"`
	Explanation     string            `json:"explanation"`
	TimeComplexity  string            `json:"time_complexity"`
	SpaceComplexity string            `json:"space_complexity"`
	TradeOffs       string            `json:"trade_offs"`
	ExpectedVerdict string            `json:"expected_verdict,omitempty"`
	Code            map[string]string `json:"code"`
}

// Comparator says how an actual output is compared with the expected one.
type Comparator struct {
	Kind      string  `json:"kind"`
	Depth     int     `json:"depth,omitempty"`
	Tolerance float64 `json:"tolerance,omitempty"`
	Name      string  `json:"name,omitempty"`
}

// Limits holds the resource limits for one test, before the language multiplier.
type Limits struct {
	TimeMS         int                `json:"time_ms"`
	MemoryMB       int                `json:"memory_mb"`
	TimeMultiplier map[string]float64 `json:"time_multiplier,omitempty"`
}

// TutorNotes is authored guidance that is safe to show the model while the problem is unsolved.
type TutorNotes struct {
	KeyInsight     string   `json:"key_insight"`
	CommonMistakes []string `json:"common_mistakes"`
	Hints          []string `json:"hints"`
}

// Source records where a problem came from.
type Source struct {
	Bank       string `json:"bank"`
	Dataset    string `json:"dataset,omitempty"`
	Revision   string `json:"revision,omitempty"`
	QuestionID string `json:"question_id,omitempty"`
}

// Problem mirrors schemas/problem.schema.json, which is the full definition.
type Problem struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Difficulty  string     `json:"difficulty"`
	Topics      []string   `json:"topics"`
	Patterns    []string   `json:"patterns"`
	Source      Source     `json:"source"`
	License     string     `json:"license"`
	Statement   string     `json:"statement"`
	Examples    []Example  `json:"examples"`
	Constraints []string   `json:"constraints"`
	Signature   Signature  `json:"signature"`
	Tests       []Test     `json:"tests"`
	Comparator  Comparator `json:"comparator"`
	Limits      Limits     `json:"limits"`
	TutorNotes  TutorNotes `json:"tutor_notes"`
	Solutions   []Solution `json:"solutions"`
}
