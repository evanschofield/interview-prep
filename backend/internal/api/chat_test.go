package api

import (
	"bufio"
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/tutor"
)

func TestChatStream(t *testing.T) {
	a := newApp(t)
	got := a.chat(chatBody("problem", "seat-holds", "Hi"))
	msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/problem/seat-holds", nil)
	if len(msgs) != 2 || msgs[0].Role != User || msgs[0].Content != "Hi" || msgs[1].Content != "Look at `left`.\n\nWhy?" {
		t.Fatalf("messages = %+v", msgs)
	}
	want := []sse{{"queued", `{"position":1}`}, {"delta", `{"text":"Look at "}`}, {"delta", `{"text":"` + "`left`" + `.\n\nWhy?"}`}, {"done", `{"message_id":` + jsonStatus(msgs[1].Id) + `}`}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	a.chat(chatBody("problem", "seat-holds", "More"))
	if c := a.tutor.lastChat(); len(c.history) != 2 || c.message != "More" || c.history[0].Content != "Hi" {
		t.Errorf("history = %+v", c)
	}
	ok[any](a, 204, "DELETE", "/tutor/conversations/problem/seat-holds", nil)
	if msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/problem/seat-holds", nil); len(msgs) != 0 {
		t.Errorf("after delete: %+v", msgs)
	}
	a.fails(404, "not_found", "POST", "/tutor/chat", chatBody("app", "other", "Hi"))
	a.fails(404, "not_found", "GET", "/tutor/conversations/lesson/nope", nil)
	a.fails(400, "invalid_request", "POST", "/tutor/chat", chatBody("app", "app", ""))
	a.fails(400, "invalid_request", "POST", "/tutor/chat", chatBody("app", "app", strings.Repeat("a", 4001)))
}

func TestChatFailureAndRetry(t *testing.T) {
	a := newApp(t)
	a.tutor.reply = func(_ context.Context, emit func(tutor.Event) error) (string, error) {
		_ = emit(tutor.Event{Kind: tutor.EventDelta, Text: "Half"})
		return "", errors.New("lost SECRET-CHAT")
	}
	got := a.chat(chatBody("app", "app", "SECRET-CHAT"))
	if last := got[len(got)-1]; last.event != "error" || !strings.Contains(last.data, "tutor_unavailable") || strings.Contains(last.data, "SECRET") {
		t.Fatalf("got %+v", got)
	}
	if msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/app/app", nil); len(msgs) != 1 {
		t.Fatalf("the question was lost: %+v", msgs)
	}
	body := chatBody("app", "app", "SECRET-CHAT")
	body["retry"] = true
	for i, text := range []string{"First", "Second"} {
		a.tutor.reply = func(context.Context, func(tutor.Event) error) (string, error) { return text, nil }
		a.chat(body)
		msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/app/app", nil)
		if len(msgs) != 2 || msgs[1].Content != text || len(a.tutor.lastChat().history) != 0 {
			t.Errorf("retry %d: %+v, history %+v", i, msgs, a.tutor.lastChat().history)
		}
	}
	if strings.Contains(a.logs.String(), "SECRET-CHAT") {
		t.Error("the log contains chat text")
	}
}

func TestDisconnectCancelsGeneration(t *testing.T) {
	a := newApp(t)
	started, stopped := make(chan struct{}), make(chan error, 1)
	a.tutor.reply = func(ctx context.Context, emit func(tutor.Event) error) (string, error) {
		_ = emit(tutor.Event{Kind: tutor.EventDelta, Text: "Hello"})
		close(started)
		select {
		case <-ctx.Done():
			stopped <- ctx.Err()
		case <-time.After(5 * time.Second):
			stopped <- errors.New("not canceled")
		}
		return "partial", ctx.Err()
	}
	ctx, cancel := context.WithCancel(t.Context())
	res, err := a.http.Client().Do(a.request("POST", basePath+"/tutor/chat", chatBody("app", "app", "Hi")).WithContext(ctx))
	if err != nil {
		t.Fatal(err)
	}
	if line, err := bufio.NewReader(res.Body).ReadString('\n'); err != nil || line != "event: delta\n" {
		t.Errorf("the first event didn't arrive before the end: %q, %v", line, err)
	}
	<-started
	cancel()
	_ = res.Body.Close()
	if err := <-stopped; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/app/app", nil); len(msgs) != 1 {
		t.Errorf("a canceled reply was saved: %+v", msgs)
	}
}

