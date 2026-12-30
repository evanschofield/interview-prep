package problem

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Pair is one entry of a decoded map.
type Pair struct{ Key, Value any }

// Decode parses the codec text that a driver returned for a value of type t.
//
// Integers and floats become json.Number, nullable values can be nil, lists, trees and graphs become []any,
// and maps become []Pair. An integer keeps its text even if it has a fraction or is out of range,
// because a program can return such a value and the user needs to see it.
func Decode(t Type, encoded string) (any, error) {
	d := decoder{text: encoded}
	v, err := d.value(t)
	if err != nil {
		return nil, err
	}
	return v, d.end()
}

// DecodeCalls parses the output of a class test. Each void call gives nil.
func DecodeCalls(sig Signature, calls []Call, encoded string) ([]any, error) {
	d := decoder{text: encoded}
	out := make([]any, len(calls))
	for i, c := range calls {
		index := methodIndex(sig, c.Method)
		if index < 0 {
			return nil, fmt.Errorf("unknown method %q", c.Method)
		}
		if sig.Methods[index].Returns.Kind == KindVoid {
			continue
		}
		v, err := d.value(sig.Methods[index].Returns)
		if err != nil {
			return nil, fmt.Errorf("call %d: %w", i, err)
		}
		out[i] = v
	}
	return out, d.end()
}

// DecodeJSON converts a JSON value from a problem file to the same form as Decode.
func DecodeJSON(t Type, raw json.RawMessage) (any, error) {
	encoded, err := Encode(t, raw)
	if err != nil {
		return nil, err
	}
	return Decode(t, encoded)
}

var errTruncated = errors.New("the encoded value ends early")

type decoder struct {
	text string
	pos  int
}

func (d *decoder) end() error {
	if d.pos < len(d.text) {
		return errors.New("unexpected data after the encoded value")
	}
	return nil
}

func (d *decoder) token() (string, error) {
	if d.pos >= len(d.text) {
		return "", errTruncated
	}
	rest := d.text[d.pos:]
	end := strings.IndexByte(rest, ' ')
	if end < 0 {
		end = len(rest)
	}
	d.pos += end + 1
	return rest[:end], nil
}

func (d *decoder) number() (json.Number, error) {
	token, err := d.token()
	if err != nil {
		return "", err
	}
	if _, err := strconv.ParseFloat(token, 64); err != nil && !errors.Is(err, strconv.ErrRange) {
		return "", fmt.Errorf("%.40q isn't a number", token)
	}
	return json.Number(token), nil
}

func (d *decoder) flag() (bool, error) {
	token, err := d.token()
	if err != nil {
		return false, err
	}
	if token != "0" && token != "1" {
		return false, fmt.Errorf("%.40q isn't 0 or 1", token)
	}
	return token == "1", nil
}

func (d *decoder) count() (int, error) {
	token, err := d.token()
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(token)
	// Every item takes at least two bytes, so a larger count is a lie that must not reserve memory.
	if err != nil || n < 0 || n > len(d.text) {
		return 0, fmt.Errorf("%.40q isn't a valid count", token)
	}
	return n, nil
}

func (d *decoder) string() (string, error) {
	rest := d.text[min(d.pos, len(d.text)):]
	colon := strings.IndexByte(rest, ':')
	if colon < 0 {
		return "", errTruncated
	}
	n, err := strconv.Atoi(rest[:colon])
	if err != nil || n < 0 || n > len(rest)-colon-1 {
		return "", errors.New("invalid string length")
	}
	end := colon + 1 + n
	if end < len(rest) && rest[end] != ' ' {
		return "", errors.New("invalid string length")
	}
	d.pos += end + 1
	return rest[colon+1 : end], nil
}

func (d *decoder) value(t Type) (any, error) {
	switch t.Kind {
	case KindInt, KindLong, KindFloat:
		return d.number()
	case KindBool:
		return d.flag()
	case KindString:
		return d.string()
	case KindNullable:
		present, err := d.flag()
		if err != nil || !present {
			return nil, err
		}
		return d.value(*t.Of)
	case KindList:
		n, err := d.count()
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, n)
		for range n {
			v, err := d.value(*t.Of)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case KindMap:
		n, err := d.count()
		if err != nil {
			return nil, err
		}
		out := make([]Pair, 0, n)
		for range n {
			key, err := d.value(*t.Key)
			if err != nil {
				return nil, err
			}
			value, err := d.value(*t.Value)
			if err != nil {
				return nil, err
			}
			out = append(out, Pair{key, value})
		}
		return out, nil
	case KindLinkedList:
		return d.value(intList)
	case KindBinaryTree:
		return d.value(nullableInts)
	case KindGraph:
		return d.value(adjacency)
	default:
		return nil, fmt.Errorf("type %q can't hold a value", t.Kind)
	}
}

// Format renders a decoded value for display. The text is also valid JSON input for a custom test,
// except for nan and inf, which JSON can't express. It stops soon after limit bytes and marks the cut.
func Format(v any, limit int) string {
	f := formatter{limit: limit}
	f.value(v)
	return f.finish()
}

type formatter struct {
	b     strings.Builder
	limit int
}

func (f *formatter) full() bool { return f.b.Len() >= f.limit }

func (f *formatter) finish() string {
	s := f.b.String()
	if len(s) <= f.limit {
		return s
	}
	return strings.ToValidUTF8(s[:f.limit], "") + "… (shortened)"
}

func (f *formatter) list(n int, item func(i int)) {
	f.b.WriteByte('[')
	for i := 0; i < n && !f.full(); i++ {
		if i > 0 {
			f.b.WriteString(", ")
		}
		item(i)
	}
	f.b.WriteByte(']')
}

