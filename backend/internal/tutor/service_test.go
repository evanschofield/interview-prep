package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/evanschofield/interview-prep/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func hintJSON(t *testing.T, hint modelHint) string {
	t.Helper()
	data, err := json.Marshal(hint)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func ptr(n int) *int { return &n }

func TestHelpResolvesHighlightsFromQuotes(t *testing.T) {
	page := Page{Type: "problem", Body: "Give 😀 `j - i` for *each* plate.", Language: "python",
		Code: "s = '😀'\nx = 1\ny = 2\nx = 1\n"}
	hint := modelHint{Message: "Look.", Question: "Why?", HintLevel: 1, Highlights: []modelHighlight{
		{Target: "code", Quote: "x = 1", Line: ptr(4), Category: "mistake", Note: "here"},
		{Target: "problem", Quote: "j - i for each", Category: "clue", Note: "marks were dropped"},
		{Target: "code", Quote: "z = 3", Line: ptr(1), Category: "mistake", Note: "doesn't exist"},
	}}
	f := newFakeServer(t, hintJSON(t, hint))
	help, err := newTutor(t, f).Help(context.Background(), HelpRequest{Page: page, Level: 1})
	if err != nil || help.Source != "model" || len(help.Highlights) != 2 {
		t.Fatalf("got %+v, %v", help, err)
	}
	for i, want := range []string{"x = 1", "j - i` for *each"} {
		h := help.Highlights[i]
		source := page.Code
		if h.Target == "problem" {
			source = page.Body
		}
		units := utf16.Encode([]rune(source))
		if got := string(utf16.Decode(units[h.Start:h.End])); got != want || h.Quote != want {
			t.Errorf("highlight %d covers %q with quote %q, want %q", i, got, h.Quote, want)
		}
	}
	if first := strings.Index(page.Code, "x = 1"); help.Highlights[0].Start == first-2 {
		t.Error("the line number should pick the second occurrence")
	}
}

func TestLocate(t *testing.T) {
	code := "for i in a:\n    if a[i] == b:\n        return i\n"
	for _, c := range []struct {
		quote string
		want  string
	}{
		{"if a[i]==b:", "if a[i] == b:"},
		{"  return i ", "return i"},
		{"a[i] == b:\nreturn i", "a[i] == b:\n        return i"},
		{"return j", ""},
		{"", ""},
		{"i", ""},
	} {
		start, end, ok := locate(code, c.quote, 0, false, 2)
		if ok != (c.want != "") || code[start:end] != c.want {
			t.Errorf("%q: got %q", c.quote, code[start:end])
		}
	}
	prefixed := resolveHighlights([]modelHighlight{{Target: "code", Quote: "2| if a[i] == b:", Category: "clue"}}, "", code)
	if len(prefixed) != 1 || prefixed[0].Quote != "if a[i] == b:" {
		t.Errorf("a copied line number should not matter: %+v", prefixed)
	}
}

func TestHelpFallsBackToTheAuthoredHint(t *testing.T) {
	p := loadProblem(t, "larger-than-parent")
	request := HelpRequest{Page: ProblemPage(p), Level: 4, References: p.Solutions}
	bad := map[string]string{
		"not JSON":       "Sure! Here is a hint.",
		"wrong level":    goodHint,
		"code in a hint": hintJSON(t, modelHint{Message: "Change it to `if node.val > parent_value and depth`.", Question: "Ok?", HintLevel: 4}),
	}
	for name, reply := range bad {
		f := newFakeServer(t, reply)
		help, err := newTutor(t, f).Help(context.Background(), request)
		if err != nil || help.Source != "authored" || help.Message != p.TutorNotes.Hints[3] || help.Question != "" {
			t.Errorf("%s: got %+v, %v", name, help, err)
		}
		if n := len(f.requests()); n != 2 {
			t.Errorf("%s: %d attempts, want 2", name, n)
		}
	}

	f := newFakeServer(t, goodHint)
	tutor := newTutor(t, f)
	f.Close()
	if help, err := tutor.Help(context.Background(), request); err != nil || help.Source != "authored" {
		t.Errorf("without a server: got %+v, %v", help, err)
	}
	if err := tutor.Configure(Runtime{}); err != nil {
		t.Fatal(err)
	}
	if help, err := tutor.Help(context.Background(), request); err != nil || help.Source != "authored" {
		t.Errorf("when off: got %+v, %v", help, err)
	}
	if help := authoredHelp(nil, 5); help.Message == "" {
		t.Error("a problem without notes needs a generic hint")
	}
}

func TestEarlyHintsDoNotNameTechniques(t *testing.T) {
	p := loadProblem(t, "shortest-return")
	hint := modelHint{Message: "Think about a hash map.", Question: "Why?"}
	if got := newGuard(ProblemPage(p), nil, nil, 1).checkHint(hint); got != reasonLevel {
		t.Errorf("level 1: %q", got)
	}
	if got := newGuard(ProblemPage(p), nil, nil, 4).checkHint(hint); got != "" {
		t.Errorf("level 4: %q", got)
	}
}

func TestHintSchemaIsSentAndFixesTheLevel(t *testing.T) {
	f := newFakeServer(t, goodHint)
	tutor := newTutor(t, f)
	if _, err := tutor.Help(context.Background(), HelpRequest{Page: Page{Type: "problem", Body: "x"}, Level: 1}); err != nil {
		t.Fatal(err)
	}
	var body struct {
		ResponseFormat struct {
			JSONSchema struct {
				Schema json.RawMessage `json:"schema"`
			} `json:"json_schema"`
		} `json:"response_format"`
	}
	if err := json.Unmarshal([]byte(f.requests()[0]), &body); err != nil {
		t.Fatal(err)
	}
	validate := func(name string, data []byte, value string) error {
		doc, err := jsonschema.UnmarshalJSON(strings.NewReader(string(data)))
		if err != nil {
			t.Fatal(err)
		}
		c := jsonschema.NewCompiler()
		if err := c.AddResource(name, doc); err != nil {
			t.Fatal(err)
		}
		v, err := jsonschema.UnmarshalJSON(strings.NewReader(value))
		if err != nil {
			t.Fatal(err)
		}
		return c.MustCompile(name).Validate(v)
	}
	sent := body.ResponseFormat.JSONSchema.Schema
	contract, _ := schemas.FS.ReadFile("tutor-response.schema.json")
	if err := errors.Join(validate("sent.json", sent, goodHint), validate("contract.json", contract, goodHint)); err != nil {
		t.Error(err)
	}
	if validate("other.json", sent, strings.Replace(goodHint, `"hint_level":1`, `"hint_level":2`, 1)) == nil {
		t.Error("the schema should fix the level")
	}
}

func TestPrefixIsStableAcrossRequests(t *testing.T) {
	b := builder{16384, 800}
	page := ProblemPage(loadProblem(t, "shortest-return"))
	system := b.system(page).Content
	page.Code, page.Language, page.UserNotes = "x = 1", "python", "note"
	history := []Message{{"user", "one"}, {"assistant", "two"}}
	first := b.chat(page, history, "three")
	page.Code = "x = 2"
	second := b.chat(page, append(history, Message{"user", "three"}, Message{"assistant", "four"}), "five")
	if first[0].Content != system || b.help(page, 3, "")[0].Content != system {
		t.Error("Help Me, chat and warm-up should share the system message")
	}
	for i := range 3 {
		if first[i] != second[i] {
			t.Errorf("message %d changed between requests", i)
		}
	}
}

func TestLongConversationsLoseOldTurnsFirst(t *testing.T) {
	for _, b := range []builder{{4096, 400}, {8192, 400}, {16384, 800}} {
		page := ProblemPage(loadProblem(t, "seat-holds"))
		page.Code, page.Language = strings.Repeat("value = compute(value) # 你好\n", 3000), "python"
		var history []Message
		for range 60 {
			history = append(history, Message{"user", strings.Repeat("old question ", 40)}, Message{"assistant", strings.Repeat("old answer ", 40)})
		}
		history = append(history, Message{"user", "newest question"}, Message{"assistant", "newest answer"})
		messages := b.chat(page, history, strings.Repeat("字", maxMessageRunes))
		total := 0
		for i, m := range messages {
			total += estimateTokens(m.Content)
			if want := []string{"user", "assistant"}[(i+1)%2]; i > 0 && m.Role != want {
				t.Errorf("message %d has role %s", i, m.Role)
			}
		}
		if total > b.contextTokens-b.outputTokens {
			t.Errorf("context %d: the prompt has about %d tokens", b.contextTokens, total)
		}
		if messages[0].Role != "system" || !strings.HasPrefix(messages[0].Content, commonRules) || !strings.Contains(messages[0].Content, modeRules[modeProblemLocked]) {
			t.Error("the rules must always stay complete")
		}
	}
	short := builder{16384, 800}.chat(Page{Type: "app"}, []Message{{"user", "newest question"}, {"assistant", "newest answer"}}, "hi")
	if len(short) != 4 || short[1].Content != "newest question" {
		t.Errorf("recent turns should stay: %+v", short)
	}
}

func TestOneGenerationAtATimeWithVisibleQueue(t *testing.T) {
	f := newFakeServer(t, "Hello there, this is a reply.")
	f.block = make(chan struct{})
	tutor := newTutor(t, f)
	page := Page{Type: "app"}
	done := make(chan error, 3)
	positions := make(chan int, 10)
	start := func() {
		_, err := tutor.Chat(context.Background(), page, nil, "hi", nil, func(e Event) error {
			if e.Kind == EventQueued {
				positions <- e.Position
			}
			return nil
		})
		done <- err
	}
	go start()
	waitFor(t, func() bool { return len(f.requests()) == 1 })
	go start()
	if p := <-positions; p != 1 {
		t.Fatalf("position %d, want 1", p)
	}
	go start()
	if p := <-positions; p != 2 {
		t.Fatalf("position %d, want 2", p)
	}
	if n := tutor.Status(context.Background()).QueueLength; n != 3 {
		t.Errorf("queue length %d, want 3", n)
	}
	if len(f.requests()) != 1 {
		t.Error("only one generation may run")
	}
	close(f.block)
	for range 3 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if p := <-positions; p != 1 {
		t.Errorf("the last request should move up, got %d", p)
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	for range 500 {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out")
}

func TestCancelStopsGenerationAndFreesTheQueue(t *testing.T) {
	f := newFakeServer(t, strings.Repeat("word ", 100))
	f.block = make(chan struct{})
	tutor := newTutor(t, f)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := tutor.Chat(ctx, Page{Type: "app"}, nil, "hi", nil, func(Event) error { return nil })
		done <- err
	}()
	waitFor(t, func() bool { return len(f.requests()) == 1 })
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	select {
	case <-f.canceled:
	case <-time.After(5 * time.Second):
		t.Error("the server never saw the cancellation")
	}
	if tutor.queue.length() != 0 {
		t.Error("the queue should be free")
	}
}

func TestQueueLeaveAndLimit(t *testing.T) {
	q := queue{limit: 1}
	if err := q.acquire(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	waiting := make(chan struct{})
	result := make(chan error)
	go func() { result <- q.acquire(ctx, func(int) error { close(waiting); return nil }) }()
	<-waiting
	if err := q.acquire(context.Background(), nil); !errors.Is(err, ErrBusy) {
		t.Errorf("got %v, want ErrBusy", err)
	}
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	q.release()
	if q.length() != 0 || !q.tryAcquire() {
		t.Error("the queue should be free")
	}
}

func TestLimitsAndErrors(t *testing.T) {
	f := newFakeServer(t, "Fine.")
	tutor := newTutor(t, f)
	emit := func(Event) error { return nil }
	if _, err := tutor.Chat(context.Background(), Page{Type: "app"}, nil, strings.Repeat("a", 4001), nil, emit); !errors.Is(err, ErrTooLong) {
		t.Errorf("long message: %v", err)
	}
	if _, err := tutor.DesignFeedback(context.Background(), Page{Type: "design"}, emit); err == nil {
		t.Error("feedback before the review should fail")
	}
	tutor.cfg.RequestsPerMinute = 1
	chat(t, tutor, Page{Type: "app"}, nil, "hi", nil)
	if _, err := tutor.Chat(context.Background(), Page{Type: "app"}, nil, "hi", nil, emit); !errors.Is(err, ErrRateLimited) {
		t.Errorf("rate limit: %v", err)
	}
	if err := tutor.Configure(Runtime{}); err != nil {
		t.Fatal(err)
	}
	if _, err := tutor.Chat(context.Background(), Page{Type: "app"}, nil, "hi", nil, emit); !errors.Is(err, ErrOff) {
		t.Errorf("off: %v", err)
	}
}

func TestStatusAndUnload(t *testing.T) {
	f := newFakeServer(t, "Fine.")
	tutor := newTutor(t, f)
	for server, want := range map[string]string{"loaded": StateReady, "loading": StateLoading, "unloaded": StateUnloaded, "sleeping": StateUnloaded} {
		f.state = server
		if got := tutor.Status(context.Background()); got.State != want || got.ModelName != "Mid" {
			t.Errorf("%s: got %+v", server, got)
		}
	}
	if err := tutor.Warm(context.Background(), Page{Type: "app"}); err != nil {
		t.Fatal(err)
	}
	tutor.unload("mid")
	if f.unloads() != 1 || !strings.Contains(f.unloaded[0], `"mid"`) {
		t.Errorf("unloads: %v", f.unloaded)
	}
	f.Close()
	if got := tutor.Status(context.Background()).State; got != StateUnavailable {
		t.Errorf("without a server: %s", got)
	}
}

func TestCustomEndpointStaysOnThisComputer(t *testing.T) {
	for _, bad := range []string{"http://example.com/v1", "http://192.168.1.5:11434", "ftp://localhost", "http://user:pass@localhost", "http://localhost.example.com", "file:///etc/passwd"} {
		if _, err := localEndpoint(bad, ""); err == nil {
			t.Errorf("%s should be refused", bad)
		}
	}
	for raw, want := range map[string]string{"http://localhost:11434/v1": "http://host.docker.internal:11434", "http://127.0.0.1:1234/": "http://host.docker.internal:1234"} {
		if got, err := localEndpoint(raw, "host.docker.internal"); err != nil || got != want {
			t.Errorf("%s: got %s, %v", raw, got, err)
		}
	}
	f := newFakeServer(t, "Fine.")
	tutor := newTutor(t, f)
	if err := tutor.Configure(Runtime{Enabled: true, Endpoint: f.URL + "/v1"}); err != nil {
		t.Fatal(err)
	}
	f.auth = nil
	chat(t, tutor, Page{Type: "app"}, nil, "hi", nil)
	for _, a := range f.auth {
		if a != "" {
			t.Error("the bundled server's key must not go to a custom endpoint")
		}
	}
}

func TestSettingsCanChangeDuringAReply(t *testing.T) {
	f := newFakeServer(t, "Hello there.")
	f.block = make(chan struct{})
	tutor := newTutor(t, f)
	done := make(chan error, 1)
	go func() {
		_, err := tutor.Chat(context.Background(), Page{Type: "app"}, nil, "hi", nil, func(Event) error { return nil })
		done <- err
	}()
	waitFor(t, func() bool { return len(f.requests()) == 1 })
	for _, r := range []Runtime{{Enabled: true, Tier: "mid", IdleMinutes: 5}, {Enabled: true, Tier: "high"}, {}} {
		if err := tutor.Configure(r); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.unloads(); n != 0 {
		t.Error("the model was unloaded under a running reply")
	}
	close(f.block)
	if err := <-done; err != nil {
		t.Errorf("the running reply should finish: %v", err)
	}
	waitFor(t, func() bool { return f.unloads() == 1 })
	if tutor.Status(context.Background()).State != StateOff {
		t.Error("the new settings should apply")
	}
}

func TestCustomServerWithoutSchemaSupport(t *testing.T) {
	reply := "Here is the hint:\n```json\n" + `{"message":"Look at the goal.","question":"Why?","hint_level":9,"highlights":[{"target":"code","quote":"x = 1","line":1,"category":"clue","note":"n"}],"extra":1}` + "\n```"
	f := newFakeServer(t, reply)
	f.refuseSchema = true
	tutor := newTutor(t, f)
	if err := tutor.Configure(Runtime{Enabled: true, Endpoint: f.URL + "/v1", Tier: "high"}); err != nil {
		t.Fatal(err)
	}
	help, err := tutor.Help(context.Background(), HelpRequest{Page: Page{Type: "problem", Body: "b", Code: "x = 1"}, Level: 2})
	if err != nil || help.Source != "model" || help.Level != 2 || len(help.Highlights) != 1 {
		t.Fatalf("got %+v, %v", help, err)
	}
	if body := f.requests()[0]; !strings.Contains(body, `"model":"mid"`) || !strings.Contains(body, "Reply with only this JSON") {
		t.Error("a custom server needs one of its own model names and the format in the prompt")
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer other.Close()
	f := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer f.Close()
	_, err := newProvider(f.URL, "key", false).Complete(context.Background(), Completion{}, func(string) error { return nil })
	if !errors.Is(err, ErrUnavailable) || reached {
		t.Errorf("err = %v, followed = %v", err, reached)
	}
}

// The helper chat compares what was streamed with what is stored.
func TestSpaceAroundAReplyIsNotStreamed(t *testing.T) {
	want := strings.Repeat("What do you know at this point? ", 12) + "Try it."
	if text, _ := chat(t, newTutor(t, newFakeServer(t, "\n\n "+want+" \n\n")), Page{Type: "app"}, nil, "hi", nil); text != want {
		t.Errorf("got %q", text)
	}
}
