package tutor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/goccy/go-yaml"
)

// fakeServer stands in for llama-server in router mode and records every request body.
type fakeServer struct {
	*httptest.Server
	mu       sync.Mutex
	bodies   []string
	auth     []string
	unloaded []string
	replies  []string // one per completion. The last one repeats.
	state    string
	block    chan struct{} // when set, completions send one piece and then wait
	canceled chan struct{}
	// refuseSchema answers 400 to schema requests, like some custom servers.
	refuseSchema bool
}

func newFakeServer(t *testing.T, replies ...string) *fakeServer {
	t.Helper()
	f := &fakeServer{replies: replies, state: "loaded", canceled: make(chan struct{}, 8)}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeServer) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	f.mu.Unlock()
	switch r.URL.Path {
	case "/v1/models", "/models":
		_, _ = fmt.Fprintf(w, `{"data":[{"id":"mid","status":{"value":%q}}]}`, f.state)
	case "/models/unload":
		f.mu.Lock()
		f.unloaded = append(f.unloaded, string(body))
		f.mu.Unlock()
		_, _ = io.WriteString(w, `{"success":true}`)
	case "/v1/chat/completions":
		if f.refuseSchema && strings.Contains(string(body), "response_format") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		n := len(f.bodies)
		f.bodies = append(f.bodies, string(body))
		reply := f.replies[min(n, len(f.replies)-1)]
		f.mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		runes := []rune(reply)
		for i := 0; i < len(runes); i += 5 {
			data, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": string(runes[i:min(i+5, len(runes))])}}}})
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			w.(http.Flusher).Flush()
			if f.block != nil {
				select {
				case <-f.block:
				case <-r.Context().Done():
					f.canceled <- struct{}{}
					return
				}
			}
		}
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fakeServer) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.bodies...)
}

func (f *fakeServer) unloads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.unloaded)
}

// newTutor connects a tutor to the fake server, with one small downloaded model named "mid".
func newTutor(t *testing.T, f *fakeServer) *Tutor {
	t.Helper()
	models := testModels(t, nil, "")
	if err := os.WriteFile(filepath.Join(models.cfg.Dir, "mid.gguf"), []byte("weights"), 0o600); err != nil {
		t.Fatal(err)
	}
	tutor, err := New(Config{URL: f.URL, APIKey: "key", Models: models, Runtime: Runtime{Enabled: true, Tier: "mid"}, RequestsPerMinute: 1000})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tutor.Close)
	return tutor
}

func loadProblem(t *testing.T, slug string) *problem.Problem {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "content", "problems", "core", slug+".yaml")) // #nosec G304 -- a fixed path in the repository
	if err != nil {
		t.Fatal(err)
	}
	var p problem.Problem
	if data, err = yaml.YAMLToJSON(data); err == nil {
		err = json.Unmarshal(data, &p)
	}
	if err != nil {
		t.Fatal(err)
	}
	return &p
}

type recorder struct{ events []Event }

func (r *recorder) emit(e Event) error { r.events = append(r.events, e); return nil }

// visible replays the events the way the browser does.
func (r *recorder) visible() string {
	text := ""
	for _, e := range r.events {
		switch e.Kind {
		case EventDelta:
			text += e.Text
		case EventReplace:
			text = e.Text
		}
	}
	return text
}

func chat(t *testing.T, tutor *Tutor, page Page, history []Message, message string, refs []problem.Solution) (string, *recorder) {
	t.Helper()
	r := &recorder{}
	text, err := tutor.Chat(context.Background(), page, history, message, refs, r.emit)
	if err != nil {
		t.Fatal(err)
	}
	if r.visible() != text {
		t.Fatalf("the browser would show %q, but %q would be stored", r.visible(), text)
	}
	return text, r
}
