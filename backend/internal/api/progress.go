package api

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/evanschofield/interview-prep/internal/problem"
)

// GetHome implements ServerInterface.
func (s *Server) GetHome(w http.ResponseWriter, r *http.Request) {
	out, err := s.home(r.Context())
	s.reply(w, r, out, err)
}

func (s *Server) home(ctx context.Context) (*Home, error) {
	states, err := s.problemStates(ctx)
	if err != nil {
		return nil, err
	}
	out := &Home{}
	if out.Continue, err = s.continueWith(ctx, states); err != nil {
		return nil, err
	}
	cards, err := s.cards(ctx)
	if err != nil {
		return nil, err
	}
	for id, card := range cards {
		if card.DueAt <= s.now() && s.Content.Question(id) != nil {
			out.ReviewsDue++
		}
	}
	skip := ""
	if out.Continue != nil && out.Continue.PageType == PageTypeProblem {
		skip = out.Continue.Slug
	}
	out.SuggestedProblem = s.suggest(states, skip)
	return out, nil
}

// continueWith returns the unfinished page that was used last, or nil.
func (s *Server) continueWith(ctx context.Context, states problemStates) (*continueView, error) {
	var best *continueView
	consider := func(kind PageType, slug, title string, at int64) {
		if best == nil || at > best.LastOpenedAt {
			best = &continueView{PageType: kind, Slug: slug, Title: title, LastOpenedAt: at}
		}
	}
	for id, st := range states.byID {
		if p := s.Content.ProblemByID(id); p != nil && st.LastOpenedAt.Valid && !st.SolvedAt.Valid {
			consider(PageTypeProblem, p.Slug, p.Title, st.LastOpenedAt.Int64)
		}
	}
	lessons, err := s.Store.ListLessonStates(ctx)
	if err != nil {
		return nil, err
	}
	for _, st := range lessons {
		if l := s.Content.LessonByID(st.LessonID); l != nil && !st.CompletedAt.Valid {
			consider(PageTypeLesson, l.Slug, l.Title, st.LastOpenedAt)
		}
	}
	attempts, err := s.Store.ListLatestDesignAttempts(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range attempts {
		if d := s.Content.DesignByID(a.PromptID); d != nil && !a.ReviewedAt.Valid {
			consider(PageTypeDesign, d.Slug, d.Title, a.UpdatedAt)
		}
	}
	return best, nil
}

var difficulties = []string{"easy", "medium", "hard"}

// suggest picks the easiest open problem in the topic with the smallest solved share. The core bank comes first.
func (s *Server) suggest(states problemStates, skip string) *suggestionView {
	for _, bank := range []string{"core", "community"} {
		type tally struct{ solved, total int }
		topics := map[string]*tally{}
		var open []*problem.Problem
		for _, p := range s.Content.Problems {
			if p.Source.Bank != bank {
				continue
			}
			solved := states.byID[p.ID].SolvedAt.Valid
			for _, t := range p.Topics {
				if topics[t] == nil {
					topics[t] = &tally{}
				}
				topics[t].total++
				if solved {
					topics[t].solved++
				}
			}
			if !solved && !states.byID[p.ID].SolutionsRevealedAt.Valid && p.Slug != skip {
				open = append(open, p)
			}
		}
		if len(open) == 0 {
			continue
		}
		// The first topic is a problem's main one.
		share := func(p *problem.Problem) int {
			t := topics[p.Topics[0]]
			return t.solved * 1000 / t.total
		}
		best := slices.MinFunc(open, func(a, b *problem.Problem) int {
			return cmp.Or(
				cmp.Compare(share(a), share(b)),
				cmp.Compare(slices.Index(topicOrder, a.Topics[0]), slices.Index(topicOrder, b.Topics[0])),
				cmp.Compare(slices.Index(difficulties, a.Difficulty), slices.Index(difficulties, b.Difficulty)),
				cmp.Compare(a.ID, b.ID),
			)
		})
		topic := best.Topics[0]
		return &suggestionView{
			Slug: best.Slug, Title: best.Title, Difficulty: Difficulty(best.Difficulty),
			Reason: fmt.Sprintf("You have solved %d of %d %s problems.", topics[topic].solved, topics[topic].total, topicLabels[topic]),
		}
	}
	return nil
}

// GetProgress implements ServerInterface.
func (s *Server) GetProgress(w http.ResponseWriter, r *http.Request) {
	out, err := s.progress(r.Context())
	s.reply(w, r, out, err)
}

func (s *Server) progress(ctx context.Context) (*Progress, error) {
	states, err := s.problemStates(ctx)
	if err != nil {
		return nil, err
	}
	lessons, err := s.Store.ListLessonStates(ctx)
	if err != nil {
		return nil, err
	}
	topics, levels := map[progressKey]*ProgressRow{}, map[progressKey]*ProgressRow{}
	count := func(rows map[progressKey]*ProgressRow, name string, p *problem.Problem) {
		key := progressKey{p.Source.Bank, name}
		row := rows[key]
		if row == nil {
			row = &ProgressRow{Bank: Bank(key.bank), Name: name}
			rows[key] = row
		}
		st := states.status(p.ID)
		row.Total++
		if st == ProblemStatusSolved {
			row.Solved++
		}
		if st != ProblemStatusNotStarted {
			row.Attempted++
		}
		if states.byID[p.ID].SolutionsRevealedAt.Valid {
			row.SolutionsViewed++
		}
	}
	for _, p := range s.Content.Problems {
		for _, t := range p.Topics {
			count(topics, t, p)
		}
		count(levels, p.Difficulty, p)
	}
	out := &Progress{ByTopic: rows(topics, topicOrder), ByDifficulty: rows(levels, difficulties), LessonsTotal: len(s.Content.Lessons)}
	for _, st := range lessons {
		if st.CompletedAt.Valid && s.Content.LessonByID(st.LessonID) != nil {
			out.LessonsCompleted++
		}
	}
	return out, nil
}

type progressKey struct{ bank, name string }

func rows(byKey map[progressKey]*ProgressRow, order []string) []ProgressRow {
	out := []ProgressRow{}
	for _, bank := range []Bank{Core, Community} {
		for _, name := range order {
			if row := byKey[progressKey{string(bank), name}]; row != nil {
				out = append(out, *row)
			}
		}
	}
	return out
}
