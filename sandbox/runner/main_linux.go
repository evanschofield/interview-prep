package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

func main() {
	if len(os.Args) > 2 && os.Args[1] == "launch" {
		fmt.Fprintln(os.Stderr, "launch:", launch(os.Args[2:]))
		os.Exit(127)
	}
	if os.Getpid() != 1 {
		fmt.Fprintln(os.Stderr, "the runner only works as PID 1 of a sandbox container")
		os.Exit(1)
	}
	if err := lockCode(); err != nil {
		fmt.Fprintln(os.Stderr, "lock memory:", err)
		os.Exit(1)
	}
	openMemoryEvents()
	// This comes before reading the header, so that the nonce is never in memory that the user's processes can read.
	if err := unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0); err != nil {
		fmt.Fprintln(os.Stderr, "prctl:", err)
		os.Exit(1)
	}
	// User code runs with the same user ID and can signal this process. Go can't handle the real-time signals, so the
	// kernel must drop them.
	for number := firstRealTimeSignal; number <= lastSignal; number++ {
		if err := setSignalAction(number, sigIgnore); err != nil {
			fmt.Fprintln(os.Stderr, "ignore signal:", err)
			os.Exit(1)
		}
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals)
	go func() {
		for range signals { //nolint:revive // Draining is the point.
		}
	}()
	debug.SetGCPercent(25)

	if err := serve(bufio.NewReader(os.Stdin), os.Stdout); err != nil && !errors.Is(err, io.EOF) {
		// The message never contains user code or output.
		fmt.Fprintln(os.Stderr, "runner:", err)
		os.Exit(1)
	}
}

// serve handles the single request that this container exists for. It returns io.EOF when the manager
// closes stdin without sending one, which happens to unused pre-warmed containers.
func serve(in *bufio.Reader, out io.Writer) error {
	line, err := in.ReadBytes('\n')
	if err != nil {
		return err
	}
	var h protocol.Header
	if err := json.Unmarshal(line, &h); err != nil {
		return errors.New("invalid header")
	}
	if len(h.Nonce) < 32 {
		return errors.New("the nonce is too short")
	}
	send := func(kind string, payload any) error {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		return protocol.WriteFrame(out, h.Nonce, kind, data)
	}
	err = execute(h, in, send)
	if err != nil {
		return errors.Join(err, send(protocol.FrameFailed, err.Error()))
	}
	return send(protocol.FrameDone, struct{}{})
}

func execute(h protocol.Header, in io.Reader, send func(string, any) error) error {
	p, err := newPlan(h)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(workDir, "tmp"), 0o700); err != nil {
		return err
	}
	for name, text := range p.files {
		if err := os.WriteFile(filepath.Join(workDir, name), []byte(text), 0o600); err != nil {
			return err
		}
	}
	compiled, err := compile(p.compile)
	if err != nil {
		return err
	}
	if err := send(protocol.FrameCompiled, compiled); err != nil || !compiled.OK {
		return err
	}
	// The container still has the compiler's memory limit until the manager gives this signal.
	var signal [1]byte
	if _, err := io.ReadFull(in, signal[:]); err != nil || signal[0] != protocol.StartByte {
		return errors.New("the start signal is missing")
	}
	return runTests(h, p, in, func(t protocol.Test) error { return send(protocol.FrameTest, t) })
}

const (
	firstRealTimeSignal = 32
	lastSignal          = 64
	sigDefault          = 0
	sigIgnore           = 1
)

// setSignalAction sets the kernel's action for a signal, because the signal package doesn't support all of them.
func setSignalAction(number int, handler uintptr) error {
	// The first field of the kernel's sigaction is the handler. The rest can be zero for these two actions.
	action := [4]uintptr{handler}
	_, _, e := unix.RawSyscall6(unix.SYS_RT_SIGACTION, uintptr(number), uintptr(unsafe.Pointer(&action)), 0, 8, 0, 0) //nolint:gosec // The kernel only reads it.
	if e != 0 {
		return e
	}
	return nil
}

// launch applies limits that Docker can't set for the user's processes alone, and then becomes the program.
func launch(argv []string) error {
	path, err := lookPath(argv[0])
	if err != nil {
		return err
	}
	// The kernel then picks the user's program when the container runs out of memory, not the runner.
	if err := os.WriteFile("/proc/self/oom_score_adj", []byte("1000"), 0); err != nil {
		return err
	}
	const stack = 64 << 20
	for _, l := range []struct {
		resource int
		value    uint64
	}{{unix.RLIMIT_NPROC, protocol.UserPIDs}, {unix.RLIMIT_CORE, 0}, {unix.RLIMIT_STACK, stack}} {
		if err := unix.Setrlimit(l.resource, &unix.Rlimit{Cur: l.value, Max: l.value}); err != nil {
			return fmt.Errorf("limit %d: %w", l.resource, err)
		}
	}
	// A program with many busy processes would otherwise leave the runner too little CPU time to stop it.
	if err := unix.Setpriority(unix.PRIO_PROCESS, 0, 19); err != nil {
		return fmt.Errorf("priority: %w", err)
	}
	for number := firstRealTimeSignal; number <= lastSignal; number++ {
		if err := setSignalAction(number, sigDefault); err != nil {
			return fmt.Errorf("signal: %w", err)
		}
	}
	// Go opens its descriptors close-on-exec already. This also covers anything that the container runtime left open.
	if err := unix.CloseRange(4, ^uint(0)>>1, unix.CLOSE_RANGE_CLOEXEC); err != nil && !errors.Is(err, unix.ENOSYS) {
		return err
	}
	return syscall.Exec(path, argv, os.Environ()) //nolint:gosec // Running the user's program is the purpose.
}

func lookPath(name string) (string, error) {
	if filepath.Base(name) != name {
		return name, nil
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.Mode()&0o111 != 0 && !info.IsDir() { //nolint:gosec // The names are constants.
			return path, nil
		}
	}
	return "", fmt.Errorf("%s: not found", name)
}