// TestStreamOutlivesTimeouts uses a real server with short timeouts, because a stream must last longer than them.
func TestStreamOutlivesTimeouts(t *testing.T) {
	a := newApp(t)
	srv := httptest.NewUnstartedServer(a.server.handler())
	srv.Config.ReadTimeout, srv.Config.WriteTimeout = 200*time.Millisecond, 200*time.Millisecond
	srv.Start()
	defer srv.Close()
	a.tutor.reply = func(ctx context.Context, emit func(tutor.Event) error) (string, error) {
		for range 5 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(150 * time.Millisecond):
			}
			if err := emit(tutor.Event{Kind: tutor.EventDelta, Text: "x"}); err != nil {
				return "", err
			}
		}
		return "xxxxx", nil
	}
	r := a.request("POST", basePath+"/tutor/chat", chatBody("app", "app", "Hi"))
	r.URL.Host = srv.Listener.Addr().String()
	res, err := srv.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if got := events(t, res.Body); len(got) != 6 || got[5].event != "done" {
		t.Errorf("got %+v", got)
	}
}

func TestTooManyStreams(t *testing.T) {
	a := newApp(t)
	hold := make(chan struct{})
	entered := make(chan struct{}, maxStreams)
	a.tutor.reply = func(context.Context, func(tutor.Event) error) (string, error) {
		entered <- struct{}{}
		<-hold
		return "ok", nil
	}
	done := make(chan struct{})
	for range maxStreams {
		go func() {
			a.chat(chatBody("app", "app", "Hi"))
			done <- struct{}{}
		}()
		<-entered
	}
	a.fails(429, "tutor_busy", "POST", "/tutor/chat", chatBody("app", "app", "Hi"))
	close(hold)
	for range maxStreams {
		<-done
	}
	a.tutor.reply = nil
	a.chat(chatBody("app", "app", "Hi"))
}

func TestEraseDuringChat(t *testing.T) {
	a := newApp(t)
	a.tutor.reply = func(context.Context, func(tutor.Event) error) (string, error) {
		ok[any](a, 204, "POST", "/data/erase", obj{"confirm": "erase"})
		return "SAVED TOO LATE", nil
	}
	got := a.chat(chatBody("app", "app", "Hi"))
	if last := got[len(got)-1]; last.event != "error" || !strings.Contains(last.data, "data_replaced") {
		t.Errorf("got %+v", got)
	}
	if res := a.do("GET", "/data/export", nil); strings.Contains(res.body, "SAVED TOO LATE") {
		t.Error("a reply was saved after the erase")
	}
}

func TestLessonPage(t *testing.T) {
	a := newApp(t)
	body := chatBody("lesson", "hash-tables", "What about a trie?")
	body["language"], body["selection"] = "java", "Java's `HashMap` promises no order"
	a.chat(body)
	p := a.tutor.lastChat().page
	if p.Selection == "" || !strings.Contains(p.Body, "```java") || strings.Contains(p.Body, "```python") {
		t.Errorf("page = %+v", p)
	}
	body["selection"] = "Imagine a cloakroom with 8 numbered hooks."
	a.chat(body)
	if p := a.tutor.lastChat().page; p.Title != "Hash tables: Intuition" || strings.Contains(p.Body, "```") || !strings.Contains(p.Body, "cloakroom") {
		t.Errorf("page = %+v", p)
	}
	a.chat(chatBody("app", "app", "Which lesson explains hash tables?"))
	if p := a.tutor.lastChat().page; len(p.Related) == 0 || !strings.Contains(p.Related[0], "Hash tables") || p.Body != appGuide {
		t.Errorf("page = %+v", p)
	}
	// Code, a selection and related content are only for the pages that they belong to.
	a.chat(chatBody("problem", "seat-holds", "hash tables"))
	if p := a.tutor.lastChat().page; p.Selection != "" || len(p.Related) == 0 || !strings.HasPrefix(p.Related[0], "Example ") || strings.Contains(strings.Join(p.Related, " "), "(lesson)") {
		t.Errorf("page = %+v", p)
	}
}

func TestDesignFeedback(t *testing.T) {
	a := newApp(t)
	const base = "/design-prompts/clinic-reminders"
	ok[DesignReview](a, 200, "POST", base+"/review", nil)
	a.fails(400, "empty_notes", "POST", base+"/review/feedback", nil)
	ok[any](a, 204, "PUT", base+"/attempt", obj{"notes": notes("Send 140 a second"), "canvas": obj{"elements": []any{"CANVAS"}}})
	a.fails(403, "review_locked", "POST", base+"/review/feedback", nil)
	ok[DesignReview](a, 200, "POST", base+"/review", nil)
	res := a.do("POST", base+"/review/feedback", nil)
	got := events(t, strings.NewReader(res.body))
	if res.status != 200 || got[len(got)-1].event != "done" {
		t.Fatalf("got %d %+v", res.status, got)
	}
	p := a.tutor.pages[len(a.tutor.pages)-1]
	if p.UserNotes != "## Requirements\n\nSend 140 a second\n\n" || p.Rubric == "" || strings.Contains(p.Body+p.UserNotes, "CANVAS") {
		t.Errorf("page = %+v", p)
	}
	if msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/design/clinic-reminders", nil); len(msgs) != 2 || msgs[0].Content != feedbackRequest {
		t.Errorf("messages = %+v", msgs)
	}
}
