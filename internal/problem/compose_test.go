package problem

import (
	"encoding/json"
	"strings"
	"testing"
)

func composed(t *testing.T, args string) string {
	t.Helper()
	got, err := Generate(GeneratorSpec{Name: "compose", Params: json.RawMessage(`{"seed":7,"args":[` + args + `]}`)})
	if err != nil {
		t.Fatalf("%s: %v", args, err)
	}
	out := make([]string, len(got))
	for i, g := range got {
		out[i] = string(g)
	}
	return strings.Join(out, " ")
}

// Stored answers depend on these exact values. If this test fails, fix the generator and not the test.
func TestComposeIsStable(t *testing.T) {
	for args, want := range map[string]string{
		`{"kind":"ints","count":5,"min":-9,"max":9}`:                                                    `[-4,5,7,2,-3]`,
		`{"kind":"edges","nodes":4,"count":3,"connected":true,"min_weight":1,"max_weight":9}`:           `[[1,3,4],[0,1,7],[0,2,7]]`,
		`{"kind":"tree","count":5,"min":1,"max":99,"order":"search"}`:                                   `[34,1,85,null,8,58]`,
		`{"kind":"tree","count":3,"min":1,"max":3,"order":"search","shape":"left"}`:                     `[3,2,null,1]`,
		`{"kind":"tree","count":3,"min":1,"max":3,"order":"ascending","distinct":true,"shape":"right"}`: `[1,null,2,null,3]`,
		`{"kind":"tree","count":6,"min":1,"max":6,"order":"search","shape":"complete"}`:                 `[4,2,6,1,3,5]`,
		`{"kind":"tree","count":0}`: `[]`,
		`{"kind":"ints","count":4,"min":1,"max":4,"distinct":true,"order":"descending"}`:                      `[4,3,2,1]`,
		`{"kind":"repeat","count":3,"value":"ab"}, {"kind":"value","value":5}`:                                `["ab","ab","ab"] 5`,
		`{"kind":"concat","parts":[{"kind":"string","count":3,"alphabet":"a"},{"kind":"value","value":"b"}]}`: `"aaab"`,
		`{"kind":"concat","parts":[{"kind":"repeat","count":2,"value":1},{"kind":"value","value":[2]}]}`:      `[1,1,2]`,
		`{"kind":"list","count":2,"of":{"kind":"ints","count":2,"min":3,"max":3}}`:                            `[[3,3],[3,3]]`,
		`{"kind":"intervals","count":2,"min":4,"max":4,"max_length":1}`:                                       `[[4,5],[4,5]]`,
	} {
		if got := composed(t, args); got != want {
			t.Errorf("%s\n got %s\nwant %s", args, got, want)
		}
	}
}

func TestComposeGraphs(t *testing.T) {
	var edges [][]int
	if err := json.Unmarshal([]byte(composed(t, `{"kind":"edges","nodes":500,"count":2000,"connected":true,"acyclic":true}`)), &edges); err != nil {
		t.Fatal(err)
	}
	parent := make([]int, 500)
	for i := range parent {
		parent[i] = i
	}
	find := func(x int) int {
		for parent[x] != x {
			x = parent[x]
		}
		return x
	}
	seen := map[[2]int]bool{}
	for _, e := range edges {
		if len(e) != 2 || e[0] >= e[1] || seen[[2]int{e[0], e[1]}] {
			t.Fatalf("bad edge %v", e)
		}
		seen[[2]int{e[0], e[1]}] = true
		parent[find(e[0])] = find(e[1])
	}
	if len(edges) != 2000 {
		t.Errorf("got %d edges", len(edges))
	}
	for i := range parent {
		if find(i) != find(0) {
			t.Fatalf("node %d isn't connected", i)
		}
	}

	var graph [][]int
	if err := json.Unmarshal([]byte(composed(t, `{"kind":"graph","nodes":50,"count":100}`)), &graph); err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, n := range graph {
		total += len(n)
	}
	if len(graph) != 50 || total != 200 {
		t.Errorf("got %d nodes and %d neighbors", len(graph), total)
	}
}

func TestComposeRenumbersPaths(t *testing.T) {
	const nodes = 1000
	var edges [][]int
	if err := json.Unmarshal([]byte(composed(t, `{"kind":"edges","nodes":1000,"count":999,"shape":"path","acyclic":true,"renumber":true}`)), &edges); err != nil {
		t.Fatal(err)
	}
	next, backward := map[int]int{}, 0
	for _, e := range edges {
		next[e[0]] = e[1]
		if e[0] > e[1] {
			backward++
		}
	}
	at, steps := 0, 0
	for ; steps < nodes; steps++ {
		to, ok := next[at]
		if !ok {
			break
		}
		at = to
	}
	if at != nodes-1 || steps != nodes-1 {
		t.Errorf("the path ends at %d after %d steps", at, steps)
	}
	if backward < nodes/3 {
		t.Errorf("only %d edges point to a lower number", backward)
	}
	if got := composed(t, `{"kind":"edges","nodes":2,"count":1,"shape":"path","acyclic":true,"renumber":true}`); got != "[[0,1]]" {
		t.Errorf("two nodes gave %s", got)
	}
}

func TestComposeRefusesBadSpecs(t *testing.T) {
	for _, args := range []string{
		`{"kind":"nope"}`, `{"kind":"ints","count":1000001}`, `{"kind":"ints","count":-1}`, `{"kind":"ints","count":3,"min":2,"max":1}`,
		`{"kind":"ints","count":3,"min":1,"max":2,"distinct":true}`, `{"kind":"ints","count":1,"order":"up"}`, `{"kind":"ints","size":1}`,
		`{"kind":"list","count":2}`, `{"kind":"list","count":1000,"of":{"kind":"ints","count":1000}}`, `{"kind":"string","count":2}`,
		`{"kind":"edges","nodes":3,"count":2,"shape":"left"}`, `{"kind":"edges","nodes":9,"count":2,"shape":"path"}`,
		`{"kind":"edges","nodes":3,"count":9}`, `{"kind":"edges","nodes":9,"count":2,"connected":true}`, `{"kind":"value"}`,
		`{"kind":"concat","parts":[{"kind":"value","value":"a"},{"kind":"value","value":[1]}]}`, `{"kind":"concat","parts":[{"kind":"value","value":1}]}`,
		`{"kind":"tree","count":2,"shape":"round","max":3}`, `{"kind":"intervals","count":1}`,
	} {
		if got, err := Generate(GeneratorSpec{Name: "compose", Params: json.RawMessage(`{"args":[` + args + `]}`)}); err == nil {
			t.Errorf("%s was accepted: %.80s", args, got)
		}
	}
}
