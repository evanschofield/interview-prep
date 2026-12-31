package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

// pipeListener accepts in-memory connections, which work with the fake clock of synctest.
type pipeListener struct {
	conns  chan net.Conn
	closed chan struct{}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}
func (l *pipeListener) Close() error   { close(l.closed); return nil }
func (l *pipeListener) Addr() net.Addr { return &net.UnixAddr{Name: "fake", Net: "unix"} }

// fakeRunner is the container's side of the attached connection. Its write method adds Docker's stream header.
type fakeRunner struct {
	in     *bufio.Reader
	conn   net.Conn
	header protocol.Header
}

func (f *fakeRunner) Write(p []byte) (int, error) {
	head := [8]byte{1}
	binary.BigEndian.PutUint32(head[4:], uint32(len(p))) //nolint:gosec // The texts are short.
	if _, err := f.conn.Write(append(head[:], p...)); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (f *fakeRunner) send(kind string, payload any) {
	data, _ := json.Marshal(payload)
	_ = protocol.WriteFrame(f, f.header.Nonce, kind, data)
}

func (f *fakeRunner) readHeader() {
	line, _ := f.in.ReadBytes('\n')
	_ = json.Unmarshal(line, &f.header)
}

func (f *fakeRunner) compile() {
	f.readHeader()
	f.send(protocol.FrameCompiled, protocol.Compiled{OK: true})
	_, _ = f.in.ReadByte()
}

// fakeDocker is a pool on a daemon whose containers run the given function instead of a runner.
func fakeDocker(t *testing.T, outOfMemory bool, runner func(*fakeRunner)) (p *pool, kills *atomic.Int32) {
	kills = &atomic.Int32{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1.44/containers/create", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, `{"Id":"c1"}`) })
	mux.HandleFunc("POST /v1.44/containers/c1/attach", func(w http.ResponseWriter, _ *http.Request) {
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.WriteString(conn, "HTTP/1.1 101 UPGRADED\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n")
		runner(&fakeRunner{in: rw.Reader, conn: conn})
		_, _ = io.Copy(io.Discard, rw) // Stay silent until the manager disconnects.
	})
	mux.HandleFunc("POST /v1.44/containers/c1/kill", func(http.ResponseWriter, *http.Request) { kills.Add(1) })
	mux.HandleFunc("GET /v1.44/containers/c1/json", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"State": map[string]bool{"OOMKilled": outOfMemory}})
	})
	mux.HandleFunc("/", func(http.ResponseWriter, *http.Request) {}) // start, update and remove
	listener := &pipeListener{conns: make(chan net.Conn), closed: make(chan struct{})}
	server := &http.Server{Handler: mux, ReadHeaderTimeout: time.Hour}
	go func() { _ = server.Serve(listener) }()
	d := newDocker(func(ctx context.Context) (net.Conn, error) {
		ours, theirs := net.Pipe()
		select {
		case listener.conns <- theirs:
			return ours, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
	p = newPool(d, "test")
	// The pool counts as full, so that only the request's own container exists.
	p.filling["python"] = poolSize
	t.Cleanup(func() {
		p.work.Wait()
		d.http.CloseIdleConnections()
		_ = server.Close()
		time.Sleep(time.Minute) // Fake time, which lets every fake runner end.
	})
	return p, kills
}

func TestStalledRunner(t *testing.T) {
	limits := protocol.Limits{TimeMS: 1000, MemoryMB: 128}
	snippet := protocol.Request{Language: "python", Inputs: []string{""}, Limits: limits}
	tests := protocol.Request{Language: "python", Driver: "d", Inputs: []string{"1", "2", "3"}, Limits: limits}
	ok := protocol.Test{Status: protocol.StatusOK, Output: "5"}
	const later = 1700*time.Millisecond + 10*100*time.Nanosecond // the runner's allowance for one input of one byte
	for _, tt := range []struct {
		name        string
		request     protocol.Request
		outOfMemory bool
		runner      func(*fakeRunner)
		status      string
		tests       []string
		took        time.Duration
	}{
		{"never reads", snippet, false, func(*fakeRunner) { time.Sleep(40 * time.Second) }, protocol.StatusCompileError, nil, 32 * time.Second},
		{"never compiles", snippet, false, (*fakeRunner).readHeader, protocol.StatusCompileError, nil, 32 * time.Second},
		{"snippet", snippet, false, (*fakeRunner).compile, protocol.StatusOK, []string{protocol.StatusTimeLimitExceeded}, 3 * time.Second},
		{"snippet out of memory", snippet, true, (*fakeRunner).compile, protocol.StatusOK, []string{protocol.StatusMemoryLimitExceeded}, 3 * time.Second},
		{"first test", tests, false, (*fakeRunner).compile, protocol.StatusOK, []string{protocol.StatusTimeLimitExceeded}, 13*time.Second + later},
		{"second test", tests, false, func(f *fakeRunner) {
			f.compile()
			time.Sleep(time.Second)
			f.send(protocol.FrameTest, ok)
		}, protocol.StatusOK, []string{protocol.StatusOK, protocol.StatusTimeLimitExceeded}, 3*time.Second + later},
		{"part of a frame", tests, true, func(f *fakeRunner) {
			f.compile()
			f.send(protocol.FrameTest, ok)
			_, _ = io.WriteString(f, f.header.Nonce+" test 100\n{")
		}, protocol.StatusOK, []string{protocol.StatusOK, protocol.StatusMemoryLimitExceeded}, 2*time.Second + later},
		{"part of a frame header", tests, false, func(f *fakeRunner) {
			f.compile()
			f.send(protocol.FrameTest, ok)
			_, _ = io.WriteString(f, f.header.Nonce[:9])
		}, protocol.StatusOK, []string{protocol.StatusOK, protocol.StatusTimeLimitExceeded}, 2*time.Second + later},
		{"no end after the last test", tests, true, func(f *fakeRunner) {
			f.compile()
			for range 3 {
				f.send(protocol.FrameTest, ok)
			}
		}, protocol.StatusOK, []string{protocol.StatusOK, protocol.StatusOK, protocol.StatusOK}, 2 * time.Second},
		{"no end after a limit", tests, false, func(f *fakeRunner) {
			f.compile()
			f.send(protocol.FrameTest, protocol.Test{Status: protocol.StatusOutputLimitExceeded})
		}, protocol.StatusOK, []string{protocol.StatusOutputLimitExceeded}, 2*time.Second + later},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, kills := fakeDocker(t, tt.outOfMemory, tt.runner)
				start := time.Now()
				res, err := p.execute(t.Context(), tt.request)
				took := time.Since(start)
				var statuses []string
				for _, test := range res.Tests {
					statuses = append(statuses, test.Status)
				}
				if err != nil || res.Status != tt.status || !slices.Equal(statuses, tt.tests) || took != tt.took || kills.Load() != 1 {
					t.Errorf("got %+v, %v after %s and %d kills; want %s", res, err, took, kills.Load(), tt.took)
				}
			})
		})
	}
}

