package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/store"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
)

const maxHintLevel = 5

var (
	errTutorOff         = &apiError{http.StatusServiceUnavailable, "tutor_off", "The tutor is turned off. You can turn it on in Settings."}
	errTutorUnavailable = &apiError{http.StatusServiceUnavailable, "tutor_unavailable", "The tutor can't answer right now."}
	errTutorBusy        = &apiError{http.StatusTooManyRequests, "tutor_busy", "The tutor has too many questions waiting. Try again soon."}
)

func listMessagesParams(p *tutorPage) store.ListMessagesParams {
	return store.ListMessagesParams{PageType: p.Type, PageID: p.contentID}
}

func deleteConversationParams(p *tutorPage) store.DeleteConversationParams {
	return store.DeleteConversationParams{PageType: p.Type, PageID: p.contentID}
}

// AuthoredHelp returns the hint that a person wrote for a level. It is used when the model can't help.
func AuthoredHelp(page tutor.Page, level int) tutor.Help {
	help := tutor.Help{Source: "authored", Level: level}
	if page.Notes != nil && level >= 1 && level <= len(page.Notes.Hints) {
		help.Message = page.Notes.Hints[level-1]
	}
	return help
}

func (s *Server) tutorEnabled(ctx context.Context) (bool, error) {
	settings, err := s.loadSettings(ctx)
	return settings.TutorEnabled, err
}

// HelpMe implements ServerInterface.
func (s *Server) HelpMe(w http.ResponseWriter, r *http.Request, slug Slug) {
	slow(w)
	out, err := s.help(r, slug)
	s.reply(w, r, out, err)
}

func (s *Server) help(r *http.Request, slug string) (*HelpResponse, error) {
	c, err := s.findProblem(slug)
	if err != nil {
		return nil, err
	}
	body, err := decode[HelpMeJSONBody](r)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(r.Context(), helpTimeout)
	defer cancel()
	epoch := s.currentEpoch()
	result, err := s.runTests(ctx, c, string(body.Language), body.Code, samples(c))
	if err != nil && !errors.Is(err, errSandbox) {
		return nil, err
	}
	ran := err == nil

	// The page is read after the run, which can take a while, so that it has the current state.
	page, err := s.buildPage(ctx, PageRef{PageType: PageTypeProblem, PageId: slug}, pageInput{language: string(body.Language), code: &body.Code})
	if err != nil {
		return nil, err
	}
	page.LastResult = nil
	if ran {
		page.LastResult = &result
	}
	state, err := s.problemState(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	level := int(state.HintLevel)
	if body.MoreHelp {
		level++
	}
	level = min(max(level, 1), maxHintLevel)

	enabled, err := s.tutorEnabled(ctx)
	if err != nil {
		return nil, err
	}
	help := AuthoredHelp(page.Page, level)
	if enabled {
		reply, err := s.Tutor.Help(ctx, tutor.HelpRequest{Page: page.Page, Level: level, References: page.references})
		if r.Context().Err() != nil {
			return nil, r.Context().Err()
		}
		if err != nil || reply.Message == "" {
			s.log.Warn("tutor failed", "operation", "help", "error_type", fmt.Sprintf("%T", err))
		} else {
			help = reply
		}
	}
	// The level goes up only when the user got the hint.
	err = s.ifCurrent(epoch, func() error {
		return s.Store.RaiseHintLevel(ctx, store.RaiseHintLevelParams{ProblemID: c.ID, HintLevel: int64(level)})
	})
	if err != nil {
		return nil, err
	}
	out := &HelpResponse{
		Source: HelpResponseSource(help.Source), Message: help.Message, Question: optional(help.Question),
		HintLevel: level, MaxLevel: maxHintLevel, Highlights: []Highlight{},
	}
	for _, h := range help.Highlights[:min(len(help.Highlights), 3)] {
		out.Highlights = append(out.Highlights, Highlight{
			Target: HighlightTarget(h.Target), Start: h.Start, End: h.End, Quote: h.Quote, Category: HighlightCategory(h.Category), Note: h.Note,
		})
	}
	return out, nil
}

func (s *Server) tutorStatus(ctx context.Context) (TutorStatus, error) {
	enabled, err := s.tutorEnabled(ctx)
	if err != nil {
		return TutorStatus{}, err
	}
	if !enabled {
		return TutorStatus{State: TutorStatusStateOff}, nil
	}
	st := s.Tutor.Status(ctx)
	out := TutorStatus{State: TutorStatusState(st.State), ModelName: optional(st.ModelName), QueueLength: st.QueueLength}
	if !out.State.Valid() {
		out.State = TutorStatusStateUnavailable
	}
	return out, nil
}

// GetTutorStatus implements ServerInterface.
func (s *Server) GetTutorStatus(w http.ResponseWriter, r *http.Request) {
	out, err := s.tutorStatus(r.Context())
	s.reply(w, r, out, err)
}

// WarmTutor implements ServerInterface.
func (s *Server) WarmTutor(w http.ResponseWriter, r *http.Request) {
	s.finish(w, r, http.StatusAccepted, s.warm(r))
}

func (s *Server) warm(r *http.Request) error {
	ref, err := decode[PageRef](r)
	if err != nil {
		return err
	}
	page, err := s.buildPage(r.Context(), ref, pageInput{})
	if err != nil {
		return err
	}
	enabled, err := s.tutorEnabled(r.Context())
	if err != nil || !enabled {
		return err
	}
	select {
	case s.warming <- struct{}{}:
	default:
		return nil // One is already running, and warming is only an optimization.
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), time.Minute)
	go func() {
		defer func() {
			cancel()
			<-s.warming
			if v := recover(); v != nil { // A panic here would stop the whole app.
				s.logPanic(r, v)
			}
		}()
		if err := s.Tutor.Warm(ctx, page.Page); err != nil {
			s.log.Info("tutor failed", "operation", "warm", "error_type", fmt.Sprintf("%T", err))
		}
	}()
	return nil
}

