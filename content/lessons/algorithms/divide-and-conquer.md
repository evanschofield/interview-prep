---
id: lesson-055
slug: divide-and-conquer
title: Divide and conquer
section: algorithms
order: 16
summary: Split a problem into independent halves, solve each, combine the answers, and read the running time from the recurrence.
minutes: 7
has_code: true
related_lessons: [recursion, merge-sort, quicksort, binary-search, segment-trees, dynamic-programming]
related_problems: []
rapid_fire_topics: [complexity, sorting]
self_check:
  - question: Why aren't the answers of the two halves enough to find the longest run?
    answer: The longest run can cross the middle. Each half must also report its length and the runs at its two ends.
  - question: Solve T(n) = 2T(n/2) + O(1) and T(n) = 2T(n/2) + O(n).
    answer: O(n) and O(n log n). In the first, the leaves dominate the total work. In the second, each of the log n levels costs O(n).
  - question: Why does the wind summary take O(n log n) instead of O(n) if you pass slices of the log?
    answer: Each call then copies its part, so combining costs as much as the part is long. All the calls on one level copy n items, over about log n levels.
  - question: How does divide and conquer differ from dynamic programming?
    answer: Its subproblems don't share work, so there is nothing to cache. Dynamic programming applies when the same subproblem comes up again and again.
---

**Divide and conquer** cuts a problem into smaller problems of the same kind, solves each by [recursion](/learn/recursion), and combines their answers.

Interviewers ask about it because the combine step shows whether you can say precisely what a subproblem must return, and because you should be able to derive the running time, not recite it.

## Intuition

A drone crew may fly only while wind gusts stay at or below 15 km/h. A mast logged one reading every ten minutes, and the crew wants the longest unbroken calm stretch.

Give the first half of the log to one person and the second half to another. Each reports the longest run in their half. That isn't enough: a run can start in one half and end in the other.

So ask each for more: how many readings they had, how long the calm run at their start is, how long the one at their end is, and their best. With those four numbers from each side, you can build the same four numbers for the whole log without seeing it.

## How it works

### Three steps

1. **Divide** the input, usually in the middle.
2. **Conquer** each part by a recursive call. A part small enough to answer directly is the **base case**.
3. **Combine** the answers.

For the wind log, combining takes constant time:

```text
                 size  head  tail  best
left   31 12  9 14 28 11   6   0   1   3
right   8 10 13  9 27 12   6   4   1   4

whole                     12   0   1   5   = left tail 1 + right head 4
```

The head of the whole is the left head, unless the left part is calm throughout, in which case the right head is added. The tail mirrors it. The best is the largest of the left best, the right best and the run across the middle.

A single left-to-right loop solves this problem too, with less code. The summary form pays off when pieces are computed separately, as on several machines, or are stored in a [segment tree](/learn/segment-trees) so that one changed reading updates the answer in O(log n).

### When the combine step does real work

Some combine steps read both parts in full. [Merge sort](/learn/merge-sort) merges two sorted halves in O(n), and the same merge can count the pairs that were out of order. That lesson shows how. The cost of this step decides the running time, as the next table shows.

### Reading the recurrence

A **recurrence** states the cost T(n) in terms of smaller sizes.

| Recurrence | Result | Example |
|---|---|---|
| T(n) = T(n/2) + O(1) | O(log n) | [Binary search](/learn/binary-search), fast powers |
| T(n) = 2T(n/2) + O(1) | O(n) | The wind summary |
| T(n) = 2T(n/2) + O(n) | O(n log n) | Merge sort |
| T(n) = 3T(n/2) + O(n) | O(n^1.585) | Karatsuba multiplication of n-digit numbers |
| T(n) = T(n - 1) + O(n) | O(n²) | [Quicksort](/learn/quicksort) with the worst pivots |

The **master theorem** covers T(n) = a·T(n/b) + Θ(nᵈ) with a ≥ 1, b > 1 and d ≥ 0. Compare d with log_b(a). If d is larger, the top level dominates: Θ(nᵈ). If they are equal, every level costs about the same: Θ(nᵈ log n). If d is smaller, the leaves dominate: Θ(n to the power log_b(a)). It doesn't apply to the last row, which shrinks by subtraction.

## Code

The program summarizes the two halves of the log and the whole of it.

```python
def calm(readings, lo, hi, limit):
    """Summary (size, head, tail, best) of readings[lo:hi]. 0 <= lo <= hi <= len(readings)."""
    if hi - lo <= 1:
        run = 1 if hi > lo and readings[lo] <= limit else 0
        return hi - lo, run, run, run
    mid = (lo + hi) // 2
    return join(calm(readings, lo, mid, limit), calm(readings, mid, hi, limit))


def join(left, right):
    size_a, head_a, tail_a, best_a = left
    size_b, head_b, tail_b, best_b = right
    head = size_a + head_b if head_a == size_a else head_a
    tail = size_b + tail_a if tail_b == size_b else tail_b
    return size_a + size_b, head, tail, max(best_a, best_b, tail_a + head_b)


gusts = [31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12]
print("first half:", *calm(gusts, 0, 6, 15))
print("second half:", *calm(gusts, 6, 12, 15))
print("whole log:", *calm(gusts, 0, 12, 15))
```

