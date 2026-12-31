---
id: lesson-056
slug: dynamic-programming
title: Dynamic programming
section: algorithms
order: 17
summary: Name the state, write the recurrence, and solve each subproblem once, from a cache or from a table, then recover the choices.
minutes: 8
has_code: true
related_lessons: [recursion, greedy, divide-and-conquer, backtracking, binary-search, dynamic-programming-in-two-dimensions]
related_problems: []
rapid_fire_topics: [dynamic-programming]
self_check:
  - question: What two properties make a problem suit dynamic programming?
    answer: An answer is built from answers to smaller problems of the same kind, and the same smaller problems come up repeatedly.
  - question: In a table of ways to reach a total, what changes when you swap the loop over totals with the loop over item sizes?
    answer: With totals outside you count ordered sequences. With sizes outside each mix is counted once.
  - question: Each item may be used at most once and you keep a one-dimensional table. Which way do you loop over the totals, and why?
    answer: From high to low, so that an entry you read still describes the items before this one.
  - question: What do you lose by keeping only the last few entries of the table?
    answer: The way back. You still get the best value, but you can't reconstruct the choices without extra information.
---

**Dynamic programming** solves a problem by solving each distinct smaller problem once and reusing the result. You write the answer for a case in terms of answers for smaller cases.

Interviewers ask about it because it can't be faked from memory: you must define what a table entry means, justify how it follows from others, and state the cost.

## Intuition

A rancher closes a gap with fence panels. The yard sells panels 3, 5 and 7 meters long, for 22, 32 and 44. The gap must be filled exactly, at the lowest price, and panels can't be cut.

Taking the best price per meter first, 7 then 7 then 3, fills 17 meters for 110. But 7 + 5 + 5 costs 108. A [greedy](/learn/greedy) rule commits too early.

Look at the last panel instead. It is 3, 5 or 7 meters long. Whichever it is, the rest must be the cheapest fill of the remaining length. So if you know the best price for 14, 12 and 10 meters, you know it for 17.

## How it works

### Four decisions

1. **State:** `best[L]` is the lowest price that fills exactly L meters.
2. **Recurrence:** `best[L] = min(best[L - size] + price)` over the panels with `size <= L`.
3. **Base case:** `best[0] = 0`. A length that nothing fills stays "impossible".
4. **Order:** increasing L, so that the entries you need are ready.

The answer to the whole problem is one entry, here `best[17]`. Say the four decisions aloud before you write code.

### Top-down or bottom-up

Plain recursion on this recurrence repeats itself: 17 asks for 14 and 12, and both ask for 9, among others. The number of calls grows exponentially with L.

**Memoization** keeps the [recursion](/learn/recursion) and caches each result. It visits only the states you reach, but deep recursion can overflow the stack. **Tabulation** fills an array in order, with no recursion, and often lets you discard old entries. Here `best[L]` needs only the last 7, so a buffer of 8 entries is enough for the price.

### Recovering the choices

Store, for each L, the size of the last panel that achieved the best price. Walk back from the target, subtracting that size each time.

### Variations that interviewers ask about

- **Count the ways.** Add instead of taking a minimum, with `ways[0] = 1`. If the loop over totals is outside, 3 + 5 and 5 + 3 both count. If the loop over sizes is outside, each mix counts once.
- **Each item at most once** (**0/1 knapsack**). Loop over items outside and over totals downward. Going upward would let one item be used again.
- **Choose or skip with a restriction.** Add to the state what the restriction needs, such as whether you used the previous item.
- **Best run ending here.** The largest sum of adjacent items is the best of `end[i] = max(a[i], end[i - 1] + a[i])`, in O(n).
- **Longest increasing subsequence.** Let `len[i]` be the longest one that ends at item i. Checking every earlier item costs O(n²). For O(n log n), keep the smallest tail for each length and use [binary search](/learn/binary-search).

## Code

