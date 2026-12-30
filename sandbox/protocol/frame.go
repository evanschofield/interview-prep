package protocol

import (
	"bufio"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Frame types that the runner writes to its stdout, in this order: one compiled frame, then one test frame for each
// input that ran, then done. FrameFailed replaces the rest when the runner itself fails.
const (
	FrameCompiled = "compiled"
	FrameTest     = "test"
	FrameDone     = "done"
	FrameFailed   = "failed"
)

// maxFrameBytes also covers a result that was cut because it was too large, whose printed text remains.
const maxFrameBytes = MaxResultBytes + 1<<20

// ErrFrame means that the runner's output isn't a valid frame, or that its nonce is wrong.
var ErrFrame = errors.New("malformed runner frame")

// WriteFrame writes "<nonce> <type> <length>\n<payload>\n".
func WriteFrame(w io.Writer, nonce, kind string, payload []byte) error {
	head := fmt.Sprintf("%s %s %d\n", nonce, kind, len(payload))
	data := make([]byte, 0, len(head)+len(payload)+1)
	data = append(append(append(data, head...), payload...), '\n')
	_, err := w.Write(data)
	return err
}

// ReadFrame reads one frame and checks its nonce. It returns io.EOF only between frames.
func ReadFrame(r *bufio.Reader, nonce string) (kind string, payload []byte, err error) {
	var line []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			if len(line) == 0 {
				return "", nil, err
			}
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return "", nil, fmt.Errorf("%w: %w", ErrFrame, err)
		}
		if b == '\n' {
			break
		}
		if line = append(line, b); len(line) > 128 {
			return "", nil, ErrFrame
		}
	}
	parts := strings.Split(string(line), " ")
	if len(parts) != 3 || subtle.ConstantTimeCompare([]byte(parts[0]), []byte(nonce)) != 1 {
		return "", nil, ErrFrame
	}
	n, err := strconv.Atoi(parts[2])
	if err != nil || n < 0 || n > maxFrameBytes {
		return "", nil, ErrFrame
	}
	// Reading through a limit grows the buffer with the data, so a false length can't reserve memory.
	payload, err = io.ReadAll(io.LimitReader(r, int64(n)+1))
	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrFrame, err)
	}
	if len(payload) != n+1 || payload[n] != '\n' {
		return "", nil, ErrFrame
	}
	return parts[1], payload[:n], nil
}
