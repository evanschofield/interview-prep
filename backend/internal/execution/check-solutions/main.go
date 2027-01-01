// Command check-solutions runs every solution and lesson example through the real sandbox.
//
// It fails when a solution doesn't get its expected verdict in any language, or when a lesson example doesn't
// print what the lesson states after "All four print:".
// TypeScript code is also run as JavaScript with its types removed. It needs a running sandbox-manager, which
// sandbox/dev.sh starts:
//
//	go run ./backend/internal/execution/check-solutions [-v] [-j 4] [file or directory ...]
//
// SANDBOX_URL and SANDBOX_TOKEN say how to reach the manager.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/evanschofield/interview-prep/backend/internal/execution"
	"github.com/evanschofield/interview-prep/internal/problem"
)

// job is one program to run. It returns an error when the outcome isn't the expected one, and otherwise a note.
type job struct {
	name string
	run  func(context.Context) (note string, err error)
}

func main() {
	verbose := flag.Bool("v", false, "print passing checks with their slowest test")
	parallel := flag.Int("j", 4, "how many programs to run at once")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"content"}
	}
	url := os.Getenv("SANDBOX_URL")
	if url == "" {
		url = "http://127.0.0.1:8090"
	}
	client := execution.New(url, os.Getenv("SANDBOX_TOKEN"))
	failed, err := check(ctx, client, paths, *parallel, *verbose)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check-solutions:", err)
		os.Exit(2)
	}
	if failed > 0 {
		os.Exit(1)
	}
}

func check(ctx context.Context, client *execution.Client, paths []string, parallel int, verbose bool) (failed int, err error) {
	if err := client.Ready(ctx); err != nil {
		return 0, err
	}
	var jobs []job
	for _, path := range paths {
		err := filepath.WalkDir(path, func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			found, err := load(client, file)
			jobs = append(jobs, found...)
			return err
		})
		if err != nil {
			return 0, err
		}
	}
	if len(jobs) == 0 {
		return 0, errors.New("found nothing to run")
	}
	start := time.Now()
	queue := make(chan job)
	var wait sync.WaitGroup
	var mu sync.Mutex
	for range max(parallel, 1) {
		wait.Go(func() {
			for j := range queue {
				note, err := j.run(ctx)
				mu.Lock()
				if err != nil {
					failed++
					fmt.Printf("FAIL %s: %v\n", j.name, err)
				} else if verbose {
					fmt.Printf("ok   %s: %s\n", j.name, note)
				}
				mu.Unlock()
			}
		})
	}
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	wait.Wait()
	fmt.Printf("%d programs, %d failed, %.1f s\n", len(jobs), failed, time.Since(start).Seconds())
	return failed, ctx.Err()
}

