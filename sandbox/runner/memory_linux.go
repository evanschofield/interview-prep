package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// When a program uses all of the container's memory, the kernel evicts file pages, including the runner's own code.
// The runner must still react quickly, so its code stays locked and reading the counter needs no new memory.

// lockCode keeps the runner's executable file in memory. It must run while /proc/self is still readable.
func lockCode() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	maps, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		return err
	}
	for line := range strings.Lines(string(maps)) {
		fields := strings.Fields(line)
		if len(fields) < 6 || fields[5] != path || strings.Contains(fields[1], "w") {
			continue
		}
		var start, end uintptr
		if _, err := fmt.Sscanf(fields[0], "%x-%x", &start, &end); err != nil {
			return err
		}
		if _, _, e := unix.Syscall(unix.SYS_MLOCK, start, end-start, 0); e != 0 {
			return e
		}
	}
	return nil
}

// memoryEvents is the kernel's counter file for this container. It is nil on a runtime that hides it.
var (
	memoryEvents *os.File
	eventsBuffer [512]byte
)

func openMemoryEvents() {
	for _, path := range []string{"/sys/fs/cgroup/memory.events", "/sys/fs/cgroup/memory/memory.oom_control"} {
		if f, err := os.Open(path); err == nil { //nolint:gosec // The paths are constants.
			memoryEvents = f
			return
		}
	}
}

// oomKills returns how many processes the kernel has killed in this container for using too much memory.
func oomKills() int {
	if memoryEvents == nil {
		return 0
	}
	n, _ := memoryEvents.ReadAt(eventsBuffer[:], 0)
	_, rest, found := bytes.Cut(eventsBuffer[:n], []byte("oom_kill "))
	if !found {
		return 0
	}
	digits, _, _ := bytes.Cut(rest, []byte("\n"))
	count, _ := strconv.Atoi(string(digits))
	return count
}
