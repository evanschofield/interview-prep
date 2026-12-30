package tutor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testModels lists three tiers. weights is the content of the "mid" file.
func testModels(t *testing.T, weights []byte, source string) *Models {
	t.Helper()
	if weights == nil {
		weights = []byte("weights")
	}
	sum := sha256.Sum256(weights)
	tier := func(id, name string, vram int) Tier {
		return Tier{ID: id, ModelName: name, MinVRAMMB: vram, Repo: "org/repo", Revision: "abc", File: id + ".gguf", SizeBytes: int64(len(weights)),
			SHA256: hex.EncodeToString(sum[:]), ContextTokens: 8192, MaxOutputTokens: 400, Flags: []string{"--cache-type-k", "q8_0", "--swa-full"}}
	}
	data, err := json.Marshal(map[string]any{"tiers": []Tier{tier("low", "Low", 0), tier("mid", "Mid", 8000), tier("high", "High", 23500)}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	config := filepath.Join(dir, "models.json")
	if err := os.WriteFile(config, data, 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := NewModels(ModelsConfig{ConfigFile: config, Dir: dir, ServerDir: "/models", HardwareFile: filepath.Join(dir, "hardware.json"), Source: source})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	return m
}

func stateOf(m *Models, id string) TierStatus {
	for _, s := range m.List() {
		if s.ID == id {
			return s
		}
	}
	return TierStatus{}
}

func TestDownloadResumesVerifiesAndPublishes(t *testing.T) {
	weights := []byte(strings.Repeat("0123456789", 5000))
	var ranges []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/repo/resolve/abc/mid.gguf" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		ranges = append(ranges, r.Header.Get("Range"))
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(string(weights)))
	}))
	defer server.Close()
	m := testModels(t, weights, server.URL)
	part := filepath.Join(m.cfg.Dir, "mid.gguf.part")
	if err := os.WriteFile(part, weights[:20000], 0o600); err != nil {
		t.Fatal(err)
	}
	if s := stateOf(m, "mid"); s.State != ModelPaused || s.DownloadedBytes != 20000 {
		t.Fatalf("got %+v", s)
	}
	if err := m.Download("mid"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return stateOf(m, "mid").State == ModelReady })
	m.Close()
	if len(ranges) != 1 || ranges[0] != "bytes=20000-" {
		t.Errorf("ranges: %v", ranges)
	}
	presets, _ := os.ReadFile(filepath.Join(m.cfg.Dir, presetsFile))
	if want := "[mid]\nmodel = /models/mid.gguf\nctx-size = 8192\ncache-type-k = q8_0\nswa-full = true\n"; !strings.Contains(string(presets), want) || strings.Contains(string(presets), "[low]") {
		t.Errorf("presets:\n%s", presets)
	}
}

func TestCorruptDownloadIsRemoved(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("wrong!!")) }))
	defer server.Close()
	m := testModels(t, []byte("weights"), server.URL)
	if err := m.Download("mid"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return stateOf(m, "mid").State == ModelFailed })
	if s := stateOf(m, "mid"); s.DownloadedBytes != 0 {
		t.Errorf("the corrupt file is still there: %+v", s)
	}
	if err := m.Download("nope"); err == nil {
		t.Error("an unknown tier should fail")
	}
}

func TestPauseKeepsThePartialFile(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("wei"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	defer close(release)
	m := testModels(t, []byte("weights"), server.URL)
	if err := m.Download("mid"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return stateOf(m, "mid").DownloadedBytes == 3 })
	if err := m.Pause("mid"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return stateOf(m, "mid").State == ModelPaused })
	if s := stateOf(m, "mid"); s.DownloadedBytes != 3 {
		t.Errorf("got %+v", s)
	}
}

func TestRecommend(t *testing.T) {
	m, err := NewModels(ModelsConfig{ConfigFile: filepath.Join("..", "..", "..", "config", "models.json"), Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		hw   Hardware
		want string
	}{
		{"no GPU", Hardware{RAMMB: 32000}, "small"},
		{"6 GB", Hardware{GPUs: []GPU{{MemoryMB: 6144, Backend: "cuda"}}}, "small"},
		{"8 GB", Hardware{GPUs: []GPU{{MemoryMB: 8188, Backend: "cuda"}}}, "8gb"},
		{"12 GB", Hardware{GPUs: []GPU{{MemoryMB: 12282, Backend: "cuda"}}}, "12gb"},
		{"16 GB", Hardware{GPUs: []GPU{{MemoryMB: 16303, Backend: "cuda"}}}, "12gb"},
		{"24 GB", Hardware{GPUs: []GPU{{MemoryMB: 24564, Backend: "cuda"}}}, "24gb"},
		{"8 GB Mac", Hardware{RAMMB: 8192, GPUs: []GPU{{MemoryMB: 8192, Backend: "metal"}}}, "small"},
		{"16 GB Mac", Hardware{RAMMB: 16384, GPUs: []GPU{{MemoryMB: 16384, Backend: "metal"}}}, "12gb"},
		{"32 GB Mac", Hardware{RAMMB: 32768, GPUs: []GPU{{MemoryMB: 32768, Backend: "metal"}}}, "24gb"},
	} {
		if got := recommend(m.tiers, c.hw); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestActiveTierFallsBackToASmallerOne(t *testing.T) {
	m := testModels(t, nil, "")
	hardware := `{"os":"linux","ram_mb":64000,"gpus":[{"name":"x","memory_mb":24564,"backend":"cuda"}]}`
	if err := os.WriteFile(m.cfg.HardwareFile, []byte(hardware), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ready := m.active(""); ready {
		t.Error("nothing is downloaded")
	}
	if err := os.WriteFile(filepath.Join(m.cfg.Dir, "mid.gguf"), []byte("weights"), 0o600); err != nil {
		t.Fatal(err)
	}
	if tier, ready := m.active(""); !ready || tier.ID != "mid" {
		t.Errorf("got %s, %v", tier.ID, ready)
	}
	if _, ready := m.active("high"); ready {
		t.Error("a chosen tier that isn't downloaded can't be used")
	}
}
