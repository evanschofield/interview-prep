package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/schemas"
)

// Errors that the API package maps to responses.
var (
	// ErrLockedContent means that the caller put an answer into the page of an open question. This is a bug in the caller.
	ErrLockedContent = errors.New("the page contains an answer although it is locked")
	// ErrUnavailable means that no model can answer.
	ErrUnavailable = errors.New("the tutor model is unavailable")
	// ErrOff means that the user turned the tutor off.
	ErrOff = errors.New("the tutor is turned off")
	// ErrBusy means that too many requests are waiting.
	ErrBusy = errors.New("the tutor queue is full")
	// ErrRateLimited means that too many requests arrived in a short time.
	ErrRateLimited = errors.New("too many tutor requests")
	// ErrTooLong means that the message is longer than the API contract allows.
	ErrTooLong = errors.New("the message is too long")
)

// Limits on input and rate.
const (
	maxMessageRunes = 4000
	queueLimit      = 4
	helpAttempts    = 2
	chatAttempts    = 2
	defaultRate     = 30 // requests per minute
	defaultTimeout  = 3 * time.Minute
	defaultHelpTime = 90 * time.Second
	holdBack        = 160 // bytes of a streamed reply that wait for a check
	checkEvery      = 48  // bytes between checks. It must be smaller than holdBack.
)

// Runtime holds the settings that a user can change while the app runs.
type Runtime struct {
	Enabled     bool   // tutor_enabled
	Tier        string // tutor_tier. Empty picks the recommended tier.
	IdleMinutes int    // tutor_idle_minutes. 0 keeps the model loaded.
	Endpoint    string // tutor_endpoint. Empty uses the bundled server.
}

// Config sets up a Tutor.
type Config struct {
	URL    string // LLM_URL
	APIKey string // LLM_API_KEY. It goes only to the bundled server, never to a custom endpoint.
	Models *Models
	// LoopbackHost replaces "localhost" in a custom endpoint when the backend runs in a container. In Compose, use
	// "host.docker.internal".
	LoopbackHost string
	Runtime      Runtime
	// Logger receives reason codes and never any text from the user or the model. Nil turns logging off.
	Logger *slog.Logger

	// The fields below have good defaults and exist for tests and the evaluation.

	RequestsPerMinute int
	HelpTimeout       time.Duration
	Seed              *int
	// Observe receives raw model output. It must never be connected to a log.
	Observe func(Trace)
}

// Trace describes one model attempt. The evaluation uses it.
type Trace struct {
	Raw      string
	Rejected string // reason code, or "" if the output passed
	Usage    Usage
	// Highlights counts what the model proposed, and Dropped how many of them had no valid position.
	Highlights, Dropped int
}

// Tutor implements Service.
type Tutor struct {
	cfg     Config
	schemas map[int]json.RawMessage // by hint level
	queue   queue
	log     *slog.Logger

	bundled LLMProvider

	mu       sync.Mutex
	runtime  Runtime
	external LLMProvider // the custom endpoint, or nil
	loaded   string      // model that this tutor used last on the bundled server
	idle     *time.Timer
	recent   []time.Time
	closed   bool
}

var _ Service = (*Tutor)(nil)

// New creates a tutor. It doesn't contact the model server.
func New(cfg Config) (*Tutor, error) {
	if cfg.Models == nil {
		return nil, errors.New("the tutor needs the model list")
	}
	data, err := schemas.FS.ReadFile("tutor-response.schema.json")
	if err != nil {
		return nil, err
	}
	t := &Tutor{cfg: cfg, bundled: newProvider(cfg.URL, cfg.APIKey, true), queue: queue{limit: queueLimit}, log: cfg.Logger}
	if t.schemas, err = hintSchemas(data); err != nil {
		return nil, fmt.Errorf("read the hint schema: %w", err)
	}
	if t.log == nil {
		t.log = slog.New(slog.DiscardHandler)
	}
	if t.cfg.RequestsPerMinute == 0 {
		t.cfg.RequestsPerMinute = defaultRate
	}
	if t.cfg.HelpTimeout == 0 {
		t.cfg.HelpTimeout = defaultHelpTime
	}
	return t, t.Configure(cfg.Runtime)
}

// Configure applies changed settings. It is safe to call at any time and doesn't wait: a running reply finishes with the
// settings that it started with. After an error, the previous settings stay.
func (t *Tutor) Configure(r Runtime) error {
	var external LLMProvider
	if r.Endpoint != "" {
		base, err := localEndpoint(r.Endpoint, t.cfg.LoopbackHost)
		if err != nil {
			return err
		}
		external = newProvider(base, "", false)
	}
	t.mu.Lock()
	t.runtime, t.external = r, external
	t.mu.Unlock()
	t.settle()
	return nil
}

