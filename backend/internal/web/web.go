// Package web serves the frontend that is embedded in the binary.
package web

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed all:static
var embedded embed.FS

// ContentSecurityPolicy allows this origin only. A page gets a nonce for the style element that the code editor adds.
// Other responses pass an empty nonce.
func ContentSecurityPolicy(nonce string) string {
	style := "'self'"
	if nonce != "" {
		style += " 'nonce-" + nonce + "'"
	}
	return "default-src 'none'; script-src 'self'; style-src " + style + "; img-src 'self' data: blob:; " +
		"font-src 'self' data:; connect-src 'self'; worker-src 'self' blob:; manifest-src 'self'; " +
		"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
}

// AcceptsGzip reports whether the client accepts a gzip response.
func AcceptsGzip(r *http.Request) bool {
	for part := range strings.SplitSeq(strings.Join(r.Header.Values("Accept-Encoding"), ","), ",") {
		coding, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			continue
		}
		q, ok := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q=")
		weight, err := strconv.ParseFloat(q, 64)
		return !ok || (err == nil && weight > 0)
	}
	return false
}

// asset is one file. It is read and compressed on first use, so an idle server holds only what a browser asked for.
type asset struct {
	name string
	load func() (representations, error)
}

type representations struct {
	etag       string
	data, gzip []byte // gzip is nil when compression doesn't help.
}

type handler struct {
	files map[string]asset
	// The page is split where the nonce goes.
	pageStart, pageEnd []byte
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
	h := &handler{files: map[string]asset{}}
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(path.Base(name), ".") || name == "index.html" {
			return err
		}
		h.files["/"+name] = asset{name, sync.OnceValues(func() (representations, error) { return load(fsys, name) })}
		return nil
	})
	if err != nil {
		return nil, err
	}
	page, err := fs.ReadFile(fsys, "index.html")
	if errors.Is(err, fs.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return nil, err
	}
	at := bytes.Index(page, []byte("</head>"))
	if at < 0 {
		return nil, errors.New("index.html has no </head>")
	}
	h.pageStart, h.pageEnd = page[:at], page[at:]
	return h, nil
}

func load(fsys fs.FS, name string) (representations, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return representations{}, err
	}
	sum := sha256.Sum256(data)
	out := representations{etag: hex.EncodeToString(sum[:16]), data: data}
	switch path.Ext(name) {
	case ".js", ".mjs", ".css", ".json", ".map", ".svg", ".wasm", ".txt":
		var b bytes.Buffer
		z, err := gzip.NewWriterLevel(&b, gzip.BestCompression)
		if err != nil {
			return representations{}, err
		}
		if _, err := z.Write(data); err != nil {
			return representations{}, err
		}
		if err := z.Close(); err != nil {
			return representations{}, err
		}
		if b.Len() < len(data) {
			out.gzip = b.Bytes()
		}
	}
	return out, nil
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Path
	if file, ok := h.files[name]; ok {
		file.serve(w, r)
		return
	}
	if name != "/index.html" && (path.Ext(name) != "" || strings.HasPrefix(name, "/assets/")) {
		// Answering a missing script with a page would hide the mistake behind a confusing error.
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	h.servePage(w)
}

// servePage writes index.html for every page of the app. It is never cached, because its nonce must be used only once.
func (h *handler) servePage(w http.ResponseWriter) {
	if h.pageStart == nil {
		http.Error(w, "This server was built without the frontend. The API is at /api/v1.", http.StatusServiceUnavailable)
		return
	}
	random := make([]byte, 16)
	_, _ = rand.Read(random) // Never fails. It stops the program when the system has no randomness.
	nonce := base64.RawURLEncoding.EncodeToString(random)
	w.Header().Set("Content-Security-Policy", ContentSecurityPolicy(nonce))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	for _, part := range [][]byte{h.pageStart, []byte(`<meta name="csp-nonce" content="` + nonce + `">`), h.pageEnd} {
		if _, err := w.Write(part); err != nil {
			return
		}
	}
}

func (a asset) serve(w http.ResponseWriter, r *http.Request) {
	file, err := a.load()
	if err != nil {
		http.Error(w, "Can't read the file", http.StatusInternalServerError)
		return
	}
	cache := "no-cache"
	if strings.HasPrefix(a.name, "assets/") {
		// Vite puts a content hash in these names, so a changed file always has a new address.
		cache = "public, max-age=31536000, immutable"
	}
	data, etag := file.data, file.etag
	if file.gzip != nil {
		w.Header().Set("Vary", "Accept-Encoding")
		if AcceptsGzip(r) {
			w.Header().Set("Content-Encoding", "gzip")
			data, etag = file.gzip, etag+"-gzip"
		}
	}
	w.Header().Set("Cache-Control", cache)
	w.Header().Set("ETag", `"`+etag+`"`)
	w.Header().Set("Content-Type", contentType(a.name))
	http.ServeContent(w, r, a.name, time.Time{}, bytes.NewReader(data))
}

// contentType doesn't rely on the operating system for the types that a browser refuses to guess. The Windows registry
// can map .js to text/plain.
func contentType(name string) string {
	switch ext := path.Ext(name); ext {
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
	case ".txt":
		return "text/plain; charset=utf-8"
	default:
		if t := mime.TypeByExtension(ext); t != "" {
			return t
		}
		return "application/octet-stream"
	}
}
