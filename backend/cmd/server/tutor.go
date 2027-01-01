package main

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"

	"github.com/evanschofield/interview-prep/backend/internal/api"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
)

// wireTutor connects the tutor and the model manager. The model manager works while the model server is down.
func wireTutor(cfg config, out *api.Config) error {
	models, err := tutor.NewModels(tutor.ModelsConfig{ConfigFile: filepath.Join(cfg.configDir, "models.json"), Dir: cfg.modelsDir, HardwareFile: cfg.hardwareFile})
	if err != nil {
		return err
	}
	service, err := tutor.New(tutor.Config{URL: cfg.llmURL, APIKey: cfg.llmAPIKey, Models: models, LoopbackHost: "host.docker.internal", Logger: out.Log})
	if err != nil {
		return err
	}
	out.Tutor, out.Models = service, modelAdapter{models}
	out.OnSettings = func(s api.Settings) {
		r := tutor.Runtime{Enabled: s.TutorEnabled, Tier: cfg.tutorTier, IdleMinutes: s.TutorIdleMinutes}
		if s.TutorTier != nil {
			r.Tier = *s.TutorTier
		}
		if s.TutorEndpoint != nil {
			r.Endpoint = *s.TutorEndpoint
		}
		if err := service.Configure(r); err != nil {
			out.Log.Warn("the tutor kept its previous settings, because the new endpoint isn't on this machine")
		}
	}
	return nil
}

type modelAdapter struct{ models *tutor.Models }

func (a modelAdapter) List(context.Context) (api.ModelList, error) {
	list := api.ModelList{RecommendedTier: a.models.Recommend()}
	// Both types follow the same schema, and this keeps an empty list of GPUs from becoming null.
	js, err := json.Marshal(a.models.Hardware())
	if err != nil {
		return list, err
	}
	if err := json.Unmarshal(js, &list.Hardware); err != nil {
		return list, err
	}
	for _, t := range a.models.List() {
		list.Tiers = append(list.Tiers, api.ModelTier{Id: t.ID, ModelName: t.ModelName, QualityNote: t.QualityNote, License: t.License, SizeBytes: t.SizeBytes, DownloadedBytes: t.DownloadedBytes, State: api.ModelTierState(t.State)})
	}
	return list, nil
}

func (a modelAdapter) Download(_ context.Context, tier string) error {
	return tierError(a.models.Download(tier))
}

func (a modelAdapter) Pause(_ context.Context, tier string) error {
	return tierError(a.models.Pause(tier))
}

func tierError(err error) error {
	if errors.Is(err, tutor.ErrUnknownTier) {
		return api.ErrUnknownTier
	}
	return err
}
