package execution

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const (
	maxDiagnostics       = 20
	maxDiagnosticMessage = 2000
	signatureMessage     = "The tests can't call your code. Keep the names, parameters and return type from the starter code."
)

// plainQuotes replaces the typographic quotes that GCC uses in a UTF-8 locale.
var plainQuotes = strings.NewReplacer("\r\n", "\n", "‘", "'", "’", "'")

var (
	// The Python checker, javac and GCC share this form.
	colonError = regexp.MustCompile(`^(?:.*/)?([\w$.+-]+):(\d+)(?::(\d+))?: (?:fatal )?error: (.*)$`)
	requiredBy = regexp.MustCompile(`^solution\.cpp:(\d+):(\d+):\s+(?:required|in 'constexpr')`)
	tscError   = regexp.MustCompile(`^(solution|driver)\.ts\((\d+),(\d+)\): error (TS\d+: .*)$`)
	nodeError  = regexp.MustCompile(`^solution\.js:(\d+)$`)
	caretLine  = regexp.MustCompile(`^\s*\^`)
	javaDetail = regexp.MustCompile(`^\s+(symbol|location|required|found|reason):`)
)

// diagnostics extracts errors on the user's own lines from compiler output.
func diagnostics(language, output string) []Diagnostic {
	var found []Diagnostic
	var elsewhere []string // Errors in the driver or a library, which have no line in the user's code.
	lines := strings.Split(plainQuotes.Replace(output), "\n")
	if language == "javascript" {
		found = nodeDiagnostics(lines)
	}
	var open *Diagnostic  // The last error on a user's line, which following lines can extend.
	var origin Diagnostic // The user's line that led to an error inside a C++ library header.
	for _, text := range lines {
		if m := requiredBy.FindStringSubmatch(text); m != nil {
			origin = Diagnostic{Line: number(m[1]), Column: number(m[2])}
			continue
		}
		file, d := "", Diagnostic{}
		if m := tscError.FindStringSubmatch(text); m != nil {
			file, d = m[1]+".ts", Diagnostic{Line: number(m[2]), Column: number(m[3]), Message: m[4]}
		} else if m := colonError.FindStringSubmatch(text); m != nil {
			file, d = m[1], Diagnostic{Line: number(m[2]), Column: number(m[3]), Message: m[4]}
		}
		if file == "" {
			extend(open, language, text)
			continue
		}
		open = nil
		switch {
		case strings.HasPrefix(file, "driver.") || file == "Driver__.java":
			elsewhere = append(elsewhere, d.Message)
			continue
		case strings.HasPrefix(file, "solution.") || strings.HasSuffix(file, ".java"):
		case origin.Line > 0:
			d.Line, d.Column = origin.Line, origin.Column
		default:
			elsewhere = append(elsewhere, d.Message)
			continue
		}
		origin = Diagnostic{}
		if len(found) < maxDiagnostics {
			found = append(found, d)
			open = &found[len(found)-1]
		}
	}
	if len(found) == 0 {
		message := strings.TrimSpace(output)
		if len(elsewhere) > 0 {
			message = signatureMessage + "\n" + elsewhere[0]
		}
		if message == "" {
			message = "The compiler failed without an explanation."
		}
		found = []Diagnostic{{Message: message}}
	}
	for i := range found {
		if m := found[i].Message; len(m) > maxDiagnosticMessage {
			found[i].Message = strings.ToValidUTF8(m[:maxDiagnosticMessage], "") + "…"
		}
	}
	return found
}

// extend adds a detail line to the previous error, or takes the column from javac's caret.
func extend(d *Diagnostic, language, text string) {
	if d == nil {
		return
	}
	switch {
	case language == "typescript" && strings.HasPrefix(text, "  "):
		d.Message += "\n" + text
	case language == "java" && javaDetail.MatchString(text):
		d.Message += "\n" + strings.TrimSpace(text)
	case language == "java" && d.Column == 0 && caretLine.MatchString(text):
		d.Column = strings.IndexByte(text, '^') + 1
		if d.Line == 1 && d.Column > len(protocol.JavaPreamble) {
			d.Column -= len(protocol.JavaPreamble)
		}
	}
}

// nodeDiagnostics parses "solution.js:<line>", the source line, a caret line and the message.
func nodeDiagnostics(lines []string) []Diagnostic {
	for i, text := range lines {
		m := nodeError.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		d := Diagnostic{Line: number(m[1])}
		for _, next := range lines[i+1:] {
			if d.Column == 0 && caretLine.MatchString(next) {
				d.Column = strings.IndexByte(next, '^') + 1
			}
			if strings.HasPrefix(next, "SyntaxError: ") {
				d.Message = next
				return []Diagnostic{d}
			}
		}
	}
	return nil
}

func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
