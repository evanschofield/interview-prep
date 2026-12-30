package api

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// contentSecurityPolicy allows this origin only. Styles can be inline because CodeMirror and Excalidraw add style
// elements at run time. Scripts can't.
const contentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; worker-src 'self' blob:; manifest-src 'self'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// statusWriter remembers whether a response has started. Unwrap lets http.ResponseController reach the connection.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// protect wraps the whole server: security headers, panic recovery, request logs, and the Host and Origin checks.
func (s *Server) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w := &statusWriter{ResponseWriter: rw}
		start := time.Now()
		defer func() {
			v := recover()
			if v != nil {
				s.logPanic(r, v)
				if w.status != 0 {
					// Part of the response is out, so only closing the connection can signal the failure.
					panic(http.ErrAbortHandler)
				}
				s.fail(w, r, errInternal)
			}
			// The pattern and never the URL, because a search query is user text.
			s.log.LogAttrs(r.Context(), slog.LevelInfo, "request", slog.String("method", knownMethod(r.Method)),
				slog.String("route", r.Pattern), slog.Int("status", w.status), slog.Duration("duration", time.Since(start)))
		}()
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), geolocation=(), microphone=()")
		if err := s.checkSource(r); err != nil {
			s.fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func knownMethod(m string) string {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions, http.MethodPatch:
		return m
	}
	return "other"
}

func (s *Server) logPanic(r *http.Request, v any) {
	// The value can hold user data, so only messages that the Go runtime wrote are logged.
	message := "panic with a custom value"
	var re runtime.Error
	if err, ok := v.(error); ok && errors.As(err, &re) {
		message = re.Error()
	}
	s.log.LogAttrs(r.Context(), slog.LevelError, "panic", slog.String("route", r.Pattern),
		slog.String("message", message), slog.String("stack", string(debug.Stack())))
}

// checkSource blocks DNS rebinding, where another site's name resolves to this machine, and requests from other sites.
func (s *Server) checkSource(r *http.Request) error {
	if !s.hosts[strings.ToLower(r.Host)] {
		return &apiError{http.StatusForbidden, "forbidden_host", "This address isn't allowed. Open the app at its usual address."}
	}
	forbidden := &apiError{http.StatusForbidden, "forbidden_origin", "Requests from other sites aren't allowed."}
	if origins := r.Header.Values("Origin"); len(origins) > 0 {
		// The app is served over plain HTTP on this machine, and its own pages always have the host that they call.
		if len(origins) > 1 || !strings.EqualFold(origins[0], "http://"+r.Host) {
			return forbidden
		}
		return nil
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return forbidden // Browsers always send Origin with these methods.
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "none", "same-origin":
		return nil
	}
	// A link on another site may open a page, but nothing else may be loaded from there.
	if r.Header.Get("Sec-Fetch-Mode") == "navigate" && r.Header.Get("Sec-Fetch-Dest") == "document" && !strings.HasPrefix(r.URL.Path, "/api/") {
		return nil
	}
	return forbidden
}

// checkEndpoint accepts model servers on this machine only. Anything else would send code and chats off the machine.
func checkEndpoint(endpoint string) error {
	invalid := badRequest("invalid_endpoint", "The model server must be on this computer, for example http://localhost:11434/v1.")
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return invalid
	}
	if port := u.Port(); port == "" && strings.HasSuffix(u.Host, ":") {
		return invalid
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "host.docker.internal" {
		return nil
	}
	if ip, err := netip.ParseAddr(host); err == nil && ip.Zone() == "" && ip.Unmap().IsLoopback() {
		return nil
	}
	return invalid
}

// PublicHosts returns the allowed Host values: the configured list, or the loopback names with the port of addr.
func PublicHosts(configured, addr string) ([]string, error) {
	var hosts []string
	for host := range strings.SplitSeq(configured, ",") {
		if host = strings.TrimSpace(host); host != "" {
			hosts = append(hosts, host)
		}
	}
	if len(hosts) > 0 {
		return hosts, nil
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	hosts = []string{"localhost:" + port, "127.0.0.1:" + port}
	if port == "80" {
		hosts = append(hosts, "localhost", "127.0.0.1")
	}
	return hosts, nil
}
