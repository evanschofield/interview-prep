package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	socketPath = "/var/run/docker.sock"
	// apiVersion is supported by Docker Engine 25 and later.
	apiVersion = "/v1.44"
)

// docker is a client for the few Docker API calls that the manager needs.
type docker struct {
	http *http.Client
	dial func(context.Context) (net.Conn, error)
}

func dialSocket(ctx context.Context) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", socketPath)
}

func newDocker(dial func(context.Context) (net.Conn, error)) *docker {
	return &docker{dial: dial, http: &http.Client{Transport: &http.Transport{
		DialContext:         func(ctx context.Context, _, _ string) (net.Conn, error) { return dial(ctx) },
		MaxIdleConnsPerHost: 16,
		IdleConnTimeout:     time.Minute,
	}}}
}

// apiError is an error status from Docker.
type apiError struct {
	Status  int
	Message string `json:"message"`
}

func (e *apiError) Error() string { return fmt.Sprintf("docker: %d %s", e.Status, e.Message) }

func hasStatus(err error, status int) bool {
	var e *apiError
	return errors.As(err, &e) && e.Status == status
}

func (d *docker) call(ctx context.Context, method, path string, query url.Values, in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://docker"+apiVersion+path+"?"+query.Encode(), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := d.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if err := checkStatus(res); err != nil {
		return err
	}
	if out == nil {
		_, err = io.Copy(io.Discard, res.Body)
		return err
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func checkStatus(res *http.Response) error {
	if res.StatusCode < 400 {
		return nil
	}
	e := &apiError{}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(e)
	e.Status = res.StatusCode
	return e
}

type daemonInfo struct {
	Runtimes        map[string]json.RawMessage
	SecurityOptions []string
	NCPU            int
	// CPUSet is false when Docker can't pin containers to CPUs, for example without the cgroup controller.
	CPUSet bool
}

func (d *docker) info(ctx context.Context) (daemonInfo, error) {
	var out daemonInfo
	err := d.call(ctx, http.MethodGet, "/info", nil, nil, &out)
	return out, err
}

func (d *docker) hasImage(ctx context.Context, name string) (bool, error) {
	err := d.call(ctx, http.MethodGet, "/images/"+name+"/json", nil, nil, nil)
	if hasStatus(err, http.StatusNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (d *docker) create(ctx context.Context, config any) (string, error) {
	var out struct{ ID string }
	err := d.call(ctx, http.MethodPost, "/containers/create", nil, config, &out)
	return out.ID, err
}

func (d *docker) start(ctx context.Context, id string) error {
	return d.call(ctx, http.MethodPost, "/containers/"+id+"/start", nil, nil, nil)
}

// runLimits replace a container's limits when its compiler has finished.
type runLimits struct {
	Memory     int64
	MemorySwap int64
	CpusetCpus string `json:",omitempty"`
}

func (d *docker) setLimits(ctx context.Context, id string, l runLimits) error {
	ctx, cancel := context.WithTimeout(ctx, dockerTimeout)
	defer cancel()
	return d.call(ctx, http.MethodPost, "/containers/"+id+"/update", nil, l, nil)
}

func (d *docker) kill(ctx context.Context, id string) error {
	return d.call(ctx, http.MethodPost, "/containers/"+id+"/kill", nil, nil, nil)
}

func (d *docker) ranOutOfMemory(ctx context.Context, id string) bool {
	var out struct{ State struct{ OOMKilled bool } }
	return d.call(ctx, http.MethodGet, "/containers/"+id+"/json", nil, nil, &out) == nil && out.State.OOMKilled
}

// remove kills and deletes a container. A container that is already gone isn't an error.
func (d *docker) remove(ctx context.Context, id string) error {
	err := d.call(ctx, http.MethodDelete, "/containers/"+id, url.Values{"force": {"1"}, "v": {"1"}}, nil, nil)
	if hasStatus(err, http.StatusNotFound) || hasStatus(err, http.StatusConflict) {
		return nil
	}
	return err
}

// list returns the IDs of all containers with the label, including stopped ones.
func (d *docker) list(ctx context.Context, label string) ([]string, error) {
	filters, err := json.Marshal(map[string][]string{"label": {label}})
	if err != nil {
		return nil, err
	}
	var out []struct{ ID string }
	err = d.call(ctx, http.MethodGet, "/containers/json", url.Values{"all": {"1"}, "filters": {string(filters)}}, nil, &out)
	ids := make([]string, len(out))
	for i, c := range out {
		ids[i] = c.ID
	}
	return ids, err
}

// stream is the attached stdin, stdout and stderr of a container.
type stream struct {
	conn   net.Conn
	reader *bufio.Reader
	left   int
	// stderr receives the runner's own diagnostics, up to a limit.
	stderr bytes.Buffer
}

// attach connects to a container before it starts, so that no output is lost.
func (d *docker) attach(ctx context.Context, id string) (*stream, error) {
	conn, err := d.dial(ctx)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://docker"+apiVersion+"/containers/"+id+"/attach?stream=1&stdin=1&stdout=1&stderr=1", nil)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "tcp")
	if err := req.Write(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	reader := bufio.NewReaderSize(conn, 64<<10)
	res, err := http.ReadResponse(reader, req) //nolint:bodyclose // The body is the hijacked connection.
	if err == nil {
		err = checkStatus(res)
	}
	if err == nil && res.StatusCode != http.StatusSwitchingProtocols && res.StatusCode != http.StatusOK {
		err = fmt.Errorf("docker: attach returned status %d", res.StatusCode)
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &stream{conn: conn, reader: reader}, nil
}

func (s *stream) Write(p []byte) (int, error) { return s.conn.Write(p) }

func (s *stream) Close() error { return s.conn.Close() }

// Read returns the container's stdout. Docker sends each chunk as a stream type, three zero bytes and a length.
func (s *stream) Read(p []byte) (int, error) {
	for s.left == 0 {
		var head [8]byte
		if _, err := io.ReadFull(s.reader, head[:]); err != nil {
			return 0, err
		}
		size := int(binary.BigEndian.Uint32(head[4:]))
		switch head[0] {
		case 1:
			s.left = size
		case 2:
			keep := min(size, max(0, 4096-s.stderr.Len()))
			if _, err := io.CopyN(&s.stderr, s.reader, int64(keep)); err != nil {
				return 0, err
			}
			if _, err := io.CopyN(io.Discard, s.reader, int64(size-keep)); err != nil {
				return 0, err
			}
		default:
			return 0, errors.New("docker: unknown stream type")
		}
	}
	n, err := s.reader.Read(p[:min(len(p), s.left)])
	s.left -= n
	return n, err
}
