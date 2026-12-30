package problem

import (
	"encoding/json"
	"fmt"
)

// maxGenerated bounds generator output so a content mistake can't exhaust memory.
const maxGenerated = 1_000_000

type generator func(params json.RawMessage) ([]any, error)

var generators = map[string]generator{
	"compose":          compose,
	"distinct-strings": distinctStrings,
}

// Generate builds the arguments for a generated test. The same spec always gives the same arguments.
func Generate(spec GeneratorSpec) ([]json.RawMessage, error) {
	g, ok := generators[spec.Name]
	if !ok {
		return nil, fmt.Errorf("unknown generator %q", spec.Name)
	}
	values, err := g(spec.Params)
	if err != nil {
		return nil, fmt.Errorf("generator %s: %w", spec.Name, err)
	}
	args := make([]json.RawMessage, len(values))
	for i, v := range values {
		if args[i], err = json.Marshal(v); err != nil {
			return nil, err
		}
	}
	return args, nil
}

// distinctStrings returns one list: prefix0, prefix1 and so on, optionally ending with a repeat of prefix0.
func distinctStrings(raw json.RawMessage) ([]any, error) {
	var p struct {
		Count       int    `json:"count"`
		Prefix      string `json:"prefix"`
		RepeatFirst bool   `json:"repeat_first"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if p.Count < 1 || p.Count > maxGenerated {
		return nil, fmt.Errorf("count must be from 1 to %d", maxGenerated)
	}
	items := make([]string, 0, p.Count+1)
	for i := range p.Count {
		items = append(items, fmt.Sprintf("%s%d", p.Prefix, i))
	}
	if p.RepeatFirst {
		items = append(items, items[0])
	}
	return []any{items}, nil
}
