// Command server runs the app: the HTTP API, the embedded frontend and the database.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/api"
	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/store"
	"github.com/evanschofield/interview-prep/backend/internal/web"
)

// version is set at build time with -ldflags "-X main.version=1.2.3".
var version = "dev"

type config struct {
	addr, publicHosts, dataDir   string
	contentDir, configDir        string
	sandboxURL, sandboxToken     string
	llmURL, llmAPIKey, modelsDir string
	// tutorTier is the tier that setup installed. It applies until the user picks one in Settings.
	tutorTier    string
	hardwareFile string
}

func loadConfig(getenv func(string) string) config {
	or := func(name, fallback string) string {
		if v := getenv(name); v != "" {
			return v
		}
		return fallback
	}
	return config{
		addr: or("APP_ADDR", "127.0.0.1:8080"), publicHosts: getenv("APP_PUBLIC_HOSTS"), dataDir: or("DATA_DIR", "./data"),
		contentDir: or("CONTENT_DIR", "./content"), configDir: or("CONFIG_DIR", "./config"),
		sandboxURL: getenv("SANDBOX_URL"), sandboxToken: getenv("SANDBOX_TOKEN"),
		llmURL: getenv("LLM_URL"), tutorTier: getenv("TUTOR_TIER"), llmAPIKey: getenv("LLM_API_KEY"), modelsDir: getenv("MODELS_DIR"), hardwareFile: getenv("HARDWARE_FILE"),
	}
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, loadConfig(os.Getenv), log)
	stop()
	if err != nil {
		log.Error("server stopped", "error", err.Error())
		os.Exit(1)
	}
}

// run serves until ctx is canceled.
func run(ctx context.Context, cfg config, log *slog.Logger) (err error) {
	start := time.Now()
	name, err := productName(cfg.configDir)
	if err != nil {
		return err
	}
	hosts, err := api.PublicHosts(cfg.publicHosts, cfg.addr)
	if err != nil {
		return fmt.Errorf("APP_ADDR: %w", err)
	}
	if _, err := os.Stat(cfg.contentDir); err != nil {
		return fmt.Errorf("CONTENT_DIR: %w", err)
	}
	library, err := content.Load(os.DirFS(cfg.contentDir))
	if err != nil {
		return err
	}
	db, err := store.Open(ctx, cfg.dataDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	if err := db.Reindex(ctx, library.Docs()); err != nil {
		return fmt.Errorf("index content: %w", err)
	}
	static, err := web.Handler()
	if err != nil {
		return err
	}
	apiConfig := api.Config{
		Version: version, ProductName: name, Hosts: hosts, Store: db, Content: library, Static: static, Log: log,
	}
	if err := wire(cfg, &apiConfig); err != nil {
		return err
	}
	handler, err := api.New(ctx, apiConfig)
	if err != nil {
		return err
	}
	// Loading leaves several times more garbage than data. Returning it matters, because the model needs the memory.
	debug.FreeOSMemory()

	// Streams end when this is canceled, because Shutdown waits for them.
	base, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	server := newHTTPServer(handler, log)
	server.BaseContext = func(net.Listener) context.Context { return base }
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.addr)
	if err != nil {
		return err
	}
	log.Info("ready", "addr", listener.Addr().String(), "hosts", hosts, "version", version, "startup", time.Since(start),
		"problems", len(library.Problems), "lessons", len(library.Lessons), "questions", len(library.Questions), "designs", len(library.Designs))
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	cancel()
	shutdown, done := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer done()
	return server.Shutdown(shutdown)
}

// newHTTPServer sets timeouts that suit ordinary requests. Handlers that stream or run code lift them for themselves.
func newHTTPServer(handler http.Handler, log *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
}

func productName(configDir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(configDir, "app.json")) //nolint:gosec // The directory comes from the operator.
	if err != nil {
		return "", fmt.Errorf("CONFIG_DIR: %w", err)
	}
	var app struct {
		ProductName string `json:"product_name"`
	}
	if err := json.Unmarshal(data, &app); err != nil {
		return "", fmt.Errorf("app.json: %w", err)
	}
	if app.ProductName == "" {
		return "", errors.New("app.json has no product_name")
	}
	return app.ProductName, nil
}