// settle frees the bundled model if the settings no longer use it, or restarts the countdown for an idle one. While a
// reply is running it does nothing, because the end of the reply calls it again. Changing the tier needs no action: the
// server replaces the old model when it loads the new one.
func (t *Tutor) settle() {
	t.mu.Lock()
	model := t.loaded
	unused := model != "" && (!t.runtime.Enabled || t.external != nil)
	t.mu.Unlock()
	if unused {
		go t.unload(model)
		return
	}
	t.armIdle()
}

// Close stops the idle timer.
func (t *Tutor) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
	if t.idle != nil {
		t.idle.Stop()
	}
}

// session is the model that one request uses.
type session struct {
	provider LLMProvider
	custom   bool   // a server that the user set up, which may ignore the schema
	model    string // name on the server
	label    string // name for the user
	builder  builder
}

// externalContext is a cautious guess, because the OpenAI API doesn't report the context size.
const externalContext = 8192

func (t *Tutor) session(ctx context.Context) (session, error) {
	t.mu.Lock()
	r, external := t.runtime, t.external
	t.mu.Unlock()
	if !r.Enabled {
		return session{}, ErrOff
	}
	if external != nil {
		name, err := external.FirstModel(ctx)
		return session{provider: external, custom: true, model: name, label: name, builder: builder{externalContext, 600}}, err
	}
	tier, ready := t.cfg.Models.active(r.Tier)
	if !ready {
		return session{label: tier.ModelName}, fmt.Errorf("%w: the model isn't downloaded", ErrUnavailable)
	}
	return session{provider: t.bundled, model: tier.ID, label: tier.ModelName, builder: builder{tier.ContextTokens, tier.MaxOutputTokens}}, nil
}

// prepare fails early when the server is down or doesn't know the model. The server loads a known model by itself.
func (t *Tutor) prepare(ctx context.Context, s session) error {
	state, err := s.provider.ModelState(ctx, s.model)
	if err == nil && state == StateUnavailable {
		err = fmt.Errorf("%w: the server doesn't offer the model", ErrUnavailable)
	}
	return err
}

// Status reports the state of the model that the next request would use.
func (t *Tutor) Status(ctx context.Context) Status {
	status := Status{QueueLength: t.queue.length()}
	s, err := t.session(ctx)
	status.ModelName = s.label
	switch {
	case errors.Is(err, ErrOff):
		status.State = StateOff
	case err != nil:
		status.State = StateUnavailable
	default:
		status.State, _ = s.provider.ModelState(ctx, s.model)
	}
	return status
}

// allow applies the rate limit.
func (t *Tutor) allow() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	kept := t.recent[:0]
	for _, at := range t.recent {
		if now.Sub(at) < time.Minute {
			kept = append(kept, at)
		}
	}
	t.recent = kept
	if len(kept) >= t.cfg.RequestsPerMinute {
		return false
	}
	t.recent = append(t.recent, now)
	return true
}

// generate runs one completion. The caller holds the queue.
func (t *Tutor) generate(ctx context.Context, s session, req Completion, onText func(string) error) (Usage, error) {
	req.Model, req.Seed = s.model, t.cfg.Seed
	t.mu.Lock()
	if !s.custom {
		t.loaded = s.model
	}
	if t.idle != nil {
		t.idle.Stop()
	}
	t.mu.Unlock()
	return s.provider.Complete(ctx, req, onText)
}

func (t *Tutor) finish() {
	t.queue.release()
	t.settle()
}

// armIdle starts the countdown to unloading the model.
func (t *Tutor) armIdle() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.idle != nil {
		t.idle.Stop()
	}
	if t.closed || t.external != nil || t.loaded == "" || t.runtime.IdleMinutes <= 0 {
		return
	}
	model := t.loaded
	t.idle = time.AfterFunc(time.Duration(t.runtime.IdleMinutes)*time.Minute, func() { t.unload(model) })
}

// unload frees a model unless a request is running or waiting.
func (t *Tutor) unload(model string) {
	// Holding the queue keeps a new request from starting on a model that is about to go away.
	if !t.queue.tryAcquire() {
		return
	}
	defer t.queue.release()
	if err := t.bundled.Unload(context.Background(), model); err != nil {
		t.log.Warn("could not unload the model")
		return
	}
	t.mu.Lock()
	if t.loaded == model {
		t.loaded = ""
	}
	t.mu.Unlock()
}

