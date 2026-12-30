package protocol

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	var b bytes.Buffer
	for _, payload := range []string{"", "a\nb", strings.Repeat("x", 100_000)} {
		if err := WriteFrame(&b, "n1", FrameTest, []byte(payload)); err != nil {
			t.Fatal(err)
		}
	}
	r := bufio.NewReader(&b)
	for _, want := range []int{0, 3, 100_000} {
		kind, payload, err := ReadFrame(r, "n1")
		if err != nil || kind != FrameTest || len(payload) != want {
			t.Fatalf("got %s with %d bytes, %v", kind, len(payload), err)
		}
	}
	if _, _, err := ReadFrame(r, "n1"); !errors.Is(err, io.EOF) {
		t.Fatalf("error = %v, want EOF", err)
	}
}

func TestReadFrameRejects(t *testing.T) {
	for name, in := range map[string]string{
		"wrong nonce":     "n2 test 1\na\n",
		"no nonce":        "test 1\na\n",
		"negative length": "n1 test -1\na\n",
		"huge length":     "n1 test 99999999999\na\n",
		"short payload":   "n1 test 5\na\n",
		"no terminator":   "n1 test 1\nab",
		"endless header":  strings.Repeat("a", 1000),
		"cut header":      "n1 te",
	} {
		if _, _, err := ReadFrame(bufio.NewReader(strings.NewReader(in)), "n1"); !errors.Is(err, ErrFrame) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

func TestValidate(t *testing.T) {
	valid := func() Request {
		return Request{Language: "python", Driver: "d", Inputs: []string{""}, Limits: Limits{TimeMS: 1000, MemoryMB: 256}}
	}
	if err := valid().Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Request){
		"language":        func(r *Request) { r.Language = "bash" },
		"source":          func(r *Request) { r.Source = strings.Repeat("a", MaxSourceBytes+1) },
		"driver":          func(r *Request) { r.Driver = strings.Repeat("a", MaxDriverBytes+1) },
		"no inputs":       func(r *Request) { r.Inputs = nil },
		"many inputs":     func(r *Request) { r.Inputs = make([]string, MaxInputs+1) },
		"large inputs":    func(r *Request) { r.Inputs = []string{strings.Repeat("a", MaxInputBytes), "a"} },
		"snippet inputs":  func(r *Request) { r.Driver = ""; r.Inputs = []string{"a"} },
		"time too low":    func(r *Request) { r.Limits.TimeMS = 99 },
		"time too high":   func(r *Request) { r.Limits.TimeMS = MaxTimeMS + 1 },
		"memory too low":  func(r *Request) { r.Limits.MemoryMB = 63 },
		"memory too high": func(r *Request) { r.Limits.MemoryMB = MaxMemoryMB + 1 },
	} {
		r := valid()
		change(&r)
		if r.Validate() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