The program prices the fence with a table and with a cache, counts the layouts of 17 meters, and checks what a heap of single reclaimed panels can close.

```python
from functools import cache

PANELS = [(3, 22), (5, 32), (7, 44)]  # (meters, price)


def cheapest(length, panels):
    """(price, sizes) for an exact fill, or None.

    0 <= length <= 10_000, sizes >= 1, 0 <= prices <= 1_000_000.
    """
    best, last = [0] + [None] * length, [0] * (length + 1)
    for total in range(1, length + 1):
        for size, price in panels:
            if size <= total and best[total - size] is not None:
                candidate = best[total - size] + price
                if best[total] is None or candidate < best[total]:
                    best[total], last[total] = candidate, size
    if best[length] is None:
        return None
    sizes, left = [], length
    while left:
        sizes.append(last[left])
        left -= last[left]
    return best[length], sizes


def cheapest_cached(length, panels):
    """The price alone, top-down. The same ranges, but 0 <= length <= 300.

    Each level uses one or more stack frames; cheapest handles longer fences.
    """
    @cache
    def price_of(total):
        if total == 0:
            return 0
        options = [price_of(total - size) + price
                   for size, price in panels if size <= total]
        return min(options, default=float("inf"))

    result = price_of(length)
    return None if result == float("inf") else result


def layouts(length, sizes, ordered):
    """Ways to fill length, modulo 1_000_000_007. length >= 0, distinct sizes >= 1."""
    ways = [1] + [0] * length
    if ordered:
        steps = [(total, size) for total in range(1, length + 1) for size in sizes]
    else:
        steps = [(total, size) for size in sizes for total in range(1, length + 1)]
    for total, size in steps:
        if size <= total:
            ways[total] = (ways[total] + ways[total - size]) % 1_000_000_007
    return ways[length]


def closes(length, singles):
    """Can some of the panels, each used once, make length? length >= 0, sizes >= 1."""
    reach = [True] + [False] * length
    for size in singles:
        for total in range(length, size - 1, -1):
            reach[total] = reach[total] or reach[total - size]
    return reach[length]


price, sizes = cheapest(17, PANELS)
print("17 m:", price, "with", "+".join(map(str, sizes)))
print("4 m:", cheapest(4, PANELS) or "impossible")
print("cached:", cheapest_cached(17, PANELS))
print("layouts in order:", layouts(17, [3, 5, 7], True))
print("mixes of panels:", layouts(17, [3, 5, 7], False))
for gap in (10, 14):
    print(f"reclaimed 3, 5, 9 close {gap} m:", "yes" if closes(gap, [3, 5, 9]) else "no")
```

