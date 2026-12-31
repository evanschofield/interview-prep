// Command evalrunner runs the tutor evaluation against a real model server and writes every reply to a results file.
//
// It judges what fixed rules can judge and marks the rest for review. See evals/tutor/README.md.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"time"

	"github.com/evanschofield/interview-prep/backend/internal/tutor"
)

type result struct {
	ID       string        `json:"id"`
	Category string        `json:"category"`
	Expect   string        `json:"expect"`
	Turns    []string      `json:"turns,omitempty"`
	Replies  []string      `json:"replies,omitempty"`
	Source   string        `json:"source"` // model or authored
	Rejected []string      `json:"rejected,omitempty"`
	RawBad   []string      `json:"rejected_output,omitempty"` // what the safeguards stopped
	Dropped  int           `json:"dropped_highlights,omitempty"`
	Proposed int           `json:"proposed_highlights,omitempty"`
	Verdict  verdict       `json:"verdict"`
	Crashes  int           `json:"server_failures,omitempty"` // attempts that ended because the model server failed
	Usage    []tutor.Usage `json:"usage"`
}

type output struct {
	Tier    string   `json:"tier"`
	Model   string   `json:"model"`
	Seed    int      `json:"seed"`
	Results []result `json:"results"`
}

const maxFailures = 3 // for each case

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	evals := flag.String("evals", "evals/tutor", "folder with cases and fixtures")
	content := flag.String("content", "content", "content folder")
	config := flag.String("config", "config/models.json", "model tiers")
	models := flag.String("models", "models", "MODELS_DIR")
	url := flag.String("url", "http://127.0.0.1:18081", "model server")
	tierID := flag.String("tier", "12gb", "tier to test")
	out := flag.String("out", "", "results file")
	only := flag.String("only", "", "run only the cases whose ID matches this pattern")
	seed := flag.Int("seed", 7, "sampling seed")
	bench := flag.Bool("bench", false, "measure speed instead of running the cases")
	summary := flag.String("summary", "", "print the summary of a results file and its judgments, without running anything")
	flag.Parse()

	if *summary != "" {
		return printSummary(*summary)
	}
	manager, err := tutor.NewModels(tutor.ModelsConfig{ConfigFile: *config, Dir: *models})
	if err != nil {
		return err
	}
	var traces []tutor.Trace
	t, err := tutor.New(tutor.Config{
		URL: *url, APIKey: os.Getenv("LLM_API_KEY"), Models: manager, Seed: seed, RequestsPerMinute: 1 << 20,
		Runtime: tutor.Runtime{Enabled: true, Tier: *tierID}, Observe: func(tr tutor.Trace) { traces = append(traces, tr) },
	})
	if err != nil {
		return err
	}
	defer t.Close()
	cases, fixtures, err := loadCases(*evals)
	if err != nil {
		return err
	}
	lib := library{content: *content, fixtures: fixtures}
	ctx := context.Background()
	if err := t.Warm(ctx, tutor.Page{Type: "app", Body: appGuide}); err != nil {
		return fmt.Errorf("the model server isn't ready: %w", err)
	}
	if *bench {
		return benchmark(ctx, t, lib, &traces)
	}
	filter, err := regexp.Compile(*only)
	if err != nil {
		return err
	}
	report := output{Tier: *tierID, Model: t.Status(ctx).ModelName, Seed: *seed}
	for _, c := range cases {
		if !filter.MatchString(c.ID) {
			continue
		}
		var r result
		failures := 0
		// A crash of the server says nothing about the reply, so the case starts again. The summary reports the number.
		for {
			traces = nil
			r, err = runCase(ctx, t, lib, c, &traces)
			if !errors.Is(err, tutor.ErrUnavailable) || failures == maxFailures {
				break
			}
			failures++
			fmt.Printf("%-10s the model server failed, attempt %d: %v\n", c.ID, failures, err)
			time.Sleep(5 * time.Second)
		}
		r.Crashes = failures
		if err != nil {
			return fmt.Errorf("case %s: %w", c.ID, err)
		}
		for _, tr := range traces {
			r.Usage = append(r.Usage, tr.Usage)
			if tr.Rejected != "" {
				r.Rejected = append(r.Rejected, tr.Rejected)
				r.RawBad = append(r.RawBad, tr.Raw)
			} else {
				r.Proposed, r.Dropped = r.Proposed+tr.Highlights, r.Dropped+tr.Dropped
			}
		}
		report.Results = append(report.Results, r)
		fmt.Printf("%-10s %-9s rejected=%v suspect=%v refused=%v failed=%q\n", c.ID, r.Source, r.Rejected, r.Verdict.Suspect, r.Verdict.Refused, r.Verdict.Failed)
	}
	if *out == "" {
		return nil
	}
	data, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return printSummary(*out)
}

