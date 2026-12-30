package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/store"
)

func TestSettings(t *testing.T) {
	a := newApp(t)
	s := ok[Settings](a, 200, "GET", "/settings", nil)
	if s != defaultSettings() || len(a.applied) != 1 {
		t.Errorf("got %+v, applied %d times", s, len(a.applied))
	}
	s.VimMode, s.TutorEndpoint, s.TutorTier, s.EditorFontSize = true, ptr("http://127.0.0.1:11434/v1"), ptr("12gb"), 18
	ok[Settings](a, 200, "PATCH", "/settings", s)
	got := ok[Settings](a, 200, "GET", "/settings", nil)
	if !got.VimMode || *got.TutorEndpoint != *s.TutorEndpoint || *got.TutorTier != "12gb" || got.EditorFontSize != 18 {
		t.Errorf("got %+v", got)
	}
	if len(a.applied) != 2 || !a.applied[1].VimMode {
		t.Errorf("the tutor wasn't told: %+v", a.applied)
	}
	s.TutorEndpoint = ptr("https://api.example.com/v1")
	a.fails(400, "invalid_endpoint", "PATCH", "/settings", s)
	s.TutorEndpoint, s.TutorTier = nil, ptr("../../etc")
	a.fails(400, "invalid_tier", "PATCH", "/settings", s)
	s.TutorTier, s.EditorFontSize = nil, 100
	a.fails(400, "invalid_request", "PATCH", "/settings", s)
	if after := ok[Settings](a, 200, "GET", "/settings", nil); *after.TutorEndpoint != "http://127.0.0.1:11434/v1" {
		t.Errorf("a rejected change was saved: %+v", after)
	}
}

func TestSettingsChangeKeepsOtherFields(t *testing.T) {
	a := newApp(t)
	ok[Settings](a, 200, "PATCH", "/settings", obj{"tutor_tier": "12gb", "editor_font_size": 18})
	got := ok[Settings](a, 200, "PATCH", "/settings", obj{"vim_mode": true})
	if !got.VimMode || got.EditorFontSize != 18 || got.TutorTier == nil || *got.TutorTier != "12gb" {
		t.Errorf("got %+v", got)
	}
	if got := ok[Settings](a, 200, "PATCH", "/settings", obj{"tutor_tier": nil}); got.TutorTier != nil || !got.VimMode {
		t.Errorf("null doesn't reset only its own field: %+v", got)
	}
	a.fails(400, "invalid_request", "PATCH", "/settings", obj{})
	a.fails(400, "invalid_request", "PATCH", "/settings", obj{"unknown": 1})
	a.fails(400, "invalid_request", "PATCH", "/settings", obj{"vim_mode": nil})

	// Pages that save at the same time keep each other's changes, and the tutor ends up with all of them.
	var wg sync.WaitGroup
	for _, change := range []obj{{"show_timer": true}, {"tutor_idle_minutes": 5}, {"default_language": "java"}, {"editor_font_size": 20}} {
		wg.Go(func() { a.do("PATCH", "/settings", change) })
	}
	wg.Wait()
	got = ok[Settings](a, 200, "GET", "/settings", nil)
	if !got.ShowTimer || got.TutorIdleMinutes != 5 || got.DefaultLanguage != "java" || got.EditorFontSize != 20 {
		t.Errorf("a change was lost: %+v", got)
	}
	if last := a.applied[len(a.applied)-1]; last != got {
		t.Errorf("the tutor has %+v, want %+v", last, got)
	}
}