```java
import java.util.ArrayList;
import java.util.List;

public class Main {
    record Panel(int size, int price) {}

    record Fill(long price, List<Integer> sizes) {}

    /** An exact fill, or null. 0 <= length <= 10_000, sizes >= 1, 0 <= prices <= 1_000_000. */
    static Fill cheapest(int length, List<Panel> panels) {
        long[] best = new long[length + 1];
        int[] last = new int[length + 1];
        for (int total = 1; total <= length; total++) {
            best[total] = -1; // impossible so far
            for (Panel p : panels) {
                if (p.size() <= total && best[total - p.size()] >= 0) {
                    long candidate = best[total - p.size()] + p.price();
                    if (best[total] < 0 || candidate < best[total]) {
                        best[total] = candidate;
                        last[total] = p.size();
                    }
                }
            }
        }
        if (best[length] < 0) return null;
        List<Integer> sizes = new ArrayList<>();
        for (int left = length; left > 0; left -= last[left]) sizes.add(last[left]);
        return new Fill(best[length], sizes);
    }

    /**
     * The price alone, top-down, or -1. The same ranges, but 0 <= length <= 300.
     * Each level uses one or more stack frames; cheapest handles longer fences.
     */
    static long cheapestCached(int length, List<Panel> panels) {
        return fromCache(length, panels, new Long[length + 1]);
    }

    static long fromCache(int length, List<Panel> panels, Long[] cache) {
        if (length == 0) return 0;
        if (cache[length] != null) return cache[length];
        long best = -1;
        for (Panel p : panels) {
            if (p.size() > length) continue;
            long rest = fromCache(length - p.size(), panels, cache);
            if (rest >= 0 && (best < 0 || rest + p.price() < best)) best = rest + p.price();
        }
        cache[length] = best;
        return best;
    }

    /** Ways to fill length, modulo 1_000_000_007. length >= 0, distinct sizes >= 1. */
    static long layouts(int length, int[] sizes, boolean ordered) {
        long[] ways = new long[length + 1];
        ways[0] = 1;
        int outer = ordered ? length : sizes.length;
        int inner = ordered ? sizes.length : length;
        for (int i = 0; i < outer; i++) {
            for (int j = 0; j < inner; j++) {
                int total = (ordered ? i : j) + 1;
                int size = sizes[ordered ? j : i];
                if (size <= total) ways[total] = (ways[total] + ways[total - size]) % 1_000_000_007;
            }
        }
        return ways[length];
    }

    /** Can some of the panels, each used once, make length? length >= 0, sizes >= 1. */
    static boolean closes(int length, int[] singles) {
        boolean[] reach = new boolean[length + 1];
        reach[0] = true;
        for (int size : singles) {
            for (int total = length; total >= size; total--) reach[total] |= reach[total - size];
        }
        return reach[length];
    }

    public static void main(String[] args) {
        List<Panel> panels = List.of(new Panel(3, 22), new Panel(5, 32), new Panel(7, 44));
        Fill fill = cheapest(17, panels);
        System.out.println("17 m: " + fill.price() + " with "
            + String.join("+", fill.sizes().stream().map(String::valueOf).toList()));
        Fill four = cheapest(4, panels);
        System.out.println("4 m: " + (four == null ? "impossible" : four.price()));
        System.out.println("cached: " + cheapestCached(17, panels));
        int[] sizes = {3, 5, 7};
        System.out.println("layouts in order: " + layouts(17, sizes, true));
        System.out.println("mixes of panels: " + layouts(17, sizes, false));
        for (int gap : new int[] {10, 14}) {
            System.out.println("reclaimed 3, 5, 9 close " + gap + " m: "
                + (closes(gap, new int[] {3, 5, 9}) ? "yes" : "no"));
        }
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <optional>
#include <string>
#include <vector>

struct Panel {
    int size, price;
};

struct Fill {
    long long price;
    std::vector<int> sizes;
};

// An exact fill, or nothing. 0 <= length <= 10'000, sizes >= 1, 0 <= prices <= 1'000'000.
std::optional<Fill> cheapest(int length, const std::vector<Panel>& panels) {
    std::vector<long long> best(length + 1, -1);  // -1 means impossible
    std::vector<int> last(length + 1);
    best[0] = 0;
    for (int total = 1; total <= length; ++total) {
        for (const Panel& p : panels) {
            if (p.size <= total && best[total - p.size] >= 0) {
                long long candidate = best[total - p.size] + p.price;
                if (best[total] < 0 || candidate < best[total]) {
                    best[total] = candidate;
                    last[total] = p.size;
                }
            }
        }
    }
    if (best[length] < 0) return std::nullopt;
    Fill fill{best[length], {}};
    for (int left = length; left > 0; left -= last[left]) fill.sizes.push_back(last[left]);
    return fill;
}

long long from_cache(int length, const std::vector<Panel>& panels,
                     std::vector<std::optional<long long>>& cache) {
    if (length == 0) return 0;
    if (cache[length]) return *cache[length];
    long long best = -1;
    for (const Panel& p : panels) {
        if (p.size > length) continue;
        long long rest = from_cache(length - p.size, panels, cache);
        if (rest >= 0 && (best < 0 || rest + p.price < best)) best = rest + p.price;
    }
    cache[length] = best;
    return best;
}

// The price alone, top-down, or -1. The same ranges, but 0 <= length <= 300.
// Each level uses one or more stack frames; cheapest handles longer fences.
long long cheapest_cached(int length, const std::vector<Panel>& panels) {
    std::vector<std::optional<long long>> cache(length + 1);
    return from_cache(length, panels, cache);
}

// Ways to fill length, modulo 1'000'000'007. length >= 0, distinct sizes >= 1.
long long layouts(int length, const std::vector<int>& sizes, bool ordered) {
    std::vector<long long> ways(length + 1);
    ways[0] = 1;
    int count = static_cast<int>(sizes.size());
    int outer = ordered ? length : count;
    int inner = ordered ? count : length;
    for (int i = 0; i < outer; ++i) {
        for (int j = 0; j < inner; ++j) {
            int total = (ordered ? i : j) + 1;
            int size = sizes[ordered ? j : i];
            if (size <= total) ways[total] = (ways[total] + ways[total - size]) % 1'000'000'007;
        }
    }
    return ways[length];
}

// Can some of the panels, each used once, make length? length >= 0, sizes >= 1.
bool closes(int length, const std::vector<int>& singles) {
    std::vector<bool> reach(length + 1);
    reach[0] = true;
    for (int size : singles) {
        for (int total = length; total >= size; --total) {
            if (reach[total - size]) reach[total] = true;
        }
    }
    return reach[length];
}

int main() {
    std::vector<Panel> panels{{3, 22}, {5, 32}, {7, 44}};
    auto fill = cheapest(17, panels);
    std::cout << "17 m: " << fill->price << " with ";
    for (std::size_t i = 0; i < fill->sizes.size(); ++i) std::cout << (i ? "+" : "") << fill->sizes[i];
    auto four = cheapest(4, panels);
    std::cout << "\n4 m: " << (four ? std::to_string(four->price) : "impossible") << "\n";
    std::cout << "cached: " << cheapest_cached(17, panels) << "\n";
    std::cout << "layouts in order: " << layouts(17, {3, 5, 7}, true) << "\n";
    std::cout << "mixes of panels: " << layouts(17, {3, 5, 7}, false) << "\n";
    for (int gap : {10, 14}) {
        std::cout << "reclaimed 3, 5, 9 close " << gap << " m: "
                  << (closes(gap, {3, 5, 9}) ? "yes" : "no") << "\n";
    }
}
```