```java
public class Main {
    record Run(int size, int head, int tail, int best) {
        @Override
        public String toString() {
            return size + " " + head + " " + tail + " " + best;
        }
    }

    /** Summary of readings[lo, hi). 0 <= lo <= hi <= readings.length. */
    static Run calm(int[] readings, int lo, int hi, int limit) {
        if (hi - lo <= 1) {
            int run = hi > lo && readings[lo] <= limit ? 1 : 0;
            return new Run(hi - lo, run, run, run);
        }
        int mid = (lo + hi) >>> 1;
        return join(calm(readings, lo, mid, limit), calm(readings, mid, hi, limit));
    }

    static Run join(Run a, Run b) {
        int head = a.head() == a.size() ? a.size() + b.head() : a.head();
        int tail = b.tail() == b.size() ? b.size() + a.tail() : b.tail();
        int best = Math.max(Math.max(a.best(), b.best()), a.tail() + b.head());
        return new Run(a.size() + b.size(), head, tail, best);
    }

    public static void main(String[] args) {
        int[] gusts = {31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12};
        System.out.println("first half: " + calm(gusts, 0, 6, 15));
        System.out.println("second half: " + calm(gusts, 6, 12, 15));
        System.out.println("whole log: " + calm(gusts, 0, 12, 15));
    }
}
```

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Run {
    int size, head, tail, best;
};

Run join(Run a, Run b) {
    int head = a.head == a.size ? a.size + b.head : a.head;
    int tail = b.tail == b.size ? b.size + a.tail : b.tail;
    return {a.size + b.size, head, tail, std::max({a.best, b.best, a.tail + b.head})};
}

// Summary of readings[lo, hi). 0 <= lo <= hi <= readings.size().
Run calm(const std::vector<int>& readings, int lo, int hi, int limit) {
    if (hi - lo <= 1) {
        int run = hi > lo && readings[lo] <= limit ? 1 : 0;
        return {hi - lo, run, run, run};
    }
    int mid = lo + (hi - lo) / 2;
    return join(calm(readings, lo, mid, limit), calm(readings, mid, hi, limit));
}

void show(const std::string& label, Run r) {
    std::cout << label << ": " << r.size << ' ' << r.head << ' ' << r.tail << ' ' << r.best << "\n";
}

int main() {
    std::vector<int> gusts{31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12};
    show("first half", calm(gusts, 0, 6, 15));
    show("second half", calm(gusts, 6, 12, 15));
    show("whole log", calm(gusts, 0, 12, 15));
}
```

```typescript
type Run = { size: number; head: number; tail: number; best: number };

function join(a: Run, b: Run): Run {
  return {
    size: a.size + b.size,
    head: a.head === a.size ? a.size + b.head : a.head,
    tail: b.tail === b.size ? b.size + a.tail : b.tail,
    best: Math.max(a.best, b.best, a.tail + b.head),
  };
}

/** Summary of readings[lo, hi). 0 <= lo <= hi <= readings.length. */
function calm(readings: number[], lo: number, hi: number, limit: number): Run {
  if (hi - lo <= 1) {
    const run = hi > lo && readings[lo]! <= limit ? 1 : 0;
    return { size: hi - lo, head: run, tail: run, best: run };
  }
  const mid = Math.floor((lo + hi) / 2);
  return join(calm(readings, lo, mid, limit), calm(readings, mid, hi, limit));
}

function show(label: string, r: Run): void {
  console.log(`${label}: ${r.size} ${r.head} ${r.tail} ${r.best}`);
}

const gusts = [31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12];
show("first half", calm(gusts, 0, 6, 15));
show("second half", calm(gusts, 6, 12, 15));
show("whole log", calm(gusts, 0, 12, 15));
```

All four print:

```text
first half: 6 0 1 3
second half: 6 4 1 4
whole log: 12 0 1 5
```

## Complexity

n is the number of items.

- **Wind summary:** 2n - 1 calls for n ≥ 1, each doing constant work: O(n) time and O(log n) stack. It passes index bounds. If you passed slices, each level would copy n items, and the time would rise to O(n log n).

Halving keeps the depth at about log n. A split that removes one item gives depth n and can overflow the stack.

## Common mistakes

- **Combining only the two best values.** A run that crosses a split is then never seen. Done at every level, this gives 1 instead of 5 for the log.
- **Adding the right head to the left head always.** Only a part that is calm throughout lets the run continue.
- **A split that doesn't shrink.** Check the sizes for two items, where `mid` must leave one on each side.

## When to use it

Use it when the parts are independent and their answers combine cheaply: sorting, counting pairs, searching, or finding the closest two points in a plane in O(n log n).

If the combine step needs to look at everything again in a costly way, return more information from each part, as the wind summary does. If the parts overlap and repeat, cache them: that is [dynamic programming](/learn/dynamic-programming), not divide and conquer.
