package problem

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// part describes one generated value. Kind decides which other fields it uses.
type part struct {
	Kind string `json:"kind"`
	// Count is the number of items, characters, edges or tree nodes.
	Count int `json:"count"`
	// Min and Max bound integers, interval starts and tree values. Both are included.
	Min int64 `json:"min"`
	Max int64 `json:"max"`
	// Order is random (the default), ascending or descending. For a tree, search makes a binary search tree.
	Order    string `json:"order"`
	Distinct bool   `json:"distinct"`
	Alphabet string `json:"alphabet"`
	// Value is the literal of a value part, and the repeated item of a repeat part.
	Value json.RawMessage `json:"value"`
	Of    *part           `json:"of"`
	Parts []part          `json:"parts"`
	// MaxLength is the longest interval.
	MaxLength int64 `json:"max_length"`
	Nodes     int   `json:"nodes"`
	Connected bool  `json:"connected"`
	// Acyclic points every edge from a lower to a higher node, before any renumbering.
	Acyclic bool `json:"acyclic"`
	// Directed gives a graph one-way edges.
	Directed bool `json:"directed"`
	// MaxWeight adds a weight from MinWeight to MaxWeight to each edge.
	MinWeight int64 `json:"min_weight"`
	MaxWeight int64 `json:"max_weight"`
	// Renumber gives the nodes of a graph random numbers, except the first and the last one.
	// Without it, a sweep in number order solves an acyclic graph at once.
	Renumber bool `json:"renumber"`
	// Shape is random, complete, left or right for a tree, and random or path for a graph.
	Shape string `json:"shape"`
}

// composer builds values from a seed. Stored answers depend on its output, so existing kinds must never change.
type composer struct {
	state uint64
	left  int
}

