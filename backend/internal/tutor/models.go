package tutor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Tier is one entry of config/models.json.
type Tier struct {
	ID              string   `json:"id"`
	ModelName       string   `json:"model_name"`
	MinVRAMMB       int      `json:"min_vram_mb"`
	Repo            string   `json:"repo"`
	Revision        string   `json:"revision"`
	File            string   `json:"file"`
	SizeBytes       int64    `json:"size_bytes"`
	SHA256          string   `json:"sha256"`
	License         string   `json:"license"`
	ContextTokens   int      `json:"context_tokens"`
	MaxOutputTokens int      `json:"max_output_tokens"`
	Flags           []string `json:"flags"`
	Evaluated       bool     `json:"evaluated"`
}

// GPU is one graphics device from the hardware file.
type GPU struct {
	Name     string `json:"name"`
	MemoryMB int    `json:"memory_mb"`
	Backend  string `json:"backend"` // cuda, metal or vulkan
}

// Hardware is what setup detected. It matches the Hardware schema in the API contract.
type Hardware struct {
	OS    string `json:"os"`
	RAMMB int    `json:"ram_mb"`
	GPUs  []GPU  `json:"gpus"`
}

// Download states from the API contract.
const (
	ModelNotDownloaded = "not_downloaded"
	ModelDownloading   = "downloading"
	ModelPaused        = "paused"
	ModelVerifying     = "verifying"
	ModelReady         = "ready"
	ModelFailed        = "failed"
)

// TierStatus is a tier with its download state.
type TierStatus struct {
	Tier
	State           string
	DownloadedBytes int64
}

const (
	partSuffix   = ".part"
	presetsFile  = "presets.ini"
	metalShare   = 0.75 // of the memory that a Mac shares between its CPU and GPU
	downloadIdle = time.Minute
)

// ModelsConfig says where the model files and their description are.
type ModelsConfig struct {
	ConfigFile   string // config/models.json
	Dir          string // MODELS_DIR, writable by the backend
	HardwareFile string // HARDWARE_FILE. A missing file means unknown hardware.
	// ServerDir is Dir as llama-server sees it: "/models" in Compose, or the same as Dir on macOS. Empty means Dir.
	ServerDir string
	// Source replaces https://huggingface.co in tests.
	Source string
}

// Models manages the model files. It is safe for concurrent use.
type Models struct {
	cfg    ModelsConfig
	tiers  []Tier
	client *http.Client

	mu     sync.Mutex
	jobs   map[string]*job
	failed map[string]bool
	wg     sync.WaitGroup
}

type job struct {
	cancel context.CancelFunc
	state  string
	bytes  int64
}