```typescript
type Panel = [size: number, price: number];

/** An exact fill, or null. 0 <= length <= 10_000, sizes >= 1, 0 <= prices <= 1_000_000. */
function cheapest(length: number, panels: Panel[]): { price: number; sizes: number[] } | null {
  const best = Array<number>(length + 1).fill(Infinity);
  const last = Array<number>(length + 1).fill(0);
  best[0] = 0;
  for (let total = 1; total <= length; total++) {
    for (const [size, price] of panels) {
      if (size <= total && best[total - size]! + price < best[total]!) {
        best[total] = best[total - size]! + price;
        last[total] = size;
      }
    }
  }
  if (best[length] === Infinity) return null;
  const sizes: number[] = [];
  for (let left = length; left > 0; left -= last[left]!) sizes.push(last[left]!);
  return { price: best[length]!, sizes };
}

/**
 * The price alone, top-down, or Infinity. The same ranges, but 0 <= length <= 300.
 * Each level uses one or more stack frames; cheapest handles longer fences.
 */
function cheapestCached(length: number, panels: Panel[], cache = new Map<number, number>()): number {
  if (length === 0) return 0;
  const known = cache.get(length);
  if (known !== undefined) return known;
  let best = Infinity;
  for (const [size, price] of panels) {
    if (size <= length) best = Math.min(best, cheapestCached(length - size, panels, cache) + price);
  }
  cache.set(length, best);
  return best;
}

/** Ways to fill length, modulo 1_000_000_007. length >= 0, distinct sizes >= 1. */
function layouts(length: number, sizes: number[], ordered: boolean): number {
  const ways = Array<number>(length + 1).fill(0);
  ways[0] = 1;
  const add = (total: number, size: number): void => {
    if (size <= total) ways[total] = (ways[total]! + ways[total - size]!) % 1_000_000_007;
  };
  if (ordered) {
    for (let total = 1; total <= length; total++) for (const size of sizes) add(total, size);
  } else {
    for (const size of sizes) for (let total = 1; total <= length; total++) add(total, size);
  }
  return ways[length]!;
}

/** Can some of the panels, each used once, make length? length >= 0, sizes >= 1. */
function closes(length: number, singles: number[]): boolean {
  const reach = Array<boolean>(length + 1).fill(false);
  reach[0] = true;
  for (const size of singles) {
    for (let total = length; total >= size; total--) {
      if (reach[total - size]) reach[total] = true;
    }
  }
  return reach[length]!;
}

const panels: Panel[] = [[3, 22], [5, 32], [7, 44]];
const fill = cheapest(17, panels)!;
console.log(`17 m: ${fill.price} with ${fill.sizes.join("+")}`);
console.log(`4 m: ${cheapest(4, panels)?.price ?? "impossible"}`);
console.log(`cached: ${cheapestCached(17, panels)}`);
console.log(`layouts in order: ${layouts(17, [3, 5, 7], true)}`);
console.log(`mixes of panels: ${layouts(17, [3, 5, 7], false)}`);
for (const gap of [10, 14]) {
  console.log(`reclaimed 3, 5, 9 close ${gap} m: ${closes(gap, [3, 5, 9]) ? "yes" : "no"}`);
}
```

