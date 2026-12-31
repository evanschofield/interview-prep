---
id: lesson-046
slug: prefix-sums
title: Prefix sums
section: algorithms
order: 7
summary: Answer range totals in constant time, count stretches with a given total, apply many range updates and sum rectangles.
minutes: 7
has_code: true
related_lessons: [arrays, hash-tables, sliding-window]
related_problems: [canal-lock-handovers, night-guard-scanner]
rapid_fire_topics: [arrays-and-strings, hash-tables]
self_check:
  - question: Why does the prefix array have n + 1 entries, starting with 0?
    answer: P[i] is the total of the first i items, so the range from l up to but not including r is P[r] - P[l], even when l is 0. No special case is needed.
  - question: When counting stretches with total k, why must the map start with a count of 1 for the sum 0?
    answer: That entry stands for the empty prefix. Without it, stretches that begin at the first item are missed.
  - question: You add v to every item from l to r inclusive, for many such updates, and read the array once at the end. What do you do?
    answer: Keep a difference array. Add v at l and subtract v at r + 1 for each update, then take a running sum. The cost is O(n + q) for q updates.
  - question: What does it take to read the sum of a rectangle from a two-dimensional prefix table?
    answer: Four lookups. Take the big corner rectangle, subtract the strip above and the strip to the left, and add back their overlap, which was subtracted twice.
---

A **prefix sum** is the total of everything from the start of a sequence up to a point. Store all of them once, and the total of any stretch is one subtraction.

Interviewers ask about prefix sums because the idea extends in several directions: counting stretches with a hash map, updating ranges and summing rectangles.

## Intuition

A book's contents page lists the page on which each chapter starts. To learn how long chapters 4 to 6 are together, you don't count their pages. You subtract the start of chapter 4 from the start of chapter 7.

## How it works

### Range totals

Let `P[i]` be the total of the first `i` items, so `P[0] = 0`. The total of the items from `l` up to but not including `r` is `P[r] - P[l]`.

The program follows one bike-share station. Each number is the net change in one hour: returns minus rentals.

```text
change:       +3   -2   -4   +5   +1   -3
P:        0    3    1   -3    2    3    0
```

Hours 1 to 3, the slice from 1 to 4, change the count by `P[4] - P[1] = 2 - 3 = -1`.

### Counting stretches with a given total

How many stretches leave the station exactly where they started, with a total of 0? A stretch from `l` to `r` has total k when `P[l] = P[r] - k`. So walk once, and at each `r` look up how many earlier prefixes had the value `P[r] - k`. A hash map from prefix value to count does this. Record the current prefix after the lookup.

This works with negative numbers, where a [sliding window](/learn/sliding-window) doesn't. Variations store something else under each prefix:

- The **first index** of each value gives the longest stretch with total k.
- The **remainder** of the prefix modulo m counts stretches divisible by m. In Java, C++ and TypeScript, `%` can return a negative remainder, so use `((p % m) + m) % m`.

### Difference arrays

The reverse problem: many updates to ranges, and then one reading. A service van adds `v` bikes to every station from `l` to `r`. Instead of touching each station, write `+v` at `l` and `-v` at `r + 1`. A running sum of these marks gives every station's total.

```text
add 4 to stations 1..3        0  +4   0   0  -4
add 2 to stations 2..4        0   0  +2   0   0   (end mark past the array)
running sum                   0   4   6   6   2
```

Make the array one longer than the data, so that `r + 1` always exists. If you must read between updates, use a **Fenwick tree**, a compact array of partial sums, which does both in O(log n).

### Two dimensions

For a grid, let `S[r][c]` be the total of the first `r` rows and `c` columns:

```text
S[r+1][c+1] = grid[r][c] + S[r][c+1] + S[r+1][c] - S[r][c]
```

The last term corrects for the overlap of the two strips. A rectangle from row `r1` to `r2` and column `c1` to `c2`, inclusive, is then:

```text
S[r2+1][c2+1] - S[r1][c2+1] - S[r2+1][c1] + S[r1][c1]
```

