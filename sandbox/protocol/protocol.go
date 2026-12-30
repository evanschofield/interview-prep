// Package protocol defines the messages between the backend, sandbox-manager and the runner.
// docs/reference/driver-protocol.md is the specification.
package protocol

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Languages lists the accepted values of Request.Language.
var Languages = []string{"python", "java", "cpp", "javascript", "typescript"}

// Limits of a request. The manager rejects a value outside them.
const (
	MaxSourceBytes = 64 << 10
	MaxDriverBytes = 256 << 10
	MaxInputs      = 200
	MaxInputBytes  = 16 << 20
	MinTimeMS      = 100
	MaxTimeMS      = 60_000
	MinMemoryMB    = 64
	MaxMemoryMB    = 1024
)

// Limits of a result.
const (
	// MaxTextBytes is how much compiler output, stdout or stderr is kept.
	MaxTextBytes = 64 << 10
	// MaxPrintedBytes is how much one test can print before the runner stops it.
	MaxPrintedBytes = 4 << 20
	// MaxOutputBytes is the size limit for one encoded return value.
	MaxOutputBytes = 16 << 20
	// MaxResultBytes is the size limit for all test results of a request in their JSON form.
	MaxResultBytes = 24 << 20
)

// Process limits. The user's processes get fewer than the container, so a fork bomb can't starve the runner.
const (
	ContainerPIDs = 128
	UserPIDs      = 96
)

// Time limits of the runner. The manager adds a grace period to them and stops a container whose runner doesn't answer.
const (
	CompileTimeout = 30 * time.Second
	// StartupTimeout covers interpreter start and loading the user's module, before the first test can begin.
	StartupTimeout = 10 * time.Second
	// TotalTimeout bounds a run with many slow tests.
	TotalTimeout = 120 * time.Second
)

// Limits holds the resource limits for each test.
type Limits struct {
	TimeMS   int `json:"time_ms"`
	MemoryMB int `json:"memory_mb"`
}

// Time returns the time limit for one test.
func (l Limits) Time() time.Duration { return time.Duration(l.TimeMS) * time.Millisecond }

// Allowance is how long the runner lets one test take. It is more than the limit, because encoding and decoding aren't
// measured, but take time that grows with the input.
func (l Limits) Allowance(inputBytes int) time.Duration {
	return l.Time() + l.Time()/5 + 500*time.Millisecond + time.Duration(inputBytes)*100*time.Nanosecond
}

// Request is the body of POST /v1/execute. A lesson snippet has an empty Driver and one empty input.
type Request struct {
	Language string   `json:"language"`
	Source   string   `json:"source"`
	Driver   string   `json:"driver"`
	Inputs   []string `json:"inputs"`
	Limits   Limits   `json:"limits"`
}

// Validate checks a request against the documented limits.
func (r Request) Validate() error {
	total := 0
	for _, in := range r.Inputs {
		total += len(in)
	}
	switch {
	case !slices.Contains(Languages, r.Language):
		return errors.New("language is not supported")
	case len(r.Source) > MaxSourceBytes:
		return fmt.Errorf("source is larger than %d bytes", MaxSourceBytes)
	case len(r.Driver) > MaxDriverBytes:
		return fmt.Errorf("driver is larger than %d bytes", MaxDriverBytes)
	case len(r.Inputs) == 0 || len(r.Inputs) > MaxInputs:
		return fmt.Errorf("inputs must have 1 to %d items", MaxInputs)
	case total > MaxInputBytes:
		return fmt.Errorf("inputs are larger than %d bytes", MaxInputBytes)
	case r.Driver == "" && (len(r.Inputs) != 1 || r.Inputs[0] != ""):
		return errors.New("a request without a driver needs exactly one empty input")
	case r.Limits.TimeMS < MinTimeMS || r.Limits.TimeMS > MaxTimeMS:
		return fmt.Errorf("limits.time_ms must be from %d to %d", MinTimeMS, MaxTimeMS)
	case r.Limits.MemoryMB < MinMemoryMB || r.Limits.MemoryMB > MaxMemoryMB:
		return fmt.Errorf("limits.memory_mb must be from %d to %d", MinMemoryMB, MaxMemoryMB)
	}
	return nil
}

// Statuses of a response or a test.
const (
	StatusOK                  = "ok"
	StatusCompileError        = "compile_error"
	StatusInternalError       = "internal_error"
	StatusRuntimeError        = "runtime_error"
	StatusTimeLimitExceeded   = "time_limit_exceeded"
	StatusMemoryLimitExceeded = "memory_limit_exceeded"
	StatusOutputLimitExceeded = "output_limit_exceeded"
)

// Response is the body of a successful POST /v1/execute.
type Response struct {
	Status        string `json:"status"`
	CompileOutput string `json:"compile_output"`
	Tests         []Test `json:"tests"`
}

// Test is the raw outcome of one input. It never says whether an output is correct.
type Test struct {
	Status          string  `json:"status"`
	Output          string  `json:"output"`
	Stdout          string  `json:"stdout"`
	StdoutTruncated bool    `json:"stdout_truncated"`
	Stderr          string  `json:"stderr"`
	StderrTruncated bool    `json:"stderr_truncated"`
	TimeMS          float64 `json:"time_ms"`
}

// Header is the JSON line that the manager writes to the runner's stdin. After the compiled frame, the manager lowers
// the memory limit and writes StartByte, followed by the inputs without separators.
type Header struct {
	Nonce        string `json:"nonce"`
	Language     string `json:"language"`
	Source       string `json:"source"`
	Driver       string `json:"driver"`
	InputLengths []int  `json:"input_lengths"`
	Limits       Limits `json:"limits"`
}

// StartByte tells the runner that the memory limit for user code is in place. No user code runs before it.
const StartByte = '\n'

// Compiled is the payload of the FrameCompiled frame.
type Compiled struct {
	OK     bool   `json:"ok"`
	Output string `json:"output"`
}

// JavaPreamble goes before the user's first line, on the same line, so that line numbers don't change.
const JavaPreamble = "import java.util.*; import java.util.function.*; import java.util.stream.*; "

// ErrorMark starts the error block that a driver or the runner writes to stderr:
//
//	ErrorMark + "error " + line + "\n" + message + "\n" + ErrorMark + "\n" + trace
const ErrorMark = "\x1e"
