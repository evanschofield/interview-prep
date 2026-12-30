package main

import (
	"github.com/evanschofield/interview-prep/backend/internal/api"
	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/internal/problem"
)

// wire connects the sandbox, the tutor, the models and the starter code. A part that isn't configured is replaced by an
// implementation that reports itself as unavailable, so the rest of the app keeps working.
//
// MERGE: the packages below aren't in this branch yet. Replace each marked line when its package is merged.
func wire(cfg config, out *api.Config) error {
	out.Runner = unavailableRunner{}
	if cfg.sandboxURL != "" {
		out.Runner = execution.New(cfg.sandboxURL, cfg.sandboxToken)
	}

	out.StarterCode = problem.StarterCode

	out.Tutor = unavailableTutor{}
	out.Models = unavailableModels{}
	if cfg.llmURL != "" {
		return wireTutor(cfg, out)
	}
	return nil
}