The same idea works for any operation that you can undo. Exclusive or has prefixes, and products do if there are no zeros. A maximum doesn't: the maximum of a longer prefix doesn't tell you the maximum of what remains.

## Code

```python
from collections import Counter
from itertools import accumulate


def prefix(values):
    """P[i] is the total of the first i values."""
    return list(accumulate(values, initial=0))


def count_stretches(values, k):
    """Counts the non-empty stretches with total k. k can be any integer."""
    seen, total, count = Counter({0: 1}), 0, 0
    for value in values:
        total += value
        count += seen[total - k]
        seen[total] += 1
    return count


def apply_visits(stations, visits):
    """Each visit (l, r, v) adds v to stations l through r. 0 <= l <= r < stations."""
    diff = [0] * (stations + 1)
    for l, r, v in visits:
        diff[l] += v
        diff[r + 1] -= v
    return list(accumulate(diff[:stations]))


def table(grid):
    """grid has at least one row, and all rows have the same length."""
    s = [[0] * (len(grid[0]) + 1) for _ in range(len(grid) + 1)]
    for r, row in enumerate(grid):
        for c, value in enumerate(row):
            s[r + 1][c + 1] = value + s[r][c + 1] + s[r + 1][c] - s[r][c]
    return s


def rectangle(s, r1, c1, r2, c2):
    """0 <= r1 <= r2 < rows and 0 <= c1 <= c2 < cols."""
    return s[r2 + 1][c2 + 1] - s[r1][c2 + 1] - s[r2 + 1][c1] + s[r1][c1]


change = [3, -2, -4, 5, 1, -3]
p = prefix(change)
print("prefix sums:", *p)
print("change in hours 1 to 3:", p[4] - p[1])
print("stretches with no net change:", count_stretches(change, 0))
print("bikes added per station:", *apply_visits(5, [(1, 3, 4), (2, 4, 2), (0, 0, 7)]))
blocks = [[2, 7, 1, 4], [5, 0, 3, 2], [6, 1, 8, 3]]
print("bikes in the north-east blocks:", rectangle(table(blocks), 0, 2, 1, 3))
```

