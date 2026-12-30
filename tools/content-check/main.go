// Command content-check validates every content file against its JSON Schema and checks cross-references.
//
// It doesn't run solution code. The sandbox does that.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	dir := flag.String("content", "content", "content directory")
	flag.Parse()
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
