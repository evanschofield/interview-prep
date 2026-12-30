package main

import (
	"context"
	"errors"

	"github.com/evanschofield/interview-prep/backend/internal/api"
	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
	"github.com/evanschofield/interview-prep/internal/problem"
)

var errNotConfigured = errors.New("not configured")

// unavailableRunner is used without a sandbox. The API reports its errors as sandbox_unavailable.
type unavailableRunner struct{}

func (unavailableRunner) RunTests(context.Context, *problem.Problem, string, string, []problem.Test) (execution.Result, error) {
	return execution.Result{}, errNotConfigured
}

func (unavailableRunner) RunSnippet(context.Context, string, string) (execution.SnippetResult, error) {
	return execution.SnippetResult{}, errNotConfigured
}

func (unavailableRunner) Ready(context.Context) error { return errNotConfigured }

// unavailableTutor is used without a model server. Help Me still works with the authored hints.
type unavailableTutor struct{}

func (unavailableTutor) Help(_ context.Context, req tutor.HelpRequest) (tutor.Help, error) {
	return api.AuthoredHelp(req.Page, req.Level), nil
}

func (unavailableTutor) Chat(context.Context, tutor.Page, []tutor.Message, string, []problem.Solution, func(tutor.Event) error) (string, error) {
	return "", errNotConfigured
}

func (unavailableTutor) DesignFeedback(context.Context, tutor.Page, func(tutor.Event) error) (string, error) {
	return "", errNotConfigured
}

func (unavailableTutor) Warm(context.Context, tutor.Page) error { return errNotConfigured }

func (unavailableTutor) Status(context.Context) tutor.Status {
	return tutor.Status{State: "unavailable"}
}

// unavailableModels is used without a model directory. The API reports its error as models_unavailable.
type unavailableModels struct{}

func (unavailableModels) List(context.Context) (api.ModelList, error) {
	return api.ModelList{}, api.ErrModelsUnavailable
}

func (unavailableModels) Download(context.Context, string) error { return api.ErrModelsUnavailable }

func (unavailableModels) Pause(context.Context, string) error { return api.ErrModelsUnavailable }
