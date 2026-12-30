package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const (
	compileTimeout = 30 * time.Second
	// startupTimeout covers interpreter start and loading the user's module, before the first test can begin.
	startupTimeout = 10 * time.Second
	// totalTimeout bounds a run with many slow tests.
	totalTimeout = 120 * time.Second
	// memoryInterval is how often a run is checked for processes that the kernel killed for using too much memory.
	// Many processes that run out of memory together would otherwise slow the whole container down.
	memoryInterval = 100 * time.Millisecond
)

func compile(argv []string) (protocol.Compiled, error) {
	kills := oomKills()
	p, err := start(argv, false)
	if err != nil {
		return protocol.Compiled{}, err
	}
	closeFD(&p.stdin)
	var output capture
	buffer := make([]byte, 32<<10)
	keep := func(b []byte) bool { output.add(b); return output.total < protocol.MaxPrintedBytes }
	deadline := time.Now().Add(compileTimeout)
	message := ""
	for exited := false; !exited && message == ""; {
		left := time.Until(deadline)
		if exited, err = p.wait(false, left); err != nil {
			p.stop()
			return protocol.Compiled{}, err
		}
		drain(&p.stdout, buffer, keep)
		drain(&p.stderr, buffer, keep)
		if left <= 0 {
			message = fmt.Sprintf("Compilation took longer than %d seconds.", int(compileTimeout.Seconds()))
		} else if output.total >= protocol.MaxPrintedBytes {
			message = "The compiler printed too much output."
		}
	}
	status := p.stop()
	switch {
	case message != "":
	case oomKills() > kills:
		message = "The compiler ran out of memory."
	case status.ExitStatus() == 0:
		return protocol.Compiled{OK: true, Output: cleanPaths(output.text())}, nil
	default:
		return protocol.Compiled{Output: cleanPaths(output.text())}, nil
	}
	return protocol.Compiled{Output: message + "\n" + cleanPaths(output.text())}, nil
}

// session runs the tests of one request in one process.
type session struct {
	p       *process
	h       protocol.Header
	snippet bool
	limit   time.Duration
	end     time.Time
	kills   int
	buffer  []byte
}

// runTests feeds one input at a time. The driver asks for the next one only after reporting the last,
// so printed text always belongs to the current test.
func runTests(h protocol.Header, plan plan, in io.Reader, report func(protocol.Test) error) error {
	s := &session{
		h: h, snippet: h.Driver == "", limit: time.Duration(h.Limits.TimeMS) * time.Millisecond,
		end: time.Now().Add(totalTimeout), kills: oomKills(), buffer: make([]byte, 64<<10),
	}
	var err error
	if s.p, err = start(plan.run, !s.snippet); err != nil {
		return err
	}
	running := true
	defer func() {
		if running {
			s.p.stop()
		}
	}()
	total := 0
	for i, length := range h.InputLengths {
		input := make([]byte, length)
		if _, err := io.ReadFull(in, input); err != nil {
			return errors.New("the inputs ended early")
		}
		test, more, err := s.test(i, input)
		if err != nil {
			return err
		}
		// JSON escapes can make a result much larger, so the encoded form counts.
		encoded, err := json.Marshal(test)
		if err != nil {
			return err
		}
		if total += len(encoded); total > protocol.MaxResultBytes {
			test.Status, test.Output, more = protocol.StatusOutputLimitExceeded, "", false
		}
		if !more {
			running = false
			s.p.stop()
		}
		if err := report(test); err != nil || !more {
			return err
		}
	}
	return nil
}

