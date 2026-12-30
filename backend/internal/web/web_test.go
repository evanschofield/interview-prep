package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(t *testing.T, h http.Handler, method, path, etag string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	if etag != "" {
		r.Header.Set("If-None-Match", etag)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestHandler(t *testing.T) {
	h, err := newHandler(fstest.MapFS{
		"index.html":          {Data: []byte("<title>app</title>")},
		"favicon.svg":         {Data: []byte("<svg/>")},
		"assets/main-ab12.js": {Data: []byte("run()")},
		".gitignore":          {Data: []byte("*")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		method, path string
		status       int
		cache, kind  string
		body         string
	}{
		{"GET", "/", 200, "no-cache", "text/html", "app"},
		{"GET", "/problems/seat-holds", 200, "no-cache", "text/html", "app"},
		{"GET", "/assets/main-ab12.js", 200, "immutable", "text/javascript", "run()"},
		{"GET", "/favicon.svg", 200, "no-cache", "image/svg+xml", "svg"},
		{"HEAD", "/", 200, "no-cache", "text/html", ""},
		{"GET", "/assets/old.js", 404, "no-store", "text/plain", "Not found"},
		{"GET", "/assets/", 404, "no-store", "text/plain", "Not found"},
		{"GET", "/.gitignore", 404, "no-store", "text/plain", "Not found"},
		{"GET", "/../web.go", 404, "no-store", "text/plain", "Not found"},
		{"POST", "/", 405, "", "text/plain", "not allowed"},
	} {
		w := get(t, h, tt.method, tt.path, "")
		if w.Code != tt.status || !strings.Contains(w.Header().Get("Cache-Control"), tt.cache) ||
			!strings.HasPrefix(w.Header().Get("Content-Type"), tt.kind) || !strings.Contains(w.Body.String(), tt.body) {
			t.Errorf("%s %s: %d %v %q", tt.method, tt.path, w.Code, w.Header(), w.Body)
		}
	}
	etag := get(t, h, "GET", "/", "").Header().Get("ETag")
	if w := get(t, h, "GET", "/", etag); etag == "" || w.Code != http.StatusNotModified {
		t.Errorf("revalidation: etag %q, status %d", etag, w.Code)
	}
}

func TestHandlerWithoutFrontend(t *testing.T) {
	h, err := newHandler(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	if w := get(t, h, "GET", "/", ""); w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "without the frontend") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
	if _, err := Handler(); err != nil {
		t.Error(err)
	}
}