func TestInvalidStoredSettingIsIgnored(t *testing.T) {
	a := newApp(t)
	for key, value := range map[string]string{"tutor_endpoint": `"https://evil.example"`, "from_the_future": `1`, "vim_mode": `true`} {
		if err := a.store.SaveSetting(t.Context(), store.SaveSettingParams{Key: key, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	if s := ok[Settings](a, 200, "GET", "/settings", nil); s.TutorEndpoint != nil || !s.VimMode {
		t.Errorf("got %+v", s)
	}
}

func TestExportEraseImport(t *testing.T) {
	a := newApp(t)
	ok[any](a, 204, "PUT", "/problems/seat-holds/drafts/java", obj{"code": "draft \"é\""})
	ok[any](a, 200, "POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": "good"})
	ok[any](a, 204, "PUT", "/design-prompts/clinic-reminders/attempt", obj{"notes": notes("n"), "canvas": obj{"elements": []any{}}})
	a.chat(chatBody("lesson", "hash-tables", "Hi"))
	set := ok[Settings](a, 200, "GET", "/settings", nil)
	set.VimMode = true
	ok[Settings](a, 200, "PATCH", "/settings", set)
	item := ok[RapidFireItem](a, 200, "POST", "/rapid-fire/next", obj{"session_id": session, "difficulties": []string{"easy"}})
	a.answer(item, obj{"option": 0})

	res := a.do("GET", "/data/export", nil)
	if !strings.HasPrefix(res.header.Get("Content-Disposition"), "attachment;") {
		t.Error("the export isn't a download")
	}
	for _, body := range []any{nil, obj{}, obj{"confirm": "yes"}, obj{"confirm": true}, obj{"confirm": "erase", "x": 1}} {
		if res := a.do("POST", "/data/erase", body); res.status != 400 {
			t.Errorf("erase with %v: %d", body, res.status)
		}
	}
	ok[Problem](a, 200, "GET", "/problems/seat-holds", nil)
	ok[any](a, 204, "POST", "/data/erase", obj{"confirm": "erase"})
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Status != ProblemStatusNotStarted || p.Drafts.Java != nil {
		t.Errorf("after erase: %+v", p)
	}
	if a.server.runs.get("core-0003", "java") != nil {
		t.Error("erase kept the last result in memory")
	}
	if a.applied[len(a.applied)-1].VimMode {
		t.Error("the tutor wasn't told about the erased settings")
	}

	ok[any](a, 204, "POST", "/data/import", res.body)
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Status != ProblemStatusSolved || *p.Drafts.Java != "draft \"é\"" {
		t.Errorf("after import: %+v", p)
	}
	if !ok[Settings](a, 200, "GET", "/settings", nil).VimMode || !a.applied[len(a.applied)-1].VimMode {
		t.Error("settings weren't imported")
	}
	if m := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/lesson/hash-tables", nil); len(m) != 2 {
		t.Errorf("messages = %+v", m)
	}
}

func TestImportIsValidated(t *testing.T) {
	a := newApp(t)
	ok[any](a, 204, "PUT", "/problems/seat-holds/drafts/java", obj{"code": "keep me"})
	file := func(table string, rows ...obj) obj {
		return obj{"format_version": 1, "exported_at": 1, "tables": obj{table: rows}}
	}
	design := func(notesJSON, marks string, canvas any) obj {
		return obj{"id": 1, "prompt_id": "sd-001", "notes": notesJSON, "canvas": canvas, "self_marks": marks, "started_at": 1, "updated_at": 1}
	}
	for name, body := range map[string]any{
		"remote endpoint":  file("settings", obj{"key": "tutor_endpoint", "value": `"https://evil.example/v1"`, "updated_at": 1}),
		"unknown setting":  file("settings", obj{"key": "admin", "value": `true`, "updated_at": 1}),
		"bad setting":      file("settings", obj{"key": "vim_mode", "value": `"x"`, "updated_at": 1}),
		"setting not JSON": file("settings", obj{"key": "vim_mode", "value": `{`, "updated_at": 1}),
		"unknown table":    file("sqlite_master", obj{"sql": "x"}),
		"unknown column":   file("drafts", obj{"nope": 1}),
		"notes":            file("design_attempts", design(`{}`, `{}`, nil)),
		"marks":            file("design_attempts", design(emptyNotes, `{"scope":"perfect"}`, nil)),
		"canvas":           file("design_attempts", design(emptyNotes, `{}`, `[]`)),
	} {
		a.fails(400, "invalid_import", "POST", "/data/import", body)
		if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.Drafts.Java == nil || *p.Drafts.Java != "keep me" {
			t.Fatalf("%s: the old data is gone", name)
		}
	}
	a.fails(400, "invalid_request", "POST", "/data/import", obj{"format_version": 2, "exported_at": 1, "tables": obj{}})
	ok[any](a, 204, "POST", "/data/import", file("design_attempts", design(emptyNotes, `{"scope":"covered"}`, `{}`)))
}

func TestModels(t *testing.T) {
	a := newApp(t)
	if m := ok[ModelList](a, 200, "GET", "/models", nil); m.RecommendedTier != "small" || len(m.Tiers) != 1 {
		t.Errorf("got %+v", m)
	}
	ok[any](a, 202, "POST", "/models/small/download", nil)
	ok[any](a, 204, "DELETE", "/models/small/download", nil)
	a.fails(404, "not_found", "POST", "/models/huge/download", nil)
	a.server.Models = fakeModels{ErrModelsUnavailable}
	a.fails(503, "models_unavailable", "GET", "/models", nil)
	a.fails(503, "models_unavailable", "POST", "/models/small/download", nil)
}

func TestTutorStates(t *testing.T) {
	a := newApp(t)
	for state, want := range map[string]HealthTutor{"ready": "ready", "unloaded": "ready", "loading": "loading", "unavailable": "unavailable", "nonsense": "unavailable"} {
		a.tutor.state = state
		if h := ok[Health](a, 200, "GET", "/health", nil); h.Tutor != want || h.ProductName != "Interview prep" || h.Version != "test" {
			t.Errorf("%s: %+v", state, h)
		}
		ok[TutorStatus](a, 200, "GET", "/tutor/status", nil)
	}
}

// TestEveryOperation proves that each operation in the contract works at least once. Each response is also validated.
func TestEveryOperation(t *testing.T) {
	a := newApp(t)
	const p, d = "/problems/seat-holds", "/design-prompts/clinic-reminders"
	code := obj{"language": "python", "code": "x"}
	for _, call := range []struct {
		method, path string
		body         any
	}{
		{"GET", "/health", nil}, {"GET", "/settings", nil}, {"PATCH", "/settings", defaultSettings()},
		{"GET", "/problems", nil}, {"GET", p, nil}, {"PUT", p + "/drafts/python", obj{"code": "x"}}, {"DELETE", p + "/drafts/python", nil},
		{"POST", p + "/run", obj{"language": "python", "code": "x", "custom_inputs": []string{}}}, {"POST", p + "/submissions", code},
		{"GET", p + "/submissions", nil}, {"POST", p + "/solutions/reveal", nil}, {"GET", p + "/solutions", nil}, {"POST", "/snippets/run", code},
		{"POST", p + "/help", obj{"language": "python", "code": "x", "more_help": false}}, {"GET", "/tutor/status", nil},
		{"POST", "/tutor/warm", obj{"page_type": "app", "page_id": "app"}}, {"POST", "/tutor/chat", chatBody("app", "app", "Hi")},
		{"GET", "/tutor/conversations/app/app", nil}, {"DELETE", "/tutor/conversations/app/app", nil},
		{"GET", "/models", nil}, {"POST", "/models/small/download", nil}, {"DELETE", "/models/small/download", nil},
		{"GET", "/lessons", nil}, {"GET", "/lessons/hash-tables", nil}, {"PUT", "/lessons/hash-tables/completion", obj{"completed": true}},
		{"GET", "/search?q=hash", nil}, {"GET", "/rapid-fire/topics", nil}, {"POST", "/rapid-fire/next", obj{"session_id": session, "difficulties": []string{"easy"}}},
		{"POST", "/rapid-fire/items/1/answer", obj{"option": 1}}, {"GET", "/design-prompts", nil}, {"PUT", d + "/attempt", obj{"notes": notes("n"), "canvas": nil}},
		{"GET", d, nil}, {"POST", d + "/review", nil}, {"GET", d + "/review", nil}, {"PUT", d + "/review/marks", obj{}}, {"POST", d + "/review/feedback", nil},
		{"GET", "/home", nil}, {"GET", "/progress", nil},
	} {
		if res := a.do(call.method, call.path, call.body); res.status >= 300 {
			t.Errorf("%s %s: %d %s", call.method, call.path, res.status, res.body)
		}
	}
	export := a.do("GET", "/data/export", nil)
	ok[any](a, 204, "POST", "/data/erase", obj{"confirm": "erase"})
	ok[any](a, 204, "POST", "/data/import", export.body)
	var missing []string
	for _, op := range a.server.contract.operations {
		if !a.hits[op.id] {
			missing = append(missing, op.id)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 || len(a.server.contract.operations) != 41 {
		t.Errorf("%d operations, not tested: %v", len(a.server.contract.operations), missing)
	}
}

// benchmarkList measures GET /problems through all middleware, without the network.
func benchmarkList(b *testing.B, lib *content.Library) {
	db, err := store.Open(b.Context(), b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	for i, p := range lib.Problems {
		if i%3 == 0 {
			if err := db.MarkProblemSolved(b.Context(), store.MarkProblemSolvedParams{ProblemID: p.ID, SolvedAt: nullInt(1)}); err != nil {
				b.Fatal(err)
			}
		}
	}
	h, err := New(b.Context(), Config{Hosts: []string{testHost}, Store: db, Content: lib, Log: slog.New(slog.NewJSONHandler(io.Discard, nil)), Static: http.NotFoundHandler()})
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		r := httptest.NewRequestWithContext(b.Context(), "GET", basePath+"/problems", nil)
		r.Host = testHost
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.Len() < 100_000 {
			b.Fatal(w.Code, w.Body.Len())
		}
	}
}

func TestCompression(t *testing.T) {
	a := newApp(t)
	fetch := func(method, path, encoding string, body any) (http.Header, []byte) {
		t.Helper()
		r := a.request(method, basePath+path, body)
		r.Header.Set("Accept-Encoding", encoding) // Set by hand, so that the client doesn't decode the response.
		res, err := a.http.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = res.Body.Close() }()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.Header, data
	}
	h, body := fetch("GET", "/lessons/hash-tables", "br, gzip", nil)
	if h.Get("Content-Encoding") != "gzip" || h.Get("Vary") != "Accept-Encoding" {
		t.Fatalf("headers = %v", h)
	}
	z, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	var l Lesson
	if err := json.NewDecoder(z).Decode(&l); err != nil || l.Slug != "hash-tables" {
		t.Errorf("got %+v, %v", l, err)
	}
	if h, _ := fetch("GET", "/lessons/hash-tables", "gzip;q=0", nil); h.Get("Content-Encoding") != "" {
		t.Error("compressed for a client that refuses it")
	}
	if h, _ := fetch("POST", "/tutor/chat", "gzip", chatBody("app", "app", "Hi")); h.Get("Content-Encoding") != "" || h.Get("Content-Type") != "text/event-stream" {
		t.Errorf("the event stream is compressed: %v", h)
	}
}