```java
import java.util.HashMap;

public class Main {
    /** p[i] is the total of the first i values. */
    static long[] prefix(int[] values) {
        long[] p = new long[values.length + 1];
        for (int i = 0; i < values.length; i++) p[i + 1] = p[i] + values[i];
        return p;
    }

    /** Counts the non-empty stretches with total k, which can be any value. */
    static long countStretches(int[] values, long k) {
        var seen = new HashMap<Long, Integer>();
        seen.put(0L, 1);
        long total = 0, count = 0;
        for (int value : values) {
            total += value;
            count += seen.getOrDefault(total - k, 0);
            seen.merge(total, 1, Integer::sum);
        }
        return count;
    }

    /** Each visit {l, r, v} adds v to stations l through r. 0 <= l <= r < stations. */
    static long[] applyVisits(int stations, int[][] visits) {
        long[] diff = new long[stations + 1];
        for (int[] visit : visits) {
            diff[visit[0]] += visit[2];
            diff[visit[1] + 1] -= visit[2];
        }
        long[] result = new long[stations];
        long running = 0;
        for (int i = 0; i < stations; i++) result[i] = running += diff[i];
        return result;
    }

    /** grid has at least one row, and all rows have the same length. */
    static long[][] table(int[][] grid) {
        long[][] s = new long[grid.length + 1][grid[0].length + 1];
        for (int r = 0; r < grid.length; r++)
            for (int c = 0; c < grid[0].length; c++)
                s[r + 1][c + 1] = grid[r][c] + s[r][c + 1] + s[r + 1][c] - s[r][c];
        return s;
    }

    /** 0 <= r1 <= r2 < rows and 0 <= c1 <= c2 < cols. */
    static long rectangle(long[][] s, int r1, int c1, int r2, int c2) {
        return s[r2 + 1][c2 + 1] - s[r1][c2 + 1] - s[r2 + 1][c1] + s[r1][c1];
    }

    static String join(String label, long[] values) {
        var line = new StringBuilder(label);
        for (long value : values) line.append(' ').append(value);
        return line.toString();
    }

    public static void main(String[] args) {
        int[] change = {3, -2, -4, 5, 1, -3};
        long[] p = prefix(change);
        System.out.println(join("prefix sums:", p));
        System.out.println("change in hours 1 to 3: " + (p[4] - p[1]));
        System.out.println("stretches with no net change: " + countStretches(change, 0));
        int[][] visits = {{1, 3, 4}, {2, 4, 2}, {0, 0, 7}};
        System.out.println(join("bikes added per station:", applyVisits(5, visits)));
        int[][] blocks = {{2, 7, 1, 4}, {5, 0, 3, 2}, {6, 1, 8, 3}};
        System.out.println("bikes in the north-east blocks: " + rectangle(table(blocks), 0, 2, 1, 3));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <string>
#include <unordered_map>
#include <vector>

using Grid = std::vector<std::vector<long long>>;

struct Visit {
    int l, r, v;
};

// p[i] is the total of the first i values.
std::vector<long long> prefix(const std::vector<int>& values) {
    std::vector<long long> p{0};
    for (int value : values) p.push_back(p.back() + value);
    return p;
}

// Counts the non-empty stretches with total k, which can be any value.
long long count_stretches(const std::vector<int>& values, long long k) {
    std::unordered_map<long long, int> seen{{0, 1}};
    long long total = 0, count = 0;
    for (int value : values) {
        total += value;
        if (auto it = seen.find(total - k); it != seen.end()) count += it->second;
        ++seen[total];
    }
    return count;
}

// Each visit adds v to stations l through r. 0 <= l <= r < stations.
std::vector<long long> apply_visits(int stations, const std::vector<Visit>& visits) {
    std::vector<long long> diff(stations + 1);
    for (auto [l, r, v] : visits) {
        diff[l] += v;
        diff[r + 1] -= v;
    }
    diff.pop_back();
    for (std::size_t i = 1; i < diff.size(); ++i) diff[i] += diff[i - 1];
    return diff;
}

// grid has at least one row, and all rows have the same length.
Grid table(const Grid& grid) {
    Grid s(grid.size() + 1, std::vector<long long>(grid[0].size() + 1));
    for (std::size_t r = 0; r < grid.size(); ++r)
        for (std::size_t c = 0; c < grid[0].size(); ++c)
            s[r + 1][c + 1] = grid[r][c] + s[r][c + 1] + s[r + 1][c] - s[r][c];
    return s;
}

// 0 <= r1 <= r2 < rows and 0 <= c1 <= c2 < cols.
long long rectangle(const Grid& s, int r1, int c1, int r2, int c2) {
    return s[r2 + 1][c2 + 1] - s[r1][c2 + 1] - s[r2 + 1][c1] + s[r1][c1];
}

void show(const std::string& label, const std::vector<long long>& values) {
    std::cout << label;
    for (long long value : values) std::cout << ' ' << value;
    std::cout << "\n";
}

int main() {
    std::vector<int> change{3, -2, -4, 5, 1, -3};
    auto p = prefix(change);
    show("prefix sums:", p);
    std::cout << "change in hours 1 to 3: " << p[4] - p[1] << "\n";
    std::cout << "stretches with no net change: " << count_stretches(change, 0) << "\n";
    show("bikes added per station:", apply_visits(5, {{1, 3, 4}, {2, 4, 2}, {0, 0, 7}}));
    Grid blocks{{2, 7, 1, 4}, {5, 0, 3, 2}, {6, 1, 8, 3}};
    std::cout << "bikes in the north-east blocks: " << rectangle(table(blocks), 0, 2, 1, 3) << "\n";
}
```

