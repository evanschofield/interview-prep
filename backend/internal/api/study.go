package api

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"slices"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/store"
)

// ListLessons implements ServerInterface.
func (s *Server) ListLessons(w http.ResponseWriter, r *http.Request) {
	states, err := s.Store.ListLessonStates(r.Context())
	completed := map[string]bool{}
	for _, st := range states {
		completed[st.LessonID] = st.CompletedAt.Valid
	}
	out := make([]LessonSummary, len(s.Content.Lessons))
	for i, l := range s.Content.Lessons {
		out[i] = LessonSummary{
			Slug: l.Slug, Title: l.Title, Section: l.Section, Order: l.Order, Summary: l.Summary, Minutes: l.Minutes, Completed: completed[l.ID],
		}
	}
	s.reply(w, r, out, err)
}

func (s *Server) findLesson(slug string) (*content.Lesson, error) {
	if l := s.Content.Lesson(slug); l != nil {
		return l, nil
	}
	return nil, notFound("lesson")
}

// GetLesson implements ServerInterface.
func (s *Server) GetLesson(w http.ResponseWriter, r *http.Request, slug Slug) {
	out, err := s.lessonPage(r.Context(), slug)
	s.reply(w, r, out, err)
}

func (s *Server) lessonPage(ctx context.Context, slug string) (*Lesson, error) {
	l, err := s.findLesson(slug)
	if err != nil {
		return nil, err
	}
	if err := s.Store.MarkLessonOpened(ctx, store.MarkLessonOpenedParams{LessonID: l.ID, LastOpenedAt: s.now()}); err != nil {
		return nil, err
	}
	state, err := s.Store.GetLessonState(ctx, l.ID)
	if err != nil {
		return nil, err
	}
	out := &Lesson{
		Slug: l.Slug, Title: l.Title, Section: l.Section, Summary: l.Summary, Minutes: l.Minutes, Completed: state.CompletedAt.Valid,
		Body: l.Body, Visualization: optional(l.Visualization), RapidFireTopics: l.RapidFireTopics,
		SelfCheck: []questionView{}, RelatedLessons: []Link{}, RelatedProblems: []Link{},
	}
	for _, q := range l.SelfCheck {
		out.SelfCheck = append(out.SelfCheck, questionView{Question: q.Question, Answer: q.Answer})
	}
	for _, slug := range l.RelatedLessons {
		if other := s.Content.Lesson(slug); other != nil {
			out.RelatedLessons = append(out.RelatedLessons, Link{Slug: other.Slug, Title: other.Title})
		}
	}
	for _, slug := range l.RelatedProblems {
		if p := s.Content.Problem(slug); p != nil {
			out.RelatedProblems = append(out.RelatedProblems, Link{Slug: p.Slug, Title: p.Title})
		}
	}
	all := s.Content.Lessons
	i := slices.Index(all, l)
	if i > 0 {
		out.Previous = &Link{Slug: all[i-1].Slug, Title: all[i-1].Title}
	}
	if i+1 < len(all) {
		out.Next = &Link{Slug: all[i+1].Slug, Title: all[i+1].Title}
	}
	return out, nil
}

// SetLessonCompletion implements ServerInterface.
func (s *Server) SetLessonCompletion(w http.ResponseWriter, r *http.Request, slug Slug) {
	l, err := s.findLesson(slug)
	body, bodyErr := decode[SetLessonCompletionJSONBody](r)
	if err = cmp.Or(err, bodyErr); err == nil {
		now := s.now()
		err = s.Store.SetLessonCompleted(r.Context(), store.SetLessonCompletedParams{
			LessonID: l.ID, LastOpenedAt: now, CompletedAt: sql.NullInt64{Int64: now, Valid: body.Completed},
		})
	}
	s.finish(w, r, http.StatusNoContent, err)
}

