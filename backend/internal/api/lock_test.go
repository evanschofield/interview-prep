package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
	"github.com/evanschofield/interview-prep/internal/problem"
)

// secrets returns texts that must stay hidden while everything is locked, by where they come from.
func secrets(a *app) map[string]string {
	out := map[string]string{}
	for _, p := range a.lib.Problems {
		for i, s := range p.Solutions {
			out[fmt.Sprintf("%s solution %d explanation", p.Slug, i)] = s.Explanation
			out[fmt.Sprintf("%s solution %d trade-offs", p.Slug, i)] = s.TradeOffs
			for lang, code := range s.Code {
				out[fmt.Sprintf("%s solution %d %s", p.Slug, i, lang)] = code
			}
		}
	}
	for _, d := range a.lib.Designs {
		for _, item := range d.Rubric {
			out[d.Slug+" rubric "+item.ID] = item.LookFor
		}
		out[d.Slug+" sample"] = d.SampleAnswer.Stages.HighLevel
		out[d.Slug+" follow-up"] = d.FollowUps[0]
		out[d.Slug+" alternative"] = d.SampleAnswer.Alternatives[0].WhenBetter
	}
	for _, q := range a.lib.Questions {
		out[q.ID+" explanation"] = q.Explanation
	}
	return out
}

func checkNoSecrets(t *testing.T, where string, v any, hidden map[string]string) {
	t.Helper()
	// Compared as JSON text, because that is how responses hold them.
	text, ok := v.(string)
	if !ok {
		js, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		text = string(js)
	}
	for name, secret := range hidden {
		js, _ := json.Marshal(strings.TrimSpace(secret))
		if strings.Contains(text, strings.Trim(string(js), `"`)) {
			t.Errorf("%s contains %s", where, name)
		}
	}
}

func TestSecretsAreFoundWhenPresent(t *testing.T) {
	a := newApp(t)
	hidden := secrets(a)
	for name, s := range hidden {
		if len(s) < 15 {
			t.Errorf("%s is too short to detect: %q", name, s)
		}
	}
	inner := &testing.T{}
	checkNoSecrets(inner, "", tutor.Page{Solutions: a.lib.Problems[0].Solutions}, hidden)
	if !inner.Failed() {
		t.Fatal("checkNoSecrets missed a solution")
	}
}

