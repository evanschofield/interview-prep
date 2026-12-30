package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/evanschofield/interview-prep/backend/internal/store"
)

// GetHealth implements ServerInterface.
func (s *Server) GetHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	out := Health{Version: s.Version, ProductName: s.ProductName, Sandbox: HealthSandboxReady}
	if s.Runner.Ready(ctx) != nil {
		out.Sandbox = HealthSandboxUnavailable
	}
	status, err := s.tutorStatus(ctx)
	switch status.State {
	case TutorStatusStateReady, TutorStatusStateUnloaded: // An unloaded model loads when it is needed.
		out.Tutor = HealthTutorReady
	case TutorStatusStateLoading:
		out.Tutor = HealthTutorLoading
	case TutorStatusStateOff:
		out.Tutor = HealthTutorOff
	default:
		out.Tutor = HealthTutorUnavailable
	}
	s.reply(w, r, out, err)
}

func defaultSettings() Settings {
	return Settings{DefaultLanguage: Python, EditorFontSize: 14, TutorEnabled: true, TutorIdleMinutes: 15}
}

// loadSettings returns the stored settings over the defaults.
func (s *Server) loadSettings(ctx context.Context) (Settings, error) {
	rows, err := s.Store.ListSettings(ctx)
	if err != nil {
		return Settings{}, err
	}
	values := map[string]json.RawMessage{}
	for _, row := range rows {
		values[row.Key] = json.RawMessage(row.Value)
	}
	out, err := s.mergeSettings(values)
	if err == nil {
		return out, nil
	}
	// Another version of the app may have stored something else. Keep what is still valid instead of refusing to start.
	valid := map[string]json.RawMessage{}
	for key, value := range values {
		valid[key] = value
		if _, err := s.mergeSettings(valid); err != nil {
			delete(valid, key)
			s.log.Warn("ignored an invalid stored setting", "key", key)
		}
	}
	return s.mergeSettings(valid)
}

// mergeSettings puts values over the defaults and validates the result.
func (s *Server) mergeSettings(values map[string]json.RawMessage) (Settings, error) {
	merged := map[string]json.RawMessage{}
	js, err := json.Marshal(defaultSettings())
	if err != nil {
		return Settings{}, err
	}
	if err := json.Unmarshal(js, &merged); err != nil {
		return Settings{}, err
	}
	for k, v := range values {
		merged[k] = v
	}
	if js, err = json.Marshal(merged); err != nil {
		return Settings{}, err
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(js))
	if err != nil {
		return Settings{}, err
	}
	if err := s.schemas.settings(doc); err != nil {
		return Settings{}, err
	}
	var out Settings
	if err := json.Unmarshal(js, &out); err != nil {
		return Settings{}, err
	}
	return out, checkSettings(out)
}

var tierID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// checkSettings adds the rules that the contract states in words.
func checkSettings(v Settings) error {
	if v.TutorTier != nil && !tierID.MatchString(*v.TutorTier) {
		return badRequest("invalid_tier", "That model tier doesn't exist.")
	}
	if v.TutorEndpoint != nil {
		return checkEndpoint(*v.TutorEndpoint)
	}
	return nil
}

// applySettings passes the stored settings to the tutor.
func (s *Server) applySettings(ctx context.Context) error {
	settings, err := s.loadSettings(ctx)
	if err == nil && s.OnSettings != nil {
		s.OnSettings(settings)
	}
	return err
}

// GetSettings implements ServerInterface.
func (s *Server) GetSettings(w http.ResponseWriter, r *http.Request) {
	out, err := s.loadSettings(r.Context())
	s.reply(w, r, out, err)
}

// UpdateSettings implements ServerInterface.
func (s *Server) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	out, err := s.saveSettings(r)
	s.reply(w, r, out, err)
}

