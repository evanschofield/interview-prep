package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/backend/internal/store"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
	"github.com/evanschofield/interview-prep/internal/problem"
)

const testHost = "localhost:18080"

// fakeRunner accepts everything unless run is set.
type fakeRunner struct {
	mu    sync.Mutex
	calls [][]problem.Test
	run   func(ctx context.Context, tests []problem.Test) (execution.Result, error)
	ready error
}

func accept(tests []problem.Test) execution.Result {
	res := execution.Result{Verdict: execution.VerdictAccepted}
	for _, t := range tests {
		tr := execution.TestResult{ID: t.ID, Verdict: execution.VerdictAccepted, TimeMS: 1.5, Input: "in " + t.ID, Expected: "want", Actual: "want"}
		if t.Visibility == "custom" {
			tr.Verdict, tr.Expected = "", ""
		}
		res.Tests = append(res.Tests, tr)
	}
	return res
}

// failFrom gives a wrong answer for every test from index n on, with details that name the test.
func failFrom(n int) func(context.Context, []problem.Test) (execution.Result, error) {
	return func(_ context.Context, tests []problem.Test) (execution.Result, error) {
		res := accept(tests)
		res.Verdict = execution.VerdictWrongAnswer
		for i := n; i < len(res.Tests); i++ {
			res.Tests[i].Verdict = execution.VerdictWrongAnswer
			res.Tests[i].Expected, res.Tests[i].Actual, res.Tests[i].Stdout = "exp "+tests[i].ID, "got "+tests[i].ID, "out "+tests[i].ID
		}
		return res, nil
	}
}

func (f *fakeRunner) RunTests(ctx context.Context, _ *problem.Problem, _, _ string, tests []problem.Test) (execution.Result, error) {
	f.mu.Lock()
	f.calls = append(f.calls, tests)
	run := f.run
	f.mu.Unlock()
	if run != nil {
		return run(ctx, tests)
	}
	return accept(tests), nil
}

func (f *fakeRunner) RunSnippet(context.Context, string, string) (execution.SnippetResult, error) {
	return execution.SnippetResult{Status: "ok", Stdout: "sugar\n", TimeMS: 12}, f.ready
}

func (f *fakeRunner) Ready(context.Context) error { return f.ready }

type chatCall struct {
	page       tutor.Page
	history    []tutor.Message
	message    string
	references []problem.Solution
}

// fakeTutor records every page that it gets and refuses one that breaks the rule in the tutor package.
type fakeTutor struct {
	t     *testing.T
	mu    sync.Mutex
	chats []chatCall
	helps []tutor.HelpRequest
	pages []tutor.Page
	reply func(ctx context.Context, emit func(tutor.Event) error) (string, error)
	help  func(tutor.HelpRequest) (tutor.Help, error)
	state string
	warm  chan struct{}
}

func (f *fakeTutor) record(p tutor.Page) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pages = append(f.pages, p)
	if !p.Unlocked && (len(p.Solutions) > 0 || p.Answer != "" || p.Rubric != "" || p.SampleAnswer != "") {
		f.t.Errorf("a locked %s page has answers", p.Type)
	}
}

func (f *fakeTutor) generate(ctx context.Context, emit func(tutor.Event) error) (string, error) {
	if f.reply != nil {
		return f.reply(ctx, emit)
	}
	for _, e := range []tutor.Event{{Kind: tutor.EventQueued, Position: 1}, {Kind: tutor.EventDelta, Text: "Look at "}, {Kind: tutor.EventDelta, Text: "`left`.\n\nWhy?"}} {
		if err := emit(e); err != nil {
			return "", err
		}
	}
	return "Look at `left`.\n\nWhy?", nil
}

func (f *fakeTutor) Help(_ context.Context, req tutor.HelpRequest) (tutor.Help, error) {
	f.record(req.Page)
	f.mu.Lock()
	f.helps = append(f.helps, req)
	f.mu.Unlock()
	if f.help != nil {
		return f.help(req)
	}
	return tutor.Help{Source: "model", Message: "Look again.", Question: "Why?", Level: req.Level, Highlights: []tutor.Highlight{
		{Target: "problem", Start: 0, End: 1, Quote: "A", Category: "clue", Note: "n"},
	}}, nil
}

