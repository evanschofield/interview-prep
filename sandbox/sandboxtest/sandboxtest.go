//go:build sandbox

// Package sandboxtest starts a real sandbox-manager for tests with the "sandbox" build tag.
//
// It needs Docker and the images from "sandbox/dev.sh build". The manager listens on a loopback port, and the harness
// touches only containers that carry its label.
package sandboxtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Manager is a sandbox-manager in its own container.
type Manager struct {
	Instance string
	URL      string
	Token    string
	Name     string
	port     string
}

// New describes a manager without starting it.
func New(instance, port string) *Manager {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return &Manager{
		Instance: instance, Token: hex.EncodeToString(b), URL: "http://127.0.0.1:" + port, port: port,
		Name: "interview-prep-manager-" + instance,
	}
}

// Docker runs a Docker command and returns its combined output.
func (m *Manager) Docker(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // Only tests call it.
	// The token reaches the manager through the environment, not through a visible argument.
	cmd.Env = append(os.Environ(), "SANDBOX_TOKEN="+m.Token)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// Start replaces a previous manager of the same name and waits until the new one is ready.
func (m *Manager) Start() error {
	_, _ = m.Docker("rm", "--force", m.Name)
	out, err := m.Docker("run", "--detach", "--name", m.Name, "--label", "interview-prep.manager="+m.Instance,
		"--publish", "127.0.0.1:"+m.port+":8090", "--volume", "/var/run/docker.sock:/var/run/docker.sock",
		"--env", "SANDBOX_TOKEN", "--env", "SANDBOX_INSTANCE="+m.Instance,
		"--read-only", "--cap-drop", "ALL", "--security-opt", "no-new-privileges:true", "--memory", "512m",
		"interview-prep-sandbox-manager:local")
	if err != nil {
		return fmt.Errorf("start the manager: %w: %s", err, out)
	}
	for range 100 {
		if m.ready() {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	logs, _ := m.Docker("logs", m.Name)
	return fmt.Errorf("the manager isn't ready: %s", logs)
}

func (m *Manager) ready() bool {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, m.URL+"/v1/ready", nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+m.Token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = res.Body.Close()
	return res.StatusCode == http.StatusOK
}

// Containers lists the IDs of the manager's sandbox containers.
func (m *Manager) Containers() []string {
	out, _ := m.Docker("ps", "--all", "--quiet", "--no-trunc", "--filter", "label=interview-prep.sandbox="+m.Instance)
	return strings.Fields(out)
}

// Main starts the manager, runs the tests, stops the manager and returns the exit code.
// It fails if the manager leaves a container behind.
func (m *Manager) Main(tests *testing.M) int {
	code := 1
	if err := m.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		code = tests.Run()
	}
	_, _ = m.Docker("stop", "--time", "30", m.Name)
	_, _ = m.Docker("rm", "--force", m.Name)
	if left := m.Containers(); len(left) > 0 {
		fmt.Fprintln(os.Stderr, "containers left behind:", left)
		code = 1
	}
	return code
}
