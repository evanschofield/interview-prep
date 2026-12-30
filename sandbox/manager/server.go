package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const (
	// maxBodyBytes leaves room for JSON escapes around the largest valid request.
	maxBodyBytes = 40 << 20
	maxQueue     = 64
	// maxHeldBytes bounds the bodies of all requests that are waiting or running, so that they fit in memory.
	maxHeldBytes = 64 << 20
)

type server struct {
	token [sha256.Size]byte
	pool  *pool
	// slots limits how many containers run user code at once.
	slots   chan struct{}
	waiting atomic.Int64
	held    atomic.Int64
	ready   func(context.Context) error
	// execute is a field so that tests can replace Docker.
	execute func(context.Context, protocol.Request) (protocol.Response, error)
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/ready", s.handleReady)
	mux.HandleFunc("POST /v1/execute", s.handleExecute)
	return s.authenticate(mux)
}

func (s *server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		// Hashing first makes the comparison independent of the token's length.
		hash := sha256.Sum256([]byte(token))
		if !ok || subtle.ConstantTimeCompare(hash[:], s.token[:]) != 1 {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.ready(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *server) handleExecute(w http.ResponseWriter, r *http.Request) {
	size := r.ContentLength
	if size < 0 {
		writeError(w, http.StatusLengthRequired, "the request needs a Content-Length")
		return
	}
	defer s.held.Add(-size)
	if s.held.Add(size) > maxHeldBytes && size <= maxBodyBytes {
		busy(w)
		return
	}
	request, err := decodeRequest(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.waiting.Add(1) > maxQueue {
		s.waiting.Add(-1)
		busy(w)
		return
	}
	select {
	case s.slots <- struct{}{}:
		s.waiting.Add(-1)
		defer func() { <-s.slots }()
	case <-r.Context().Done():
		s.waiting.Add(-1)
		return
	}
	start := time.Now()
	response, err := s.execute(r.Context(), request)
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		// The error comes from Docker or the runner and never contains user code or output.
		slog.Error("execution failed", "language", request.Language, "error", err)
		response = protocol.Response{Status: protocol.StatusInternalError, Tests: []protocol.Test{}}
	}
	slog.Info("executed", "language", request.Language, "status", response.Status, "tests", len(response.Tests), "ms", time.Since(start).Milliseconds())
	writeJSON(w, http.StatusOK, response)
}

// decodeRequest accepts exactly one JSON object with known fields.
func decodeRequest(body io.Reader) (protocol.Request, error) {
	var r protocol.Request
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return r, errors.New("invalid request: " + err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return r, errors.New("invalid request: unexpected data after the object")
	}
	return r, r.Validate()
}

// checkReady returns a check that Docker answers, is safe to use and has every image.
func checkReady(d *docker) func(context.Context) error {
	return func(ctx context.Context) error {
		info, err := d.info(ctx)
		if err != nil {
			return errors.New("the Docker daemon doesn't answer")
		}
		if _, err := chooseRuntime(info); err != nil {
			return err
		}
		var images []string
		for _, l := range languages {
			images = append(images, imageName(l.image))
		}
		slices.Sort(images)
		for _, name := range slices.Compact(images) {
			ok, err := d.hasImage(ctx, name)
			if err != nil {
				return errors.New("the Docker daemon doesn't answer")
			}
			if !ok {
				return errors.New("image " + name + " is missing")
			}
		}
		return nil
	}
}

func busy(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "5")
	writeError(w, http.StatusTooManyRequests, "too many submissions are waiting")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Debug("client disconnected", "error", err)
	}
}