// NewModels reads the tier list and writes the preset file that llama-server starts with.
func NewModels(cfg ModelsConfig) (*Models, error) {
	data, err := os.ReadFile(cfg.ConfigFile)
	if err != nil {
		return nil, fmt.Errorf("read model tiers: %w", err)
	}
	var file struct {
		Tiers []Tier `json:"tiers"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("read model tiers: %w", err)
	}
	if len(file.Tiers) == 0 {
		return nil, errors.New("the model file lists no tiers")
	}
	for _, t := range file.Tiers {
		if t.File != filepath.Base(t.File) || t.File != path.Base(t.File) || t.ContextTokens <= t.MaxOutputTokens {
			return nil, fmt.Errorf("tier %s has an invalid file name or limits", t.ID)
		}
		if _, err := presetLines(t.Flags); err != nil {
			return nil, fmt.Errorf("tier %s: %w", t.ID, err)
		}
	}
	if cfg.Source == "" {
		cfg.Source = "https://huggingface.co"
	}
	if cfg.ServerDir == "" {
		cfg.ServerDir = filepath.ToSlash(cfg.Dir)
	}
	m := &Models{
		cfg: cfg, tiers: file.Tiers, client: &http.Client{}, jobs: map[string]*job{}, failed: map[string]bool{},
	}
	return m, m.writePresets()
}

// Tier returns a tier by ID.
func (m *Models) Tier(id string) (Tier, bool) {
	for _, t := range m.tiers {
		if t.ID == id {
			return t, true
		}
	}
	return Tier{}, false
}

// List returns every tier with its download state, smallest first.
func (m *Models) List() []TierStatus {
	list := make([]TierStatus, len(m.tiers))
	for i, t := range m.tiers {
		state, size := m.state(t)
		list[i] = TierStatus{Tier: t, State: state, DownloadedBytes: size}
	}
	return list
}

func (m *Models) state(t Tier) (string, int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j := m.jobs[t.ID]; j != nil {
		return j.state, j.bytes
	}
	// A file gets its final name only after its checksum was verified.
	if info, err := os.Stat(filepath.Join(m.cfg.Dir, t.File)); err == nil && info.Size() == t.SizeBytes {
		return ModelReady, t.SizeBytes
	}
	if m.failed[t.ID] {
		return ModelFailed, m.partSize(t)
	}
	if size := m.partSize(t); size > 0 {
		return ModelPaused, size
	}
	return ModelNotDownloaded, 0
}

func (m *Models) partSize(t Tier) int64 {
	info, err := os.Stat(filepath.Join(m.cfg.Dir, t.File+partSuffix))
	if err != nil {
		return 0
	}
	return info.Size()
}

// Hardware returns what setup detected, or an empty value if that is unknown.
func (m *Models) Hardware() Hardware {
	hw := Hardware{OS: "unknown", GPUs: []GPU{}}
	data, err := os.ReadFile(m.cfg.HardwareFile)
	if err != nil || json.Unmarshal(data, &hw) != nil || hw.GPUs == nil {
		hw.GPUs = []GPU{}
	}
	return hw
}

// Recommend returns the largest tier that fits the detected hardware.
func (m *Models) Recommend() string {
	return recommend(m.tiers, m.Hardware())
}

func recommend(tiers []Tier, hw Hardware) string {
	memory := 0
	for _, gpu := range hw.GPUs {
		usable := gpu.MemoryMB
		if gpu.Backend == "metal" {
			// macOS lets the GPU use about three quarters of the shared memory.
			usable = int(float64(max(usable, hw.RAMMB)) * metalShare)
		}
		memory = max(memory, usable)
	}
	best := tiers[0]
	for _, t := range tiers {
		if t.MinVRAMMB <= memory && t.MinVRAMMB >= best.MinVRAMMB {
			best = t
		}
	}
	return best.ID
}

// active returns the tier to use: the chosen one, or without a choice the recommended one or the next smaller one that
// is downloaded.
func (m *Models) active(chosen string) (Tier, bool) {
	if chosen != "" {
		t, ok := m.Tier(chosen)
		if !ok {
			return Tier{}, false
		}
		state, _ := m.state(t)
		return t, state == ModelReady
	}
	limit, _ := m.Tier(m.Recommend())
	best, found := Tier{}, false
	for _, t := range m.tiers {
		if state, _ := m.state(t); state == ModelReady && t.MinVRAMMB <= limit.MinVRAMMB && (!found || t.MinVRAMMB > best.MinVRAMMB) {
			best, found = t, true
		}
	}
	return best, found
}

// ErrUnknownTier means that no tier has the given ID.
var ErrUnknownTier = errors.New("unknown model tier")

// Download starts or resumes a download in the background. It does nothing if the model is ready or on its way.
func (m *Models) Download(id string) error {
	t, ok := m.Tier(id)
	if !ok {
		return ErrUnknownTier
	}
	if state, _ := m.state(t); state == ModelReady {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jobs[id] != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := &job{cancel: cancel, state: ModelDownloading, bytes: m.partSize(t)}
	m.jobs[id] = j
	delete(m.failed, id)
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer cancel()
		err := m.fetch(ctx, t, j)
		m.mu.Lock()
		delete(m.jobs, id)
		// A pause isn't a failure. The partial file stays for the next attempt.
		m.failed[id] = err != nil && ctx.Err() == nil
		m.mu.Unlock()
		if err == nil {
			_ = m.writePresets()
		}
	}()
	return nil
}

// Pause stops a download and keeps the partial file.
func (m *Models) Pause(id string) error {
	if _, ok := m.Tier(id); !ok {
		return ErrUnknownTier
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if j := m.jobs[id]; j != nil {
		j.cancel()
	}
	return nil
}

// Close pauses all downloads and waits for them to stop.
func (m *Models) Close() {
	m.mu.Lock()
	for _, j := range m.jobs {
		j.cancel()
	}
	m.mu.Unlock()
	m.wg.Wait()
}

func (m *Models) fetch(ctx context.Context, t Tier, j *job) error {
	part := filepath.Join(m.cfg.Dir, t.File+partSuffix)
	size := m.partSize(t)
	if size > t.SizeBytes {
		if err := os.Remove(part); err != nil {
			return err
		}
		size = 0
	}
	if size < t.SizeBytes {
		if err := m.transfer(ctx, t, j, part, size); err != nil {
			return err
		}
	}
	m.mu.Lock()
	j.state = ModelVerifying
	m.mu.Unlock()
	sum, err := checksum(ctx, part)
	if err != nil {
		return err
	}
	if sum != t.SHA256 {
		// Resuming can't repair a corrupt file.
		return errors.Join(errors.New("the checksum doesn't match"), os.Remove(part))
	}
	return os.Rename(part, filepath.Join(m.cfg.Dir, t.File))
}

func (m *Models) transfer(ctx context.Context, t Tier, j *job, part string, offset int64) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	url := fmt.Sprintf("%s/%s/resolve/%s/%s", m.cfg.Source, t.Repo, t.Revision, t.File)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	// A stalled connection would otherwise look like a slow download forever.
	idle := time.AfterFunc(downloadIdle, cancel)
	defer idle.Stop()
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	flags := os.O_CREATE | os.O_WRONLY
	switch resp.StatusCode {
	case http.StatusPartialContent:
		if !strings.HasPrefix(resp.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", offset)) {
			return errors.New("the server resumed at the wrong position")
		}
		flags |= os.O_APPEND
	case http.StatusOK: // the server ignored the range, so start over
		flags |= os.O_TRUNC
		offset = 0
	default:
		return fmt.Errorf("download returned status %d", resp.StatusCode)
	}
	file, err := os.OpenFile(part, flags, 0o600) // #nosec G304 -- the name comes from the pinned tier list
	if err != nil {
		return err
	}
	written, err := io.Copy(io.MultiWriter(file, progress(func(n int) {
		idle.Reset(downloadIdle)
		m.mu.Lock()
		offset += int64(n)
		j.bytes = offset
		m.mu.Unlock()
	})), io.LimitReader(resp.Body, t.SizeBytes-offset+1))
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	if m.partSize(t) != t.SizeBytes {
		return fmt.Errorf("the download ended after %d new bytes with the wrong size", written)
	}
	return nil
}

type progress func(int)

func (p progress) Write(b []byte) (int, error) {
	p(len(b))
	return len(b), nil
}

func checksum(ctx context.Context, name string) (string, error) {
	file, err := os.Open(name) // #nosec G304 -- the name comes from the pinned tier list
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	buffer := make([]byte, 1<<20)
	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, err := file.Read(buffer)
		hash.Write(buffer[:n])
		if errors.Is(err, io.EOF) {
			return hex.EncodeToString(hash.Sum(nil)), nil
		}
		if err != nil {
			return "", err
		}
	}
}

// writePresets lists the ready models for llama-server's router mode, with one section per tier. The router reads the
// file at startup and when the backend asks it to, which is how a tier changes without access to Docker.
func (m *Models) writePresets() error {
	var s strings.Builder
	s.WriteString("; Written by the app. Changes are lost.\nversion = 1\n")
	for _, t := range m.List() {
		if t.State != ModelReady {
			continue
		}
		lines, err := presetLines(t.Flags)
		if err != nil {
			return err
		}
		fmt.Fprintf(&s, "\n[%s]\nmodel = %s\nctx-size = %d\n%s", t.ID, path.Join(m.cfg.ServerDir, t.File), t.ContextTokens, lines)
	}
	target := filepath.Join(m.cfg.Dir, presetsFile)
	if old, err := os.ReadFile(target); err == nil && string(old) == s.String() { // #nosec G304 -- fixed name
		return nil
	}
	temporary := target + ".tmp"
	// llama-server can run as another user, and the file holds no secrets.
	if err := os.WriteFile(temporary, []byte(s.String()), 0o644); err != nil { // #nosec G306
		return fmt.Errorf("write model presets: %w", err)
	}
	return os.Rename(temporary, target)
}

// presetLines turns command-line flags into INI lines: ["--a", "1", "--b"] becomes "a = 1" and "b = true".
func presetLines(flags []string) (string, error) {
	var s strings.Builder
	for i := 0; i < len(flags); i++ {
		name, ok := strings.CutPrefix(flags[i], "--")
		if !ok || strings.ContainsAny(flags[i], "\r\n=[];") {
			return "", fmt.Errorf("invalid flag %q", flags[i])
		}
		value := "true"
		if i+1 < len(flags) && !strings.HasPrefix(flags[i+1], "--") {
			i++
			value = flags[i]
			if strings.ContainsAny(value, "\r\n") {
				return "", fmt.Errorf("invalid value for %q", name)
			}
		}
		fmt.Fprintf(&s, "%s = %s\n", name, value)
	}
	return s.String(), nil
}
