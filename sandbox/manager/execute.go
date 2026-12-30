package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const (
	// runTimeout is the last resort for a whole request.
	runTimeout = 170 * time.Second
	// grace is how much later than the runner's own limits the manager stops waiting for it. The runner shares its
	// container's CPU time and memory with user code, so it can't be trusted to always answer in time.
	grace = 2 * time.Second
	// killTimeout bounds the calls that stop a container whose runner doesn't answer.
	killTimeout = 5 * time.Second
)

// errNoFrames means that the container ended before the runner said anything, so a retry is safe.
var errNoFrames = errors.New("the container ended before it began")

// execute runs one request in its own container.
func (p *pool) execute(ctx context.Context, r protocol.Request) (protocol.Response, error) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	l := languages[r.Language]
	for {
		c, warm, err := p.take(ctx, l)
		if err != nil {
			return protocol.Response{}, err
		}
		response, err := p.run(ctx, c, l, r)
		// Removal takes a while and the result doesn't depend on it.
		p.work.Go(func() { p.discard(c) })
		if warm && errors.Is(err, errNoFrames) && ctx.Err() == nil {
			slog.Warn("a warm container was dead", "image", l.image)
			continue
		}
		return response, err
	}
}

func (p *pool) run(ctx context.Context, c *container, l language, r protocol.Request) (protocol.Response, error) {
	// Closing the connection unblocks the reads and writes below.
	stop := context.AfterFunc(ctx, func() { _ = c.stream.Close() })
	defer stop()

	response := protocol.Response{Tests: []protocol.Test{}}
	fail := func(err error) (protocol.Response, error) {
		if ctx.Err() != nil {
			return response, ctx.Err()
		}
		if note := strings.TrimSpace(c.stream.stderr.String()); note != "" {
			err = fmt.Errorf("%w (%s)", err, note)
		}
		return response, err
	}
	header := protocol.Header{
		Nonce: newNonce(), Language: r.Language, Source: r.Source, Driver: r.Driver, Limits: r.Limits,
		InputLengths: make([]int, len(r.Inputs)),
	}
	for i, in := range r.Inputs {
		header.InputLengths[i] = len(in)
	}
	_ = c.stream.conn.SetDeadline(time.Now().Add(protocol.CompileTimeout + grace))
	line, err := json.Marshal(header)
	if err != nil {
		return fail(err)
	}
	if _, err := c.stream.Write(append(line, '\n')); err != nil && !timedOut(err) {
		return fail(errNoFrames)
	}

	frames := bufio.NewReader(c.stream)
	kind, payload, err := protocol.ReadFrame(frames, header.Nonce)
	if timedOut(err) {
		response.Status = protocol.StatusCompileError
		response.CompileOutput = fmt.Sprintf("Compilation took longer than %d seconds.", int(protocol.CompileTimeout.Seconds()))
		if p.killStalled(ctx, c, "compile") {
			response.CompileOutput = "The compiler ran out of memory."
		}
		return response, nil
	}
	if err != nil {
		if errors.Is(err, io.EOF) && !errors.Is(err, protocol.ErrFrame) {
			if p.docker.ranOutOfMemory(ctx, c.id) {
				response.Status, response.CompileOutput = protocol.StatusCompileError, "The compiler ran out of memory."
				return response, nil
			}
			return fail(errNoFrames)
		}
		return fail(err)
	}
	var compiled protocol.Compiled
	if kind != protocol.FrameCompiled || json.Unmarshal(payload, &compiled) != nil {
		return fail(fmt.Errorf("%w: unexpected %.20q", protocol.ErrFrame, kind))
	}
	response.CompileOutput = compiled.Output
	if !compiled.OK {
		response.Status = protocol.StatusCompileError
		return response, nil
	}

	// The runner waits for the start byte, so no user code runs with the compiler's limit.
	memory := runMemoryBytes(l, r)
	if err := p.docker.setLimits(ctx, c.id, runLimits{Memory: memory, MemorySwap: memory, CpusetCpus: p.pin(c)}); err != nil {
		p.mu.Lock()
		runtime := p.runtime
		p.mu.Unlock()
		if runtime == "" {
			return fail(fmt.Errorf("set the limits: %w", err))
		}
		// Some gVisor versions can't change a limit. The container then keeps the compile limit, which still contains it.
		slog.Warn("could not set the limits for user code", "error", err)
	}
	// The inputs have no deadline of their own. Closing the connection ends the write.
	_ = c.stream.conn.SetWriteDeadline(time.Time{})
	go func() {
		if _, err := c.stream.Write([]byte{protocol.StartByte}); err != nil {
			return
		}
		for _, in := range r.Inputs {
			// The runner stops reading after a failed test. Closing the connection then ends this write.
			if _, err := io.WriteString(c.stream, in); err != nil {
				return
			}
		}
	}()

	last := time.Now().Add(protocol.TotalTimeout + grace)
	for {
		deadline := time.Now().Add(frameTimeout(r, len(response.Tests)))
		if deadline.After(last) {
			deadline = last
		}
		_ = c.stream.conn.SetReadDeadline(deadline)
		kind, payload, err := protocol.ReadFrame(frames, header.Nonce)
		switch {
		case timedOut(err):
			outOfMemory := p.killStalled(ctx, c, "test")
			response.Status = protocol.StatusOK
			if !finished(r, response.Tests) {
				t := protocol.Test{Status: protocol.StatusTimeLimitExceeded, TimeMS: float64(r.Limits.TimeMS)}
				if outOfMemory {
					t.Status = protocol.StatusMemoryLimitExceeded
				}
				response.Tests = append(response.Tests, t)
			}
			return response, nil
		case err != nil:
			if errors.Is(err, io.EOF) && len(response.Tests) < len(r.Inputs) && p.docker.ranOutOfMemory(ctx, c.id) {
				response.Status = protocol.StatusOK
				response.Tests = append(response.Tests, protocol.Test{Status: protocol.StatusMemoryLimitExceeded})
				return response, nil
			}
			return fail(fmt.Errorf("read results: %w", err))
		case kind == protocol.FrameTest && len(response.Tests) < len(r.Inputs):
			var t protocol.Test
			if err := json.Unmarshal(payload, &t); err != nil {
				return fail(protocol.ErrFrame)
			}
			response.Tests = append(response.Tests, t)
		case kind == protocol.FrameDone && len(response.Tests) > 0:
			response.Status = protocol.StatusOK
			return response, nil
		case kind == protocol.FrameFailed:
			return fail(errors.New("the runner failed"))
		default:
			return fail(fmt.Errorf("%w: unexpected %.20q", protocol.ErrFrame, kind))
		}
	}
}