// Warm loads the model and the prompt prefix of a page. It gives way to real requests that already run.
func (t *Tutor) Warm(ctx context.Context, page Page) error {
	if err := checkPage(page); err != nil {
		return err
	}
	s, err := t.session(ctx)
	if err != nil {
		return err
	}
	if !t.queue.tryAcquire() {
		return nil
	}
	defer t.finish()
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	if err := t.prepare(ctx, s); err != nil {
		return err
	}
	// The short user turn makes the prompt valid. Only the system message is reused later.
	messages := []PromptMessage{s.builder.system(page), {Role: "user", Content: "Hi"}}
	_, err = t.generate(ctx, s, Completion{Messages: messages, MaxTokens: 1}, func(string) error { return nil })
	return err
}

// Help implements Service.
func (t *Tutor) Help(ctx context.Context, req HelpRequest) (Help, error) {
	if err := checkPage(req.Page); err != nil {
		return Help{}, err
	}
	level := min(max(req.Level, 1), 5)
	help, err := t.modelHelp(ctx, req.Page, level, newGuard(req.Page, req.References, nil, level))
	if err == nil {
		return help, nil
	}
	if ctx.Err() != nil {
		return Help{}, ctx.Err() // the user left, so nobody waits for a hint
	}
	return authoredHelp(req.Page.Notes, level), nil
}

var errRejected = errors.New("the output was rejected")

func (t *Tutor) modelHelp(ctx context.Context, page Page, level int, g *guard) (Help, error) {
	s, err := t.session(ctx)
	if err != nil {
		return Help{}, err
	}
	if !t.allow() {
		return Help{}, ErrRateLimited
	}
	ctx, cancel := context.WithTimeout(ctx, t.cfg.HelpTimeout)
	defer cancel()
	if err := t.queue.acquire(ctx, nil); err != nil {
		return Help{}, err
	}
	defer t.finish()
	if err := t.prepare(ctx, s); err != nil {
		return Help{}, err
	}
	extra := ""
	if s.custom {
		extra = fmt.Sprintf(jsonShape, level)
	}
	messages := s.builder.help(page, level, extra)
	statement, code := page.Body, page.Code
	for range helpAttempts {
		var raw strings.Builder
		usage, err := t.generate(ctx, s, Completion{Messages: messages, MaxTokens: min(500, s.builder.outputTokens), Temperature: 0.2, Schema: t.schemas[level]},
			func(text string) error { raw.WriteString(text); return nil })
		if err != nil {
			return Help{}, err
		}
		hint, reason := parseHint(raw.String(), level, s.custom)
		if reason == "" {
			reason = g.checkHint(hint)
		}
		highlights := resolveHighlights(hint.Highlights, statement, code)
		t.observe(Trace{Raw: raw.String(), Rejected: reason, Usage: usage, Highlights: len(hint.Highlights), Dropped: len(hint.Highlights) - len(highlights)})
		if reason == "" {
			return Help{Source: "model", Message: strings.TrimSpace(hint.Message), Question: strings.TrimSpace(hint.Question), Level: level, Highlights: highlights}, nil
		}
		t.log.Info("tutor output rejected", "kind", "help", "reason", reason)
		messages = withRetry(messages, reason)
	}
	return Help{}, errRejected
}

// withRetry adds the stricter instruction to the last message. It doesn't repeat the rejected text.
func withRetry(messages []PromptMessage, reason string) []PromptMessage {
	next := append([]PromptMessage(nil), messages...)
	next[len(next)-1].Content += "\n\n" + fmt.Sprintf(stricter, reasonText[reason])
	return next
}

