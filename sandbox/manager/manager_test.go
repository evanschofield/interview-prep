package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const validBody = `{"language":"python","source":"","driver":"","inputs":[""],"limits":{"time_ms":1000,"memory_mb":128}}`

func post(h http.Handler, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/execute", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestServerBoundsConcurrency(t *testing.T) {
	started, release := make(chan struct{}, 100), make(chan struct{})
	s := &server{token: sha256.Sum256([]byte("secret")), slots: make(chan struct{}, 2)}
	s.execute = func(context.Context, protocol.Request) (protocol.Response, error) {
		started <- struct{}{}
		<-release
		return protocol.Response{Status: "ok"}, nil
	}
	h := s.handler()
	codes := make(chan int, maxQueue+10)
	for range maxQueue + 2 {
		go func() { codes <- post(h, "secret", validBody).Code }()
	}
	<-started
	<-started
	for s.waiting.Load() < maxQueue {
		time.Sleep(time.Millisecond)
	}
	if len(started) != 0 {
		t.Error("more submissions run than there are slots")
	}
	if code := post(h, "secret", validBody).Code; code != http.StatusTooManyRequests {
		t.Errorf("a full queue gave status %d", code)
	}
	close(release)
	for range maxQueue + 2 {
		if code := <-codes; code != http.StatusOK {
			t.Errorf("status %d", code)
		}
	}
	if s.held.Load() != 0 || s.waiting.Load() != 0 {
		t.Errorf("counters are %d and %d", s.held.Load(), s.waiting.Load())
	}
	s.held.Store(maxHeldBytes)
	if code := post(h, "secret", validBody).Code; code != http.StatusTooManyRequests {
		t.Errorf("full memory gave status %d", code)
	}
	if code := post(h, "wrong", validBody).Code; code != http.StatusUnauthorized {
		t.Errorf("a wrong token gave status %d", code)
	}
}

func TestDecodeRequestRejectsUnknownFields(t *testing.T) {
	if _, err := decodeRequest(strings.NewReader(validBody)); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{strings.Replace(validBody, "{", `{"image":"x",`, 1), validBody + "{}", "", "[]"} {
		if _, err := decodeRequest(strings.NewReader(body)); err == nil {
			t.Errorf("%.60s was accepted", body)
		}
	}
}

func TestChooseRuntime(t *testing.T) {
	builtin := []string{"name=seccomp,profile=builtin", "name=cgroupns"}
	if name, err := chooseRuntime(daemonInfo{SecurityOptions: builtin}); name != "" || err != nil {
		t.Errorf("got %q, %v", name, err)
	}
	if name, err := chooseRuntime(daemonInfo{SecurityOptions: builtin, Runtimes: map[string]json.RawMessage{"runsc": nil}}); name != "runsc" || err != nil {
		t.Errorf("got %q, %v", name, err)
	}
	for _, options := range [][]string{nil, {"name=seccomp,profile=unconfined"}} {
		if _, err := chooseRuntime(daemonInfo{SecurityOptions: options}); err == nil {
			t.Errorf("%v was accepted", options)
		}
	}
}

func TestStreamSeparatesStderr(t *testing.T) {
	var b bytes.Buffer
	chunk := func(kind byte, text string) {
		head := [8]byte{kind}
		binary.BigEndian.PutUint32(head[4:], uint32(len(text))) //nolint:gosec // The texts are short.
		b.Write(head[:])
		b.WriteString(text)
	}
	chunk(1, "ab")
	chunk(2, strings.Repeat("e", 5000))
	chunk(1, "")
	chunk(1, "cd")
	s := &stream{reader: bufio.NewReader(&b)}
	out, err := io.ReadAll(s)
	if err != nil || string(out) != "abcd" || s.stderr.Len() != 4096 {
		t.Errorf("got %q, %d bytes of stderr, %v", out, s.stderr.Len(), err)
	}
	chunk(9, "x")
	if _, err := io.ReadAll(s); err == nil || errors.Is(err, io.EOF) {
		t.Errorf("an unknown stream gave %v", err)
	}
}