func (f *fakeTutor) Chat(ctx context.Context, p tutor.Page, history []tutor.Message, message string, refs []problem.Solution, emit func(tutor.Event) error) (string, error) {
	f.record(p)
	f.mu.Lock()
	f.chats = append(f.chats, chatCall{p, history, message, refs})
	f.mu.Unlock()
	return f.generate(ctx, emit)
}

func (f *fakeTutor) DesignFeedback(ctx context.Context, p tutor.Page, emit func(tutor.Event) error) (string, error) {
	f.record(p)
	return f.generate(ctx, emit)
}

func (f *fakeTutor) Warm(_ context.Context, p tutor.Page) error {
	f.record(p)
	f.warm <- struct{}{}
	return nil
}

func (f *fakeTutor) Status(context.Context) tutor.Status {
	return tutor.Status{State: f.state, ModelName: "Test model"}
}

func (f *fakeTutor) lastChat() chatCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chats[len(f.chats)-1]
}

type fakeModels struct{ err error }

func (m fakeModels) List(context.Context) (ModelList, error) {
	return ModelList{Hardware: Hardware{Os: "linux", RamMb: 1}, RecommendedTier: "small", Tiers: []ModelTier{{Id: "small", ModelName: "m", License: "MIT", State: ModelTierStateReady}}}, m.err
}
func (m fakeModels) Download(_ context.Context, tier string) error { return m.tier(tier) }
func (m fakeModels) Pause(_ context.Context, tier string) error    { return m.tier(tier) }
func (m fakeModels) tier(tier string) error {
	if tier != "small" {
		return ErrUnknownTier
	}
	return m.err
}

