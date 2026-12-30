package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// start runs the server on a free port with the real content. stop waits for a clean end.
func start(t *testing.T, change func(*config)) (base string, stop func()) {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	cfg := loadConfig(func(string) string { return "" })
	cfg.addr, cfg.dataDir, cfg.contentDir, cfg.configDir = addr, t.TempDir(), "../../../content", "../../../config"
	if change != nil {
		change(&cfg)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg, slog.New(slog.NewJSONHandler(io.Discard, nil))) }()
	for range 200 {
		if conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", addr); err == nil {
			_ = conn.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return "http://" + addr, func() {
		t.Helper()
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("run: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("the server didn't stop")
		}
	}
}

func call(t *testing.T, base, method, path, body string) (int, string) {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), method, base+"/api/v1"+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Origin", base)
	r.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(data)
}

// TestServerWithoutHelpers covers the mode without a sandbox or a model. Everything else must work.
func TestServerWithoutHelpers(t *testing.T) {
	base, stop := start(t, nil)
	defer stop()
	for _, tt := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/health", "", 200, `"sandbox":"unavailable","tutor":"unavailable"`},
		{"GET", "/problems", "", 200, "shortest-return"},
		{"POST", "/problems/seat-holds/run", `{"language":"java","code":"x","custom_inputs":[]}`, 503, "sandbox_unavailable"},
		{"POST", "/snippets/run", `{"language":"java","code":"x"}`, 503, "sandbox_unavailable"},
		{"POST", "/problems/seat-holds/help", `{"language":"java","code":"x","more_help":true}`, 200, `"source":"authored"`},
		{"GET", "/tutor/status", "", 200, "unavailable"},
		{"POST", "/tutor/warm", `{"page_type":"app","page_id":"app"}`, 202, ""},
		{"POST", "/tutor/chat", `{"page":{"page_type":"app","page_id":"app"},"message":"Hi"}`, 200, "event: error\ndata: {\"code\":\"tutor_unavailable\""},
		{"GET", "/models", "", 503, "models_unavailable"},
		{"POST", "/models/small/download", "", 503, "models_unavailable"},
		{"DELETE", "/models/small/download", "", 503, "models_unavailable"},
	} {
		if status, body := call(t, base, tt.method, tt.path, tt.body); status != tt.status || !strings.Contains(body, tt.want) {
			t.Errorf("%s %s: %d %s", tt.method, tt.path, status, body)
		}
	}
}

func TestStartupErrors(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	good := config{addr: "127.0.0.1:0", dataDir: t.TempDir(), contentDir: "../../../content", configDir: "../../../config"}
	for want, change := range map[string]func(*config){
		"CONTENT_DIR": func(c *config) { c.contentDir = filepath.Join(t.TempDir(), "missing") },
		"CONFIG_DIR":  func(c *config) { c.configDir = t.TempDir() },
		"APP_ADDR":    func(c *config) { c.addr = "nonsense" },
	} {
		cfg := good
		change(&cfg)
		if err := run(t.Context(), cfg, log); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to name %s", err, want)
		}
	}
}
