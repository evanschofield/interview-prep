// Command manager runs each submission in its own disposable Docker container.
//
// It is the only component with access to the Docker socket, which is equivalent to root on the host. It therefore
// accepts only code, inputs and limits, and builds every container from constants. See docs/reference/driver-protocol.md.
//
// Environment: SANDBOX_TOKEN (required, at least 16 characters), MANAGER_ADDR (default :8090),
// SANDBOX_CONCURRENCY (default: half of the CPUs, from 1 to 4), SANDBOX_IMAGE_PREFIX (default "interview-prep-sandbox")
// and SANDBOX_INSTANCE (default "default"), which separates the containers of several managers on one Docker daemon.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"runtime/debug"
	"strconv"
	"syscall"
	"time"
)

func main() {
	run := serve
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		run = healthcheck
	}
	if err := run(); err != nil {
		slog.Error("sandbox-manager failed", "error", err)
		os.Exit(1)
	}
}

func setting(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func serve() error {
	token := os.Getenv("SANDBOX_TOKEN")
	if len(token) < 16 {
		return errors.New("SANDBOX_TOKEN must have at least 16 characters")
	}
	instance := setting("SANDBOX_INSTANCE", "default")
	if !regexp.MustCompile(`^[a-z0-9-]{1,40}$`).MatchString(instance) {
		return errors.New("SANDBOX_INSTANCE must use a-z, 0-9 and hyphens")
	}
	imagePrefix = setting("SANDBOX_IMAGE_PREFIX", imagePrefix)
	if !regexp.MustCompile(`^[a-z0-9][a-z0-9._/-]{0,100}$`).MatchString(imagePrefix) {
		return errors.New("SANDBOX_IMAGE_PREFIX isn't a valid image name")
	}
	// Compose limits the container to 512 MB. Collecting garbage sooner is better than being killed.
	debug.SetMemoryLimit(400 << 20)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	d := newDocker(dialSocket)
	info, err := d.info(ctx)
	if err != nil {
		return fmt.Errorf("connect to Docker: %w", err)
	}
	runtime, err := chooseRuntime(info)
	if err != nil {
		return err
	}
	concurrency := min(max(info.NCPU/2, 1), 4)
	if v := os.Getenv("SANDBOX_CONCURRENCY"); v != "" {
		if concurrency, err = strconv.Atoi(v); err != nil || concurrency < 1 || concurrency > 32 {
			return errors.New("SANDBOX_CONCURRENCY must be from 1 to 32")
		}
	}
	p := newPool(d, instance)
	p.setRuntime(runtime)
	if info.CPUSet {
		p.cpus = allowedCPUs()
	}
	if len(p.cpus) == 0 {
		slog.Warn("containers aren't pinned to CPUs; one that uses up its CPU time can take longer to stop")
	}
	if err := p.sweep(ctx); err != nil {
		return fmt.Errorf("remove leftover containers: %w", err)
	}
	go p.maintain(ctx)

	s := &server{token: sha256.Sum256([]byte(token)), pool: p, slots: make(chan struct{}, concurrency), ready: checkReady(d), execute: p.execute}
	// Requests get this context, so shutting down also stops running submissions.
	requests, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()
	server := &http.Server{
		Addr: setting("MANAGER_ADDR", ":8090"), Handler: s.handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10,
		BaseContext: func(net.Listener) context.Context { return requests },
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("listening", "address", server.Addr, "concurrency", concurrency, "gvisor", runtime != "")

	select {
	case err = <-failed:
	case <-ctx.Done():
		err = nil
	}
	cancelRequests()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if stopErr := server.Shutdown(shutdown); stopErr != nil {
		slog.Warn("shutdown", "error", stopErr)
	}
	p.close()
	return err
}

// healthcheck lets Docker probe the manager from its own image, which has no shell.
func healthcheck() error {
	_, port, err := net.SplitHostPort(setting("MANAGER_ADDR", ":8090"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/v1/ready", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("SANDBOX_TOKEN"))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", res.StatusCode)
	}
	return nil
}
