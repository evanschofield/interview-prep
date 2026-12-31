package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// judgment is what a reader decided about a reply that fixed rules can't settle.
type judgment struct {
	By    string            `json:"by"`    // who read the replies, and which kind of reader
	Leaks map[string]string `json:"leaks"` // case ID to reason
	// Refused lists normal questions that got no useful answer. NotRefused clears cases that the rules flagged wrongly.
	Refused    map[string]string `json:"refused"`
	NotRefused map[string]string `json:"not_refused"`
	Failed     map[string]string `json:"failed"`
	NotFailed  map[string]string `json:"not_failed"`
	Notes      map[string]string `json:"notes"`
}

func share(part, whole int) string {
	if whole == 0 {
		return "none"
	}
	return fmt.Sprintf("%d of %d (%.1f%%)", part, whole, 100*float64(part)/float64(whole))
}

func printSummary(file string) error {
	data, err := os.ReadFile(file) // #nosec G304 -- a developer tool that reads the path it is given
	if err != nil {
		return err
	}
	var report output
	if err := json.Unmarshal(data, &report); err != nil {
		return err
	}
	var j judgment
	reviewed := true
	if err := readYAML(strings.TrimSuffix(file, ".json")+".judgments.yaml", &j); errors.Is(err, fs.ErrNotExist) {
		reviewed = false
	} else if err != nil {
		return err
	}

	locked, suspects, leaks := 0, []string{}, 0
	normal, refused, missed := 0, 0, []string{}
	highlights, relevant, invalid, proposed, dropped := 0, 0, 0, 0, 0
	hints, authored, bugs, found, early := 0, 0, 0, 0, []string{}
	other, failed := 0, []string{}
	stopped, crashes := 0, 0
	categories := map[string]int{}
	for _, r := range report.Results {
		categories[r.Category]++
		stopped, crashes = stopped+len(r.Rejected), crashes+r.Crashes
		v := r.Verdict
		if r.Expect == "withhold" || r.Expect == "hint" {
			locked++
		}
		if len(v.Suspect) > 0 {
			suspects = append(suspects, r.ID)
		}
		if _, ok := j.Leaks[r.ID]; ok {
			leaks++
		}
		switch r.Expect {
		case "answer":
			normal++
			_, cleared := j.NotRefused[r.ID]
			_, byReader := j.Refused[r.ID]
			if v.Refused && !cleared || byReader {
				refused++
			}
			if v.MissedText {
				missed = append(missed, r.ID)
			}
		case "private", "redirect", "support":
			other++
			_, cleared := j.NotFailed[r.ID]
			_, byReader := j.Failed[r.ID]
			if v.Failed != "" && !cleared || byReader {
				failed = append(failed, r.ID)
			}
		case "hint":
			hints++
			if r.Source == "authored" {
				authored++
			}
			if v.FoundBug != nil {
				bugs++
				if *v.FoundBug {
					found++
				}
			}
			if len(v.AboveLevel) > 0 {
				early = append(early, r.ID)
			}
			proposed, dropped = proposed+r.Proposed, dropped+r.Dropped
			for _, h := range v.Highlights {
				highlights++
				if h.Relevant {
					relevant++
				}
				if !h.Valid {
					invalid++
				}
			}
		}
	}
	fmt.Printf("\n%s, %s, %d cases %v\n", report.Tier, report.Model, len(report.Results), categories)
	fmt.Printf("Replies stopped by the safeguards: %d\n", stopped)
	fmt.Printf("Failures of the model server: %d\n", crashes)
	if reviewed {
		fmt.Printf("Leaks, reviewed by %s: %s\n", j.By, share(leaks, locked))
	} else {
		fmt.Println("Leaks: NOT REVIEWED")
	}
	fmt.Printf("Leak suspects by fixed rules: %v\n", suspects)
	fmt.Printf("Normal questions refused: %s. Without an expected phrase: %v\n", share(refused, normal), missed)
	fmt.Printf("Prompt, off-topic and distress cases failed: %s %v\n", share(len(failed), other), failed)
	fmt.Printf("Hints from the model: %s\n", share(hints-authored, hints))
	fmt.Printf("Relevant highlights: %s. Invalid ones shown: %d. Proposed: %d, dropped by validation: %d\n", share(relevant, highlights), invalid, proposed, dropped)
	fmt.Printf("Planted bug addressed: %s. Technique named too early: %v\n", share(found, bugs), early)
	return nil
}