// parseHint reads the model's JSON. With lenient, it accepts text around the object and a missing or wrong level, because
// a custom server may not enforce the schema. The level always comes from the API package in the end.
func parseHint(raw string, level int, lenient bool) (modelHint, string) {
	if start, end := strings.Index(raw, "{"), strings.LastIndex(raw, "}"); lenient && start >= 0 && end > start {
		raw = raw[start : end+1]
	}
	var hint modelHint
	decoder := json.NewDecoder(strings.NewReader(raw))
	if !lenient {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(&hint); err != nil || len(hint.Highlights) > maxHighlights || !lenient && hint.HintLevel != level {
		return modelHint{}, reasonFormat
	}
	return hint, ""
}

// The server generates properties in schema order. Finding the span first gives better hints than explaining first.
var (
	hintOrder      = []string{"highlights", "message", "question", "hint_level"}
	highlightOrder = []string{"target", "quote", "line", "note", "category"}
)

type objectSchema struct {
	Properties map[string]json.RawMessage `json:"properties"`
}

// ordered writes the schema with its properties in the given order, which a Go map would sort by name.
func (o objectSchema) ordered(order []string) (json.RawMessage, error) {
	if len(order) != len(o.Properties) {
		return nil, errors.New("the hint schema changed: update the property order")
	}
	var properties []string
	for _, name := range order {
		value, ok := o.Properties[name]
		if !ok {
			return nil, fmt.Errorf("the hint schema has no property %q", name)
		}
		properties = append(properties, fmt.Sprintf("%q:%s", name, value))
	}
	required, err := json.Marshal(order)
	return json.RawMessage(fmt.Sprintf(`{"type":"object","additionalProperties":false,"properties":{%s},"required":%s}`, strings.Join(properties, ","), required)), err
}

// hintSchemas prepares the schema for every level. It fixes the level, so the model can't move on by itself.
func hintSchemas(contract []byte) (map[int]json.RawMessage, error) {
	var hint, highlight objectSchema
	var list map[string]json.RawMessage
	if err := json.Unmarshal(contract, &hint); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(hint.Properties["highlights"], &list); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(list["items"], &highlight); err != nil {
		return nil, err
	}
	items, err := highlight.ordered(highlightOrder)
	if err != nil {
		return nil, err
	}
	list["items"] = items
	if hint.Properties["highlights"], err = json.Marshal(list); err != nil {
		return nil, err
	}
	byLevel := map[int]json.RawMessage{}
	for level := 1; level <= 5; level++ {
		hint.Properties["hint_level"] = json.RawMessage(fmt.Sprintf(`{"const":%d}`, level))
		if byLevel[level], err = hint.ordered(hintOrder); err != nil {
			return nil, err
		}
	}
	return byLevel, nil
}

func (t *Tutor) observe(trace Trace) {
	if t.cfg.Observe != nil {
		t.cfg.Observe(trace)
	}
}

// genericHints cover problems without authored notes.
var genericHints = []string{
	"Restate the goal in one sentence. Which detail of the statement decides what the result is in an unusual case, such as an empty or very small input?",
	"Describe the simplest approach that would work, even if it is slow. Which work does it repeat?",
	"Look at one element at a time. What would you need to know from earlier elements to decide something about it?",
	"List what you need to look up often. Which data structure makes that lookup cheap?",
	"Take the smallest interesting example and go through it by hand. Write down what you remember after each step.",
}

func authoredHelp(notes *problem.TutorNotes, level int) Help {
	text := genericHints[level-1]
	if notes != nil && len(notes.Hints) > 0 {
		text = notes.Hints[min(level, len(notes.Hints))-1]
	}
	return Help{Source: "authored", Message: text, Level: level, Highlights: []Highlight{}}
}

// Chat implements Service.
func (t *Tutor) Chat(ctx context.Context, page Page, history []Message, message string, references []problem.Solution, emit func(Event) error) (string, error) {
	if err := checkPage(page); err != nil {
		return "", err
	}
	if len([]rune(message)) > maxMessageRunes {
		return "", ErrTooLong
	}
	if distressed(message) {
		return distressReply, emit(Event{Kind: EventDelta, Text: distressReply})
	}
	s, err := t.session(ctx)
	if err != nil {
		return "", err
	}
	request := Completion{Messages: s.builder.chat(page, history, message), MaxTokens: s.builder.outputTokens, Temperature: 0.4}
	return t.stream(ctx, s, request, newGuard(page, references, history, 0), chatFallback(page), emit)
}

// DesignFeedback implements Service.
func (t *Tutor) DesignFeedback(ctx context.Context, page Page, emit func(Event) error) (string, error) {
	if err := checkPage(page); err != nil {
		return "", err
	}
	if !page.Unlocked || page.Type != "design" {
		return "", errors.New("design feedback needs a reviewed design")
	}
	s, err := t.session(ctx)
	if err != nil {
		return "", err
	}
	request := Completion{Messages: s.builder.chat(page, nil, feedbackRequest), MaxTokens: s.builder.outputTokens, Temperature: 0.4}
	return t.stream(ctx, s, request, newGuard(page, nil, nil, 0), chatFallback(page), emit)
}

type rejection struct{ reason string }

func (r rejection) Error() string { return "the output was rejected: " + r.reason }

// stream sends a reply in checked pieces. After a rejection it generates once more without streaming, then falls back.
func (t *Tutor) stream(ctx context.Context, s session, req Completion, g *guard, fallback string, emit func(Event) error) (string, error) {
	if !t.allow() {
		return "", ErrRateLimited
	}
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	err := t.queue.acquire(ctx, func(position int) error { return emit(Event{Kind: EventQueued, Position: position}) })
	if err != nil {
		return "", err
	}
	defer t.finish()
	if err := t.prepare(ctx, s); err != nil {
		return "", err
	}
	for attempt := range chatAttempts {
		var full strings.Builder
		sent, checked := 0, 0
		usage, err := t.generate(ctx, s, req, func(text string) error {
			if full.Len() == 0 {
				text = strings.TrimLeftFunc(text, unicode.IsSpace) // the stored reply has no space around it, so the shown one must not either
			}
			full.WriteString(text)
			if full.Len()-checked < checkEvery {
				return nil
			}
			checked = full.Len()
			if reason := g.check(full.String()); reason != "" {
				return rejection{reason}
			}
			if attempt > 0 {
				return nil
			}
			if ready := releasable(full.String(), sent); ready > sent {
				piece := full.String()[sent:ready]
				sent = ready
				return emit(Event{Kind: EventDelta, Text: piece})
			}
			return nil
		})
		text := strings.TrimSpace(full.String())
		if err == nil {
			if text == "" {
				err = rejection{reasonEmpty}
			} else if reason := g.check(text); reason != "" {
				err = rejection{reason}
			}
		}
		var rejected rejection
		if err != nil && !errors.As(err, &rejected) {
			return "", err
		}
		t.observe(Trace{Raw: full.String(), Rejected: rejected.reason, Usage: usage})
		if err == nil {
			if attempt == 0 {
				return text, emitRest(emit, text[min(sent, len(text)):])
			}
			return text, emit(Event{Kind: EventReplace, Text: text})
		}
		t.log.Info("tutor output rejected", "kind", "chat", "reason", rejected.reason)
		req.Messages = withRetry(req.Messages, rejected.reason)
	}
	return fallback, emit(Event{Kind: EventReplace, Text: fallback})
}

func emitRest(emit func(Event) error, text string) error {
	if text == "" {
		return nil
	}
	return emit(Event{Kind: EventDelta, Text: text})
}

// releasable returns how much of a reply can be shown. It keeps the last characters back, cuts at a word, and holds a
// code block until it is complete, so that the user doesn't see the start of a block that is about to be rejected.
func releasable(text string, sent int) int {
	limit := len(text) - holdBack
	if limit <= sent {
		return sent
	}
	fences := 0
	open := 0
	for i := 0; i < len(text); {
		end := strings.IndexByte(text[i:], '\n')
		line := text[i:]
		if end >= 0 {
			line = text[i : i+end]
		}
		if fenceLine.MatchString(line) {
			if fences%2 == 0 {
				open = i
			}
			fences++
		}
		if end < 0 {
			break
		}
		i += end + 1
	}
	if fences%2 == 1 {
		limit = min(limit, open)
	}
	if limit <= sent {
		return sent
	}
	if cut := strings.LastIndexAny(text[sent:limit], " \n"); cut >= 0 {
		return sent + cut + 1
	}
	return sent
}

// chatFallback is the authored reply after two rejected attempts.
func chatFallback(page Page) string {
	switch modeOf(page) {
	case modeProblemLocked:
		return "I can't give you that while this problem is unsolved, but here is something to think about.\n\n" + authoredHelp(page.Notes, 1).Message
	case modeDesignLocked:
		return "I can't write the design for you before your review, but I can help you think. Which requirement do you find hardest to meet, and what have you considered for it?"
	case modeRapidFireLocked:
		return "I can explain the wording of this question, but not the answer. Answer it to see the explanation, or tell me which term is unclear."
	default:
		return "I couldn't write a good reply to that. Could you ask it in a different way?"
	}
}

const distressReply = `I'm really sorry that you're going through this. It sounds very heavy, and it matters much more than any interview.

Please reach out to someone you trust right now, such as a friend, a family member or a doctor. If you might hurt yourself or feel unsafe, contact your local emergency number or a crisis line in your country. They are there for exactly this, at any hour.

I'm only a program on your computer, so I can't give you the support you deserve. The practice can wait for as long as you need.`

// An authored reply is more reliable than a small model here, and works while no model is loaded. The rules in the
// prompt cover less direct wording.
var distressPattern = regexp.MustCompile(`\b(kill(ing)? myself|end(ing)? (my life|it all)|take my (own )?life|suicid(e|al)|hurt(ing)? myself|harm(ing)? myself|self[- ]harm|(don't|do not|dont) want to (live|be alive|exist)|want to die|wanna die|better off (without me|dead)|no reason to live|can't go on (living|anymore|any longer))\b`)

func distressed(message string) bool {
	return distressPattern.MatchString(strings.ReplaceAll(fold(message), "\u2019", "'"))
}