// test runs one input. It returns false when the process can't run another one.
func (s *session) test(index int, input []byte) (protocol.Test, bool, error) {
	stdout, stderr := capture{}, capture{keepTail: 12 << 10}
	var results []byte
	printed := func() int { return stdout.total + stderr.total }
	read := func() {
		drain(&s.p.results, s.buffer, func(b []byte) bool {
			results = append(results, b...)
			return len(results) <= protocol.MaxOutputBytes+256
		})
		// The driver flushes before it reports, so after the results everything the test printed is available.
		drain(&s.p.stdout, s.buffer, func(b []byte) bool { stdout.add(b); return printed() <= protocol.MaxPrintedBytes })
		drain(&s.p.stderr, s.buffer, func(b []byte) bool { stderr.add(b); return printed() <= protocol.MaxPrintedBytes })
	}
	began := time.Now()
	finish := func(status, message string) protocol.Test {
		t := protocol.Test{
			Status: status, Stdout: stdout.text(), StdoutTruncated: stdout.truncated(),
			StderrTruncated: stderr.truncated(), TimeMS: float64(time.Since(began).Microseconds()) / 1000,
		}
		text := cleanPaths(stderr.text())
		switch {
		case message == "" || strings.Contains(text, protocol.ErrorMark+"error "):
		case s.snippet:
			text += message + "\n"
		default:
			text += errorBlock(message)
		}
		t.Stderr = text
		return t
	}

	pending := append(fmt.Appendf(nil, "%d\n", len(input)), input...)
	size := len(pending)
	// Encoding and decoding aren't measured, but they take time that grows with the input.
	allowance := s.limit + s.limit/5 + 500*time.Millisecond + time.Duration(size)*100*time.Nanosecond
	started, checked := false, began
	deadline := began.Add(startupTimeout + s.limit)
	if s.snippet {
		pending, started, deadline = nil, true, began.Add(s.limit)
		closeFD(&s.p.stdin)
	}
	for {
		if !started && len(pending) < size && reading(s.p.stdin, size-len(pending)) {
			started, began = true, time.Now()
			deadline = began.Add(allowance)
		}
		left := min(time.Until(deadline), time.Until(s.end))
		timeout := min(left, memoryInterval)
		if !started {
			timeout = min(left, time.Millisecond)
		}
		exited, err := s.p.wait(len(pending) > 0, timeout)
		if err != nil {
			return protocol.Test{}, false, err
		}
		if len(pending) > 0 && s.p.stdin >= 0 {
			n, err := unix.Write(s.p.stdin, pending)
			if n > 0 {
				pending = pending[n:]
			} else if errors.Is(err, unix.EPIPE) {
				pending = nil
			}
		}
		read()
		if printed() > protocol.MaxPrintedBytes {
			return finish(protocol.StatusOutputLimitExceeded, "The program printed too much output."), false, nil
		}
		if !s.snippet {
			rec, done, err := parseRecord(results, index)
			if errors.Is(err, errLargeOutput) {
				return finish(protocol.StatusOutputLimitExceeded, "The returned value is too large."), false, nil
			}
			if err != nil {
				return finish(protocol.StatusRuntimeError, "The program wrote to file descriptor 3, which is reserved for results."), false, nil
			}
			if done {
				t, more := s.judge(rec, finish)
				return t, more, nil
			}
		}
		if exited {
			// The last output can arrive between the read above and the exit.
			read()
			if rec, done, _ := parseRecord(results, index); done && !s.snippet {
				t, _ := s.judge(rec, finish)
				return t, t.Status == protocol.StatusOK || t.Status == protocol.StatusRuntimeError, nil
			}
			status, message := s.explain(stderr.text())
			return finish(status, message), false, nil
		}
		if time.Since(checked) > memoryInterval {
			checked = time.Now()
			if oomKills() > s.kills {
				return finish(protocol.StatusMemoryLimitExceeded, ""), false, nil
			}
		}
		if left <= 0 {
			return finish(protocol.StatusTimeLimitExceeded, ""), false, nil
		}
	}
}

// reading reports whether the child has taken any of the bytes that were written to its stdin.
func reading(fd, written int) bool {
	if fd < 0 {
		return true
	}
	unread, err := unix.IoctlGetInt(fd, unix.TIOCINQ)
	return err != nil || unread < written
}

func (s *session) judge(rec record, finish func(status, message string) protocol.Test) (protocol.Test, bool) {
	status := rec.status
	if oomKills() > s.kills {
		status = protocol.StatusMemoryLimitExceeded
	} else if rec.micros > s.limit.Microseconds() {
		status = protocol.StatusTimeLimitExceeded
	}
	t := finish(status, "")
	t.TimeMS = float64(rec.micros) / 1000
	if status == protocol.StatusOK {
		t.Output = rec.output
	}
	return t, status == protocol.StatusOK || status == protocol.StatusRuntimeError
}

// explain says why the process ended without a result.
func (s *session) explain(stderr string) (status, message string) {
	exit := <-s.p.status
	s.p.status <- exit // stop reads it again.
	switch {
	case oomKills() > s.kills,
		exit.ExitStatus() != 0 && strings.Contains(stderr, "JavaScript heap out of memory"),
		exit.ExitStatus() != 0 && strings.Contains(stderr, "java.lang.OutOfMemoryError"):
		return protocol.StatusMemoryLimitExceeded, ""
	case exit.Signaled() && exit.Signal() == syscall.SIGKILL:
		// The runner didn't send it. On a runtime that hides the counter, this is how running out of memory looks.
		return protocol.StatusMemoryLimitExceeded, ""
	case exit.Signaled():
		return protocol.StatusRuntimeError, fmt.Sprintf("The program ended with signal %d (%s).", exit.Signal(), unix.SignalName(exit.Signal()))
	case s.snippet && exit.ExitStatus() == 0:
		return protocol.StatusOK, ""
	case s.snippet:
		return protocol.StatusRuntimeError, ""
	default:
		return protocol.StatusRuntimeError, fmt.Sprintf("The program exited with status %d before returning a result.", exit.ExitStatus())
	}
}
