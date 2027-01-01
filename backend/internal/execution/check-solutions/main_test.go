package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-yaml"
)

func TestExamplesPairProgramsWithTheirOutput(t *testing.T) {
	const f = "```"
	got := examples("A diagram:\n\n" + f + "text\nbox\n" + f + "\n\n" + f + "python\na\n" + f + "\n" + f + "java\nb\n" + f +
		"\n\nAll four print:\n\n" + f + "text\none\n" + f + "\n\n" + f + "cpp\nc\n" + f + "\n\nAnother diagram:\n\n" + f + "text\nbox\n" + f + "\n")
	want := []example{{"python", "a\n", "one\n", true}, {"java", "b\n", "one\n", true}, {"cpp", "c\n", "", false}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("program %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestLoadReadsYAMLAndJSONProblems(t *testing.T) {
	core := filepath.Join("..", "..", "..", "..", "content", "problems", "core", "airlock-doors.yaml")
	fromYAML, err := load(nil, core)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(core) //nolint:gosec // The path is fixed.
	if err != nil {
		t.Fatal(err)
	}
	if data, err = yaml.YAMLToJSON(data); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "problems", "airlock-doors.json")
	if err := os.Mkdir(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0o600); err != nil { //nolint:gosec // The path is in a temporary directory.
		t.Fatal(err)
	}
	fromJSON, err := load(nil, file)
	if err != nil {
		t.Fatal(err)
	}
	if len(fromYAML) == 0 || len(fromJSON) != len(fromYAML) {
		t.Errorf("got %d programs from YAML and %d from JSON", len(fromYAML), len(fromJSON))
	}
}