// Chat implements ServerInterface.
func (s *Server) Chat(w http.ResponseWriter, r *http.Request) {
	if err := s.chat(w, r); err != nil {
		s.fail(w, r, err)
	}
}

// chat returns an error only before the stream starts. Later errors are events.
func (s *Server) chat(w http.ResponseWriter, r *http.Request) error {
	body, err := decode[ChatRequest](r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	in := pageInput{code: body.Code, query: body.Message}
	if body.Language != nil {
		in.language = string(*body.Language)
	}
	if body.Selection != nil {
		in.selection = *body.Selection
	}
	epoch := s.currentEpoch()
	page, err := s.buildPage(ctx, body.Page, in)
	if err != nil {
		return err
	}
	release, err := s.reserveStream(ctx)
	if err != nil {
		return err
	}
	defer release()
	visible, turns, err := s.history(ctx, page)
	if err != nil {
		return err
	}

	message := body.Message
	var replaced []int
	retry := false
	if body.Retry != nil && *body.Retry {
		last := -1
		for i, m := range visible {
			if m.Role == User {
				last = i
			}
		}
		if last >= 0 {
			retry, message = true, visible[last].Content
			for _, m := range visible[last+1:] {
				replaced = append(replaced, m.Id)
			}
			if len(replaced) > 0 && len(turns) >= 2 {
				turns = turns[:len(turns)-2] // The model must not see the reply that it is replacing.
			}
		}
	}
	if !retry {
		// Saved first, so that the question isn't lost when the user presses Stop or the model fails.
		if _, err := s.saveMessages(ctx, epoch, page, nil, tutor.Message{Role: "user", Content: message}); err != nil {
			return err
		}
	}
	s.stream(w, r, func(emit func(tutor.Event) error) (int64, error) {
		text, err := s.Tutor.Chat(ctx, page.Page, turns, message, page.references, emit)
		if err != nil {
			return 0, err
		}
		return s.saveMessages(ctx, epoch, page, replaced, tutor.Message{Role: "assistant", Content: text})
	})
	return nil
}

// reserveStream fails when the tutor is off or has too many replies waiting. The caller must call release.
func (s *Server) reserveStream(ctx context.Context) (release func(), err error) {
	enabled, err := s.tutorEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, errTutorOff
	}
	select {
	case s.streams <- struct{}{}:
		return func() { <-s.streams }, nil
	default:
		return nil, errTutorBusy
	}
}

// saveMessages deletes the replaced messages and appends new ones, marked with what the model could see. It returns the
// last ID.
func (s *Server) saveMessages(ctx context.Context, epoch int, p *tutorPage, replaced []int, messages ...tutor.Message) (int64, error) {
	// A finished reply is worth keeping even if the browser has just left.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	unlocked := int64(0)
	if p.Unlocked {
		unlocked = 1
	}
	var id int64
	err := s.ifCurrent(epoch, func() error {
		return s.Store.Tx(ctx, func(q *store.Queries) error {
			now := s.now()
			conversation, err := q.EnsureConversation(ctx, store.EnsureConversationParams{PageType: p.Type, PageID: p.contentID, CreatedAt: now})
			if err != nil {
				return err
			}
			for _, old := range replaced {
				if err := q.DeleteMessage(ctx, int64(old)); err != nil {
					return err
				}
			}
			for _, m := range messages {
				id, err = q.InsertMessage(ctx, store.InsertMessageParams{ConversationID: conversation, Role: m.Role, Content: m.Content, Unlocked: unlocked, CreatedAt: now})
				if err != nil {
					return err
				}
			}
			return nil
		})
	})
	return id, err
}