// app is a running server with fakes behind it. It checks every JSON response against the contract.
type app struct {
	t       *testing.T
	server  *Server
	http    *httptest.Server
	runner  *fakeRunner
	tutor   *fakeTutor
	store   *store.Store
	lib     *content.Library
	logs    *lockedBuffer
	applied []Settings

	mu   sync.Mutex
	now  time.Time
	hits map[string]bool // Operations that succeeded.
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// testContent is a fixed copy of the sample content, so that tests can rely on its details while content/ grows.
var testContent = sync.OnceValues(func() (*content.Library, error) { return content.Load(os.DirFS("testdata/content")) })

func newApp(t *testing.T) *app {
	t.Helper()
	lib, err := testContent()
	if err != nil {
		t.Fatal(err)
	}
	return newAppWith(t, lib)
}

func newAppWith(t *testing.T, lib *content.Library) *app {
	t.Helper()
	db, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Reindex(t.Context(), lib.Docs()); err != nil {
		t.Fatal(err)
	}
	a := &app{t: t, runner: &fakeRunner{}, tutor: &fakeTutor{t: t, state: "ready", warm: make(chan struct{}, 10)}, store: db, lib: lib,
		logs: &lockedBuffer{}, now: time.UnixMilli(1_800_000_000_000), hits: map[string]bool{}}
	a.server, err = newServer(t.Context(), Config{
		Version: "test", ProductName: "Interview prep", Hosts: []string{testHost}, Store: db, Content: lib,
		Runner: a.runner, Tutor: a.tutor, Models: fakeModels{},
		Static:      http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }),
		Log:         slog.New(slog.NewJSONHandler(a.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		StarterCode: func(sig problem.Signature, language string) (string, error) { return language + " " + sig.Name, nil },
		OnSettings:  func(s Settings) { a.applied = append(a.applied, s) },
		Now: func() time.Time {
			a.mu.Lock()
			defer a.mu.Unlock()
			return a.now
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	a.http = httptest.NewServer(a.server.handler())
	t.Cleanup(func() {
		a.http.Close()
		_ = db.Close()
	})
	return a
}

func (a *app) advance(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.now = a.now.Add(d)
}

func (a *app) request(method, path string, body any) *http.Request {
	a.t.Helper()
	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(b)
	default:
		js, err := json.Marshal(b)
		if err != nil {
			a.t.Fatal(err)
		}
		reader = bytes.NewReader(js)
	}
	r, err := http.NewRequestWithContext(a.t.Context(), method, a.http.URL+path, reader)
	if err != nil {
		a.t.Fatal(err)
	}
	r.Host = testHost
	r.Header.Set("Origin", "http://"+testHost)
	r.Header.Set("Content-Type", "application/json")
	return r
}

type response struct {
	status int
	header http.Header
	body   string
}

func (a *app) send(r *http.Request) response {
	a.t.Helper()
	res, err := a.http.Client().Do(r)
	if err != nil {
		a.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		a.t.Fatal(err)
	}
	out := response{res.StatusCode, res.Header, string(body)}
	a.checkContract(r, out)
	return out
}

// checkContract finds the operation of a request and validates the response against its schema.
func (a *app) checkContract(r *http.Request, res response) {
	a.t.Helper()
	mux := http.NewServeMux()
	for pattern := range a.server.contract.operations {
		mux.HandleFunc(pattern, func(http.ResponseWriter, *http.Request) {})
	}
	_, pattern := mux.Handler(r)
	op := a.server.contract.operations[pattern]
	if op == nil {
		return
	}
	if res.status < 300 {
		a.mu.Lock()
		a.hits[op.id] = true
		a.mu.Unlock()
	}
	schema := op.responses["default"]
	if res.status < 300 {
		if schema = op.responses[jsonStatus(res.status)]; schema == nil {
			if res.header.Get("Content-Type") == "application/json" {
				a.t.Errorf("%s: unexpected JSON for %d", op.id, res.status)
			}
			return
		}
	}
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(res.body))
	if err != nil {
		a.t.Errorf("%s: %d response isn't JSON: %q", op.id, res.status, res.body)
		return
	}
	if err := schema.Validate(doc); err != nil {
		a.t.Errorf("%s: %d response breaks the contract: %v\n%s", op.id, res.status, err, res.body)
	}
}

func jsonStatus(n int) string {
	js, _ := json.Marshal(n)
	return string(js)
}

func (a *app) do(method, path string, body any) response {
	a.t.Helper()
	return a.send(a.request(method, basePath+path, body))
}

// ok sends a request that must give the status, and decodes a JSON response.
func ok[T any](a *app, status int, method, path string, body any) T {
	a.t.Helper()
	var v T
	res := a.do(method, path, body)
	if res.status != status {
		a.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.status, status, res.body)
	}
	if status == http.StatusOK && res.header.Get("Content-Type") == "application/json" {
		if err := json.Unmarshal([]byte(res.body), &v); err != nil {
			a.t.Fatal(err)
		}
	}
	return v
}

// fails sends a request that must give the status and error code.
func (a *app) fails(status int, code, method, path string, body any) {
	a.t.Helper()
	res := a.do(method, path, body)
	var e Error
	_ = json.Unmarshal([]byte(res.body), &e)
	if res.status != status || e.Code != code || e.Message == "" {
		a.t.Errorf("%s %s: got %d %q, want %d %s", method, path, res.status, res.body, status, code)
	}
}

type sse struct{ event, data string }

func events(t *testing.T, body io.Reader) []sse {
	t.Helper()
	var out []sse
	var cur sse
	sc := bufio.NewScanner(body)
	for sc.Scan() {
		line := sc.Text()
		if v, ok := strings.CutPrefix(line, "event: "); ok {
			cur.event = v
		} else if v, ok := strings.CutPrefix(line, "data: "); ok {
			cur.data = v
		} else if line == "" {
			out = append(out, cur)
			cur = sse{}
		} else {
			t.Errorf("unexpected line %q", line)
		}
	}
	return out
}

// chat sends a chat body and returns the events.
func (a *app) chat(body any) []sse {
	a.t.Helper()
	res := a.do("POST", "/tutor/chat", body)
	if res.status != 200 || res.header.Get("Content-Type") != "text/event-stream" {
		a.t.Fatalf("chat: %d %s", res.status, res.body)
	}
	return events(a.t, strings.NewReader(res.body))
}

type obj = map[string]any

func chatBody(kind, id, message string) obj {
	return obj{"page": obj{"page_type": kind, "page_id": id}, "message": message}
}

func notes(text string) obj {
	return obj{"requirements": text, "estimates": "", "api": "", "data_model": "", "high_level": "", "deep_dives": "", "trade_offs": ""}
}

const session = "7d3f1f0e-7f5e-4b0a-9a51-5d0c2a3e9b11"
