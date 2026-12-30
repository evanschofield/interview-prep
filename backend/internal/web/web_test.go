package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func get(t *testing.T, h http.Handler, method, path string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1]) //nolint:gosec // Callers pass pairs.
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

var script = strings.Repeat("run();", 100)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := newHandler(fstest.MapFS{
		"index.html":          {Data: []byte("<head><title>app</title></head><body>")},
		"favicon.svg":         {Data: []byte("<svg/>")},
		"assets/main-ab12.js": {Data: []byte(script)},
		".gitignore":          {Data: []byte("*")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHandler(t *testing.T) {
	h := testHandler(t)
	for _, tt := range []struct {
		method, path string
		status       int
		cache, kind  string
		body         string
	}{
		{"GET", "/", 200, "no-store", "text/html", "app"},
		{"GET", "/index.html", 200, "no-store", "text/html", "app"},
		{"GET", "/problems/seat-holds", 200, "no-store", "text/html", "app"},
		{"HEAD", "/", 200, "no-store", "text/html", ""},
		{"GET", "/assets/main-ab12.js", 200, "immutable", "text/javascript", "run()"},
		{"GET", "/favicon.svg", 200, "no-cache", "image/svg+xml", "svg"},
		{"GET", "/assets/old.js", 404, "", "text/plain", "Not found"},
		{"GET", "/assets/", 404, "", "text/plain", "Not found"},
		{"GET", "/.gitignore", 404, "", "text/plain", "Not found"},
		{"GET", "/../web.go", 404, "", "text/plain", "Not found"},
		{"POST", "/", 405, "", "text/plain", "not allowed"},
	} {
		w := get(t, h, tt.method, tt.path)
		if w.Code != tt.status || !strings.Contains(w.Header().Get("Cache-Control"), tt.cache) ||
			!strings.HasPrefix(w.Header().Get("Content-Type"), tt.kind) || !strings.Contains(w.Body.String(), tt.body) {
			t.Errorf("%s %s: %d %v %q", tt.method, tt.path, w.Code, w.Header(), w.Body)
		}
	}
}

func TestNonce(t *testing.T) {
	h := testHandler(t)
	meta := regexp.MustCompile(`<meta name="csp-nonce" content="([A-Za-z0-9_-]{22})"></head>`)
	seen := map[string]bool{}
	for range 5 {
		w := get(t, h, "GET", "/learn/hash-tables")
		m := meta.FindStringSubmatch(w.Body.String())
		if m == nil {
			t.Fatalf("no nonce in %s", w.Body)
		}
		if csp := w.Header().Get("Content-Security-Policy"); csp != ContentSecurityPolicy(m[1]) || !strings.Contains(csp, "style-src 'self' 'nonce-"+m[1]+"';") || strings.Contains(csp, "unsafe") {
			t.Errorf("CSP = %s", csp)
		}
		if seen[m[1]] {
			t.Error("a nonce was used twice")
		}
		seen[m[1]] = true
	}
}

func TestGzipAndRevalidation(t *testing.T) {
	h := testHandler(t)
	const path = "/assets/main-ab12.js"
	plain, zipped := get(t, h, "GET", path), get(t, h, "GET", path, "Accept-Encoding", "gzip, br")
	if zipped.Header().Get("Content-Encoding") != "gzip" || zipped.Body.Len() >= len(script) {
		t.Fatalf("headers = %v", zipped.Header())
	}
	z, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := io.ReadAll(z); err != nil || string(data) != script || plain.Body.String() != script {
		t.Errorf("got %q, %v", data, err)
	}
	a, b := plain.Header().Get("ETag"), zipped.Header().Get("ETag")
	if a == "" || a == b || plain.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("ETags %s and %s, Vary %q", a, b, plain.Header().Get("Vary"))
	}
	if w := get(t, h, "GET", path, "Accept-Encoding", "gzip", "If-None-Match", b); w.Code != http.StatusNotModified {
		t.Errorf("revalidation: %d", w.Code)
	}
	if w := get(t, h, "GET", "/favicon.svg", "Accept-Encoding", "gzip"); w.Header().Get("Content-Encoding") != "" {
		t.Error("compressed a file that doesn't get smaller")
	}
}

func TestAcceptsGzip(t *testing.T) {
	for header, want := range map[string]bool{"": false, "gzip": true, "br, GZIP;q=0.5": true, "gzip;q=0": false, "gzip; q=0.0": false, "xgzip": false, "identity": false} {
		r := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
		r.Header.Set("Accept-Encoding", header)
		if got := AcceptsGzip(r); got != want {
			t.Errorf("%q: %v", header, got)
		}
	}
}

func TestHandlerWithoutFrontend(t *testing.T) {
	h, err := newHandler(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	if w := get(t, h, "GET", "/"); w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "without the frontend") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
	if _, err := Handler(); err != nil {
		t.Error(err)
	}
}