```typescript
/** p[i] is the total of the first i values. */
function prefix(values: number[]): number[] {
  const p = [0];
  for (const value of values) p.push(p[p.length - 1]! + value);
  return p;
}

/** Counts the non-empty stretches with total k, which can be any value. */
function countStretches(values: number[], k: number): number {
  const seen = new Map<number, number>([[0, 1]]);
  let total = 0;
  let count = 0;
  for (const value of values) {
    total += value;
    count += seen.get(total - k) ?? 0;
    seen.set(total, (seen.get(total) ?? 0) + 1);
  }
  return count;
}

/** Each visit [l, r, v] adds v to stations l through r. 0 <= l <= r < stations. */
function applyVisits(stations: number, visits: [number, number, number][]): number[] {
  const diff = Array<number>(stations + 1).fill(0);
  for (const [l, r, v] of visits) {
    diff[l]! += v;
    diff[r + 1]! -= v;
  }
  let running = 0;
  return diff.slice(0, stations).map((mark) => (running += mark));
}

/** grid has at least one row, and all rows have the same length. */
function table(grid: number[][]): number[][] {
  const s = Array.from({ length: grid.length + 1 }, () => Array<number>(grid[0]!.length + 1).fill(0));
  grid.forEach((row, r) =>
    row.forEach((value, c) => {
      s[r + 1]![c + 1] = value + s[r]![c + 1]! + s[r + 1]![c]! - s[r]![c]!;
    }),
  );
  return s;
}

/** 0 <= r1 <= r2 < rows and 0 <= c1 <= c2 < cols. */
function rectangle(s: number[][], r1: number, c1: number, r2: number, c2: number): number {
  return s[r2 + 1]![c2 + 1]! - s[r1]![c2 + 1]! - s[r2 + 1]![c1]! + s[r1]![c1]!;
}

const change = [3, -2, -4, 5, 1, -3];
const p = prefix(change);
console.log(`prefix sums: ${p.join(" ")}`);
console.log(`change in hours 1 to 3: ${p[4]! - p[1]!}`);
console.log(`stretches with no net change: ${countStretches(change, 0)}`);
console.log(`bikes added per station: ${applyVisits(5, [[1, 3, 4], [2, 4, 2], [0, 0, 7]]).join(" ")}`);
const blocks = [[2, 7, 1, 4], [5, 0, 3, 2], [6, 1, 8, 3]];
console.log(`bikes in the north-east blocks: ${rectangle(table(blocks), 0, 2, 1, 3)}`);
```

All four print:

```text
prefix sums: 0 3 1 -3 2 3 0
change in hours 1 to 3: -1
stretches with no net change: 2
bikes added per station: 7 4 6 6 2
bikes in the north-east blocks: 10
```

The first row of the grid is north, and the last column is east.

## Complexity

| Task | Build | Each query or update | Extra space |
|---|---|---|---|
| Range totals | O(n) | O(1) per query | O(n) |
| Counting stretches | | O(n) expected for the whole pass | O(n) map entries |
| Difference array | O(n + q) for q updates | O(1) per update | O(n) |
| Rectangle totals | O(rows × cols) | O(1) per query | O(rows × cols) |

**Why.** Each prefix or table cell is computed from earlier ones with a fixed number of operations. A query reads two entries, or four. The counting pass does one lookup and one insertion per item, which are O(1) on average in a hash map and can degrade with many collisions.

Without the table, q queries cost O(qn). With it they cost O(n + q). Changing one original item invalidates every later prefix, which costs O(n) to repair.

## Common mistakes

- **Mixing up inclusive and exclusive ends.** Fix one convention, and test the range that starts at 0 and the range that is one item long.
- **Recording the prefix before the lookup.** For k = 0, every position then counts its own empty stretch.
- **Overflow.** Totals outgrow the item type, so store them in a 64-bit integer. In TypeScript, numbers are exact integers only up to 2⁵³ - 1.
- **An empty grid.** The code reads `grid[0]`, so check for no rows first.

## When to use it

Use prefix sums when the data stays fixed and you ask about many ranges, or when a question about stretches involves exact totals or negative numbers. Use a difference array when updates come first and reading comes last.

Choose a sliding window for non-negative data with a limit, which needs no extra memory, and a Fenwick tree or segment tree when updates and queries alternate.
