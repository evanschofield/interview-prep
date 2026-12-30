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

// Encode converts a JSON value of type t to the token codec in docs/reference/driver-protocol.md.
// It returns an error when the value doesn't match the type.
func Encode(t Type, raw json.RawMessage) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", fmt.Errorf("decode value: %w", err)
	}
	var tokens []string
	if err := encode(t, v, &tokens); err != nil {
		return "", err
	}
	return strings.Join(tokens, " "), nil
}

// EncodeArgs encodes one value per parameter, in order.
func EncodeArgs(params []Param, args []json.RawMessage) (string, error) {
	if len(args) != len(params) {
		return "", fmt.Errorf("got %d arguments, want %d", len(args), len(params))
	}
	parts := make([]string, 0, len(args))
	for i, p := range params {
		s, err := Encode(p.Type, args[i])
		if err != nil {
			return "", fmt.Errorf("argument %q: %w", p.Name, err)
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " "), nil
}

var (
	intList      = Type{Kind: KindList, Of: &Type{Kind: KindInt}}
	nullableInts = Type{Kind: KindList, Of: &Type{Kind: KindNullable, Of: &Type{Kind: KindInt}}}
	adjacency    = Type{Kind: KindList, Of: &intList}
)

func encode(t Type, v any, out *[]string) error {
	switch t.Kind {
	case KindInt, KindLong:
		return encodeInteger(t.Kind, v, out)
	case KindFloat:
		n, ok := v.(json.Number)
		if !ok {
			return mismatch(t, v)
		}
		f, err := n.Float64()
		if err != nil {
			return fmt.Errorf("float %s: %w", n, err)
		}
		*out = append(*out, strconv.FormatFloat(f, 'g', -1, 64))
	case KindBool:
		b, ok := v.(bool)
		if !ok {
			return mismatch(t, v)
		}
		if b {
			*out = append(*out, "1")
		} else {
			*out = append(*out, "0")
		}
	case KindString:
		s, ok := v.(string)
		if !ok {
			return mismatch(t, v)
		}
		*out = append(*out, strconv.Itoa(len(s))+":"+s)
	case KindNullable:
		if v == nil {
			*out = append(*out, "0")
			return nil
		}
		*out = append(*out, "1")
		return encode(*t.Of, v, out)
	case KindList:
		items, ok := v.([]any)
		if !ok {
			return mismatch(t, v)
		}
		*out = append(*out, strconv.Itoa(len(items)))
		for i, item := range items {
			if err := encode(*t.Of, item, out); err != nil {
				return fmt.Errorf("item %d: %w", i, err)
			}
		}
	case KindMap:
		return encodeMap(t, v, out)
	case KindLinkedList:
		return encode(intList, v, out)
	case KindBinaryTree:
		if err := checkTree(v); err != nil {
			return err
		}
		return encode(nullableInts, v, out)
	case KindGraph:
		if err := checkGraph(v); err != nil {
			return err
		}
		return encode(adjacency, v, out)
	default:
		return fmt.Errorf("type %q can't hold a value", t.Kind)
	}
	return nil
}

func encodeInteger(kind Kind, v any, out *[]string) error {
	var text string
	switch n := v.(type) {
	case json.Number:
		text = n.String()
	case string:
		if kind != KindLong {
			return mismatch(Type{Kind: kind}, v)
		}
		text = n
	default:
		return mismatch(Type{Kind: kind}, v)
	}
	i, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return fmt.Errorf("integer %q: %w", text, err)
	}
	if kind == KindInt && (i < math.MinInt32 || i > math.MaxInt32) {
		return fmt.Errorf("%d doesn't fit in int; use long", i)
	}
	*out = append(*out, strconv.FormatInt(i, 10))
	return nil
}

func encodeMap(t Type, v any, out *[]string) error {
	pairs, ok := v.([]any)
	if !ok {
		return mismatch(t, v)
	}
	*out = append(*out, strconv.Itoa(len(pairs)))
	seen := make(map[string]bool, len(pairs))
	for i, p := range pairs {
		pair, ok := p.([]any)
		if !ok || len(pair) != 2 {
			return fmt.Errorf("map entry %d must be a [key, value] pair", i)
		}
		var key []string
		if err := encode(*t.Key, pair[0], &key); err != nil {
			return fmt.Errorf("map key %d: %w", i, err)
		}
		if seen[key[0]] {
			return fmt.Errorf("map key %s is repeated", key[0])
		}
		seen[key[0]] = true
		*out = append(*out, key[0])
		if err := encode(*t.Value, pair[1], out); err != nil {
			return fmt.Errorf("map value %d: %w", i, err)
		}
	}
	return nil
}

// checkTree rejects level-order lists that name a child of a missing parent or end in null.
func checkTree(v any) error {
	items, ok := v.([]any)
	if !ok {
		return mismatch(Type{Kind: KindBinaryTree}, v)
	}
	if len(items) == 0 {
		return nil
	}
	if items[0] == nil || items[len(items)-1] == nil {
		return errors.New("tree must not start or end with null")
	}
	slots := 1
	for i, item := range items {
		if slots == 0 {
			return fmt.Errorf("tree value %d has no parent", i)
		}
		slots--
		if item != nil {
			slots += 2
		}
	}
	return nil
}

func checkGraph(v any) error {
	nodes, ok := v.([]any)
	if !ok {
		return mismatch(Type{Kind: KindGraph}, v)
	}
	for i, n := range nodes {
		neighbors, ok := n.([]any)
		if !ok {
			return fmt.Errorf("graph node %d must be a list", i)
		}
		for _, x := range neighbors {
			num, ok := x.(json.Number)
			if !ok {
				return fmt.Errorf("graph node %d has a non-integer neighbor", i)
			}
			if j, err := num.Int64(); err != nil || j < 0 || j >= int64(len(nodes)) {
				return fmt.Errorf("graph node %d has an unknown neighbor %s", i, num)
			}
		}
	}
	return nil
}

func mismatch(t Type, v any) error {
	return fmt.Errorf("value of type %T doesn't match %s", v, t.Kind)
}
