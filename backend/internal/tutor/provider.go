package tutor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// Completion is one request to a model server.
type Completion struct {
	Model       string
	Messages    []PromptMessage
	MaxTokens   int
	Temperature float64
	// Schema constrains the reply to JSON that matches it. Nil means free text.
	Schema json.RawMessage
	// Seed makes evaluation runs repeatable. Nil leaves the choice to the server.
	Seed *int
}

// PromptMessage is one message as the model server receives it.
type PromptMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Usage describes the work that one completion took. Token counts and speeds are zero if the server doesn't report them.
type Usage struct {
	FirstToken      time.Duration
	Total           time.Duration
	PromptTokens    int
	CachedTokens    int
	OutputTokens    int
	TokensPerSecond float64
}

// LLMProvider streams completions from an OpenAI-compatible server.
type LLMProvider interface {
	// Complete calls onText for every piece of text. An error from onText stops generation and is returned.
	Complete(ctx context.Context, req Completion, onText func(string) error) (Usage, error)
	// ModelState reports the state of a model by its name on the server.
	ModelState(ctx context.Context, model string) (string, error)
	// Unload frees the memory of a model.
	Unload(ctx context.Context, model string) error
	// FirstModel returns the name of the first model that the server offers. Custom servers don't know our tier names.
	FirstModel(ctx context.Context) (string, error)
}

// Model states from Status.
const (
	StateReady       = "ready"
	StateLoading     = "loading"
	StateUnloaded    = "unloaded"
	StateUnavailable = "unavailable"
	StateOff         = "off"
)

const (
	controlTimeout   = 5 * time.Second
	maxStreamLine    = 1 << 20
	maxErrorBodySize = 4 << 10
)

type openAIProvider struct {
	base   string
	key    string
	router bool // the bundled llama-server in router mode, which can load and unload models
	client *http.Client
	// noSchema is set after a custom server refused a request with a schema.
	noSchema atomic.Bool
}

// statusError is a reply other than 200. It counts as ErrUnavailable.
type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("the model server returned status %d", int(e))
}

func (e statusError) Unwrap() error { return ErrUnavailable }

