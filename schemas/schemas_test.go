package schemas

import (
	"os"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestModelConfigIsValid(t *testing.T) {
	s, err := jsonschema.NewCompiler().Compile("models.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../config/models.json")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(doc); err != nil {
		t.Fatal(err)
	}
}

func TestTutorSchemaRejectsExtraHighlights(t *testing.T) {
	s, err := jsonschema.NewCompiler().Compile("tutor-response.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	highlight := map[string]any{"target": "code", "quote": "x", "line": 1, "category": "clue", "note": "n"}
	response := map[string]any{"message": "m", "question": "q", "hint_level": 1, "highlights": []any{highlight, highlight, highlight}}
	if err := s.Validate(response); err != nil {
		t.Fatalf("valid response rejected: %v", err)
	}
	response["highlights"] = []any{highlight, highlight, highlight, highlight}
	if s.Validate(response) == nil {
		t.Error("four highlights were accepted")
	}
}
