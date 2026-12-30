package api

// The generator writes objects inside other objects as unnamed structs. These aliases name them. A field or tag that no
// longer matches the generated type is a compile error where the alias is used.
type (
	exampleView = struct {
		Explanation *string `json:"explanation,omitempty"`
		Input       string  `json:"input"`
		Output      string  `json:"output"`
		TestId      string  `json:"test_id"` //nolint:revive // The generated name.
	}
	paramView = struct {
		Name      string `json:"name"`
		TypeLabel string `json:"type_label"`
	}
	diagnosticView = struct {
		Column  *int   `json:"column,omitempty"`
		Line    *int   `json:"line"`
		Message string `json:"message"`
	}
	errorView = struct {
		Line    *int    `json:"line,omitempty"`
		Message string  `json:"message"`
		Trace   *string `json:"trace,omitempty"`
	}
	questionView = struct {
		Answer   string `json:"answer"`
		Question string `json:"question"`
	}
	rubricView = struct {
		Criterion string `json:"criterion"`
		Id        string `json:"id"` //nolint:revive // The generated name.
		LookFor   string `json:"look_for"`
		Stage     string `json:"stage"`
	}
	alternativeView = struct {
		Choice     string `json:"choice"`
		WhenBetter string `json:"when_better"`
	}
	continueView = struct {
		// LastOpenedAt UTC Unix milliseconds
		LastOpenedAt Timestamp `json:"last_opened_at"`
		PageType     PageType  `json:"page_type"`
		Slug         string    `json:"slug"`
		Title        string    `json:"title"`
	}
	suggestionView = struct {
		Difficulty Difficulty `json:"difficulty"`

		// Reason Examples: You have solved 1 of 9 graph problems.
		Reason string `json:"reason"`
		Slug   string `json:"slug"`
		Title  string `json:"title"`
	}
)

type gpuView = struct {
	Backend  HardwareGpusBackend `json:"backend"`
	MemoryMb int                 `json:"memory_mb"`
	Name     string              `json:"name"`
}
