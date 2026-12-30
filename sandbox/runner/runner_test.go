package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

func TestParseRecord(t *testing.T) {
	tests := []struct {
		in   string
		done bool
		err  error
	}{
		{"2 ok 15 3\na b\n", true, nil},
		{"2 ok 15 0\n\n", true, nil},
		{"2 ok 15 3\na", false, nil},
		{"2 ok", false, nil},
		{"1 ok 15 1\na\n", false, errBadRecord},
		{"2 accepted 15 1\na\n", false, errBadRecord},
		{"2 ok -1 1\na\n", false, errBadRecord},
		{"2 ok 1 -1\n\n", false, errBadRecord},
		{"2 ok 1 1\na\n3 ok 1 1\na\n", false, errBadRecord},
		{"2 ok 1 1\nab", false, errBadRecord},
		{"2 ok 1 999999999\n", false, errLargeOutput},
		{strings.Repeat("x", 200), false, errBadRecord},
	}
	for _, tt := range tests {
		rec, done, err := parseRecord([]byte(tt.in), 2)
		if done != tt.done || !errors.Is(err, tt.err) {
			t.Errorf("%.20q: got %+v, %v, %v", tt.in, rec, done, err)
		}
	}
}

func TestCaptureKeepsBothEnds(t *testing.T) {
	c := capture{keepTail: 100}
	for range 100 {
		c.add([]byte(strings.Repeat("a", 1000)))
	}
	c.add([]byte("the end"))
	if text := c.text(); !c.truncated() || len(text) > protocol.MaxTextBytes+10 || !strings.HasPrefix(text, "aaa") || !strings.HasSuffix(text, "athe end") {
		t.Errorf("got %d bytes", len(text))
	}
	short := capture{keepTail: 100}
	short.add([]byte("short"))
	if short.truncated() || short.text() != "short" {
		t.Errorf("got %q", short.text())
	}
}

func TestJavaFileName(t *testing.T) {
	for source, want := range map[string]string{
		"class Solution {}": "Solution.java",
		"public class SeatHolds { public static class Node {} }":     "SeatHolds.java",
		"class Solution {\n  public static final class Node {}\n}":   "Solution.java",
		"import x.y;\npublic final class Trie {\n public class N {}": "Trie.java",
	} {
		p, err := newPlan(protocol.Header{Language: "java", Source: source, Driver: "d"})
		if err != nil || p.files[want] != protocol.JavaPreamble+source {
			t.Errorf("%q: files %v, %v", source, p.files, err)
		}
	}
	if _, err := newPlan(protocol.Header{Language: "cobol"}); err == nil {
		t.Error("unknown language was accepted")
	}
}

func TestTextForTheUser(t *testing.T) {
	in := "/work/solution.py:3 file:///work/out/solution.js:4 " + workDir + "/out/x"
	if got := cleanPaths(in); got != "solution.py:3 solution.js:4 x" {
		t.Errorf("got %q", got)
	}
	if got := errorBlock("m"); got != "\n\x1eerror 0\nm\n\x1e\n\n" {
		t.Errorf("got %q", got)
	}
}
