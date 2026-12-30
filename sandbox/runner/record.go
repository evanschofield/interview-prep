package main

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

// record is what a driver reports for one test: "<index> <status> <time_us> <length>\n<output>\n".
type record struct {
	status string
	micros int64
	output string
}

var (
	errBadRecord   = errors.New("the program wrote invalid data to the result channel")
	errLargeOutput = errors.New("the returned value is too large")
)

var driverStatuses = []string{protocol.StatusOK, protocol.StatusRuntimeError, protocol.StatusMemoryLimitExceeded}

// parseRecord returns false while the record for the given index is incomplete. User code can write to the same
// descriptor, so everything here is untrusted.
func parseRecord(data []byte, index int) (record, bool, error) {
	end := bytes.IndexByte(data, '\n')
	if end < 0 {
		if len(data) > 128 {
			return record{}, false, errBadRecord
		}
		return record{}, false, nil
	}
	parts := strings.Split(string(data[:min(end, 129)]), " ")
	if end > 128 || len(parts) != 4 || parts[0] != strconv.Itoa(index) || !slices.Contains(driverStatuses, parts[1]) {
		return record{}, false, errBadRecord
	}
	micros, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || micros < 0 {
		return record{}, false, errBadRecord
	}
	length, err := strconv.Atoi(parts[3])
	if err != nil || length < 0 {
		return record{}, false, errBadRecord
	}
	if length > protocol.MaxOutputBytes {
		return record{}, false, errLargeOutput
	}
	body := data[end+1:]
	if len(body) < length+1 {
		return record{}, false, nil
	}
	if len(body) != length+1 || body[length] != '\n' {
		return record{}, false, errBadRecord
	}
	return record{status: parts[1], micros: micros, output: string(body[:length])}, true, nil
}

// capture keeps the start of a stream and counts the rest. With a tail it also keeps the end, where errors are.
type capture struct {
	head, tail []byte
	keepTail   int
	total      int
}

func (c *capture) add(p []byte) {
	c.total += len(p)
	n := min(len(p), protocol.MaxTextBytes-c.keepTail-len(c.head))
	c.head = append(c.head, p[:n]...)
	if c.keepTail > 0 && n < len(p) {
		c.tail = append(c.tail, p[n:]...)
		if extra := len(c.tail) - c.keepTail; extra > 0 {
			c.tail = append(c.tail[:0], c.tail[extra:]...)
		}
	}
}

func (c *capture) truncated() bool { return c.total > len(c.head)+len(c.tail) }

func (c *capture) text() string {
	if c.truncated() && len(c.tail) > 0 {
		return string(c.head) + "\n[...]\n" + string(c.tail)
	}
	return string(c.head) + string(c.tail)
}

func errorBlock(message string) string {
	return fmt.Sprintf("\n%serror 0\n%s\n%s\n\n", protocol.ErrorMark, message, protocol.ErrorMark)
}