func newProvider(base, key string, router bool) *openAIProvider {
	return &openAIProvider{
		base: strings.TrimRight(base, "/"), key: key, router: router,
		client: &http.Client{
			// A proxy from the environment would send prompts to another machine, and so could a redirect.
			Transport: &http.Transport{
				Proxy:           nil,
				DialContext:     (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
				IdleConnTimeout: time.Minute,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (p *openAIProvider) request(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, p.base+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.key != "" {
		req.Header.Set("Authorization", "Bearer "+p.key)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()
		// The body can echo the prompt, so only the status goes into the error.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBodySize))
		return nil, statusError(resp.StatusCode)
	}
	return resp, nil
}

type streamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		Details          struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	Timings *struct {
		PredictedPerSecond float64 `json:"predicted_per_second"`
	} `json:"timings"`
	Error json.RawMessage `json:"error"`
}

func (p *openAIProvider) Complete(ctx context.Context, req Completion, onText func(string) error) (Usage, error) {
	body := map[string]any{
		"model": req.Model, "messages": req.Messages, "max_tokens": req.MaxTokens, "temperature": req.Temperature,
		"stream": true, "stream_options": map[string]any{"include_usage": true},
	}
	if p.router {
		body["cache_prompt"] = true
	}
	if req.Seed != nil {
		body["seed"] = *req.Seed
	}
	if req.Schema != nil && !p.noSchema.Load() {
		body["response_format"] = map[string]any{
			"type": "json_schema", "json_schema": map[string]any{"name": "hint", "strict": true, "schema": req.Schema},
		}
	}
	// Canceling closes the connection, which is how the server learns to stop generating.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	start := time.Now()
	resp, err := p.request(ctx, http.MethodPost, "/v1/chat/completions", body)
	var status statusError
	if _, sent := body["response_format"]; sent && !p.router && errors.As(err, &status) && status >= 400 && status < 500 {
		// Some servers refuse schemas. The prompt describes the format as well, and the reply is validated in any case.
		p.noSchema.Store(true)
		delete(body, "response_format")
		resp, err = p.request(ctx, http.MethodPost, "/v1/chat/completions", body)
	}
	if err != nil {
		return Usage{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	var usage Usage
	finished := false
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64<<10), maxStreamLine)
	for scanner.Scan() {
		data, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			finished = true
			break
		}
		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return usage, fmt.Errorf("%w: unreadable stream", ErrUnavailable)
		}
		if chunk.Error != nil {
			return usage, fmt.Errorf("%w: the model server stopped with an error", ErrUnavailable)
		}
		if chunk.Usage != nil {
			usage.PromptTokens = chunk.Usage.PromptTokens
			usage.CachedTokens = chunk.Usage.Details.CachedTokens
			usage.OutputTokens = chunk.Usage.CompletionTokens
		}
		if chunk.Timings != nil {
			usage.TokensPerSecond = chunk.Timings.PredictedPerSecond
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content == "" {
				continue
			}
			if usage.FirstToken == 0 {
				usage.FirstToken = time.Since(start)
			}
			if err := onText(choice.Delta.Content); err != nil {
				return usage, err
			}
		}
	}
	usage.Total = time.Since(start)
	if ctx.Err() != nil {
		return usage, ctx.Err()
	}
	if err := scanner.Err(); err != nil {
		return usage, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if !finished {
		return usage, fmt.Errorf("%w: the reply ended early", ErrUnavailable)
	}
	return usage, nil
}

type modelList struct {
	Data []struct {
		ID     string `json:"id"`
		Status struct {
			Value string `json:"value"`
		} `json:"status"`
	} `json:"data"`
}

func (p *openAIProvider) list(ctx context.Context, path string) (modelList, error) {
	ctx, cancel := context.WithTimeout(ctx, controlTimeout)
	defer cancel()
	var models modelList
	resp, err := p.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return models, err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxStreamLine)).Decode(&models); err != nil {
		return models, fmt.Errorf("%w: unreadable model list", ErrUnavailable)
	}
	return models, nil
}

func (p *openAIProvider) ModelState(ctx context.Context, model string) (string, error) {
	models, err := p.list(ctx, "/v1/models")
	if err != nil {
		return StateUnavailable, err
	}
	for _, m := range models.Data {
		if m.ID != model {
			continue
		}
		switch m.Status.Value {
		case "loading", "downloading":
			return StateLoading, nil
		case "unloaded", "sleeping":
			return StateUnloaded, nil
		default: // "loaded", or a server without states
			return StateReady, nil
		}
	}
	return StateUnavailable, nil
}

func (p *openAIProvider) FirstModel(ctx context.Context) (string, error) {
	models, err := p.list(ctx, "/v1/models")
	if err != nil {
		return "", err
	}
	for _, m := range models.Data {
		if !strings.Contains(strings.ToLower(m.ID), "embed") { // embedding models can't chat
			return m.ID, nil
		}
	}
	return "", fmt.Errorf("%w: the server offers no model", ErrUnavailable)
}

func (p *openAIProvider) Unload(ctx context.Context, model string) error {
	if !p.router {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, controlTimeout)
	defer cancel()
	resp, err := p.request(ctx, http.MethodPost, "/models/unload", map[string]string{"model": model})
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// localEndpoint checks that a custom endpoint is on this machine, because prompts contain the user's code.
// loopbackHost replaces a loopback name when the backend runs in a container.
func localEndpoint(raw, loopbackHost string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" {
		return "", errors.New("the tutor endpoint must be an http address without credentials or a query")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if !strings.EqualFold(host, "localhost") && host != "host.docker.internal" && (ip == nil || !ip.IsLoopback()) {
		return "", errors.New("the tutor endpoint must be on this computer")
	}
	if loopbackHost != "" {
		if port := u.Port(); port != "" {
			u.Host = net.JoinHostPort(loopbackHost, port)
		} else {
			u.Host = loopbackHost
		}
	}
	return strings.TrimSuffix(strings.TrimRight(u.String(), "/"), "/v1"), nil
}
