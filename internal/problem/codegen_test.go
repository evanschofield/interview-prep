package problem

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDecodeFormatsLikeJSON(t *testing.T) {
	tests := []struct{ typ, in, want string }{
		{`{"kind":"int"}`, `-12`, `-12`},
		{`{"kind":"long"}`, `"9007199254740993"`, `9007199254740993`},
		{`{"kind":"float"}`, `2.50`, `2.5`},
		{`{"kind":"bool"}`, `true`, `true`},
		{`{"kind":"string"}`, `"é b\n\"<"`, `"é b\n\"<"`},
		{`{"kind":"list","of":{"kind":"list","of":{"kind":"string"}}}`, `[["a b"],[],["",":"]]`, `[["a b"], [], ["", ":"]]`},
		{`{"kind":"nullable","of":{"kind":"int"}}`, `null`, `null`},
		{`{"kind":"map","key":{"kind":"string"},"value":{"kind":"list","of":{"kind":"int"}}}`, `[["ab",[7]],["",[]]]`, `[["ab", [7]], ["", []]]`},
		{`{"kind":"linked_list"}`, `[4,5]`, `[4, 5]`},
		{`{"kind":"binary_tree"}`, `[1,null,3]`, `[1, null, 3]`},
		{`{"kind":"graph"}`, `[[1],[0]]`, `[[1], [0]]`},
	}
	for _, tt := range tests {
		v, err := DecodeJSON(typ(t, tt.typ), json.RawMessage(tt.in))
		if err != nil {
			t.Errorf("%s: %v", tt.in, err)
			continue
		}
		if got := Format(v, 1000); got != tt.want {
			t.Errorf("got %s, want %s", got, tt.want)
		}
	}
}

func TestDecodeRejectsMalformedOutput(t *testing.T) {
	list := typ(t, `{"kind":"list","of":{"kind":"string"}}`)
	for _, in := range []string{"", "1", "x", "-1", "999999999999", "1 5:ab", "1 1:ab", "1 1:a 2", "1 -1:a"} {
		if v, err := Decode(list, in); err == nil {
			t.Errorf("%q decoded to %v", in, v)
		}
	}
}

func TestFormatShortensLongValues(t *testing.T) {
	for _, v := range []any{strings.Repeat("é", 500), make([]any, 500), []any{strings.Repeat("x", 500)}} {
		got := Format(v, 100)
		if len(got) > 130 || !strings.HasSuffix(got, "(shortened)") {
			t.Errorf("got %d bytes: %s", len(got), got)
		}
	}
}

func TestIdentifier(t *testing.T) {
	for _, tt := range [][3]string{
		{"heldCount", "python", "held_count"}, {"parseURL", "python", "parse_url"}, {"getHTTPCode", "python", "get_http_code"},
		{"from", "python", "from_"}, {"from", "java", "from"}, {"delete", "cpp", "delete_"}, {"in", "typescript", "in_"},
		{"heldCount", "java", "heldCount"},
	} {
		if got := Identifier(tt[0], tt[1]); got != tt[2] {
			t.Errorf("Identifier(%s, %s) = %s, want %s", tt[0], tt[1], got, tt[2])
		}
	}
}

func signature(t *testing.T, s string) Signature {
	t.Helper()
	var sig Signature
	if err := json.Unmarshal([]byte(s), &sig); err != nil {
		t.Fatal(err)
	}
	return sig
}

func TestStarterCode(t *testing.T) {
	sig := signature(t, `{"kind":"function","name":"closestPair","params":[{"name":"dayRates","type":{"kind":"list","of":{"kind":"long"}}},{"name":"root","type":{"kind":"binary_tree"}}],"returns":{"kind":"nullable","of":{"kind":"string"}}}`)
	want := map[string]string{
		"python":     "    def closest_pair(self, day_rates: list[int], root: TreeNode | None) -> str | None:",
		"java":       "    public String closestPair(long[] dayRates, TreeNode root) {",
		"cpp":        "    std::optional<std::string> closestPair(std::vector<long long>& dayRates, TreeNode* root) {",
		"javascript": " * @param {bigint[]} dayRates\n * @param {TreeNode | null} root\n * @returns {string | null}\n */\nexport function closestPair(dayRates, root) {",
		"typescript": "export function closestPair(dayRates: bigint[], root: TreeNode | null): string | null {",
	}
	for _, language := range Languages {
		code, err := StarterCode(sig, language)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(code, want[language]) || !strings.Contains(code, "Already defined") || strings.Contains(code, "ListNode") {
			t.Errorf("%s:\n%s", language, code)
		}
	}
	if _, err := StarterCode(sig, "cobol"); err == nil {
		t.Error("unknown language was accepted")
	}
	if _, err := Driver(Signature{Kind: "function", Name: "f", Returns: Type{Kind: "list"}}, "java"); err == nil {
		t.Error("list without an item type was accepted")
	}
}

func TestParseCustomInput(t *testing.T) {
	fn := signature(t, `{"kind":"function","name":"f","params":[{"name":"nums","type":{"kind":"list","of":{"kind":"int"}}},{"name":"k","type":{"kind":"int"}}],"returns":{"kind":"int"}}`)
	class := signature(t, `{"kind":"class","name":"Box","constructor":[{"name":"size","type":{"kind":"int"}}],"methods":[{"name":"put","params":[{"name":"x","type":{"kind":"string"}}],"returns":{"kind":"void"}},{"name":"count","params":[],"returns":{"kind":"int"}}]}`)
	good := []struct {
		sig                   Signature
		text, encoded, format string
	}{
		{fn, `[[1,2],3]`, "2 1 2 3", "nums = [1, 2]\nk = 3"},
		{class, `[[5],["put","a b"],["count"]]`, "5 2 0 3:a b 1", "Box(5)\nput(\"a b\")\ncount()"},
	}
	for _, tt := range good {
		test, err := ParseCustomInput(tt.sig, "custom-1", tt.text)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := EncodeInput(tt.sig, test)
		if err != nil || encoded != tt.encoded {
			t.Errorf("encoded %q, %v; want %q", encoded, err, tt.encoded)
		}
		if got, err := FormatInput(tt.sig, test, 1000); err != nil || got != tt.format {
			t.Errorf("formatted %q, %v; want %q", got, err, tt.format)
		}
		if _, known, err := ExpectedValue(tt.sig, test); known || err != nil {
			t.Errorf("custom input has an expected value, %v", err)
		}
	}
	for _, text := range []string{``, `{}`, `null`, `[[1,2]]`, `[[1,2],"x"]`, `[[1],2] []`} {
		if _, err := ParseCustomInput(fn, "c", text); err == nil {
			t.Errorf("%s was accepted", text)
		}
	}
	for _, text := range []string{`[]`, `[5]`, `[[5],["nope"]]`, `[[5],[]]`, `[[5],"count"]`} {
		if _, err := ParseCustomInput(class, "c", text); err == nil {
			t.Errorf("%s was accepted", text)
		}
	}
}