func (s *Server) saveSettings(r *http.Request) (Settings, error) {
	// A map keeps the difference between a field that is null and one that is left out.
	change, err := decode[map[string]json.RawMessage](r)
	if err != nil {
		return Settings{}, err
	}
	if _, err := s.mergeSettings(change); err != nil {
		return Settings{}, err
	}
	// Without the lock, two changes at once could give the tutor the older settings last.
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	err = s.Store.Tx(r.Context(), func(q *store.Queries) error {
		for key, value := range change {
			if err := q.SaveSetting(r.Context(), store.SaveSettingParams{Key: key, Value: string(value), UpdatedAt: s.now()}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Settings{}, err
	}
	if err := s.applySettings(r.Context()); err != nil {
		return Settings{}, err
	}
	return s.loadSettings(r.Context())
}

// ExportData implements ServerInterface.
func (s *Server) ExportData(w http.ResponseWriter, r *http.Request) {
	slow(w)
	tables, err := s.Store.Export(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="interview-prep-`+s.Now().UTC().Format("2006-01-02")+`.json"`)
	s.write(w, r, http.StatusOK, DataExport{FormatVersion: 1, ExportedAt: s.now(), Tables: tables})
}

// ImportData implements ServerInterface.
func (s *Server) ImportData(w http.ResponseWriter, r *http.Request) {
	slow(w)
	s.finish(w, r, http.StatusNoContent, s.importData(r))
}

func (s *Server) importData(r *http.Request) error {
	body, err := decode[DataExport](r)
	if err != nil {
		return err
	}
	if err := s.checkImport(body.Tables); err != nil {
		return err
	}
	return s.replaceData(r.Context(), func(ctx context.Context) error {
		err := s.Store.Import(ctx, body.Tables)
		if errors.Is(err, store.ErrInvalidImport) {
			return badRequest("invalid_import", "This file doesn't match the app's data. Nothing was changed. "+err.Error()+".")
		}
		return err
	})
}

// checkImport applies the rules that the API enforces when the same data is saved normally. Without it, an import could
// point the tutor at a server on the internet, or store notes that the design page can't read.
func (s *Server) checkImport(tables map[string][]store.Row) error {
	invalid := func(table string) error {
		return badRequest("invalid_import", "This file doesn't match the app's data. Nothing was changed. Table: "+table+".")
	}
	parse := func(v any) (any, bool) {
		text, ok := v.(string)
		if !ok {
			return nil, false
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(text)))
		return doc, err == nil
	}
	settings := map[string]json.RawMessage{}
	for _, row := range tables["settings"] {
		key, keyOK := row["key"].(string)
		value, valueOK := row["value"].(string)
		if !keyOK || !valueOK || !json.Valid([]byte(value)) {
			return invalid("settings")
		}
		settings[key] = json.RawMessage(value)
	}
	if _, err := s.mergeSettings(settings); err != nil {
		return invalid("settings")
	}
	for _, row := range tables["design_attempts"] {
		notes, ok := parse(row["notes"])
		var canvas any
		if row["canvas"] != nil && ok {
			canvas, ok = parse(row["canvas"])
		}
		if !ok || s.schemas.attempt(map[string]any{"notes": notes, "canvas": canvas}) != nil {
			return invalid("design_attempts")
		}
		if row["self_marks"] != nil {
			if marks, ok := parse(row["self_marks"]); !ok || s.schemas.marks(marks) != nil {
				return invalid("design_attempts")
			}
		}
	}
	return nil
}

// replaceData runs fn, which replaces user data, and drops everything in memory that came from the old data.
func (s *Server) replaceData(ctx context.Context, fn func(context.Context) error) error {
	// Once it has started, it must finish even if the browser leaves.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	if err := fn(ctx); err != nil {
		return err
	}
	s.epoch++
	s.runs.clear()
	return s.applySettings(ctx)
}

// EraseData implements ServerInterface. The contract accepts only the literal confirmation, and validate checks it.
func (s *Server) EraseData(w http.ResponseWriter, r *http.Request) {
	slow(w)
	body, err := decode[EraseDataJSONBody](r)
	if err == nil && body.Confirm != "erase" {
		err = badRequest("not_confirmed", "Confirm that you want to erase your data.")
	}
	if err == nil {
		err = s.replaceData(r.Context(), s.Store.Erase)
	}
	s.finish(w, r, http.StatusNoContent, err)
}
