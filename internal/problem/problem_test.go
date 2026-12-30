package problem

import (
	"encoding/json"
	"strings"
	"testing"
)

func typ(t *testing.T, s string) Type {
	t.Helper()
	var out Type
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEncode(t *testing.T) {
	const intT = `{"kind":"int"}`
	tests := []struct{ name, typ, in, want, wantErr string }{
		{"int", intT, `-12`, "-12", ""},
		{"int overflow", intT, `2147483648`, "", "use long"},
		{"int from float", intT, `1.5`, "", "integer"},
		{"long string", `{"kind":"long"}`, `"9007199254740993"`, "9007199254740993", ""},
		{"float", `{"kind":"float"}`, `0.50`, "0.5", ""},
		{"bool", `{"kind":"bool"}`, `true`, "1", ""},
		{"string counts bytes", `{"kind":"string"}`, `"é b"`, "4:é b", ""},
		{"nested list", `{"kind":"list","of":{"kind":"list","of":{"kind":"int"}}}`, `[[1],[]]`, "2 1 1 0", ""},
		{"null in plain list", `{"kind":"list","of":{"kind":"int"}}`, `[null]`, "", "doesn't match"},
		{"nullable", `{"kind":"nullable","of":{"kind":"int"}}`, `null`, "0", ""},
		{"map", `{"kind":"map","key":{"kind":"string"},"value":{"kind":"int"}}`, `[["ab",7]]`, "1 2:ab 7", ""},
		{"map repeated key", `{"kind":"map","key":{"kind":"int"},"value":{"kind":"int"}}`, `[[1,1],[1,2]]`, "", "repeated"},
		{"linked list", `{"kind":"linked_list"}`, `[4,5]`, "2 4 5", ""},
		{"tree", `{"kind":"binary_tree"}`, `[1,null,3]`, "3 1 1 0 1 3", ""},
		{"empty tree", `{"kind":"binary_tree"}`, `[]`, "0", ""},
		{"tree trailing null", `{"kind":"binary_tree"}`, `[1,null]`, "", "end with null"},
		{"tree orphan", `{"kind":"binary_tree"}`, `[1,null,null,4]`, "", "no parent"},
		{"graph", `{"kind":"graph"}`, `[[1],[0]]`, "2 1 1 1 0", ""},
		{"graph bad neighbor", `{"kind":"graph"}`, `[[5]]`, "", "unknown neighbor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Encode(typ(t, tt.typ), json.RawMessage(tt.in))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestGenerateDistinctStrings(t *testing.T) {
	args, err := Generate(GeneratorSpec{Name: "distinct-strings", Params: json.RawMessage(`{"count":2,"prefix":"A","repeat_first":true}`)})
	if err != nil || len(args) != 1 || string(args[0]) != `["A0","A1","A0"]` {
		t.Fatalf("got %s, %v", args, err)
	}
	if _, err := Generate(GeneratorSpec{Name: "nope"}); err == nil {
		t.Fatal("unknown generator was accepted")
	}
}

func TestCheckFindsMistakes(t *testing.T) {
	p := &Problem{
		Signature: Signature{Kind: "function", Params: []Param{{Name: "x", Type: Type{Kind: KindInt}}}, Returns: Type{Kind: KindBool}},
		Examples:  []Example{{TestID: "b"}},
		Tests: []Test{
			{ID: "a", Visibility: "sample", Args: []json.RawMessage{json.RawMessage(`1`)}, Expected: json.RawMessage(`3`)},
			{ID: "b", Visibility: "hidden", Args: nil, Expected: json.RawMessage(`true`)},
		},
		Solutions: []Solution{{ExpectedVerdict: "time_limit_exceeded"}},
	}
	err := Check(p)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"expected: value", "got 0 arguments, want 1", "example b isn't a sample", "no solution is expected"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
}
