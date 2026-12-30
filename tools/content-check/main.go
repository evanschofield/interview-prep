// Command content-check validates every content file against its JSON Schema and checks cross-references.
//
// It doesn't run solution code. The sandbox does that.
//
//	content-check -print content/problems/core/shortest-return.yaml large-no-returns
//
// prints the arguments of one test as JSON, so that an author can work out the answer of a generated test separately.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/goccy/go-yaml"

	"github.com/evanschofield/interview-prep/internal/problem"
)

func main() {
	dir := flag.String("content", "content", "content directory")
	printFile := flag.String("print", "", "print the arguments of the test named by the first argument, from this problem file")
	flag.Parse()
	if *printFile != "" {
		if err := printArgs(os.Stdout, *printFile, flag.Arg(0)); err != nil {
			fmt.Fprintln(os.Stderr, "content-check:", err)
			os.Exit(2)
		}
		return
	}
	report, err := checkContent(os.DirFS(*dir))
	if err != nil {
		fmt.Fprintln(os.Stderr, "content-check:", err)
		os.Exit(2)
	}
	for _, p := range report.Problems {
		fmt.Fprintln(os.Stderr, p)
	}
	fmt.Printf("%d problems, %d lessons, %d rapid fire questions, %d design prompts: %d errors\n",
		report.Counts["problem"], report.Counts["lesson"], report.Counts["rapid-fire"], report.Counts["system-design"], len(report.Problems))
	if len(report.Problems) > 0 {
		os.Exit(1)
	}
}

// printArgs writes the arguments of one test as a JSON array.
func printArgs(out io.Writer, file, id string) error {
	data, err := os.ReadFile(file) //nolint:gosec // The developer chooses the file.
	if err != nil {
		return err
	}
	js, err := yaml.YAMLToJSON(data)
	if err != nil {
		return err
	}
	var p problem.Problem
	if err := json.Unmarshal(js, &p); err != nil {
		return err
	}
	for _, t := range p.Tests {
		if t.ID != id {
			continue
		}
		args := t.Args
		if t.Generator != nil {
			if args, err = problem.Generate(*t.Generator); err != nil {
				return err
			}
		}
		return json.NewEncoder(out).Encode(args)
	}
	return fmt.Errorf("%s has no test %q", file, id)
}