// Search implements ServerInterface.
func (s *Server) Search(w http.ResponseWriter, r *http.Request, params SearchParams) {
	limit := 20
	if params.Limit != nil {
		limit = *params.Limit
	}
	hits, err := s.Store.Search(r.Context(), params.Q, limit)
	out := make([]SearchResult, len(hits))
	for i, h := range hits {
		out[i] = SearchResult{Kind: SearchResultKind(h.Kind), Slug: h.Slug, Anchor: optional(h.Anchor), Title: h.Title, Snippet: h.Snippet}
	}
	s.reply(w, r, out, err)
}

// boxIntervals is the time until the next review for Leitner boxes 1 to 5.
var boxIntervals = [...]time.Duration{24 * time.Hour, 3 * 24 * time.Hour, 7 * 24 * time.Hour, 16 * 24 * time.Hour, 35 * 24 * time.Hour}

// schedule returns a card after an answer. A wrong answer goes back to box 1. A right one moves up a box, but only when
// the card was new or due, because answering early shows little about long-term memory.
func schedule(card store.ReviewCard, isNew, correct bool, now int64) store.ReviewCard {
	due := isNew || card.DueAt <= now
	if isNew {
		card.Box = 1
	}
	card.SeenCount++
	card.LastAnsweredAt = nullInt(now)
	switch {
	case !correct:
		card.Box = 1
	case due:
		card.Box = min(card.Box+1, int64(len(boxIntervals)))
	}
	if correct {
		card.CorrectCount++
	}
	if due || !correct {
		card.DueAt = now + boxIntervals[card.Box-1].Milliseconds()
	}
	return card
}

// ListRapidFireTopics implements ServerInterface.
func (s *Server) ListRapidFireTopics(w http.ResponseWriter, r *http.Request) {
	cards, err := s.cards(r.Context())
	now := s.now()
	type topic struct {
		Topic string `json:"topic"`
		Total int    `json:"total"`
		Due   int    `json:"due"`
	}
	out := []topic{}
	index := map[string]int{}
	for _, q := range s.Content.Questions {
		i, ok := index[q.Topic]
		if !ok {
			i = len(out)
			index[q.Topic] = i
			out = append(out, topic{Topic: q.Topic})
		}
		out[i].Total++
		if card, ok := cards[q.ID]; ok && card.DueAt <= now {
			out[i].Due++
		}
	}
	slices.SortFunc(out, func(a, b topic) int { return cmp.Compare(a.Topic, b.Topic) })
	s.reply(w, r, out, err)
}

func (s *Server) cards(ctx context.Context) (map[string]store.ReviewCard, error) {
	rows, err := s.Store.ListCards(ctx)
	cards := make(map[string]store.ReviewCard, len(rows))
	for _, c := range rows {
		cards[c.QuestionID] = c
	}
	return cards, err
}

// NextQuestion implements ServerInterface.
func (s *Server) NextQuestion(w http.ResponseWriter, r *http.Request) {
	out, err := s.nextQuestion(r)
	s.reply(w, r, out, err)
}