func load(client *execution.Client, file string) ([]job, error) {
	slash := filepath.ToSlash(file)
	isJSON := strings.HasSuffix(slash, ".json") // the community bank
	isProblem := (isJSON || strings.HasSuffix(slash, ".yaml")) && strings.Contains(slash, "problems/")
	isLesson := strings.HasSuffix(slash, ".md") && strings.Contains(slash, "lessons/")
	if !isProblem && !isLesson {
		return nil, nil
	}
	data, err := os.ReadFile(file) //nolint:gosec // The developer chooses the files.
	if err != nil {
		return nil, err
	}
	if isLesson {
		return lessonJobs(client, filepath.Base(file), string(data)), nil
	}
	if !isJSON {
		if data, err = yaml.YAMLToJSON(data); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	p, err := parseProblem(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return problemJobs(client, p), nil
}

func parseProblem(data []byte) (*problem.Problem, error) {
	var p problem.Problem
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, problem.Check(&p)
}

func problemJobs(client *execution.Client, p *problem.Problem) []job {
	var jobs []job
	for _, s := range p.Solutions {
		want := execution.Verdict(s.ExpectedVerdict)
		if want == "" {
			want = execution.VerdictAccepted
		}
		add := func(language, code string, strip bool) {
			jobs = append(jobs, job{
				name: fmt.Sprintf("%s / %s / %s", p.Slug, s.Name, language),
				run: func(ctx context.Context) (string, error) {
					if strip {
						var err error
						if code, err = stripTypes(ctx, client, code); err != nil {
							return "", err
						}
					}
					return checkSolution(ctx, client, p, language, code, want)
				},
			})
		}
		for _, language := range problem.Languages {
			if code, ok := s.Code[language]; ok {
				add(language, code, false)
			}
		}
		if code, ok := s.Code["typescript"]; ok && s.Code["javascript"] == "" {
			add("javascript", code, true)
		}
	}
	return jobs
}

func checkSolution(ctx context.Context, client *execution.Client, p *problem.Problem, language, code string, want execution.Verdict) (string, error) {
	if want == execution.VerdictTimeLimitExceeded {
		// It must also be too slow with twice the time, or a faster computer would accept it.
		relaxed := *p
		relaxed.Limits.TimeMS *= 2
		p = &relaxed
	}
	r, err := client.RunTests(ctx, p, language, code, p.Tests)
	if err != nil {
		return "", err
	}
	slowest := execution.TestResult{}
	for _, t := range r.Tests {
		if t.TimeMS > slowest.TimeMS {
			slowest = t
		}
	}
	if r.Verdict == want {
		return fmt.Sprintf("%s, slowest test %s took %.1f ms", r.Verdict, slowest.ID, slowest.TimeMS), nil
	}
	message := fmt.Sprintf("got %s, want %s", r.Verdict, want)
	for _, d := range r.Diagnostics {
		message += fmt.Sprintf("\n  line %d: %s", d.Line, d.Message)
	}
	for _, t := range r.Tests {
		if t.Verdict == r.Verdict {
			message += fmt.Sprintf("\n  test %s (%.1f ms)\n  input: %.300s\n  expected: %.300s\n  actual: %.300s\n  %s\n  %s", t.ID, t.TimeMS, t.Input, t.Expected, t.Actual, t.ErrorMessage, t.ErrorTrace)
			break
		}
	}
	return "", errors.New(message)
}

var fence = regexp.MustCompile("(?ms)^```([a-z]+)[^\n]*\n(.*?)^```")

// outputMarker introduces the text block with the output of the programs above it.
const outputMarker = "All four print:"

// example is one program of a lesson and the output that the lesson states for it.
type example struct {
	language, code, output string
	stated                 bool
}

func examples(text string) []example {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var found []example
	first := 0 // the first program without a stated output
	for _, m := range fence.FindAllStringSubmatchIndex(text, -1) {
		language, code := text[m[2]:m[3]], text[m[4]:m[5]]
		if slices.Contains(problem.Languages, language) {
			found = append(found, example{language: language, code: code})
		} else if strings.HasSuffix(strings.TrimSpace(text[:m[0]]), outputMarker) {
			for i := first; i < len(found); i++ {
				found[i].output, found[i].stated = code, true
			}
			first = len(found)
		}
	}
	return found
}

func lessonJobs(client *execution.Client, name, text string) []job {
	var jobs []job
	for i, e := range examples(text) {
		label := fmt.Sprintf("%s / example %d / ", name, i+1)
		jobs = append(jobs, job{label + e.language, func(ctx context.Context) (string, error) {
			return checkSnippet(ctx, client, e)
		}})
		if e.language == "typescript" {
			jobs = append(jobs, job{label + "javascript", func(ctx context.Context) (string, error) {
				stripped, err := stripTypes(ctx, client, e.code)
				if err != nil {
					return "", err
				}
				return checkSnippet(ctx, client, example{"javascript", stripped, e.output, e.stated})
			}})
		}
	}
	return jobs
}

func checkSnippet(ctx context.Context, client *execution.Client, e example) (string, error) {
	if !e.stated {
		return "", fmt.Errorf("the lesson doesn't state the output in a text block after %q", outputMarker)
	}
	r, err := client.RunSnippet(ctx, e.language, e.code)
	if err != nil {
		return "", err
	}
	if r.Status != "ok" {
		return "", fmt.Errorf("got %s\n%s", r.Status, r.Stderr)
	}
	if strings.TrimSpace(r.Stdout) != strings.TrimSpace(e.output) {
		return "", fmt.Errorf("the output differs from the lesson\n  stated: %q\n  actual: %q", e.output, r.Stdout)
	}
	return fmt.Sprintf("printed %.60q in %.1f ms", r.Stdout, r.TimeMS), nil
}

// stripTypes removes the types from TypeScript code with Node's own function, inside the sandbox.
func stripTypes(ctx context.Context, client *execution.Client, code string) (string, error) {
	text, err := json.Marshal(code)
	if err != nil {
		return "", err
	}
	// Syntax that needs generated code, such as an enum, isn't supported by the strip mode.
	r, err := client.RunSnippet(ctx, "javascript", `const { stripTypeScriptTypes } = require("node:module");
const code = `+string(text)+`;
let out;
try { out = stripTypeScriptTypes(code, { mode: "strip" }); }
catch { out = stripTypeScriptTypes(code, { mode: "transform" }); }
process.stdout.write(out);`)
	if err != nil {
		return "", err
	}
	if r.Status != "ok" {
		return "", fmt.Errorf("could not remove the types: %s\n%s", r.Status, r.Stderr)
	}
	return r.Stdout, nil
}
