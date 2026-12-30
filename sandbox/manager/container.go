package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const (
	// containerCPUs is how much CPU time a container gets, and how many CPUs it is pinned to while user code runs.
	//
	// The quota alone isn't enough. The kernel applies it when a process returns to user mode. Many processes at the
	// memory limit stay in the kernel for long, and on many CPUs they use far more than the quota. The whole container
	// then stands still until it has paid this back, including the runner. On as many CPUs as the quota allows, a
	// container can't use more than its quota.
	containerCPUs = 2
	label         = "interview-prep.sandbox"
	// createMemoryMB is the limit while compiling. The manager lowers it before any user code runs.
	createMemoryMB = 1024
	mib            = 1 << 20
)

// language holds what differs between toolchains. Nothing in it comes from a request.
type language struct {
	image string
	// overheadMB is what the runtime itself needs on top of the problem's memory limit.
	overheadMB int
	// exec allows programs on the tmpfs, which only compiled C++ needs.
	exec bool
}

var languages = map[string]language{
	"python":     {image: "python", overheadMB: 48},
	"java":       {image: "java", overheadMB: 256},
	"cpp":        {image: "cpp", overheadMB: 40, exec: true},
	"javascript": {image: "typescript", overheadMB: 160},
	"typescript": {image: "typescript", overheadMB: 160},
}

// imagePrefix is a variable because tests of the setup scripts use other tags. It never comes from a request.
var imagePrefix = "interview-prep-sandbox"

func imageName(image string) string { return imagePrefix + "-" + image + ":local" }

type ulimit struct {
	Name string
	Soft int
	Hard int
}

type hostConfig struct {
	NetworkMode    string
	IpcMode        string
	ReadonlyRootfs bool
	CapDrop        []string
	SecurityOpt    []string
	Memory         int64
	MemorySwap     int64
	NanoCpus       int64
	PidsLimit      int64
	Ulimits        []ulimit
	Tmpfs          map[string]string
	LogConfig      map[string]string
	Runtime        string `json:",omitempty"`
	Privileged     bool
	RestartPolicy  map[string]string
}

type containerConfig struct {
	Image           string
	User            string
	Labels          map[string]string
	NetworkDisabled bool
	OpenStdin       bool
	StdinOnce       bool
	AttachStdin     bool
	AttachStdout    bool
	AttachStderr    bool
	Tty             bool
	HostConfig      hostConfig
}

// newContainerConfig builds the only kind of container that the manager can create.
func newContainerConfig(l language, instance, runtime string, uid int) containerConfig {
	// noexec also keeps an interpreter image from running a downloaded or generated binary.
	exec := "noexec"
	if l.exec {
		exec = "exec"
	}
	return containerConfig{
		Image: imageName(l.image),
		// Each container has its own user ID, because the kernel counts processes per user ID across containers.
		User:            fmt.Sprintf("%d:%d", uid, uid),
		Labels:          map[string]string{label: instance},
		NetworkDisabled: true,
		// The runner's stdin closes when the manager disconnects, so the container ends even if the manager crashes.
		OpenStdin: true, StdinOnce: true, AttachStdin: true, AttachStdout: true, AttachStderr: true,
		HostConfig: hostConfig{
			NetworkMode: "none",
			// This also leaves out /dev/shm, which would be a second writable place.
			IpcMode:        "none",
			ReadonlyRootfs: true,
			CapDrop:        []string{"ALL"},
			SecurityOpt:    []string{"no-new-privileges:true"},
			Memory:         createMemoryMB * mib,
			MemorySwap:     createMemoryMB * mib,
			NanoCpus:       containerCPUs * 1e9,
			PidsLimit:      protocol.ContainerPIDs,
			// Docker mounts /dev/mqueue in any case. Without a quota for message queues, nothing can be created there.
			Ulimits: []ulimit{{"nofile", 256, 256}, {"core", 0, 0}, {"msgqueue", 0, 0}, {"memlock", 8 << 20, 8 << 20}},
			Tmpfs:   map[string]string{"/work": fmt.Sprintf("rw,nosuid,nodev,%s,size=64m,mode=0700,uid=%d,gid=%d", exec, uid, uid)},
			// User output must not reach a log file on the host.
			LogConfig:     map[string]string{"Type": "none"},
			Runtime:       runtime,
			RestartPolicy: map[string]string{"Name": "no"},
		},
	}
}

// allowedCPUs returns the numbers of the CPUs that this process can use, or nothing if the kernel doesn't tell.
func allowedCPUs() []int {
	status, _ := os.ReadFile("/proc/self/status")
	_, rest, _ := strings.Cut(string(status), "Cpus_allowed_list:")
	list, _, _ := strings.Cut(rest, "\n")
	return parseCPUs(strings.TrimSpace(list))
}

// parseCPUs reads a list such as "0-3,8". It returns nothing if the list is invalid.
func parseCPUs(list string) []int {
	var cpus []int
	for part := range strings.SplitSeq(list, ",") {
		from, to, isRange := strings.Cut(part, "-")
		if !isRange {
			to = from
		}
		first, err := strconv.Atoi(from)
		last, err2 := strconv.Atoi(to)
		if err != nil || err2 != nil || first < 0 || last > 1<<16 {
			return nil
		}
		for cpu := first; cpu <= last; cpu++ {
			cpus = append(cpus, cpu)
		}
	}
	return cpus
}

// runMemoryBytes returns the memory limit for the test phase. The runner holds one input and one output at a time.
func runMemoryBytes(l language, r protocol.Request) int64 {
	largest := 0
	for _, in := range r.Inputs {
		largest = max(largest, len(in))
	}
	return int64(r.Limits.MemoryMB+l.overheadMB)*mib + 2*int64(largest)
}

// chooseRuntime prefers gVisor and refuses a daemon that runs containers without a seccomp profile.
func chooseRuntime(info daemonInfo) (string, error) {
	filtered := false
	for _, option := range info.SecurityOptions {
		if strings.HasPrefix(option, "name=seccomp") {
			filtered = !strings.Contains(option, "profile=unconfined")
		}
	}
	if !filtered {
		return "", fmt.Errorf("the Docker daemon doesn't apply a seccomp profile by default (security options: %s)", strings.Join(info.SecurityOptions, " "))
	}
	if _, ok := info.Runtimes["runsc"]; ok {
		return "runsc", nil
	}
	return "", nil
}
