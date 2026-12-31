package api

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/store"
	"github.com/evanschofield/interview-prep/internal/problem"
)

const day = 24 * time.Hour

func TestSchedule(t *testing.T) {
	now := int64(1_000_000_000_000)
	at := func(d time.Duration) int64 { return now + d.Milliseconds() }
	for _, tt := range []struct {
		name          string
		box, due      int64
		isNew, right  bool
		wantBox, want int64
	}{
		{"new, right", 0, 0, true, true, 2, at(3 * day)},
		{"new, wrong", 0, 0, true, false, 1, at(day)},
		{"due, right", 3, now, false, true, 4, at(16 * day)},
		{"last box", 5, now, false, true, 5, at(35 * day)},
		{"due, wrong", 4, now, false, false, 1, at(day)},
		{"early, right", 3, at(day), false, true, 3, at(day)},
		{"early, wrong", 3, at(5 * day), false, false, 1, at(day)},
	} {
		got := schedule(store.ReviewCard{Box: tt.box, DueAt: tt.due}, tt.isNew, tt.right, now)
		if got.Box != tt.wantBox || got.DueAt != tt.want || got.SeenCount != 1 || (got.CorrectCount == 1) != tt.right {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
}

func (a *app) serve(format string) RapidFireItem {
	a.t.Helper()
	for range 20 {
		if item := ok[RapidFireItem](a, 200, "POST", "/rapid-fire/next", obj{"session_id": session}); string(item.Format) == format {
			return item
		}
	}
	a.t.Fatalf("no %s question", format)
	return RapidFireItem{}
}

func (a *app) answer(item RapidFireItem, body obj) answerResponse {
	a.t.Helper()
	return ok[answerResponse](a, 200, "POST", fmt.Sprintf("/rapid-fire/items/%d/answer", item.ItemId), body)
}

func TestMultipleChoice(t *testing.T) {
	a := newApp(t)
	item := a.serve("multiple_choice")
	if len(*item.Options) != 4 {
		t.Fatalf("options = %v", item.Options)
	}
	path := fmt.Sprintf("/rapid-fire/items/%d/answer", item.ItemId)
	a.fails(400, "invalid_option", "POST", path, obj{})
	a.fails(400, "invalid_option", "POST", path, obj{"self_correct": true})
	a.fails(400, "invalid_request", "POST", path, obj{"option": 4})
	right := -1
	for i, o := range *item.Options {
		if strings.HasPrefix(o, "The number of entries divided") {
			right = i
		}
	}
	got := a.answer(item, obj{"option": right})
	if !*got.Correct || *got.CorrectOption != right || got.Answer != (*item.Options)[right] || got.LessonSlug != "hash-tables" || *got.NextDueAt != a.now.Add(3*day).UnixMilli() {
		t.Errorf("got %+v", got)
	}
	// Only the first answer counts.
	if got := a.answer(item, obj{"option": (right + 1) % 4}); !*got.Correct {
		t.Error("a second answer changed the result")
	}
	if cards, _ := a.store.ListCards(t.Context()); len(cards) != 1 || cards[0].SeenCount != 1 {
		t.Errorf("cards = %+v", cards)
	}
	a.fails(404, "not_found", "POST", "/rapid-fire/items/999/answer", obj{"option": 0})
	a.fails(400, "invalid_request", "POST", "/rapid-fire/items/x/answer", obj{"option": 0})
}

func TestFlashcard(t *testing.T) {
	a := newApp(t)
	item := a.serve("flashcard")
	if item.Options != nil {
		t.Errorf("options = %v", *item.Options)
	}
	shown := a.answer(item, obj{})
	if shown.Correct != nil || shown.Answer == "" || shown.CorrectOption != nil || shown.NextDueAt != nil {
		t.Errorf("reveal = %+v", shown)
	}
	if cards, _ := a.store.ListCards(t.Context()); len(cards) != 0 {
		t.Error("revealing graded the card")
	}
	if got := a.answer(item, obj{"self_correct": false}); *got.Correct || *got.NextDueAt != a.now.Add(day).UnixMilli() {
		t.Errorf("grade = %+v", got)
	}
}

func TestTrueFalse(t *testing.T) {
	a := newApp(t)
	item := a.serve("true_false") // The right answer is "false".
	if strings.Join(*item.Options, " ") != "True False" {
		t.Errorf("options = %v", *item.Options)
	}
	if got := a.answer(item, obj{"option": 1, "reason": "Keys can share a hash."}); !*got.Correct || got.Answer != "False" {
		t.Errorf("choice = %+v", got)
	}
	// The user then judges the reason.
	if got := a.answer(item, obj{"self_correct": false}); *got.Correct || *got.NextDueAt != a.now.Add(day).UnixMilli() {
		t.Errorf("reason = %+v", got)
	}
	if cards, _ := a.store.ListCards(t.Context()); cards[0].Box != 1 || cards[0].SeenCount != 1 || cards[0].CorrectCount != 0 {
		t.Errorf("cards = %+v", cards)
	}
	if got := a.answer(item, obj{"self_correct": true}); *got.Correct {
		t.Error("a wrong reason became right")
	}
}

func TestSessionOrder(t *testing.T) {
	a := newApp(t)
	next := func(id string, extra obj) RapidFireItem {
		t.Helper()
		body := obj{"session_id": id}
		for k, v := range extra {
			body[k] = v
		}
		return ok[RapidFireItem](a, 200, "POST", "/rapid-fire/next", body)
	}
	n := len(a.lib.Questions)
	var prompts []string
	for range 2 * n {
		prompts = append(prompts, next(session, nil).Prompt)
	}
	seen := map[string]bool{}
	for i := range n {
		if seen[prompts[i]] {
			t.Errorf("question %d repeats before all were served", i)
		}
		seen[prompts[i]] = true
		if prompts[i] != prompts[i+n] {
			t.Errorf("question %d of the second round isn't the one served longest ago", i)
		}
	}

	a.fails(404, "no_questions", "POST", "/rapid-fire/next", obj{"session_id": session, "due_only": true})
	a.fails(404, "no_questions", "POST", "/rapid-fire/next", obj{"session_id": session, "topics": []string{"other"}})
	a.fails(400, "invalid_request", "POST", "/rapid-fire/next", obj{"session_id": "not-a-uuid"})
	item := next(session, obj{"difficulties": []string{"easy"}, "topics": []string{"hash-tables"}})
	a.answer(item, obj{"option": 0})
	a.advance(4 * day)
	if topics := ok[[]struct{ Total, Due int }](a, 200, "GET", "/rapid-fire/topics", nil); topics[0].Total != n || topics[0].Due != 1 {
		t.Errorf("topics = %+v", topics)
	}
	if h := ok[Home](a, 200, "GET", "/home", nil); h.ReviewsDue != 1 {
		t.Errorf("reviews due = %d", h.ReviewsDue)
	}
	const other = "11111111-2222-4333-8444-555555555555"
	if got := next(other, nil); got.Prompt != item.Prompt {
		t.Error("a due card doesn't come first")
	}
	// A session of due cards ends when each was served once.
	a.fails(404, "no_questions", "POST", "/rapid-fire/next", obj{"session_id": other, "due_only": true})
}

func TestDisplayedSurvivesChangedContent(t *testing.T) {
	q := &content.QuickQuestion{Format: "complexity", Answer: "A", Distractors: []string{"B", "C", "D"}}
	if options, right := displayed(q, "[2,0,3,1]"); strings.Join(options, "") != "CADB" || right != 1 {
		t.Errorf("got %v %d", options, right)
	}
	for _, order := range []string{"", "[]", "[0,1]", "[0,1,2,9]", "[0,0,1,2]", "[-1,0,1,2]", `"x"`} {
		if options, right := displayed(q, order); len(options) != 4 || options[right] != "A" {
			t.Errorf("order %s: %v %d", order, options, right)
		}
	}
}

func TestLessons(t *testing.T) {
	a := newApp(t)
	l := ok[Lesson](a, 200, "GET", "/lessons/hash-tables", nil)
	if l.Completed || len(l.RelatedProblems) != 2 || l.RelatedProblems[0].Title == "" || l.Previous != nil || strings.HasPrefix(l.Body, "---") {
		t.Errorf("got %+v", l)
	}
	ok[any](a, 204, "PUT", "/lessons/hash-tables/completion", obj{"completed": true})
	if got := ok[[]LessonSummary](a, 200, "GET", "/lessons", nil); !got[0].Completed {
		t.Error("not completed")
	}
	ok[any](a, 204, "PUT", "/lessons/hash-tables/completion", obj{"completed": false})
	if ok[Lesson](a, 200, "GET", "/lessons/hash-tables", nil).Completed {
		t.Error("still completed")
	}
	a.fails(404, "not_found", "GET", "/lessons/nope", nil)
	a.fails(404, "not_found", "PUT", "/lessons/nope/completion", obj{"completed": true})
}

func TestSearch(t *testing.T) {
	a := newApp(t)
	got := ok[[]SearchResult](a, 200, "GET", "/search?q=load+fac", nil)
	if !slices.ContainsFunc(got, func(r SearchResult) bool {
		return r.Kind == SearchResultKindTerm && r.Slug == "hash-tables" && r.Title == "Hash tables: How it works" && *r.Anchor == "how-it-works"
	}) {
		t.Errorf("got %+v", got)
	}
	if got := ok[[]SearchResult](a, 200, "GET", "/search?q=a&limit=1", nil); len(got) != 1 {
		t.Errorf("limit: got %d", len(got))
	}
	if got := ok[[]SearchResult](a, 200, "GET", `/search?q=%22%29+OR+1%3D1+--`, nil); got == nil {
		t.Error("no list")
	}
	for _, bad := range []string{"", "?q=", "?q=a&limit=0", "?q=a&limit=51", "?q=a&limit=x", "?q=" + strings.Repeat("a", 101)} {
		a.fails(400, "invalid_request", "GET", "/search"+bad, nil)
	}
}

func TestDesign(t *testing.T) {
	a := newApp(t)
	const base = "/design-prompts/clinic-reminders"
	if d := ok[DesignPrompt](a, 200, "GET", base, nil); d.Status != DesignPromptStatusNotStarted || d.Attempt != nil || len(d.Clarifications) == 0 {
		t.Errorf("got %+v", d)
	}
	canvas := obj{"elements": []any{obj{"x": 1.5, "id": "a"}}, "version": 9007199254740993}
	ok[any](a, 204, "PUT", base+"/attempt", obj{"notes": notes("one"), "canvas": canvas})
	res := a.do("GET", base, nil)
	if !strings.Contains(res.body, `"in_progress"`) || !strings.Contains(res.body, "1.5") {
		t.Errorf("got %s", res.body)
	}
	if list := ok[[]DesignSummary](a, 200, "GET", "/design-prompts", nil); list[0].Status != DesignSummaryStatusInProgress {
		t.Errorf("got %+v", list)
	}
	if h := ok[Home](a, 200, "GET", "/home", nil); h.Continue == nil || h.Continue.PageType != PageTypeDesign {
		t.Errorf("home = %+v", h)
	}
	r := ok[DesignReview](a, 200, "POST", base+"/review", nil)
	if r.Canvas == nil || (*r.Canvas)["elements"] == nil {
		t.Errorf("the review has no canvas: %+v", r)
	}
	if r.Notes.Requirements != "one" || len(r.Rubric) == 0 || r.SampleAnswer.HighLevel == "" || len(r.Marks) != 0 || len(r.Alternatives) == 0 {
		t.Errorf("review = %+v", r)
	}
	ok[any](a, 204, "PUT", base+"/review/marks", obj{r.Rubric[0].Id: "partly"})
	a.fails(400, "unknown_rubric_item", "PUT", base+"/review/marks", obj{"other": "covered"})
	a.fails(400, "invalid_request", "PUT", base+"/review/marks", obj{r.Rubric[0].Id: "perfect"})
	if r := ok[DesignReview](a, 200, "GET", base+"/review", nil); r.Marks[r.Rubric[0].Id] != "partly" {
		t.Errorf("marks = %+v", r.Marks)
	}
	if d := ok[DesignPrompt](a, 200, "GET", base, nil); d.Status != DesignPromptStatusReviewed || d.Attempt != nil {
		t.Errorf("after review: %+v", d)
	}
	a.fails(400, "invalid_request", "PUT", base+"/attempt", obj{"notes": notes(strings.Repeat("a", 20001)), "canvas": nil})
	a.fails(404, "not_found", "GET", "/design-prompts/nope", nil)
	a.fails(404, "not_found", "POST", "/design-prompts/nope/review", nil)
}

func TestHomeAndProgress(t *testing.T) {
	a := newApp(t)
	h := ok[Home](a, 200, "GET", "/home", nil)
	if h.Continue != nil || h.SuggestedProblem == nil || h.SuggestedProblem.Slug != "shortest-return" ||
		h.SuggestedProblem.Reason != "You have solved 0 of 2 array and hashing problems." {
		t.Errorf("first visit: %+v %+v", h, h.SuggestedProblem)
	}
	ok[any](a, 200, "POST", "/problems/shortest-return/submissions", obj{"language": "java", "code": "x"})
	ok[Problem](a, 200, "GET", "/problems/larger-than-parent", nil)
	a.advance(time.Minute)
	ok[Lesson](a, 200, "GET", "/lessons/hash-tables", nil)
	h = ok[Home](a, 200, "GET", "/home", nil)
	if h.Continue.Slug != "hash-tables" || h.Continue.PageType != PageTypeLesson || h.SuggestedProblem.Slug != "larger-than-parent" {
		t.Errorf("got %+v %+v", h.Continue, h.SuggestedProblem)
	}
	// Finished pages aren't offered again, and the page to continue isn't also the suggestion.
	ok[any](a, 204, "PUT", "/lessons/hash-tables/completion", obj{"completed": true})
	h = ok[Home](a, 200, "GET", "/home", nil)
	if h.Continue.Slug != "larger-than-parent" || h.SuggestedProblem.Slug != "seat-holds" {
		t.Errorf("got %+v %+v", h.Continue, h.SuggestedProblem)
	}
	ok[any](a, 204, "POST", "/problems/seat-holds/solutions/reveal", nil)
	p := ok[Progress](a, 200, "GET", "/progress", nil)
	if p.LessonsCompleted != 1 || p.LessonsTotal != 1 || p.ByDifficulty[0] != (ProgressRow{Bank: Core, Name: "easy", Solved: 1, Attempted: 1, Total: 1}) {
		t.Errorf("progress = %+v", p)
	}
	for _, row := range p.ByTopic {
		if row.Name == "arrays-hashing" && row != (ProgressRow{Bank: Core, Name: row.Name, Solved: 1, Attempted: 1, SolutionsViewed: 1, Total: 2}) {
			t.Errorf("topic = %+v", row)
		}
	}
	// With nothing left, there is no suggestion.
	ok[any](a, 200, "POST", "/problems/larger-than-parent/submissions", obj{"language": "java", "code": "x"})
	if h := ok[Home](a, 200, "GET", "/home", nil); h.SuggestedProblem != nil || h.Continue != nil {
		t.Errorf("got %+v", h)
	}
}

// syntheticProblems makes test data for the list. It is never written to content/.
func syntheticProblems(n int) []*problem.Problem {
	out := make([]*problem.Problem, n)
	for i := range out {
		out[i] = &problem.Problem{
			ID: fmt.Sprintf("community-%04d", i), Slug: fmt.Sprintf("synthetic-problem-%d", i), Title: fmt.Sprintf("Synthetic problem %d", i),
			Difficulty: difficulties[i%3], Topics: []string{topicOrder[i%len(topicOrder)], topicOrder[(i+7)%len(topicOrder)]}, Source: problem.Source{Bank: "community"},
		}
	}
	return out
}

func BenchmarkListProblems(b *testing.B) {
	benchmarkList(b, &content.Library{Problems: syntheticProblems(1200)})
}
