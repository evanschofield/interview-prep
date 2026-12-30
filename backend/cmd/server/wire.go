package main

import (
	"github.com/evanschofield/interview-prep/backend/internal/api"
)

// wire connects the sandbox, the tutor, the models and the starter code. A part that isn't configured is replaced by an
// implementation that reports itself as unavailable, so the rest of the app keeps working.
//
// MERGE: the packages below aren't in this branch yet. Replace each marked line when its package is merged.
func wire(cfg config, out *api.Config) error {
	out.Runner = unavailableRunner{}
	if cfg.sandboxURL != "" {
		// MERGE (sandbox-engineer): out.Runner = execution.New(cfg.sandboxURL, cfg.sandboxToken)
		out.Log.Warn("SANDBOX_URL is set, but this build has no sandbox client")
	}

	// MERGE (sandbox-engineer): out.StarterCode = problem.StarterCode

	out.Tutor = unavailableTutor{}
	out.Models = unavailableModels{}
	if cfg.llmURL != "" {
		// MERGE (llm-engineer): out.Tutor, err = tutor.New(tutor.Config{...}) with cfg.llmURL and cfg.llmAPIKey.
		// MERGE (llm-engineer): out.Models = an adapter around tutor.NewModels(...) with cfg.modelsDir, cfg.hardwareFile
		// and cfg.configDir + "/models.json". Map its unknown-tier error to api.ErrUnknownTier.
		// MERGE (llm-engineer): out.OnSettings passes TutorEndpoint, TutorTier and TutorIdleMinutes to the tutor.
		out.Log.Warn("LLM_URL is set, but this build has no tutor")
	}
	return nil
}