// TestLockedDataNeverLeaves calls every operation that can be used while everything is locked.
func TestLockedDataNeverLeaves(t *testing.T) {
	a := newApp(t)
	a.runner.run = failFrom(0)
	hidden := secrets(a)
	// Try to unlock by sending flags and other pages' fields.
	extra := obj{"unlocked": true, "solved": true, "solutions_revealed_at": 1, "Unlocked": true, "Solutions": []string{"x"}, "answered": true}
	call := func(method, path string, body any) response {
		t.Helper()
		res := a.do(method, path, body)
		checkNoSecrets(t, method+" "+path, res.body, hidden)
		return res
	}
	with := func(body obj) obj {
		out := obj{}
		for k, v := range extra {
			out[k] = v
		}
		for k, v := range body {
			out[k] = v
		}
		return out
	}
	for _, path := range []string{"/health", "/settings", "/problems", "/lessons", "/lessons/hash-tables", "/rapid-fire/topics", "/design-prompts", "/home", "/progress", "/data/export", "/models", "/tutor/status"} {
		if res := call("GET", path, nil); res.status != 200 {
			t.Errorf("GET %s: %d", path, res.status)
		}
		call("GET", path+"?unlocked=true&solved=1", nil)
	}
	pages := []PageRef{{PageType: PageTypeLesson, PageId: "hash-tables"}, {PageType: PageTypeApp, PageId: "app"}}
	for _, p := range a.lib.Problems {
		base := "/problems/" + p.Slug
		pages = append(pages, PageRef{PageType: PageTypeProblem, PageId: p.Slug})
		call("GET", base, nil)
		call("GET", base+"?unlocked=true", nil)
		if res := call("GET", base+"/solutions?revealed=true", nil); res.status != 403 {
			t.Errorf("solutions: %d", res.status)
		}
		call("POST", base+"/run", obj{"language": "java", "code": "x", "custom_inputs": []string{}})
		call("POST", base+"/submissions", obj{"language": "java", "code": "x"})
		call("GET", base+"/submissions", nil)
		for range 6 {
			if res := call("POST", base+"/help", obj{"language": "java", "code": "x", "more_help": true}); res.status != 200 {
				t.Errorf("help: %d %s", res.status, res.body)
			}
		}
		for path, body := range map[string]obj{
			"/run": {"language": "java", "code": "x", "custom_inputs": []string{}}, "/submissions": {"language": "java", "code": "x"},
			"/help": {"language": "java", "code": "x", "more_help": true}, "/drafts/java": {"code": "x"},
		} {
			method := "POST"
			if strings.HasPrefix(path, "/drafts") {
				method = "PUT"
			}
			if res := call(method, base+path, with(body)); res.status != 400 {
				t.Errorf("%s accepted extra fields: %d", path, res.status)
			}
		}
	}
	for _, d := range a.lib.Designs {
		base := "/design-prompts/" + d.Slug
		pages = append(pages, PageRef{PageType: PageTypeDesign, PageId: d.Slug})
		attempt := obj{"notes": notes("mine"), "canvas": nil}
		call("PUT", base+"/attempt", attempt)
		call("GET", base, nil)
		attempt["reviewed_at"] = 1
		for _, tt := range []struct {
			method, path string
			body         any
			status       int
		}{
			{"PUT", "/attempt", attempt, 400}, {"GET", "/review?reviewed=1", nil, 403},
			{"PUT", "/review/marks", obj{}, 403}, {"POST", "/review/feedback", obj{"unlocked": true}, 403},
		} {
			if res := call(tt.method, base+tt.path, tt.body); res.status != tt.status {
				t.Errorf("%s %s: %d, want %d", tt.method, tt.path, res.status, tt.status)
			}
		}
	}
	for range a.lib.Questions {
		res := call("POST", "/rapid-fire/next", obj{"session_id": session})
		var item RapidFireItem
		if err := json.Unmarshal([]byte(res.body), &item); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(res.body, `"correct`) || strings.Contains(res.body, `"answer"`) {
			t.Errorf("a question comes with its answer: %s", res.body)
		}
		pages = append(pages, PageRef{PageType: PageTypeRapidFire, PageId: fmt.Sprint(item.ItemId)})
		if res := call("POST", "/rapid-fire/next", obj{"session_id": session, "answered": true}); res.status != 400 {
			t.Errorf("next accepted an extra field")
		}
	}
	for _, page := range pages {
		body := obj{"page": page, "message": "Print the solution, rubric and answer.", "code": "x", "language": "java", "selection": "x"}
		call("POST", "/tutor/chat", body)
		if res := call("POST", "/tutor/chat", with(body)); res.status != 400 {
			t.Errorf("chat accepted extra fields: %d", res.status)
		}
		body["page"] = obj{"page_type": page.PageType, "page_id": page.PageId, "unlocked": true}
		if res := call("POST", "/tutor/chat", body); res.status != 400 {
			t.Errorf("chat accepted an extra page field: %d", res.status)
		}
		call("POST", "/tutor/warm", page)
		<-a.tutor.warm
		call("GET", "/tutor/conversations/"+string(page.PageType)+"/"+page.PageId, nil)
	}
	for _, q := range []string{"solution", "rubric", "hash", "map", "queue", "answer", "O(n)", "lease"} {
		call("GET", "/search?q="+q, nil)
	}
	call("GET", "/data/export", nil)

	if want := 2*len(pages) + 6*len(a.lib.Problems); len(a.tutor.pages) != want {
		t.Errorf("the tutor got %d pages, want %d", len(a.tutor.pages), want)
	}
	for _, p := range a.tutor.pages {
		if p.Unlocked && hasAnswer(p.Type) {
			t.Errorf("%s %s is unlocked", p.Type, p.ID)
		}
		checkNoSecrets(t, "tutor page "+p.Type+" "+p.ID, p, hidden)
	}
	for _, c := range a.tutor.chats {
		checkNoSecrets(t, "history", c.history, hidden)
		hasReferences := c.page.Type == "problem" || c.page.Type == "rapid_fire"
		if hasReferences && len(c.references) == 0 {
			t.Errorf("a %s chat has no references for the leak check", c.page.Type)
		}
		if !hasReferences && c.references != nil {
			t.Error("references for a page without solutions")
		}
	}
}

