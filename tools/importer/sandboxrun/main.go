// Command sandboxrun runs programs of the KodCode importer in the sandbox.
//
// It reads one JSON object per line from stdin and writes one per line to stdout, in any order. With "starter" set, it
// runs the starter code of the language with a body that fails, which proves that the signature compiles.
//
// SANDBOX_URL and SANDBOX_TOKEN say how to reach the manager, which sandbox/dev.sh starts.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

type job struct {
	Key       string            `json:"key"`
	Language  string            `json:"language"`
	Source    string            `json:"source"`
	Starter   bool              `json:"starter"`
	Signature problem.Signature `json:"signature"`
	Tests     []problem.Test    `json:"tests"`
	TimeMS    int               `json:"time_ms"`
	MemoryMB  int               `json:"memory_mb"`
}

// result has one output per test, in the JSON encoding of problem files. The importer compares them with the expected
// values, which never enter the sandbox.
type result struct {
	Key     string            `json:"key"`
	Status  string            `json:"status"`
	Detail  string            `json:"detail,omitempty"`
	Outputs []json.RawMessage `json:"outputs,omitempty"`
	MaxMS   float64           `json:"max_ms"`
}

func main() {
	parallel := flag.Int("j", 4, "how many programs to run at once")
	flag.Parse()
	if err := run(context.Background(), os.Stdin, os.Stdout, *parallel); err != nil {
		fmt.Fprintln(os.Stderr, "sandboxrun:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, in io.Reader, out io.Writer, parallel int) error {
	jobs := make(chan job)
	var wait sync.WaitGroup
	var mu sync.Mutex
	var failure error
	encoder := json.NewEncoder(out)
	for range max(parallel, 1) {
		wait.Go(func() {
			for j := range jobs {
				r, err := execute(ctx, j)
				mu.Lock()
				if err == nil {
					err = encoder.Encode(r)
				}
				if err != nil && failure == nil {
					failure = fmt.Errorf("%s: %w", j.Key, err)
				}
				mu.Unlock()
			}
		})
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(nil, 4<<20)
	for scanner.Scan() {
		var j job
		if err := json.Unmarshal(scanner.Bytes(), &j); err != nil {
			close(jobs)
			wait.Wait()
			return err
		}
		jobs <- j
	}
	close(jobs)
	wait.Wait()
	return errors.Join(failure, scanner.Err())
}

// emptyBody finds the lines of starter code where the user writes the solution. They only have an indentation.
var emptyBody = regexp.MustCompile(`(?m)^ +$`)

// failing has one statement per language that fits a function of any type, since an empty body doesn't compile.
var failing = map[string]string{
	"python": "raise NotImplementedError", "java": "throw new RuntimeException();", "cpp": "throw 1;",
	"javascript": "throw new Error();", "typescript": "throw new Error();",
}

func execute(ctx context.Context, j job) (result, error) {
	r := result{Key: j.Key}
	source := j.Source
	if j.Starter {
		var err error
		if source, err = problem.StarterCode(j.Signature, j.Language); err != nil {
			return r, err
		}
		source = emptyBody.ReplaceAllString(source, "${0}"+failing[j.Language])
	}
	driver, err := problem.Driver(j.Signature, j.Language)
	if err != nil {
		return r, err
	}
	request := protocol.Request{
		Language: j.Language, Source: source, Driver: driver,
		Limits: protocol.Limits{TimeMS: j.TimeMS, MemoryMB: j.MemoryMB},
	}
	for _, t := range j.Tests {
		input, err := problem.EncodeInput(j.Signature, t)
		if err != nil {
			return r, fmt.Errorf("test %s: %w", t.ID, err)
		}
		request.Inputs = append(request.Inputs, input)
	}
	response, err := post(ctx, request)
	if err != nil {
		return r, err
	}
	r.Status, r.Detail = response.Status, response.CompileOutput
	for _, t := range response.Tests {
		r.MaxMS = max(r.MaxMS, t.TimeMS)
		if t.Status != protocol.StatusOK {
			r.Status, r.Detail = t.Status, t.Stderr
			return r, nil
		}
		value, err := problem.Decode(j.Signature.Returns, t.Output)
		if err != nil {
			r.Status, r.Detail = "invalid_output", err.Error()
			return r, nil
		}
		text := problem.Format(value, 1<<20)
		if !json.Valid([]byte(text)) {
			r.Status, r.Detail = "invalid_output", "nan or inf"
			return r, nil
		}
		r.Outputs = append(r.Outputs, json.RawMessage(text))
	}
	return r, nil
}

func post(ctx context.Context, request protocol.Request) (protocol.Response, error) {
	var out protocol.Response
	body, err := json.Marshal(request)
	if err != nil {
		return out, err
	}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, os.Getenv("SANDBOX_URL")+"/v1/execute", bytes.NewReader(body)) //nolint:gosec // The developer sets the URL.
		if err != nil {
			return out, err
		}
		req.Header.Set("Authorization", "Bearer "+os.Getenv("SANDBOX_TOKEN"))
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req) //nolint:gosec // The developer sets the URL.
		if err != nil {
			return out, err
		}
		data, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
		_ = res.Body.Close()
		if err != nil {
			return out, err
		}
		if res.StatusCode == http.StatusTooManyRequests {
			time.Sleep(time.Second)
			continue
		}
		if res.StatusCode != http.StatusOK {
			return out, fmt.Errorf("the sandbox returned status %d: %.300s", res.StatusCode, data)
		}
		return out, json.Unmarshal(data, &out)
	}
}
