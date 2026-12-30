// Package api serves the HTTP API in api/openapi.yaml.
//
// It decides from stored state what is unlocked. Solutions, answers and rubrics leave this package, to the browser or
// the tutor, only through functions that check that state first.
package api

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/backend/internal/store"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
	"github.com/evanschofield/interview-prep/backend/internal/web"
	"github.com/evanschofield/interview-prep/internal/problem"
)

const (
	// runTimeout is for a whole request. The sandbox has its own shorter limits for each test.
	runTimeout  = 3 * time.Minute
	helpTimeout = 3 * time.Minute
	// maxStreams bounds waiting replies. The tutor answers one at a time.
	maxStreams = 4
	// minCompress is the size from which JSON is worth compressing. Event streams are never compressed.
	minCompress = 4 << 10
)

// ModelList is the response of GET /models.
type ModelList struct {
	Hardware        Hardware    `json:"hardware"`
	RecommendedTier string      `json:"recommended_tier"`
	Tiers           []ModelTier `json:"tiers"`
}

// Errors that a Models implementation returns for cases that the API reports in a specific way.
var (
	ErrUnknownTier       = errors.New("unknown model tier")
	ErrModelsUnavailable = errors.New("models are unavailable")
)

// Models manages model files.
type Models interface {
	List(ctx context.Context) (ModelList, error)
	// Download starts or resumes a download and returns without waiting for it.
	Download(ctx context.Context, tier string) error
	// Pause stops a download and keeps the partial file.
	Pause(ctx context.Context, tier string) error
}

// Config holds what the server needs. Every field except StarterCode and OnSettings is required.
type Config struct {
	Version     string
	ProductName string
	// Hosts are the allowed Host header values, with their ports.
	Hosts   []string
	Store   *store.Store
	Content *content.Library
	Runner  execution.Runner
	Tutor   tutor.Service
	Models  Models
	// Static serves the frontend.
	Static http.Handler
	Log    *slog.Logger
	// StarterCode generates starter code for one language.
	StarterCode func(sig problem.Signature, language string) (string, error)
	// OnSettings is called at startup and after each change, so that the tutor can apply its settings.
	OnSettings func(Settings)
	// Now is the clock. The default is time.Now.
	Now func() time.Time
}

// Server implements the API.
type Server struct {
	Config
	log      *slog.Logger
	hosts    map[string]bool
	contract *contract
	schemas  struct{ settings, attempt, marks schemaChecker }
	runs     lastRuns
	streams  chan struct{}
	warming  chan struct{}

	// dataMu and epoch keep work that started before an import or erase from writing its result afterwards.
	dataMu sync.RWMutex
	epoch  int

	settingsMu sync.Mutex
}

type schemaChecker func(value any) error

var _ ServerInterface = (*Server)(nil)

// New returns the handler for the whole app.
func New(ctx context.Context, cfg Config) (http.Handler, error) {
	s, err := newServer(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return s.handler(), nil
}

func newServer(ctx context.Context, cfg Config) (*Server, error) {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	c, err := loadContract()
	if err != nil {
		return nil, err
	}
	s := &Server{
		Config: cfg, log: cfg.Log, hosts: map[string]bool{}, contract: c,
		streams: make(chan struct{}, maxStreams), warming: make(chan struct{}, 1),
	}
	for name, target := range map[string]*schemaChecker{
		"Settings": &s.schemas.settings, "DesignAttempt": &s.schemas.attempt, "RubricMarks": &s.schemas.marks,
	} {
		schema, err := c.component(name)
		if err != nil {
			return nil, err
		}
		*target = func(v any) error { return check(schema, v) }
	}
	for _, h := range cfg.Hosts {
		s.hosts[strings.ToLower(h)] = true
	}
	return s, s.applySettings(ctx)
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	HandlerWithOptions(s, StdHTTPServerOptions{
		BaseURL: basePath, BaseRouter: mux, Middlewares: []MiddlewareFunc{s.validate},
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, _ error) {
			s.fail(w, r, badRequest("invalid_request", "A parameter is missing or invalid."))
		},
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { s.fail(w, r, notFound("API operation")) })
	mux.Handle("/", s.Static)
	return s.protect(mux)
}

// apiError is an error that the browser may see.
type apiError struct {
	status        int
	code, message string
}

func (e *apiError) Error() string { return e.code + ": " + e.message }

var (
	errInternal = &apiError{http.StatusInternalServerError, "internal", "Something went wrong. Check the app's log."}
	errSandbox  = &apiError{http.StatusServiceUnavailable, "sandbox_unavailable", "Code can't run right now. Check that Docker is running."}
	errReplaced = &apiError{http.StatusConflict, "data_replaced", "Your data was erased or replaced while this ran, so the result wasn't saved."}
)

func badRequest(code, message string) *apiError {
	return &apiError{http.StatusBadRequest, code, message}
}

func notFound(what string) *apiError {
	return &apiError{http.StatusNotFound, "not_found", "That " + what + " doesn't exist."}
}

// fail writes an error. Only an apiError shows its message. Others are logged and reported as internal.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil && errors.Is(err, r.Context().Err()) {
		return // The browser is gone.
	}
	var known *apiError
	if !errors.As(err, &known) {
		s.log.LogAttrs(r.Context(), slog.LevelError, "request failed", slog.String("route", r.Pattern), slog.String("error", err.Error()))
		known = errInternal
	}
	s.write(w, r, known.status, Error{Code: known.code, Message: known.message})
}

func (s *Server) write(w http.ResponseWriter, r *http.Request, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		s.log.Error("encode response", "type", fmt.Sprintf("%T", v))
		status, data = http.StatusInternalServerError, []byte(`{"code":"internal","message":"Something went wrong."}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Accept-Encoding")
	if len(data) > minCompress && web.AcceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(status)
		// BestSpeed, because the time counts more than the size on the same computer.
		if z, err := gzip.NewWriterLevel(w, gzip.BestSpeed); err == nil {
			_, _ = z.Write(data)
			_ = z.Close()
		}
		return
	}
	w.WriteHeader(status)
	_, _ = w.Write(data) // The browser may be gone, and nothing can be done about it.
}

// reply writes v, or err when it isn't nil.
func (s *Server) reply(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.write(w, r, http.StatusOK, v)
}

// finish writes a status without a body, or err when it isn't nil.
func (s *Server) finish(w http.ResponseWriter, r *http.Request, status int, err error) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
}

// slow removes the connection's deadlines for a request that can outlast them. The body has been read by now, and
// net/http reads on in the background to notice when the browser leaves.
func slow(w http.ResponseWriter) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{}) // Not supported by test recorders, which have no deadline.
	_ = rc.SetWriteDeadline(time.Time{})
}

func (s *Server) now() int64 { return s.Now().UnixMilli() }

func (s *Server) currentEpoch() int {
	s.dataMu.RLock()
	defer s.dataMu.RUnlock()
	return s.epoch
}

// ifCurrent runs fn unless user data was replaced since epoch.
func (s *Server) ifCurrent(epoch int, fn func() error) error {
	s.dataMu.RLock()
	defer s.dataMu.RUnlock()
	if s.epoch != epoch {
		return errReplaced
	}
	return fn()
}

func ptr[T any](v T) *T { return &v }

// optional returns nil for a zero value, so that the field is left out.
func optional[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}
