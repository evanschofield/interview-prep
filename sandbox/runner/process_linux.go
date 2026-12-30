package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// process is a child in its own process group, with non-blocking pipes on the runner's side.
type process struct {
	pid int
	// Our ends of the child's descriptors 0 to 3, or -1 when closed or unused.
	stdin, stdout, stderr, results int
	// exit becomes readable when the child ends. A pipe works with poll on every runtime, unlike a pidfd.
	exit   int
	status chan syscall.WaitStatus
}

// environment is all that a program inherits.
func environment() []string {
	env := []string{"HOME=" + workDir, "TMPDIR=" + workDir + "/tmp", "LANG=C.UTF-8"}
	for _, name := range []string{"PATH", "JAVA_HOME"} {
		if v := os.Getenv(name); v != "" {
			env = append(env, name+"="+v)
		}
	}
	return env
}

// start launches argv. Without results, descriptor 3 stays closed.
func start(argv []string, withResults bool) (*process, error) {
	p := &process{stdin: -1, stdout: -1, stderr: -1, results: -1, exit: -1, status: make(chan syscall.WaitStatus, 1)}
	var theirs []uintptr
	closeTheirs := func() {
		for _, fd := range theirs {
			_ = unix.Close(int(fd)) //nolint:gosec // Descriptors are small.
		}
	}
	pipe := func(ours *int, childReads bool) error {
		var fds [2]int
		if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
			return err
		}
		child, own := fds[1], fds[0]
		if childReads {
			child, own = fds[0], fds[1]
		}
		theirs = append(theirs, uintptr(child)) //nolint:gosec // Descriptors aren't negative.
		*ours = own
		// Only our end is non-blocking, because the flag belongs to the open file and not to the pipe.
		return unix.SetNonblock(own, true)
	}
	ends := []struct {
		fd         *int
		childReads bool
	}{{&p.stdin, true}, {&p.stdout, false}, {&p.stderr, false}, {&p.results, false}}
	if !withResults {
		ends = ends[:3]
	}
	for _, e := range ends {
		if err := pipe(e.fd, e.childReads); err != nil {
			closeTheirs()
			p.close()
			return nil, err
		}
	}
	var exit [2]int
	if err := unix.Pipe2(exit[:], unix.O_CLOEXEC); err != nil {
		closeTheirs()
		p.close()
		return nil, err
	}
	p.exit = exit[0]
	pid, err := syscall.ForkExec("/usr/local/bin/runner", append([]string{"runner", "launch"}, argv...), &syscall.ProcAttr{ //nolint:gosec // Running it is the purpose.
		Dir: workDir, Env: environment(), Files: theirs, Sys: &syscall.SysProcAttr{Setpgid: true},
	})
	closeTheirs()
	if err != nil {
		_ = unix.Close(exit[1])
		p.close()
		return nil, fmt.Errorf("start %s: %w", argv[0], err)
	}
	p.pid = pid
	go p.reap(exit[1])
	return p, nil
}

// reap waits for the child and, as PID 1 must, for any orphan that ends before it.
func (p *process) reap(notify int) {
	for {
		var status syscall.WaitStatus
		pid, err := syscall.Wait4(-1, &status, 0, nil)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if pid == p.pid || err != nil {
			p.status <- status
			_ = unix.Close(notify)
			return
		}
	}
}

// stop kills the process group and everything that left it, waits, and returns the child's status.
func (p *process) stop() syscall.WaitStatus {
	_ = unix.Kill(-p.pid, unix.SIGKILL)
	// For PID 1 this means every other process in the container.
	_ = unix.Kill(-1, unix.SIGKILL)
	status := <-p.status
	for {
		_, err := syscall.Wait4(-1, nil, 0, nil)
		if errors.Is(err, syscall.EINTR) || err == nil {
			continue
		}
		break
	}
	p.close()
	return status
}

func (p *process) close() {
	for _, fd := range []*int{&p.stdin, &p.stdout, &p.stderr, &p.results, &p.exit} {
		closeFD(fd)
	}
}

func closeFD(fd *int) {
	if *fd >= 0 {
		_ = unix.Close(*fd)
		*fd = -1
	}
}

// wait polls until something happens or the timeout passes. It reports whether the child has ended.
func (p *process) wait(wantWrite bool, timeout time.Duration) (exited bool, err error) {
	fds := []unix.PollFd{{Fd: int32(p.exit), Events: unix.POLLIN}} //nolint:gosec // Descriptors are small.
	for _, fd := range []int{p.stdout, p.stderr, p.results} {
		if fd >= 0 {
			fds = append(fds, unix.PollFd{Fd: int32(fd), Events: unix.POLLIN}) //nolint:gosec // Descriptors are small.
		}
	}
	if wantWrite && p.stdin >= 0 {
		fds = append(fds, unix.PollFd{Fd: int32(p.stdin), Events: unix.POLLOUT}) //nolint:gosec // Descriptors are small.
	}
	ts := unix.NsecToTimespec(max(timeout, 0).Nanoseconds())
	if _, err := unix.Ppoll(fds, &ts, nil); err != nil && !errors.Is(err, unix.EINTR) {
		return false, err
	}
	return fds[0].Revents != 0, nil
}

// drain reads what is available now and closes fd at the end of the stream. The sink returns false to stop early.
func drain(fd *int, buffer []byte, sink func([]byte) bool) {
	for *fd >= 0 {
		n, err := unix.Read(*fd, buffer)
		switch {
		case n > 0:
			if !sink(buffer[:n]) {
				return
			}
		case errors.Is(err, unix.EINTR):
		case errors.Is(err, unix.EAGAIN):
			return
		default:
			closeFD(fd)
		}
	}
}