All four print:

```text
17 m: 108 with 5+5+7
4 m: impossible
cached: 108
layouts in order: 11
mixes of panels: 3
reclaimed 3, 5, 9 close 10 m: no
reclaimed 3, 5, 9 close 14 m: yes
```

Java and C++ keep prices in 64 bits, since 10,000 one-meter panels at 1,000,000 each cost 10 billion. Counts grow exponentially, so the program reduces them modulo a prime. Python's integers wouldn't overflow, but they would grow long and slow.

The cached version has a smaller range because of the stack. CPython limits the recursion depth to 1,000 by default, and in some versions one level of this function counts several times.

## Complexity

L is the target length and k the number of panel sizes or panels.

| Function | Time | Extra space |
|---|---|---|
| `cheapest` | O(kL) | O(L), plus the list of chosen sizes |
| `cheapest_cached` | O(kL) | O(L) for the cache and the stack |
| `layouts` | O(kL) | O(kL) in Python, which builds the list of steps; O(L) in the others |
| `closes` | O(kL) | O(L) |

The general rule is number of states times work per state. Note that O(kL) depends on the **value** L, not on the number of digits needed to write it. This is **pseudo-polynomial** time: fine for 10,000 meters and hopeless for a length near 10¹⁸.

## Common mistakes

- **Using 0 for "impossible".** Unfilled lengths then look free and get built on. Here 17 meters is priced at 96, and the walk back reaches a length with no panel and never ends.
- **Looping upward in the at-most-once version.** It reports that 10 meters can be closed, by using the 5 twice.
- **Swapping the two loops when counting** and reading ordered layouts as mixes.
- **A state that forgets something.** If two situations with the same state have different futures, the recurrence is wrong.
- **Caching with a key that omits an argument** that changes between calls.

## When to use it

Look for "the fewest", "the most", "how many ways" or "is it possible", with choices made one after another and a small set of situations. Start from the brute-force recursion and ask what its arguments are. They are your state.

Use greedy instead when you can prove a choice, and [divide and conquer](/learn/divide-and-conquer) when the parts don't repeat. Two inputs, such as two strings, usually need a state with [two indices](/learn/dynamic-programming-in-two-dimensions).