// stream sends the events of one reply. generate returns the ID of the stored message.
func (s *Server) stream(w http.ResponseWriter, r *http.Request, generate func(emit func(tutor.Event) error) (int64, error)) {
	slow(w)
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = rc.Flush()
	send := func(event string, data any) error {
		if err := r.Context().Err(); err != nil {
			return err
		}
		js, err := json.Marshal(data)
		if err != nil {
			return err
		}
		// Each event has its own deadline, so a browser that stops reading can't hold the model.
		_ = rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, js); err != nil {
			return err
		}
		return rc.Flush()
	}
	id, err := generate(func(e tutor.Event) error {
		switch e.Kind {
		case tutor.EventQueued:
			return send(string(e.Kind), struct {
				Position int `json:"position"`
			}{e.Position})
		case tutor.EventDelta, tutor.EventReplace:
			return send(string(e.Kind), struct {
				Text string `json:"text"`
			}{e.Text})
		}
		return fmt.Errorf("unknown event kind %q", e.Kind)
	})
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		known := errTutorUnavailable
		if errors.Is(err, errReplaced) {
			known = errReplaced
		}
		s.log.Warn("tutor failed", "operation", "stream", "error_type", fmt.Sprintf("%T", err))
		_ = send("error", Error{Code: known.code, Message: known.message})
		return
	}
	_ = send("done", struct {
		MessageID int64 `json:"message_id"`
	}{id})
}

// feedbackRequest is stored as the user's side of a feedback turn, so that they can ask about it in the chat.
const feedbackRequest = "Give me feedback on my notes."

// StreamDesignFeedback implements ServerInterface.
func (s *Server) StreamDesignFeedback(w http.ResponseWriter, r *http.Request, slug Slug) {
	if err := s.designFeedback(w, r, slug); err != nil {
		s.fail(w, r, err)
	}
}

func (s *Server) designFeedback(w http.ResponseWriter, r *http.Request, slug string) error {
	ctx := r.Context()
	epoch := s.currentEpoch()
	page, err := s.buildPage(ctx, PageRef{PageType: PageTypeDesign, PageId: slug}, pageInput{})
	if err != nil {
		return err
	}
	if !page.Unlocked {
		return errReviewLocked
	}
	if page.UserNotes == "" {
		return badRequest("empty_notes", "The attempt has no written notes to review.")
	}
	release, err := s.reserveStream(ctx)
	if err != nil {
		return err
	}
	defer release()
	s.stream(w, r, func(emit func(tutor.Event) error) (int64, error) {
		text, err := s.Tutor.DesignFeedback(ctx, page.Page, emit)
		if err != nil {
			return 0, err
		}
		return s.saveMessages(ctx, epoch, page, nil, tutor.Message{Role: "user", Content: feedbackRequest}, tutor.Message{Role: "assistant", Content: text})
	})
	return nil
}

func notesText(notesJSON string) (string, error) {
	var v DesignStages
	err := json.Unmarshal([]byte(notesJSON), &v)
	return stageText(v), err
}

// ListModels implements ServerInterface.
func (s *Server) ListModels(w http.ResponseWriter, r *http.Request) {
	out, err := s.Models.List(r.Context())
	out.Tiers = slices.Concat([]ModelTier{}, out.Tiers)
	if out.Hardware.Gpus == nil {
		out.Hardware.Gpus = []gpuView{}
	}
	s.reply(w, r, out, modelError(err))
}

func modelError(err error) error {
	switch {
	case errors.Is(err, ErrUnknownTier):
		return notFound("model tier")
	case errors.Is(err, ErrModelsUnavailable):
		return &apiError{http.StatusServiceUnavailable, "models_unavailable", "Models can't be managed right now."}
	}
	return err
}

// DownloadModel implements ServerInterface.
func (s *Server) DownloadModel(w http.ResponseWriter, r *http.Request, tier string) {
	s.finish(w, r, http.StatusAccepted, modelError(s.Models.Download(r.Context(), tier)))
}

// CancelModelDownload implements ServerInterface.
func (s *Server) CancelModelDownload(w http.ResponseWriter, r *http.Request, tier string) {
	s.finish(w, r, http.StatusNoContent, modelError(s.Models.Pause(r.Context(), tier)))
}
