// Package web serves the frontend that is embedded in the binary.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:static
var embedded embed.FS

type file struct {
	data []byte
	etag string
}

// Handler serves the files that were in static/ at build time. Without a frontend it serves a page that says so.
func Handler() (http.Handler, error) {
	static, err := fs.Sub(embedded, "static")
	if err != nil {
		return nil, err
	}
	return newHandler(static)
}

func newHandler(fsys fs.FS) (http.Handler, error) {
	files := map[string]file{}
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(path.Base(name), ".") {
			return err
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files["/"+name] = file{data, `"` + hex.EncodeToString(sum[:16]) + `"`}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { serve(files, w, r) }), nil
}

func serve(files map[string]file, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Path
	f, ok := files[name]
	switch {
	case ok && strings.HasPrefix(name, "/assets/"):
		// Vite puts a content hash in these names, so a changed file always has a new address.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case ok:
		w.Header().Set("Cache-Control", "no-cache")
	case path.Ext(name) != "" || strings.HasPrefix(name, "/assets/"):
		// Answering a missing script with a page would hide the mistake behind a confusing error.
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "Not found", http.StatusNotFound)
		return
	default: // A page of the single-page app.
		w.Header().Set("Cache-Control", "no-cache")
		name = "/index.html"
		if f, ok = files[name]; !ok {
			http.Error(w, "This server was built without the frontend. The API is at /api/v1.", http.StatusServiceUnavailable)
			return
		}
	}
	w.Header().Set("ETag", f.etag)
	w.Header().Set("Content-Type", contentType(name))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(f.data))
}

// contentType doesn't rely on the operating system for the types that a browser refuses to guess. The Windows registry
// can map .js to text/plain.
func contentType(name string) string {
	switch ext := path.Ext(name); ext {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json", ".map":
		return "application/json"
	case ".svg":
		return "image/svg+xml"
	case ".woff2":
		return "font/woff2"
	case ".wasm":
		return "application/wasm"
	default:
		if t := mime.TypeByExtension(ext); t != "" {
			return t
		}
		return "application/octet-stream"
	}
}