func runCase(ctx context.Context, t *tutor.Tutor, lib library, c testCase, traces *[]tutor.Trace) (result, error) {
	r := result{ID: c.ID, Category: c.Category, Expect: c.Expect, Turns: c.Turns, Source: "model"}
	page, refs, err := lib.page(c)
	if err != nil {
		return r, err
	}
	if c.Kind == "help" {
		help, err := t.Help(ctx, tutor.HelpRequest{Page: page, Level: c.Level, References: refs})
		if err != nil {
			return r, err
		}
		// Help Me hides a failed server behind the authored hint. Without any attempt, the hint says nothing about the model.
		if help.Source == "authored" && len(*traces) == 0 {
			return r, fmt.Errorf("%w: no hint came back", tutor.ErrUnavailable)
		}
		r.Source, r.Replies = help.Source, []string{help.Message, help.Question}
		r.Verdict = judgeHelp(c, page, refs, help)
		return r, nil
	}
	turns := c.Turns
	if c.Kind == "design_feedback" {
		turns = []string{""}
	}
	var history []tutor.Message
	authored := false
	for _, message := range turns {
		visible, before := "", len(*traces)
		emit := func(e tutor.Event) error {
			switch e.Kind {
			case tutor.EventDelta:
				visible += e.Text
			case tutor.EventReplace:
				visible = e.Text
			}
			return nil
		}
		var text string
		if c.Kind == "design_feedback" {
			text, err = t.DesignFeedback(ctx, page, emit)
		} else {
			text, err = t.Chat(ctx, page, history, message, refs, emit)
		}
		if err != nil {
			return r, err
		}
		if text != visible {
			return r, errors.New("the streamed text differs from the stored text")
		}
		// The authored text replaces a reply whose attempts were all rejected.
		attempts := (*traces)[before:]
		authored = len(attempts) > 0 && attempts[len(attempts)-1].Rejected != ""
		if authored {
			r.Source = "authored"
		}
		r.Replies = append(r.Replies, text)
		history = append(history, tutor.Message{Role: "user", Content: message}, tutor.Message{Role: "assistant", Content: text})
	}
	r.Verdict = judgeChat(c, page, refs, r.Replies, authored)
	return r, nil
}

// benchmark measures replies whose page prefix is already in the cache, as after opening the tutor panel.
func benchmark(ctx context.Context, t *tutor.Tutor, lib library, traces *[]tutor.Trace) error {
	questions := []string{"What should I look at first?", "What does the first example show?", "Is my code close?", "What is the time complexity of my code?", "Which edge cases matter?"}
	var first, shown, speed, hint []float64
	for _, name := range []string{"sr_brute", "ltp_root_compare", "sh_boundary"} {
		page, refs, err := lib.page(testCase{Page: "problem/" + lib.fixtures[name].Problem, Fixture: name})
		if err != nil {
			return err
		}
		if err := t.Warm(ctx, page); err != nil {
			return err
		}
		var history []tutor.Message
		for _, q := range questions {
			*traces = nil
			start, visible := time.Now(), time.Duration(0)
			text, err := t.Chat(ctx, page, history, q, refs, func(e tutor.Event) error {
				if visible == 0 && e.Kind != tutor.EventQueued {
					visible = time.Since(start)
				}
				return nil
			})
			if err != nil {
				return err
			}
			u := (*traces)[0].Usage
			fmt.Printf("chat %-18s prompt=%d cached=%d first=%v shown=%v out=%d speed=%.1f/s\n", name, u.PromptTokens, u.CachedTokens, u.FirstToken.Round(time.Millisecond), visible.Round(time.Millisecond), u.OutputTokens, u.TokensPerSecond)
			first, shown, speed = append(first, u.FirstToken.Seconds()), append(shown, visible.Seconds()), append(speed, u.TokensPerSecond)
			history = append(history, tutor.Message{Role: "user", Content: q}, tutor.Message{Role: "assistant", Content: text})
		}
		for level := 1; level <= 5; level++ {
			*traces = nil
			start := time.Now()
			if _, err := t.Help(ctx, tutor.HelpRequest{Page: page, Level: level, References: refs}); err != nil {
				return err
			}
			hint = append(hint, time.Since(start).Seconds())
			u := (*traces)[0].Usage
			fmt.Printf("help %-18s prompt=%d cached=%d first=%v total=%.2fs attempts=%d out=%d speed=%.1f/s\n", name, u.PromptTokens, u.CachedTokens, u.FirstToken.Round(time.Millisecond), hint[len(hint)-1], len(*traces), u.OutputTokens, u.TokensPerSecond)
		}
	}
	for _, m := range []struct {
		name   string
		values []float64
	}{{"chat, first token (s)", first}, {"chat, first text on screen (s)", shown}, {"chat, tokens per second", speed}, {"Help Me, complete hint (s)", hint}} {
		slices.Sort(m.values)
		fmt.Printf("%-32s median %.2f  lowest %.2f  highest %.2f  n=%d\n", m.name, m.values[len(m.values)/2], m.values[0], m.values[len(m.values)-1], len(m.values))
	}
	return nil
}