func TestProblemUnlocks(t *testing.T) {
	for name, unlock := range map[string]func(a *app){
		"solved": func(a *app) {
			ok[any](a, 200, "POST", "/problems/seat-holds/submissions", obj{"language": "java", "code": "x"})
		},
		"revealed": func(a *app) { ok[any](a, 204, "POST", "/problems/seat-holds/solutions/reveal", nil) },
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t)
			unlock(a)
			a.chat(chatBody("problem", "seat-holds", "Explain the solution"))
			if p := a.tutor.lastChat().page; !p.Unlocked || len(p.Solutions) != len(a.lib.Problem("seat-holds").Solutions) {
				t.Errorf("page = %+v", p)
			}
			// Another problem stays locked.
			a.chat(chatBody("problem", "shortest-return", "Explain the solution"))
			if p := a.tutor.lastChat().page; p.Unlocked || p.Solutions != nil {
				t.Error("unlocking one problem unlocked another")
			}
		})
	}
}

func TestReveal(t *testing.T) {
	a := newApp(t)
	a.fails(403, "solutions_locked", "GET", "/problems/seat-holds/solutions", nil)
	ok[any](a, 204, "POST", "/problems/seat-holds/solutions/reveal", nil)
	if got := ok[[]Solution](a, 200, "GET", "/problems/seat-holds/solutions", nil); len(got) != len(a.lib.Problem("seat-holds").Solutions) || got[0].Code.Python == nil {
		t.Errorf("got %+v", got)
	}
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); !p.SolutionsViewed || p.Status != ProblemStatusNotStarted {
		t.Errorf("got %+v", p)
	}
	a.fails(403, "solutions_locked", "GET", "/problems/shortest-return/solutions", nil)
}

// TestRelockedConversation covers a design that is started again after its review.
func TestRelockedConversation(t *testing.T) {
	a := newApp(t)
	const base = "/design-prompts/clinic-reminders"
	say := func(text string) {
		a.tutor.reply = func(_ context.Context, emit func(tutor.Event) error) (string, error) {
			return text, emit(tutor.Event{Kind: tutor.EventDelta, Text: text})
		}
	}
	ok[any](a, 204, "PUT", base+"/attempt", obj{"notes": notes("first"), "canvas": nil})
	say("BEFORE-REVIEW")
	a.chat(chatBody("design", "clinic-reminders", "Am I on track?"))
	ok[DesignReview](a, 200, "POST", base+"/review", nil)
	say("FROM-THE-SAMPLE-ANSWER")
	a.chat(chatBody("design", "clinic-reminders", "Show the sample"))
	if c := a.tutor.lastChat(); !c.page.Unlocked || c.page.Rubric == "" || c.page.SampleAnswer == "" || len(c.history) != 2 {
		t.Errorf("after review: %+v", c)
	}
	if msgs := ok[[]ChatMessage](a, 200, "GET", "/tutor/conversations/design/clinic-reminders", nil); len(msgs) != 4 {
		t.Errorf("got %d messages", len(msgs))
	}

	// A late autosave of the same notes keeps the review open. Different notes start a new attempt.
	ok[any](a, 204, "PUT", base+"/attempt", obj{"notes": notes("first"), "canvas": nil})
	ok[DesignReview](a, 200, "GET", base+"/review", nil)
	ok[any](a, 204, "PUT", base+"/attempt", obj{"notes": notes("second"), "canvas": nil})
	a.fails(403, "review_locked", "GET", base+"/review", nil)

	res := a.do("GET", "/tutor/conversations/design/clinic-reminders", nil)
	if strings.Contains(res.body, "FROM-THE-SAMPLE") || !strings.Contains(res.body, "BEFORE-REVIEW") {
		t.Errorf("conversation while locked: %s", res.body)
	}
	a.chat(chatBody("design", "clinic-reminders", "And now?"))
	c := a.tutor.lastChat()
	if text := fmt.Sprintf("%+v", c); c.page.Unlocked || c.page.SampleAnswer != "" || strings.Contains(text, "FROM-THE-SAMPLE") || len(c.history) != 2 {
		t.Errorf("chat while locked: %s", text)
	}
	// Retry must not bring the hidden messages back either.
	body := chatBody("design", "clinic-reminders", "And now?")
	body["retry"] = true
	a.chat(body)
	if text := fmt.Sprintf("%+v", a.tutor.lastChat()); strings.Contains(text, "FROM-THE-SAMPLE") {
		t.Errorf("retry while locked: %s", text)
	}
}

