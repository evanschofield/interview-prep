package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/backend/internal/content"
	"github.com/evanschofield/interview-prep/backend/internal/tutor"
	"github.com/evanschofield/interview-prep/internal/problem"
)

// appGuide is what the tutor knows on pages without content.
const appGuide = `Interview prep helps the user prepare for software engineering interviews. Everything runs on their own computer.

- Problems: coding problems with an editor. Run uses the sample tests, and Submit uses all tests. Help Me gives one hint at a time. Solutions can be viewed after a confirmation.
- System design: prompts with a notes area for each stage and a canvas. Finishing an attempt shows a rubric and a sample answer.
- Rapid fire: short questions by topic and difficulty. Questions come back for review after 1, 3, 7, 16 or 35 days.
- Learn: lessons on data structures, algorithms, system design, core computer science and the interview itself. Examples can be run.
- Home shows what to continue, reviews that are due and a suggested problem. Progress is shown by topic and difficulty.
- Search opens with Ctrl+K or Cmd+K. Settings has the editor options, the tutor model, and export, import and erase.

A good study plan alternates one topic's lesson, a few problems on that topic, and rapid fire reviews.`

// pageInput is what the browser may add to a page. Nothing in it can unlock anything.
type pageInput struct {
	language  string
	code      *string
	selection string
	// query finds related lessons. It is the user's message.
	query string
}

// tutorPage is a page for the tutor, with what belongs to it but must stay out of a prompt.
type tutorPage struct {
	tutor.Page
	contentID  string // The conversation key, which stays the same when a slug changes.
	references []problem.Solution
}

