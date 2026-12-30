package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
)

func TestHostAndOrigin(t *testing.T) {
	a := newApp(t)
	const erase = `{"confirm":"erase"}`
	none := map[string]string{"Origin": ""}
	for _, tt := range []struct {
		name, method, path, host string
		headers                  map[string]string
		status                   int
		code                     string
	}{
		{"same origin", "POST", "/data/erase", testHost, nil, 204, ""},
		{"host in capitals", "GET", "/health", "LocalHost:18080", none, 200, ""},
		{"DNS rebinding read", "GET", "/problems", "evil.example:18080", none, 403, "forbidden_host"},
		{"DNS rebinding write, same origin to the browser", "POST", "/data/erase", "evil.example:18080", map[string]string{"Origin": "http://evil.example:18080"}, 403, "forbidden_host"},
		{"name that starts with an allowed host", "GET", "/health", "localhost.evil.example:18080", none, 403, "forbidden_host"},
		{"other port", "GET", "/health", "localhost:9999", none, 403, "forbidden_host"},
		{"no port", "GET", "/health", "localhost", none, 403, "forbidden_host"},
		{"trailing dot", "GET", "/health", "localhost.:18080", none, 403, "forbidden_host"},
		{"other loopback address", "GET", "/health", "127.0.0.2:18080", none, 403, "forbidden_host"},
		{"cross-site POST", "POST", "/data/erase", testHost, map[string]string{"Origin": "https://evil.example"}, 403, "forbidden_origin"},
		{"cross-site GET", "GET", "/data/export", testHost, map[string]string{"Origin": "https://evil.example"}, 403, "forbidden_origin"},
		{"sandboxed frame", "POST", "/data/erase", testHost, map[string]string{"Origin": "null"}, 403, "forbidden_origin"},
		{"other local app", "POST", "/data/erase", testHost, map[string]string{"Origin": "http://localhost:3000"}, 403, "forbidden_origin"},
		{"other scheme", "POST", "/data/erase", testHost, map[string]string{"Origin": "https://" + testHost}, 403, "forbidden_origin"},
		{"write without Origin", "POST", "/data/erase", testHost, none, 403, "forbidden_origin"},
		{"delete without Origin", "DELETE", "/problems/seat-holds/drafts/java", testHost, none, 403, "forbidden_origin"},
		{"image on another site", "GET", "/home", testHost, map[string]string{"Origin": "", "Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "no-cors"}, 403, "forbidden_origin"},
		{"link on another site to the API", "GET", "/data/export", testHost, map[string]string{"Origin": "", "Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document"}, 403, "forbidden_origin"},
		{"own page", "GET", "/home", testHost, map[string]string{"Origin": "", "Sec-Fetch-Site": "same-origin"}, 200, ""},
		{"address bar", "GET", "/home", testHost, map[string]string{"Origin": "", "Sec-Fetch-Site": "none"}, 200, ""},
	} {
		var body any
		if tt.method == "POST" {
			body = erase
		}
		r := a.request(tt.method, basePath+tt.path, body)
		r.Host = tt.host
		for k, v := range tt.headers {
			r.Header.Set(k, v)
			if v == "" {
				r.Header.Del(k)
			}
		}
		res := a.send(r)
		if res.status != tt.status || !strings.Contains(res.body, tt.code) {
			t.Errorf("%s: got %d %s, want %d %s", tt.name, res.status, res.body, tt.status, tt.code)
		}
		if res.header.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s: has a CORS header", tt.name)
		}
	}
}

func TestPagesFromOtherSites(t *testing.T) {
	a := newApp(t)
	for name, tt := range map[string]struct {
		mode, dest string
		status     int
	}{
		"link":   {"navigate", "document", 200},
		"frame":  {"navigate", "iframe", 403},
		"script": {"no-cors", "script", 403},
	} {
		r := a.request("GET", "/problems/seat-holds", nil)
		r.Header.Del("Origin")
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Sec-Fetch-Mode", tt.mode)
		r.Header.Set("Sec-Fetch-Dest", tt.dest)
		if res := a.send(r); res.status != tt.status {
			t.Errorf("%s: %d, want %d", name, res.status, tt.status)
		}
	}
}

func TestPreflightIsRefused(t *testing.T) {
	a := newApp(t)
	r := a.request("OPTIONS", basePath+"/data/erase", nil)
	r.Header.Set("Origin", "https://evil.example")
	r.Header.Set("Access-Control-Request-Method", "POST")
	res := a.send(r)
	if res.status < 400 {
		t.Errorf("status %d", res.status)
	}
	for name := range res.header {
		if strings.HasPrefix(name, "Access-Control-") {
			t.Errorf("has %s", name)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	a := newApp(t)
	for _, path := range []string{"/", basePath + "/health", basePath + "/nope"} {
		res := a.send(a.request("GET", path, nil))
		csp := res.header.Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "script-src 'self';") || !strings.Contains(csp, "style-src 'self';") || strings.Contains(csp, "unsafe") || strings.Contains(csp, "http") || strings.Contains(csp, "*") {
			t.Errorf("%s: CSP = %q", path, csp)
		}
		for name, want := range map[string]string{"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer", "Cross-Origin-Resource-Policy": "same-origin"} {
			if got := res.header.Get(name); got != want {
				t.Errorf("%s: %s = %q", path, name, got)
			}
		}
	}
	if res := a.do("GET", "/settings", nil); res.header.Get("Cache-Control") != "no-store" {
		t.Error("an API response can be cached")
	}
	a.fails(404, "not_found", "GET", "/nope", nil)
	a.fails(404, "not_found", "DELETE", "/settings", nil)
}

func TestBodies(t *testing.T) {
	a := newApp(t)
	const path = "/problems/seat-holds/drafts/java"
	for name, tt := range map[string]struct {
		body, kind string
		status     int
		code       string
	}{
		"form post":         {"code=x", "application/x-www-form-urlencoded", 415, "unsupported_media_type"},
		"text post":         {`{"code":"x"}`, "text/plain", 415, "unsupported_media_type"},
		"no type":           {`{"code":"x"}`, "", 415, "unsupported_media_type"},
		"charset":           {`{"code":"x"}`, "application/json; charset=utf-8", 204, ""},
		"not JSON":          {`{"code":`, "application/json", 400, "invalid_request"},
		"trailing data":     {`{"code":"x"}{"code":"y"}`, "application/json", 400, "invalid_request"},
		"empty":             {``, "application/json", 400, "invalid_request"},
		"missing field":     {`{}`, "application/json", 400, "invalid_request"},
		"wrong type":        {`{"code":5}`, "application/json", 400, "invalid_request"},
		"null":              {`null`, "application/json", 400, "invalid_request"},
		"extra field":       {`{"code":"x","solved":true}`, "application/json", 400, "invalid_request"},
		"field in capitals": {`{"code":"x","CODE":"y"}`, "application/json", 400, "invalid_request"},
		"too large":         {`{"code":"` + strings.Repeat("a", defaultBodyLimit) + `"}`, "application/json", 413, "too_large"},
	} {
		r := a.request("PUT", basePath+path, tt.body)
		r.Header.Del("Content-Type")
		if tt.kind != "" {
			r.Header.Set("Content-Type", tt.kind)
		}
		if res := a.send(r); res.status != tt.status || !strings.Contains(res.body, tt.code) {
			t.Errorf("%s: got %d %.200s, want %d %s", name, res.status, res.body, tt.status, tt.code)
		}
	}
	// An error describes the position and doesn't repeat what was sent.
	res := a.do("PATCH", "/settings", obj{"default_language": "SECRET-VALUE"})
	if res.status != 400 || strings.Contains(res.body, "SECRET-VALUE") {
		t.Errorf("got %d %s", res.status, res.body)
	}
}

func TestPanicsDontLeak(t *testing.T) {
	a := newApp(t)
	a.runner.run = nil
	a.server.Runner = panicRunner{a.runner}
	res := a.do("GET", "/health", nil)
	if res.status != 500 || strings.Contains(res.body, "SECRET") || !strings.Contains(res.body, `"internal"`) {
		t.Errorf("got %d %s", res.status, res.body)
	}
	if logs := a.logs.String(); strings.Contains(logs, "SECRET") || !strings.Contains(logs, "panicRunner") {
		t.Errorf("log = %s", logs)
	}
	ok[Settings](a, 200, "GET", "/settings", nil) // The server still works.
}

type panicRunner struct{ execution.Runner }

func (panicRunner) Ready(context.Context) error { panic("SECRET user code") }

func TestLogsHoldNoUserText(t *testing.T) {
	a := newApp(t)
	const secret = "SECRETTEXT"
	a.do("GET", "/search?q="+secret, nil)
	a.do("PUT", "/problems/seat-holds/drafts/java", obj{"code": secret})
	a.do("POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": secret})
	a.do("POST", "/problems/seat-holds/run", obj{"language": "java", "code": secret, "custom_inputs": []string{secret}})
	a.chat(chatBody("problem", "seat-holds", secret))
	a.do("PUT", "/design-prompts/clinic-reminders/attempt", obj{"notes": notes(secret), "canvas": nil})
	a.do("GET", "/problems/"+strings.ToLower(secret), nil)
	a.do(secret, "/settings", nil)
	logs := a.logs.String()
	if strings.Contains(strings.ToUpper(logs), secret) {
		t.Errorf("the log contains user text: %s", logs)
	}
	if !strings.Contains(logs, "GET /api/v1/search") {
		t.Errorf("requests aren't logged: %s", logs)
	}
}

func TestCheckEndpoint(t *testing.T) {
	for _, good := range []string{"http://localhost:11434/v1", "http://127.0.0.1:1234", "https://LOCALHOST", "http://[::1]:8080/v1", "http://127.8.9.1/", "http://host.docker.internal:11434/v1"} {
		if err := checkEndpoint(good); err != nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{
		"", "localhost:11434", "http://", "//localhost", "http://example.com", "http://localhost.evil.example", "http://localhost@evil.example",
		"http://user:pw@localhost", "http://evil.example#localhost", "http://evil.example/?localhost", "http://localhost/?x=1", "http://localhost/#x",
		"http://127.0.0.1.nip.io", "http://2130706433", "http://0x7f.1", "http://127.1", "http://0.0.0.0", "http://[::]", "http://192.168.1.5", "http://10.0.0.1",
		"http://169.254.169.254", "http://[::ffff:8.8.8.8]", "http://[fe80::1%25eth0]", "http://localhost:", "http://localhost:x", "file:///etc/passwd", "ftp://localhost",
		"http://localhost\\@evil.example", "http://evil.example\\.localhost", "http://localhost%2eevil.example", "http://xhost.docker.internal", "gopher://127.0.0.1",
	} {
		if checkEndpoint(bad) == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestPublicHosts(t *testing.T) {
	for _, tt := range []struct{ configured, addr, want string }{
		{"", "127.0.0.1:18080", "localhost:18080 127.0.0.1:18080"},
		{"", "0.0.0.0:80", "localhost:80 127.0.0.1:80 localhost 127.0.0.1"},
		{" localhost , 127.0.0.1,", "0.0.0.0:8080", "localhost 127.0.0.1"},
	} {
		if got, err := PublicHosts(tt.configured, tt.addr); err != nil || strings.Join(got, " ") != tt.want {
			t.Errorf("PublicHosts(%q, %q) = %v, %v", tt.configured, tt.addr, got, err)
		}
	}
	if _, err := PublicHosts("", "nonsense"); err == nil {
		t.Error("an invalid address was accepted")
	}
}

func TestContractCopyIsCurrent(t *testing.T) {
	source, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(openapi, []byte("\r\n"), []byte("\n"))) {
		t.Error("openapi.gen.yaml differs from api/openapi.yaml. Run just generate.")
	}
}

func TestSlowBodyIsCut(t *testing.T) {
	a := newApp(t)
	pr, pw := io.Pipe()
	r, err := http.NewRequestWithContext(t.Context(), "PUT", a.http.URL+basePath+"/problems/seat-holds/drafts/java", pr)
	if err != nil {
		t.Fatal(err)
	}
	r.Host = testHost
	r.Header.Set("Origin", "http://"+testHost)
	r.Header.Set("Content-Type", "application/json")
	go func() {
		// Sends without a length, so only the reader's own limit can stop it.
		chunk := bytes.Repeat([]byte("a"), 64<<10)
		for range 64 {
			if _, err := pw.Write(chunk); err != nil {
				return
			}
		}
		_ = pw.Close()
	}()
	res, err := a.http.Client().Do(r)
	if err != nil {
		return // The server closed the connection, which is also a refusal.
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("status %d", res.StatusCode)
	}
}