func (f *formatter) value(v any) {
	switch x := v.(type) {
	case nil:
		f.b.WriteString("null")
	case bool:
		f.b.WriteString(strconv.FormatBool(x))
	case json.Number:
		f.b.WriteString(formatNumber(x))
	case string:
		if len(x) > f.limit {
			x = strings.ToValidUTF8(x[:f.limit], "")
			f.b.WriteString(jsonString(x))
			f.b.WriteByte(' ') // Pushes the length over the limit so that the cut is marked.
			return
		}
		f.b.WriteString(jsonString(x))
	case []any:
		f.list(len(x), func(i int) { f.value(x[i]) })
	case []Pair:
		f.list(len(x), func(i int) { f.value([]any{x[i].Key, x[i].Value}) })
	default:
		fmt.Fprint(&f.b, x)
	}
}

// formatNumber gives a number the same text no matter which language wrote it.
func formatNumber(n json.Number) string {
	text := n.String()
	if _, err := strconv.ParseInt(text, 10, 64); err == nil {
		return text
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return text
	}
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	if text := strconv.FormatFloat(f, 'f', -1, 64); len(text) <= 24 {
		return text
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// FormatInput renders the input of a test: one "name = value" line per parameter, or one line per call.
func FormatInput(sig Signature, t Test, limit int) (string, error) {
	f := formatter{limit: limit}
	arguments := func(list []Param, args []json.RawMessage, separator string, named bool) error {
		if len(args) != len(list) {
			return fmt.Errorf("got %d arguments, want %d", len(args), len(list))
		}
		for i, p := range list {
			v, err := DecodeJSON(p.Type, args[i])
			if err != nil {
				return err
			}
			if i > 0 {
				f.b.WriteString(separator)
			}
			if named {
				f.b.WriteString(p.Name + " = ")
			}
			f.value(v)
		}
		return nil
	}
	if sig.Kind != "class" {
		args := t.Args
		if t.Generator != nil {
			var err error
			if args, err = Generate(*t.Generator); err != nil {
				return "", err
			}
		}
		err := arguments(sig.Params, args, "\n", true)
		return f.finish(), err
	}
	f.b.WriteString(sig.Name + "(")
	if err := arguments(sig.Constructor, t.ConstructorArgs, ", ", false); err != nil {
		return "", err
	}
	f.b.WriteByte(')')
	for _, c := range t.Calls {
		if f.full() {
			break
		}
		index := methodIndex(sig, c.Method)
		if index < 0 {
			return "", fmt.Errorf("unknown method %q", c.Method)
		}
		f.b.WriteString("\n" + c.Method + "(")
		if err := arguments(sig.Methods[index].Params, c.Args, ", ", false); err != nil {
			return "", err
		}
		f.b.WriteByte(')')
	}
	return f.finish(), nil
}

// ExpectedValue decodes the expected output of a test: one value, or one value per call of a class test.
// The boolean is false when the test is a custom input without an expected output.
func ExpectedValue(sig Signature, t Test) (any, bool, error) {
	if sig.Kind != "class" {
		if len(t.Expected) == 0 {
			return nil, false, nil
		}
		v, err := DecodeJSON(sig.Returns, t.Expected)
		return v, err == nil, err
	}
	out := make([]any, len(t.Calls))
	for i, c := range t.Calls {
		if len(c.Expected) == 0 {
			return nil, false, nil
		}
		index := methodIndex(sig, c.Method)
		if index < 0 {
			return nil, false, fmt.Errorf("unknown method %q", c.Method)
		}
		if sig.Methods[index].Returns.Kind == KindVoid {
			continue
		}
		v, err := DecodeJSON(sig.Methods[index].Returns, c.Expected)
		if err != nil {
			return nil, false, fmt.Errorf("call %d: %w", i, err)
		}
		out[i] = v
	}
	return out, true, nil
}

// ParseCustomInput parses the JSON text of a custom test.
//
// For a function it is the argument list, as in [[1, 2], 3]. For a class it is the constructor arguments followed by
// the calls, as in [[2, 10], ["hold", 0, 1], ["heldCount", 5]]. The returned error is safe to show the user.
func ParseCustomInput(sig Signature, id, text string) (Test, error) {
	t := Test{ID: id, Visibility: "custom"}
	var items []json.RawMessage
	dec := json.NewDecoder(bytes.NewReader([]byte(text)))
	if err := dec.Decode(&items); err != nil || dec.More() {
		return t, errors.New("the input must be a JSON array")
	}
	if sig.Kind != "class" {
		t.Args = items
		if items == nil {
			t.Args = []json.RawMessage{}
		}
		_, err := EncodeInput(sig, t)
		return t, err
	}
	if len(items) == 0 {
		return t, errors.New("the first item must be the list of constructor arguments")
	}
	if err := json.Unmarshal(items[0], &t.ConstructorArgs); err != nil {
		return t, errors.New("the first item must be the list of constructor arguments")
	}
	t.Calls = []Call{}
	for i, item := range items[1:] {
		var parts []json.RawMessage
		var method string
		if err := json.Unmarshal(item, &parts); err != nil || len(parts) == 0 || json.Unmarshal(parts[0], &method) != nil {
			return t, fmt.Errorf("call %d must look like [\"method\", argument, ...]", i+1)
		}
		t.Calls = append(t.Calls, Call{Method: method, Args: parts[1:]})
	}
	_, err := EncodeInput(sig, t)
	return t, err
}
