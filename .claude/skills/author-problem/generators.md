# Generated tests

Use the `compose` generator for inputs that are too large to write out. The same spec always gives the same input. It works for function problems only.

```yaml
- id: large-random
  visibility: hidden
  purpose: Comparing every pair is too slow
  generator:
    name: compose
    params:
      seed: 1
      args: # one part per parameter
        - { kind: ints, count: 100000, min: 1, max: 1000000000, distinct: true }
        - { kind: value, value: 7 }
  expected: 12
```

| Kind | Fields | Gives |
|---|---|---|
| `value` | `value` | That literal |
| `int` | `min`, `max` | One integer |
| `ints` | `count`, `min`, `max`, `order` (`random`, `ascending`, `descending`), `distinct` | List of integers. Use it for `linked_list` too. |
| `string` | `count`, `alphabet` | Random string |
| `list` | `count`, `of` (a part) | List of parts. A grid is a `list` of `ints`. |
| `repeat` | `count`, `value` | The same item `count` times |
| `concat` | `parts` | Joined lists, or joined strings |
| `intervals` | `count`, `min`, `max`, `max_length`, `order`, `distinct` | `[start, end]` items. The range applies to the start. |
| `edges` | `nodes`, `count`, `connected`, `acyclic`, `shape: path`, `renumber`, `min_weight`, `max_weight` | Different `[from, to]` items, with a weight if `max_weight` is above 0 |
| `graph` | `nodes`, `count`, `connected`, `directed`, `acyclic`, `shape: path`, `renumber` | Adjacency lists |
| `tree` | `count`, `min`, `max`, `shape` (`random`, `complete`, `left`, `right`), `order: search` for a search tree, `distinct` | Binary tree |

One test holds at most 1,000,000 values. A `left` or `right` tree is one long path, which is a good test for recursion depth. Keep it under 1,000 nodes unless the constraints state the depth.

For graphs:

- `acyclic` points every edge from a lower to a higher number.
- `shape: path` first joins node 0 to 1, 1 to 2 and so on, then adds random edges up to `count`.
- `renumber` gives the nodes random numbers, but node 0 and the last node keep theirs. Use it in every large test of a directed graph. Without it, a slow solution that sweeps the nodes in number order can finish at once.

Two useful combinations: `intervals` with `max_length: 1` and `distinct: true` gives a chain of edges `[i, i + 1]`, and `concat` of two `ints` parts with one item each gives a pair with a different range for each side. Maps have no generator.

## Expected answers

Print the input, and work out the answer with a different method from the solution under test:

```bash
go run ./tools/content-check -print content/problems/core/shortest-return.yaml large-no-returns > "$SCRATCH/input.json"
```

A slow, obvious program that runs for a minute is a good second method. If the answer is known by construction, such as a planted match, that is better still.