func (s *Server) nextQuestion(r *http.Request) (*RapidFireItem, error) {
	body, err := decode[NextQuestionJSONBody](r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	cards, err := s.cards(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.Store.ListSessionItems(ctx, body.SessionId.String())
	if err != nil {
		return nil, err
	}
	served := make(map[string]int64, len(rows))
	for _, row := range rows {
		served[row.QuestionID] = row.LastID
	}
	dueOnly := body.DueOnly != nil && *body.DueOnly
	now := s.now()
	// Due cards come first, then new questions, then the rest. A session repeats a question only when it has used all
	// of them, starting with the one it served longest ago. A session of due cards ends instead.
	rank := func(q *content.QuickQuestion) (class int, last int64) {
		card, seen := cards[q.ID]
		switch last, again := served[q.ID]; {
		case again:
			return 3, last
		case seen && card.DueAt <= now:
			return 0, 0
		case !seen:
			return 1, 0
		}
		return 2, 0
	}
	var best []*content.QuickQuestion
	bestClass, bestLast := 4, int64(0)
	for _, q := range s.Content.Questions {
		if (body.Topics != nil && len(*body.Topics) > 0 && !slices.Contains(*body.Topics, q.Topic)) ||
			(body.Difficulties != nil && len(*body.Difficulties) > 0 && !slices.Contains(*body.Difficulties, Difficulty(q.Difficulty))) {
			continue
		}
		class, last := rank(q)
		if dueOnly && class != 0 {
			continue
		}
		switch c := cmp.Or(cmp.Compare(class, bestClass), cmp.Compare(last, bestLast)); {
		case c < 0:
			best, bestClass, bestLast = []*content.QuickQuestion{q}, class, last
		case c == 0:
			best = append(best, q)
		}
	}
	if len(best) == 0 {
		return nil, &apiError{http.StatusNotFound, "no_questions", "No questions match."}
	}
	q := best[rand.IntN(len(best))] //nolint:gosec // The order of questions isn't a secret.
	options, _ := choices(q)
	order := rand.Perm(len(options)) //nolint:gosec // As above.
	if q.Format == "true_false" {
		order = []int{0, 1}
	}
	orderJSON, err := json.Marshal(order)
	if err != nil {
		return nil, err
	}
	id, err := s.Store.InsertItem(ctx, store.InsertItemParams{
		SessionID: body.SessionId.String(), QuestionID: q.ID, OptionOrder: string(orderJSON), ServedAt: now,
	})
	if err != nil {
		return nil, err
	}
	out := &RapidFireItem{
		ItemId: int(id), Format: RapidFireItemFormat(q.Format), Topic: q.Topic, Difficulty: Difficulty(q.Difficulty), Prompt: q.Prompt,
	}
	if shown, _ := displayed(q, string(orderJSON)); len(shown) > 0 {
		out.Options = &shown
	}
	return out, nil
}

// choices returns the options in their authored order and the index of the right one, or -1 for a flashcard.
func choices(q *content.QuickQuestion) ([]string, int) {
	switch q.Format {
	case "flashcard":
		return nil, -1
	case "true_false":
		if q.Answer == "true" {
			return []string{"True", "False"}, 0
		}
		return []string{"True", "False"}, 1
	}
	return append([]string{q.Answer}, q.Distractors...), 0
}

// displayed returns the options in the order that the item stored, and the index of the right one.
func displayed(q *content.QuickQuestion, orderJSON string) ([]string, int) {
	options, right := choices(q)
	var order []int
	if json.Unmarshal([]byte(orderJSON), &order) != nil || len(order) != len(options) {
		return options, right // The question changed after an update.
	}
	out, correct := make([]string, len(order)), -1
	used := make([]bool, len(order))
	for i, from := range order {
		if from < 0 || from >= len(options) || used[from] {
			return options, right
		}
		used[from] = true
		out[i] = options[from]
		if from == right {
			correct = i
		}
	}
	return out, correct
}

// AnswerQuestion implements ServerInterface.
func (s *Server) AnswerQuestion(w http.ResponseWriter, r *http.Request, itemID int) {
	out, err := s.answer(r, int64(itemID))
	s.reply(w, r, out, err)
}

type answerResponse struct {
	Correct       *bool  `json:"correct"`
	Answer        string `json:"answer"`
	CorrectOption *int   `json:"correct_option,omitempty"`
	Explanation   string `json:"explanation"`
	LessonSlug    string `json:"lesson_slug"`
	NextDueAt     *int64 `json:"next_due_at,omitempty"`
}

// findItem returns a served question and its content.
func (s *Server) findItem(ctx context.Context, id int64) (store.RapidFireItem, *content.QuickQuestion, error) {
	item, err := s.Store.GetItem(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return item, nil, notFound("question")
	}
	if err != nil {
		return item, nil, err
	}
	q := s.Content.Question(item.QuestionID)
	if q == nil {
		return item, nil, notFound("question")
	}
	return item, q, nil
}

func (s *Server) answer(r *http.Request, id int64) (*answerResponse, error) {
	body, err := decode[AnswerQuestionJSONBody](r)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	_, q, err := s.findItem(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &answerResponse{Answer: q.Answer, Explanation: q.Explanation, LessonSlug: q.Lesson}
	now := s.now()
	err = s.Store.Tx(ctx, func(tx *store.Queries) error {
		// Read again inside the transaction, so that two quick requests can't both count.
		item, err := tx.GetItem(ctx, id)
		if err != nil {
			return err
		}
		options, right := displayed(q, item.OptionOrder)
		if right >= 0 {
			out.Answer, out.CorrectOption = options[right], &right
		}
		card, err := tx.GetCard(ctx, q.ID)
		isNew := errors.Is(err, sql.ErrNoRows)
		if err != nil && !isNew {
			return err
		}
		if isNew {
			card = store.ReviewCard{QuestionID: q.ID}
		}
		graded := true
		switch {
		case item.Correct.Valid && q.Format == "true_false" && item.Correct.Int64 == 1 && body.SelfCorrect != nil && !*body.SelfCorrect:
			// The choice was right, but the user says that the reason wasn't.
			item.Correct = nullInt(0)
			card.CorrectCount = max(card.CorrectCount-1, 0)
			card.Box, card.DueAt = 1, now+boxIntervals[0].Milliseconds()
		case item.Correct.Valid:
			graded = false // Only the first answer counts.
		case right < 0 && body.SelfCorrect == nil:
			graded = false // A flashcard is revealed first and graded later.
		default:
			var correct bool
			if right < 0 {
				correct = *body.SelfCorrect
			} else {
				if body.Option == nil || *body.Option >= len(options) {
					return badRequest("invalid_option", "Choose one of the options.")
				}
				correct = *body.Option == right && (q.Format != "true_false" || body.SelfCorrect == nil || *body.SelfCorrect)
			}
			item.Correct = nullInt(0)
			if correct {
				item.Correct = nullInt(1)
			}
			card = schedule(card, isNew, correct, now)
		}
		if graded {
			if err := tx.SaveCard(ctx, store.SaveCardParams(card)); err != nil {
				return err
			}
		}
		if !item.AnsweredAt.Valid {
			item.AnsweredAt = nullInt(now)
		}
		if item.Correct.Valid {
			out.Correct = ptr(item.Correct.Int64 == 1)
			out.NextDueAt = &card.DueAt
		}
		return tx.AnswerItem(ctx, store.AnswerItemParams{ID: id, AnsweredAt: item.AnsweredAt, Correct: item.Correct})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Server) findDesign(slug string) (*content.Design, error) {
	if d := s.Content.Design(slug); d != nil {
		return d, nil
	}
	return nil, notFound("design prompt")
}

func designStatus(exists, reviewed bool) DesignPromptStatus {
	switch {
	case reviewed:
		return DesignPromptStatusReviewed
	case exists:
		return DesignPromptStatusInProgress
	}
	return DesignPromptStatusNotStarted
}

// latestAttempt returns the newest attempt, or nil. Only a reviewed latest attempt unlocks the rubric and sample
// answer, so starting again locks them again.
func (s *Server) latestAttempt(ctx context.Context, promptID string) (*store.DesignAttempt, error) {
	a, err := s.Store.LatestDesignAttempt(ctx, promptID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &a, err
}

func reviewed(a *store.DesignAttempt) bool { return a != nil && a.ReviewedAt.Valid }

// ListDesignPrompts implements ServerInterface.
func (s *Server) ListDesignPrompts(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Store.ListLatestDesignAttempts(r.Context())
	states := map[string]DesignPromptStatus{}
	for _, a := range rows {
		states[a.PromptID] = designStatus(true, a.ReviewedAt.Valid)
	}
	out := make([]DesignSummary, len(s.Content.Designs))
	for i, d := range s.Content.Designs {
		out[i] = DesignSummary{
			Slug: d.Slug, Title: d.Title, Difficulty: Difficulty(d.Difficulty), Categories: d.Categories,
			Status: DesignSummaryStatus(cmp.Or(states[d.ID], DesignPromptStatusNotStarted)),
		}
	}
	s.reply(w, r, out, err)
}

// GetDesignPrompt implements ServerInterface.
func (s *Server) GetDesignPrompt(w http.ResponseWriter, r *http.Request, slug Slug) {
	out, err := s.designPage(r.Context(), slug)
	s.reply(w, r, out, err)
}

func (s *Server) designPage(ctx context.Context, slug string) (*DesignPrompt, error) {
	d, err := s.findDesign(slug)
	if err != nil {
		return nil, err
	}
	a, err := s.latestAttempt(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	out := &DesignPrompt{
		Slug: d.Slug, Title: d.Title, Difficulty: Difficulty(d.Difficulty), Categories: d.Categories, Status: designStatus(a != nil, reviewed(a)),
		Prompt: d.Prompt, StageGuidance: stages(d.StageGuidance), Clarifications: []questionView{},
	}
	for _, q := range d.Clarifications {
		out.Clarifications = append(out.Clarifications, questionView{Question: q.Question, Answer: q.Answer})
	}
	if a != nil && !reviewed(a) {
		out.Attempt = &DesignAttempt{}
		if err := json.Unmarshal([]byte(a.Notes), &out.Attempt.Notes); err != nil {
			return nil, err
		}
		if a.Canvas.Valid {
			if err := json.Unmarshal([]byte(a.Canvas.String), &out.Attempt.Canvas); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func stages(v content.Stages) DesignStages {
	return DesignStages{
		Requirements: v.Requirements, Estimates: v.Estimates, Api: v.API, DataModel: v.DataModel,
		HighLevel: v.HighLevel, DeepDives: v.DeepDives, TradeOffs: v.TradeOffs,
	}
}

// SaveDesignAttempt implements ServerInterface.
func (s *Server) SaveDesignAttempt(w http.ResponseWriter, r *http.Request, slug Slug) {
	s.finish(w, r, http.StatusNoContent, s.saveAttempt(r, slug))
}

func (s *Server) saveAttempt(r *http.Request, slug string) error {
	d, err := s.findDesign(slug)
	if err != nil {
		return err
	}
	body, err := decode[DesignAttempt](r)
	if err != nil {
		return err
	}
	notes, err := json.Marshal(body.Notes)
	if err != nil {
		return err
	}
	canvas := sql.NullString{Valid: body.Canvas != nil}
	if canvas.Valid {
		js, err := json.Marshal(*body.Canvas)
		if err != nil {
			return err
		}
		canvas.String = string(js)
	}
	ctx, now := r.Context(), s.now()
	return s.Store.Tx(ctx, func(q *store.Queries) error {
		a, err := q.LatestDesignAttempt(ctx, d.ID)
		switch {
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return err
		case err == nil && !a.ReviewedAt.Valid:
			return q.UpdateDesignAttempt(ctx, store.UpdateDesignAttemptParams{Notes: string(notes), Canvas: canvas, UpdatedAt: now, ID: a.ID})
		case err == nil && a.Notes == string(notes) && a.Canvas == canvas:
			return nil // A late autosave of the reviewed attempt must not start a new one and lock the review.
		}
		_, err = q.InsertDesignAttempt(ctx, store.InsertDesignAttemptParams{PromptID: d.ID, Notes: string(notes), Canvas: canvas, StartedAt: now, UpdatedAt: now})
		return err
	})
}

var errReviewLocked = &apiError{http.StatusForbidden, "review_locked", "Finish the attempt first."}

// GetDesignReview implements ServerInterface.
func (s *Server) GetDesignReview(w http.ResponseWriter, r *http.Request, slug Slug) {
	out, err := s.review(r.Context(), slug)
	s.reply(w, r, out, err)
}

// reviewedAttempt returns a prompt and its latest attempt, or errReviewLocked.
func (s *Server) reviewedAttempt(ctx context.Context, slug string) (*content.Design, *store.DesignAttempt, error) {
	d, err := s.findDesign(slug)
	if err != nil {
		return nil, nil, err
	}
	a, err := s.latestAttempt(ctx, d.ID)
	if err != nil {
		return nil, nil, err
	}
	if !reviewed(a) {
		return nil, nil, errReviewLocked
	}
	return d, a, nil
}

func (s *Server) review(ctx context.Context, slug string) (*DesignReview, error) {
	d, a, err := s.reviewedAttempt(ctx, slug)
	if err != nil {
		return nil, err
	}
	out := &DesignReview{
		FollowUps: d.FollowUps, SampleAnswer: stages(d.SampleAnswer.Stages), Marks: RubricMarks{},
		Rubric: []rubricView{}, Alternatives: []alternativeView{},
	}
	if err := errors.Join(json.Unmarshal([]byte(a.Notes), &out.Notes), json.Unmarshal([]byte(a.SelfMarks), &out.Marks)); err != nil {
		return nil, err
	}
	if a.Canvas.Valid {
		if err := json.Unmarshal([]byte(a.Canvas.String), &out.Canvas); err != nil {
			return nil, err
		}
	}
	for _, item := range d.Rubric {
		out.Rubric = append(out.Rubric, rubricView{Id: item.ID, Stage: item.Stage, Criterion: item.Criterion, LookFor: item.LookFor})
	}
	for _, alt := range d.SampleAnswer.Alternatives {
		out.Alternatives = append(out.Alternatives, alternativeView(alt))
	}
	return out, nil
}

// StartDesignReview implements ServerInterface.
func (s *Server) StartDesignReview(w http.ResponseWriter, r *http.Request, slug Slug) {
	out, err := s.startReview(r.Context(), slug)
	s.reply(w, r, out, err)
}

func (s *Server) startReview(ctx context.Context, slug string) (*DesignReview, error) {
	d, err := s.findDesign(slug)
	if err != nil {
		return nil, err
	}
	now := s.now()
	err = s.Store.Tx(ctx, func(q *store.Queries) error {
		a, err := q.LatestDesignAttempt(ctx, d.ID)
		if errors.Is(err, sql.ErrNoRows) {
			// The user may read the sample answer without writing anything, as with solutions.
			a, err = q.InsertDesignAttempt(ctx, store.InsertDesignAttemptParams{PromptID: d.ID, Notes: emptyNotes, StartedAt: now, UpdatedAt: now})
		}
		if err != nil || a.ReviewedAt.Valid {
			return err
		}
		return q.ReviewDesignAttempt(ctx, store.ReviewDesignAttemptParams{ID: a.ID, ReviewedAt: nullInt(now)})
	})
	if err != nil {
		return nil, err
	}
	return s.review(ctx, slug)
}

const emptyNotes = `{"requirements":"","estimates":"","api":"","data_model":"","high_level":"","deep_dives":"","trade_offs":""}`

// SaveRubricMarks implements ServerInterface.
func (s *Server) SaveRubricMarks(w http.ResponseWriter, r *http.Request, slug Slug) {
	s.finish(w, r, http.StatusNoContent, s.saveMarks(r, slug))
}

func (s *Server) saveMarks(r *http.Request, slug string) error {
	d, a, err := s.reviewedAttempt(r.Context(), slug)
	if err != nil {
		return err
	}
	marks, err := decode[RubricMarks](r)
	if err != nil {
		return err
	}
	for id := range marks {
		if !slices.ContainsFunc(d.Rubric, func(item content.RubricItem) bool { return item.ID == id }) {
			return badRequest("unknown_rubric_item", "A mark is for an item that isn't in the rubric.")
		}
	}
	js, err := json.Marshal(marks)
	if err != nil {
		return err
	}
	return s.Store.SaveDesignMarks(r.Context(), store.SaveDesignMarksParams{SelfMarks: string(js), ID: a.ID})
}