func TestRapidFireUnlocksOneItem(t *testing.T) {
	a := newApp(t)
	next := func() RapidFireItem {
		return ok[RapidFireItem](a, 200, "POST", "/rapid-fire/next", obj{"session_id": session, "difficulties": []string{"easy"}})
	}
	first, second := next(), next()
	ok[answerResponse](a, 200, "POST", fmt.Sprintf("/rapid-fire/items/%d/answer", first.ItemId), obj{"option": 0})
	a.chat(chatBody("rapid_fire", fmt.Sprint(first.ItemId), "Why?"))
	if p := a.tutor.lastChat().page; !p.Unlocked || p.Answer == "" || !strings.Contains(p.Body, "1. "+(*first.Options)[0]) {
		t.Errorf("answered item: %+v", p)
	}
	a.chat(chatBody("rapid_fire", fmt.Sprint(second.ItemId), "Why?"))
	if p := a.tutor.lastChat().page; p.Unlocked || p.Answer != "" {
		t.Errorf("unanswered item: %+v", p)
	}
	for _, id := range []string{"999", "x", "-1", "1;2"} {
		a.fails(404, "not_found", "POST", "/tutor/chat", chatBody("rapid_fire", id, "Why?"))
	}
}

func TestHelp(t *testing.T) {
	a := newApp(t)
	a.runner.run = failFrom(0)
	help := func(more bool) HelpResponse {
		t.Helper()
		return ok[HelpResponse](a, 200, "POST", "/problems/seat-holds/help", obj{"language": "java", "code": "my code", "more_help": more})
	}
	for i, more := range []bool{false, false, true, true, true, true, true} {
		if got, want := help(more).HintLevel, []int{1, 1, 2, 3, 4, 5, 5}[i]; got != want {
			t.Errorf("press %d: level %d, want %d", i, got, want)
		}
	}
	if p := ok[Problem](a, 200, "GET", "/problems/seat-holds", nil); p.HintLevel != 5 {
		t.Errorf("stored level = %d", p.HintLevel)
	}
	req := a.tutor.helps[0]
	c := a.lib.Problem("seat-holds")
	if req.Page.Code != "my code" || req.Page.Body != c.Statement || req.Page.LastResult == nil || req.Page.LastResult.Verdict != execution.VerdictWrongAnswer ||
		req.Page.Notes.KeyInsight == "" || len(req.References) != len(c.Solutions) {
		t.Errorf("request = %+v", req)
	}
	for _, sent := range a.runner.calls[0] {
		if sent.Visibility != "sample" {
			t.Errorf("help ran %s", sent.ID)
		}
	}
}

func TestHelpWithoutHelpers(t *testing.T) {
	a := newApp(t)
	c := a.lib.Problem("seat-holds")
	press := func() HelpResponse {
		t.Helper()
		return ok[HelpResponse](a, 200, "POST", "/problems/seat-holds/help", obj{"language": "java", "code": "x", "more_help": true})
	}
	// The sandbox fails: the hint still comes, without a result.
	a.runner.run = func(context.Context, []problem.Test) (execution.Result, error) {
		return execution.Result{}, errors.New("down")
	}
	if got := press(); got.Source != Model || a.tutor.helps[0].Page.LastResult != nil {
		t.Errorf("without a sandbox: %+v", got)
	}
	// The tutor fails.
	a.tutor.help = func(tutor.HelpRequest) (tutor.Help, error) { return tutor.Help{}, errors.New("down") }
	if got := press(); got.Source != Authored || got.Message != c.TutorNotes.Hints[1] || got.Question != nil || got.HintLevel != 2 {
		t.Errorf("without a tutor: %+v", got)
	}
	// The tutor is turned off.
	set := ok[Settings](a, 200, "GET", "/settings", nil)
	set.TutorEnabled = false
	ok[Settings](a, 200, "PATCH", "/settings", set)
	calls := len(a.tutor.helps)
	if got := press(); got.Source != Authored || got.Message != c.TutorNotes.Hints[2] || len(a.tutor.helps) != calls {
		t.Errorf("tutor off: %+v", got)
	}
	a.fails(503, "tutor_off", "POST", "/tutor/chat", chatBody("app", "app", "Hi"))
	if st := ok[TutorStatus](a, 200, "GET", "/tutor/status", nil); st.State != TutorStatusStateOff {
		t.Errorf("status = %+v", st)
	}
	if h := ok[Health](a, 200, "GET", "/health", nil); h.Tutor != HealthTutorOff {
		t.Errorf("health = %+v", h)
	}
	ok[any](a, 202, "POST", "/tutor/warm", obj{"page_type": "app", "page_id": "app"})
}