// frameTimeout returns how long the frame after the given number of tests can take.
func frameTimeout(r protocol.Request, done int) time.Duration {
	if done == len(r.Inputs) {
		return grace
	}
	if r.Driver == "" {
		return r.Limits.Time() + grace
	}
	// The runner also counts the line with the length, which is at most 9 bytes.
	wait := r.Limits.Allowance(len(r.Inputs[done])+9) + grace
	if done == 0 {
		wait += protocol.StartupTimeout + r.Limits.Time()
	}
	return wait
}

// finished reports whether only the end of the run is missing: every input ran, or a limit stopped the program.
func finished(r protocol.Request, tests []protocol.Test) bool {
	if len(tests) == 0 {
		return false
	}
	status := tests[len(tests)-1].Status
	return len(tests) == len(r.Inputs) || (status != protocol.StatusOK && status != protocol.StatusRuntimeError)
}

func timedOut(err error) bool { return errors.Is(err, os.ErrDeadlineExceeded) }

// killStalled kills a container whose runner doesn't answer. It reports whether the kernel killed a process in it for
// using too much memory. The kill comes from outside, so it works whatever the container's processes do.
func (p *pool) killStalled(ctx context.Context, c *container, phase string) bool {
	slog.Warn("the runner didn't answer in time", "phase", phase)
	ctx, cancel := context.WithTimeout(ctx, killTimeout)
	defer cancel()
	if err := p.docker.kill(ctx, c.id); err != nil {
		// Discarding the container kills it too.
		slog.Warn("could not kill a stalled container", "error", err)
	}
	return p.docker.ranOutOfMemory(ctx, c.id)
}

func newNonce() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // It never fails; the runtime aborts instead.
	return hex.EncodeToString(b[:])
}