// compose builds one argument per part.
func compose(raw json.RawMessage) ([]any, error) {
	var p struct {
		Seed uint64 `json:"seed"`
		Args []part `json:"args"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	c := &composer{state: p.Seed, left: maxGenerated}
	out := make([]any, len(p.Args))
	for i, a := range p.Args {
		v, err := c.build(a)
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", i, err)
		}
		out[i] = v
	}
	return out, nil
}

// next is SplitMix64. The standard library doesn't promise the same numbers in every Go version.
func (c *composer) next() uint64 {
	c.state += 0x9e3779b97f4a7c15
	z := c.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// between returns a number from low to high, both included. The slight bias of the remainder doesn't matter for tests.
func (c *composer) between(low, high int64) int64 {
	return low + int64(c.next()%uint64(high-low+1)) //nolint:gosec // checkRange keeps the span far below the limit.
}

func (c *composer) index(n int) int { return int(c.between(0, int64(n)-1)) }

func (c *composer) spend(n int) error {
	if n < 0 || n > c.left {
		return fmt.Errorf("a generated test holds at most %d values", maxGenerated)
	}
	c.left -= n
	return nil
}

func checkRange(low, high int64) error {
	const limit = 1 << 53 // Larger numbers aren't exact in TypeScript.
	if low > high || low < -limit || high > limit {
		return fmt.Errorf("invalid range from %d to %d", low, high)
	}
	return nil
}

func (c *composer) build(p part) (any, error) {
	switch p.Kind {
	case "value":
		if p.Value == nil {
			return nil, errors.New("value is missing")
		}
		return p.Value, c.spend(1)
	case "int":
		if err := checkRange(p.Min, p.Max); err != nil {
			return nil, err
		}
		return c.between(p.Min, p.Max), c.spend(1)
	case "ints":
		return c.ints(p)
	case "string":
		return c.text(p)
	case "list":
		return c.list(p)
	case "repeat":
		if err := c.spend(p.Count); err != nil {
			return nil, err
		}
		return slices.Repeat([]json.RawMessage{p.Value}, p.Count), nil
	case "concat":
		return c.concat(p)
	case "intervals":
		return c.intervals(p)
	case "edges":
		return c.edges(p)
	case "graph":
		return c.graph(p)
	case "tree":
		return c.tree(p)
	}
	return nil, fmt.Errorf("unknown kind %q", p.Kind)
}

func (c *composer) ints(p part) ([]int64, error) {
	if err := errors.Join(checkRange(p.Min, p.Max), c.spend(p.Count)); err != nil {
		return nil, err
	}
	out := make([]int64, 0, p.Count)
	if !p.Distinct {
		for range p.Count {
			out = append(out, c.between(p.Min, p.Max))
		}
		return out, c.sort(out, p.Order)
	}
	span := p.Max - p.Min + 1
	if span < int64(p.Count) {
		return nil, errors.New("the range is too small for distinct values")
	}
	if span <= 2*int64(p.Count) {
		for v := p.Min; v <= p.Max; v++ {
			out = append(out, v)
		}
		shuffle(c, out)
		out = out[:p.Count]
	} else {
		seen := make(map[int64]bool, p.Count)
		for len(out) < p.Count {
			if v := c.between(p.Min, p.Max); !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	return out, c.sort(out, p.Order)
}

func (c *composer) sort(v []int64, order string) error {
	switch order {
	case "", "random":
	case "ascending":
		slices.Sort(v)
	case "descending":
		slices.Sort(v)
		slices.Reverse(v)
	default:
		return fmt.Errorf("unknown order %q", order)
	}
	return nil
}

func shuffle[T any](c *composer, v []T) {
	for i := len(v) - 1; i > 0; i-- {
		j := c.index(i + 1)
		v[i], v[j] = v[j], v[i]
	}
}

func (c *composer) text(p part) (string, error) {
	if p.Alphabet == "" {
		return "", errors.New("alphabet is missing")
	}
	if err := c.spend(p.Count); err != nil {
		return "", err
	}
	letters := []rune(p.Alphabet)
	out := make([]rune, p.Count)
	for i := range out {
		out[i] = letters[c.index(len(letters))]
	}
	return string(out), nil
}

func (c *composer) list(p part) ([]any, error) {
	if p.Of == nil {
		return nil, errors.New("of is missing")
	}
	if err := c.spend(p.Count); err != nil {
		return nil, err
	}
	out := make([]any, p.Count)
	for i := range out {
		v, err := c.build(*p.Of)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// concat joins lists, or strings if every part is a string.
func (c *composer) concat(p part) (any, error) {
	list, text, texts := []json.RawMessage{}, "", 0
	for _, sub := range p.Parts {
		v, err := c.build(sub)
		if err != nil {
			return nil, err
		}
		js, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		var s string
		var items []json.RawMessage
		if json.Unmarshal(js, &s) == nil {
			text += s
			texts++
		} else if json.Unmarshal(js, &items) == nil {
			list = append(list, items...)
		} else {
			return nil, errors.New("concat joins lists or strings")
		}
	}
	if texts == 0 {
		return list, nil
	}
	if texts != len(p.Parts) {
		return nil, errors.New("concat can't mix lists and strings")
	}
	return text, nil
}

func (c *composer) intervals(p part) ([][]int64, error) {
	starts, err := c.ints(part{Count: p.Count, Min: p.Min, Max: p.Max, Order: p.Order, Distinct: p.Distinct})
	if err != nil {
		return nil, err
	}
	if p.MaxLength < 1 || p.MaxLength > 1<<53 {
		return nil, errors.New("max_length must be at least 1")
	}
	out := make([][]int64, len(starts))
	for i, s := range starts {
		out[i] = []int64{s, s + c.between(1, p.MaxLength)}
	}
	return out, nil
}

// edges returns different [from, to] or [from, to, weight] items without loops.
func (c *composer) edges(p part) ([][]int64, error) {
	if err := errors.Join(c.spend(p.Nodes), c.spend(p.Count), checkRange(p.MinWeight, max(p.MaxWeight, p.MinWeight))); err != nil {
		return nil, err
	}
	if p.Shape != "" && p.Shape != "random" && p.Shape != "path" {
		return nil, fmt.Errorf("unknown shape %q", p.Shape)
	}
	path := p.Shape == "path"
	n := int64(p.Nodes)
	// Half of all pairs, so that drawing a new pair stays fast. A tree needs them all when it is tiny.
	if p.Count > 0 && (n < 2 || int64(p.Count) > max(n*(n-1)/4, n-1)) {
		return nil, errors.New("too many edges for the number of nodes")
	}
	if (p.Connected || path) && int64(p.Count) < n-1 {
		return nil, errors.New("a connected graph needs at least nodes - 1 edges")
	}
	seen := make(map[[2]int64]bool, p.Count)
	out := make([][]int64, 0, p.Count)
	add := func(a, b int64) {
		key := [2]int64{min(a, b), max(a, b)}
		if a == b || seen[key] {
			return
		}
		seen[key] = true
		if p.Acyclic {
			a, b = key[0], key[1]
		}
		edge := []int64{a, b}
		if p.MaxWeight > 0 {
			edge = append(edge, c.between(p.MinWeight, p.MaxWeight))
		}
		out = append(out, edge)
	}
	if path {
		for b := int64(1); b < n; b++ {
			add(b-1, b)
		}
	} else if p.Connected {
		for b := int64(1); b < n; b++ {
			add(c.between(0, b-1), b)
		}
	}
	for len(out) < p.Count {
		add(c.between(0, n-1), c.between(0, n-1))
	}
	if p.Renumber && n > 2 {
		names := make([]int64, n)
		for i := range names {
			names[i] = int64(i)
		}
		shuffle(c, names[1:n-1])
		for _, e := range out {
			e[0], e[1] = names[e[0]], names[e[1]]
		}
	}
	shuffle(c, out)
	return out, nil
}

// graph returns adjacency lists.
func (c *composer) graph(p part) ([][]int64, error) {
	p.MinWeight, p.MaxWeight = 0, 0
	edges, err := c.edges(p)
	if err != nil {
		return nil, err
	}
	out := make([][]int64, p.Nodes)
	for i := range out {
		out[i] = []int64{}
	}
	for _, e := range edges {
		out[e[0]] = append(out[e[0]], e[1])
		if !p.Directed && !p.Acyclic {
			out[e[1]] = append(out[e[1]], e[0])
		}
	}
	return out, nil
}

// tree returns a binary tree in level order, without trailing nulls.
func (c *composer) tree(p part) ([]any, error) {
	search := p.Order == "search"
	order := p.Order
	if search {
		order = "ascending"
	}
	values, err := c.ints(part{Count: p.Count, Min: p.Min, Max: p.Max, Order: order, Distinct: p.Distinct || search})
	if err != nil {
		return nil, err
	}
	const none = -1
	left, right := slices.Repeat([]int{none}, p.Count), slices.Repeat([]int{none}, p.Count)
	for i := 1; i < p.Count; i++ {
		switch p.Shape {
		case "left":
			left[i-1] = i
		case "right":
			right[i-1] = i
		case "complete":
			if i%2 == 1 {
				left[i/2] = i
			} else {
				right[i/2-1] = i
			}
		case "", "random":
			// Walk down random sides until there is a free place.
			for at := 0; ; {
				side := left
				if c.index(2) == 1 {
					side = right
				}
				if side[at] == none {
					side[at] = i
					break
				}
				at = side[at]
			}
		default:
			return nil, fmt.Errorf("unknown shape %q", p.Shape)
		}
	}
	if search {
		values = inOrder(left, right, values)
	}
	out := []any{}
	if p.Count == 0 {
		return out, nil
	}
	for queue := []int{0}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		if at == none {
			out = append(out, nil)
			continue
		}
		out = append(out, values[at])
		queue = append(queue, left[at], right[at])
	}
	for len(out) > 0 && out[len(out)-1] == nil {
		out = out[:len(out)-1]
	}
	return out, nil
}

// inOrder gives sorted values to the nodes from left to right. It uses its own stack, because a tree can be one long path.
func inOrder(left, right []int, sorted []int64) []int64 {
	out := make([]int64, len(sorted))
	next, at := 0, 0
	if len(sorted) == 0 {
		at = -1
	}
	for stack := []int{}; at >= 0 || len(stack) > 0; {
		for ; at >= 0; at = left[at] {
			stack = append(stack, at)
		}
		at = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		out[at] = sorted[next]
		next++
		at = right[at]
	}
	return out
}