// buildPage assembles a page from content and stored state. It is the only place that sets Unlocked, Solutions, Answer,
// Rubric and SampleAnswer.
func (s *Server) buildPage(ctx context.Context, ref PageRef, in pageInput) (*tutorPage, error) {
	p := &tutorPage{Page: tutor.Page{Type: string(ref.PageType), ID: ref.PageId, Language: in.language}}
	if p.Language == "" {
		settings, err := s.loadSettings(ctx)
		if err != nil {
			return nil, err
		}
		p.Language = string(settings.DefaultLanguage)
	}
	var err error
	switch ref.PageType {
	case PageTypeProblem:
		err = s.fillProblem(ctx, p, in)
	case PageTypeDesign:
		err = s.fillDesign(ctx, p)
	case PageTypeRapidFire:
		err = s.fillQuestion(ctx, p)
	case PageTypeLesson:
		err = s.fillLesson(ctx, p, in)
	case PageTypeApp:
		if ref.PageId != "app" {
			return nil, notFound("page")
		}
		p.contentID, p.Title, p.Body = "app", s.ProductName, appGuide
		p.Related, err = s.related(ctx, in.query, "")
	default:
		return nil, notFound("page")
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Server) fillProblem(ctx context.Context, p *tutorPage, in pageInput) error {
	c, err := s.findProblem(p.ID)
	if err != nil {
		return err
	}
	state, err := s.problemState(ctx, c.ID)
	if err != nil {
		return err
	}
	notes := c.TutorNotes
	p.contentID, p.Title, p.Notes = c.ID, c.Title, &notes
	p.Body = c.Statement // Exactly the statement, because highlight offsets count from its start.
	p.Constraints = c.Constraints
	p.LastResult = s.runs.get(c.ID, p.Language)
	p.references = c.Solutions
	p.Related = tutor.Examples(c)
	if in.code != nil {
		p.Code = *in.code
	} else {
		drafts, err := s.Store.ListDrafts(ctx, c.ID)
		if err != nil {
			return err
		}
		for _, d := range drafts {
			if d.Language == p.Language {
				p.Code = d.Code
			}
		}
	}
	p.Unlocked = state.SolvedAt.Valid || state.SolutionsRevealedAt.Valid
	if p.Unlocked {
		p.Solutions = c.Solutions
	}
	return nil
}

func (s *Server) fillDesign(ctx context.Context, p *tutorPage) error {
	d, err := s.findDesign(p.ID)
	if err != nil {
		return err
	}
	a, err := s.latestAttempt(ctx, d.ID)
	if err != nil {
		return err
	}
	p.contentID, p.Title = d.ID, d.Title
	var body strings.Builder
	body.WriteString(d.Prompt + "\n## Clarifications\n\n")
	for _, q := range d.Clarifications {
		body.WriteString("- " + q.Question + " " + q.Answer + "\n")
	}
	body.WriteString("\n## Guidance for each stage\n\n" + stageText(stages(d.StageGuidance)))
	p.Body = body.String()
	if a != nil {
		if p.UserNotes, err = notesText(a.Notes); err != nil {
			return err
		}
	}
	p.Unlocked = reviewed(a)
	if p.Unlocked {
		p.Rubric, p.SampleAnswer = rubricText(d), sampleText(d)
	}
	return nil
}

func rubricText(d *content.Design) string {
	var b strings.Builder
	for _, item := range d.Rubric {
		b.WriteString("- [" + item.Stage + "] " + item.Criterion + ". " + item.LookFor + "\n")
	}
	b.WriteString("\nFollow-up questions:\n")
	for _, q := range d.FollowUps {
		b.WriteString("- " + q + "\n")
	}
	return b.String()
}

func sampleText(d *content.Design) string {
	var b strings.Builder
	b.WriteString(stageText(stages(d.SampleAnswer.Stages)) + "## Alternatives\n\n")
	for _, a := range d.SampleAnswer.Alternatives {
		b.WriteString("- " + a.Choice + ". Better when: " + a.WhenBetter + "\n")
	}
	return b.String()
}

// stageText writes the stages that have text, each under a heading.
func stageText(v DesignStages) string {
	var b strings.Builder
	for _, stage := range []struct{ name, text string }{
		{"Requirements", v.Requirements}, {"Estimates", v.Estimates}, {"API", v.Api}, {"Data model", v.DataModel},
		{"High-level design", v.HighLevel}, {"Deep dives", v.DeepDives}, {"Trade-offs", v.TradeOffs},
	} {
		if text := strings.TrimSpace(stage.text); text != "" {
			b.WriteString("## " + stage.name + "\n\n" + text + "\n\n")
		}
	}
	return b.String()
}

func (s *Server) fillQuestion(ctx context.Context, p *tutorPage) error {
	id, err := strconv.ParseInt(p.ID, 10, 64)
	if err != nil {
		return notFound("question")
	}
	item, q, err := s.findItem(ctx, id)
	if err != nil {
		return err
	}
	p.contentID = strconv.FormatInt(id, 10)
	p.Title = "Rapid fire question"
	p.Body = q.Prompt
	options, right := displayed(q, item.OptionOrder)
	answer := q.Answer
	if right >= 0 {
		answer = options[right]
	}
	// Only for the check of the reply. References never reach a prompt.
	p.references = []problem.Solution{{Explanation: answer}, {Explanation: q.Explanation}}
	for i, option := range options {
		p.Body += "\n" + strconv.Itoa(i+1) + ". " + option
	}
	p.Unlocked = item.AnsweredAt.Valid
	if p.Unlocked {
		p.Answer = answer + "\n\n" + q.Explanation
	}
	return nil
}

func (s *Server) fillLesson(ctx context.Context, p *tutorPage, in pageInput) error {
	l, err := s.findLesson(p.ID)
	if err != nil {
		return err
	}
	p.contentID, p.Title, p.Selection = l.ID, l.Title, in.selection
	p.Body = content.OneLanguage(l.Body, p.Language)
	if in.selection != "" {
		// A selection in one section makes the others unnecessary. Rendered text can differ from its Markdown, and then
		// the whole lesson is sent.
		for _, section := range l.Sections() {
			if strings.Contains(section.Body, in.selection) {
				p.Title += ": " + section.Title
				p.Body = content.OneLanguage(section.Body, p.Language)
				break
			}
		}
	}
	p.Related, err = s.related(ctx, strings.TrimSpace(in.query+" "+in.selection), l.Slug)
	return err
}

// related returns short search results for lessons and app pages. The index has no answers in it.
func (s *Server) related(ctx context.Context, query, skipLesson string) ([]string, error) {
	const maxRelated = 4
	hits, err := s.Store.Search(ctx, query, maxRelated*2)
	var out []string
	for _, h := range hits {
		if h.Slug == skipLesson || len(out) == maxRelated {
			continue
		}
		out = append(out, h.Title+" ("+h.Kind+"): "+h.Snippet)
	}
	return out, err
}

// history returns the messages to send with a page. A message written while the answer was visible may contain it, so a
// page that is locked again leaves those out. Unanswered messages are left out too, because models expect turns to alternate.
func (s *Server) history(ctx context.Context, p *tutorPage) ([]ChatMessage, []tutor.Message, error) {
	const maxMessages = 40
	visible, err := s.messages(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	var turns []tutor.Message
	for i := 0; i+1 < len(visible); i++ {
		if visible[i].Role == User && visible[i+1].Role == Assistant {
			turns = append(turns, tutor.Message{Role: "user", Content: visible[i].Content}, tutor.Message{Role: "assistant", Content: visible[i+1].Content})
		}
	}
	return visible, turns[max(0, len(turns)-maxMessages):], nil
}

// messages returns the stored conversation of a page, without messages that the page must hide.
func (s *Server) messages(ctx context.Context, p *tutorPage) ([]ChatMessage, error) {
	rows, err := s.Store.ListMessages(ctx, listMessagesParams(p))
	out := []ChatMessage{}
	for _, m := range rows {
		if m.Unlocked != 0 && !p.Unlocked && hasAnswer(p.Type) {
			continue
		}
		out = append(out, ChatMessage{Id: int(m.ID), Role: ChatMessageRole(m.Role), Content: m.Content, CreatedAt: m.CreatedAt})
	}
	return out, err
}

// hasAnswer reports whether a page has something to hide. Lessons and app pages are never locked.
func hasAnswer(pageType string) bool {
	return pageType != string(PageTypeLesson) && pageType != string(PageTypeApp)
}

// GetConversation implements ServerInterface.
func (s *Server) GetConversation(w http.ResponseWriter, r *http.Request, pageType PageType, pageID string) {
	p, err := s.buildPage(r.Context(), PageRef{PageType: pageType, PageId: pageID}, pageInput{})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := s.messages(r.Context(), p)
	s.reply(w, r, out, err)
}

// DeleteConversation implements ServerInterface.
func (s *Server) DeleteConversation(w http.ResponseWriter, r *http.Request, pageType PageType, pageID string) {
	p, err := s.buildPage(r.Context(), PageRef{PageType: pageType, PageId: pageID}, pageInput{})
	if err == nil {
		err = s.Store.DeleteConversation(r.Context(), deleteConversationParams(p))
	}
	s.finish(w, r, http.StatusNoContent, err)
}