// TestTotalTimeout has a runner that answers each test just in time, but would take too long for all of them.
func TestTotalTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		request := protocol.Request{Language: "python", Driver: "d", Inputs: slices.Repeat([]string{"1"}, 100), Limits: protocol.Limits{TimeMS: 2000, MemoryMB: 128}}
		p, _ := fakeDocker(t, false, func(f *fakeRunner) {
			f.compile()
			// The inputs must be read, because the connection has no buffer.
			read := make(chan struct{})
			go func() {
				defer close(read)
				_, _ = io.Copy(io.Discard, f.in)
			}()
			// The fake reads the rest itself afterward, so this reader must be finished.
			defer func() { <-read }()
			for range 70 {
				time.Sleep(2 * time.Second)
				f.send(protocol.FrameTest, protocol.Test{Status: protocol.StatusOK})
			}
		})
		start := time.Now()
		res, err := p.execute(t.Context(), request)
		if took := time.Since(start); err != nil || took != protocol.TotalTimeout+grace || res.Tests[len(res.Tests)-1].Status != protocol.StatusTimeLimitExceeded {
			t.Errorf("%d tests, %v after %s", len(res.Tests), err, took)
		}
	})
}

func TestCancelledRequestIsNoResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, _ := fakeDocker(t, false, (*fakeRunner).compile)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		request := protocol.Request{Language: "python", Inputs: []string{""}, Limits: protocol.Limits{TimeMS: 5000, MemoryMB: 128}}
		if _, err := p.execute(ctx, request); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v", err)
		}
	})
}

func TestPinSpreadsContainers(t *testing.T) {
	p := newPool(nil, "test")
	a, b, c := &container{}, &container{}, &container{}
	if got := p.pin(a); got != "" {
		t.Errorf("without CPUs, got %q", got)
	}
	p.cpus = parseCPUs("0-3,8")
	if got := []string{p.pin(a), p.pin(b), p.pin(c)}; strings.Join(got, " ") != "0,1 2,3 8,0" {
		t.Errorf("got %q", got)
	}
	p.release(b)
	if got := p.pin(b); got != "2,3" {
		t.Errorf("after a release, got %q", got)
	}
	for _, list := range []string{"", "x", "1-", "-1"} {
		if cpus := parseCPUs(list); cpus != nil {
			t.Errorf("%q gave %v", list, cpus)
		}
	}
}
