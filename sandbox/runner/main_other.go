//go:build !linux

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "the runner only works inside a sandbox container")
	os.Exit(1)
}
