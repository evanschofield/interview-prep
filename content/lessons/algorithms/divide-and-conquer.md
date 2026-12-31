---
id: lesson-055
slug: divide-and-conquer
title: Divide and conquer
section: algorithms
order: 16
summary: Split a problem into independent halves, solve each, combine the answers, and read the running time from the recurrence.
minutes: 8
has_code: true
related_lessons: [recursion, merge-sort, quicksort, binary-search, segment-trees, dynamic-programming]
related_problems: []
rapid_fire_topics: [complexity, sorting]
self_check:
  - question: Why aren't the answers of the two halves enough to find the longest run?
    answer: The longest run can cross the middle. Each half must also report its length and the runs at its two ends.
  - question: Solve T(n) = 2T(n/2) + O(1) and T(n) = 2T(n/2) + O(n).
    answer: O(n) and O(n log n). In the first, the leaves dominate the total work. In the second, each of the log n levels costs O(n).
  - question: While merging to count inversions, how many do you add when you take an item from the right half?
    answer: The number of items still waiting in the left half, since each of them is larger and stood before it.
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

An **inversion** is a pair of items that stand in the wrong order. A bakery hands out numbered tickets, and each inversion in the order of service is a pair of customers served out of turn. Checking all pairs costs O(n²).

[Merge sort](/learn/merge-sort) counts them for free. After sorting and counting each half, merge them. When the next item comes from the right half, it is smaller than every item still waiting on the left, and it stood after all of them. Add that many at once. Equal numbers aren't inversions, so take from the left on a tie.

The same pattern, sort while you answer, counts pairs with other conditions, such as "earlier and more than twice as large", with a separate counting pass before each merge.

### Reading the recurrence

A **recurrence** states the cost T(n) in terms of smaller sizes.

| Recurrence | Result | Example |
|---|---|---|
| T(n) = T(n/2) + O(1) | O(log n) | [Binary search](/learn/binary-search), fast powers |
| T(n) = 2T(n/2) + O(1) | O(n) | The wind summary |
| T(n) = 2T(n/2) + O(n) | O(n log n) | Merge sort |
| T(n) = 3T(n/2) + O(n) | O(n^1.585) | Karatsuba multiplication |
| T(n) = T(n - 1) + O(n) | O(n²) | [Quicksort](/learn/quicksort) with the worst pivots |

The **master theorem** covers T(n) = a·T(n/b) + Θ(nᵈ) with a ≥ 1, b > 1 and d ≥ 0. Compare d with log_b(a). If d is larger, the top level dominates: Θ(nᵈ). If they are equal, every level costs about the same: Θ(nᵈ log n). If d is smaller, the leaves dominate: Θ(n to the power log_b(a)). It doesn't apply to the last row, which shrinks by subtraction.

## Code

The program summarizes the two halves and the whole log, then counts the customers served out of turn. One ticket number appears twice because the roll was changed.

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


def sort_and_count(items):
    """Returns (sorted copy, inversions)."""
    if len(items) <= 1:
        return list(items), 0
    mid = len(items) // 2
    left, in_left = sort_and_count(items[:mid])
    right, in_right = sort_and_count(items[mid:])
    merged, count, i, j = [], in_left + in_right, 0, 0
    while i < len(left) and j < len(right):
        if left[i] <= right[j]:
            merged.append(left[i])
            i += 1
        else:
            merged.append(right[j])
            j += 1
            count += len(left) - i
    return merged + left[i:] + right[j:], count


gusts = [31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12]
print("first half:", *calm(gusts, 0, 6, 15))
print("second half:", *calm(gusts, 6, 12, 15))
print("whole log:", *calm(gusts, 0, 12, 15))
print("served out of turn:", sort_and_count([6, 4, 1, 7, 3, 5, 3])[1])
```

```java
import java.util.Arrays;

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

    /** Sorts items[lo, hi) and returns its inversions. spare is as long as items. */
    static long sortAndCount(int[] items, int[] spare, int lo, int hi) {
        if (hi - lo <= 1) return 0;
        int mid = (lo + hi) >>> 1;
        long count = sortAndCount(items, spare, lo, mid) + sortAndCount(items, spare, mid, hi);
        System.arraycopy(items, lo, spare, lo, hi - lo);
        int i = lo, j = mid, out = lo;
        while (i < mid && j < hi) {
            if (spare[i] <= spare[j]) {
                items[out++] = spare[i++];
            } else {
                items[out++] = spare[j++];
                count += mid - i;
            }
        }
        while (i < mid) items[out++] = spare[i++];
        while (j < hi) items[out++] = spare[j++];
        return count;
    }

    static long inversions(int[] items) {
        return sortAndCount(items.clone(), new int[items.length], 0, items.length);
    }

    public static void main(String[] args) {
        int[] gusts = {31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12};
        System.out.println("first half: " + calm(gusts, 0, 6, 15));
        System.out.println("second half: " + calm(gusts, 6, 12, 15));
        System.out.println("whole log: " + calm(gusts, 0, 12, 15));
        System.out.println("served out of turn: " + inversions(new int[] {6, 4, 1, 7, 3, 5, 3}));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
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

// Sorts items[lo, hi) and returns its inversions. spare is as long as items.
long long sort_and_count(std::vector<int>& items, std::vector<int>& spare, int lo, int hi) {
    if (hi - lo <= 1) return 0;
    int mid = lo + (hi - lo) / 2;
    long long count = sort_and_count(items, spare, lo, mid);
    count += sort_and_count(items, spare, mid, hi);
    std::copy(items.begin() + lo, items.begin() + hi, spare.begin() + lo);
    int i = lo, j = mid, out = lo;
    while (i < mid && j < hi) {
        if (spare[i] <= spare[j]) {
            items[out++] = spare[i++];
        } else {
            items[out++] = spare[j++];
            count += mid - i;
        }
    }
    while (i < mid) items[out++] = spare[i++];
    while (j < hi) items[out++] = spare[j++];
    return count;
}

long long inversions(std::vector<int> items) {
    std::vector<int> spare(items.size());
    return sort_and_count(items, spare, 0, static_cast<int>(items.size()));
}

void show(const std::string& label, Run r) {
    std::cout << label << ": " << r.size << ' ' << r.head << ' ' << r.tail << ' ' << r.best << "\n";
}

int main() {
    std::vector<int> gusts{31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12};
    show("first half", calm(gusts, 0, 6, 15));
    show("second half", calm(gusts, 6, 12, 15));
    show("whole log", calm(gusts, 0, 12, 15));
    std::cout << "served out of turn: " << inversions({6, 4, 1, 7, 3, 5, 3}) << "\n";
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

/** Returns a sorted copy and the number of inversions. */
function sortAndCount(items: number[]): [number[], number] {
  if (items.length <= 1) return [[...items], 0];
  const mid = Math.floor(items.length / 2);
  const [left, inLeft] = sortAndCount(items.slice(0, mid));
  const [right, inRight] = sortAndCount(items.slice(mid));
  const merged: number[] = [];
  let count = inLeft + inRight;
  let i = 0;
  let j = 0;
  while (i < left.length && j < right.length) {
    if (left[i]! <= right[j]!) {
      merged.push(left[i++]!);
    } else {
      merged.push(right[j++]!);
      count += left.length - i;
    }
  }
  while (i < left.length) merged.push(left[i++]!);
  while (j < right.length) merged.push(right[j++]!);
  return [merged, count];
}

function show(label: string, r: Run): void {
  console.log(`${label}: ${r.size} ${r.head} ${r.tail} ${r.best}`);
}

const gusts = [31, 12, 9, 14, 28, 11, 8, 10, 13, 9, 27, 12];
show("first half", calm(gusts, 0, 6, 15));
show("second half", calm(gusts, 6, 12, 15));
show("whole log", calm(gusts, 0, 12, 15));
console.log(`served out of turn: ${sortAndCount([6, 4, 1, 7, 3, 5, 3])[1]}`);
```

All four print:

```text
first half: 6 0 1 3
second half: 6 4 1 4
whole log: 12 0 1 5
served out of turn: 12
```

A list of n items can hold n(n - 1)/2 inversions, which no longer fits 32 bits from n = 65,537 on. So Java and C++ count in a 64-bit integer.

## Complexity

n is the number of items.

- **Wind summary:** 2n - 1 calls for n ≥ 1, each doing constant work: O(n) time and O(log n) stack. It passes index bounds. If you passed slices, each level would copy n items, and the time would rise to O(n log n).
- **Counting inversions:** about log n levels, each merging n items in total: O(n log n) time in every case. The extra space is O(n) for the copies or the spare array, plus O(log n) stack. The Python and TypeScript versions allocate O(n log n) over the run but hold only O(n) at once.

Halving keeps the depth at about log n. A split that removes one item gives depth n and can overflow the stack.

## Common mistakes

- **Combining only the two best values.** A run that crosses a split is then never seen. Done at every level, this gives 1 instead of 5 for the log.
- **Adding the right head to the left head always.** Only a part that is calm throughout lets the run continue.
- **Counting one inversion per item taken from the right.** Each one passes every item left waiting, and here you would get 10 instead of 12.
- **Taking from the right on a tie.** The two tickets with number 3 then count as a pair, giving 13 instead of 12.
- **A split that doesn't shrink.** Check the sizes for two items, where `mid` must leave one on each side.

## When to use it

Use it when the parts are independent and their answers combine cheaply: sorting, counting pairs, searching, or finding the closest two points in a plane in O(n log n).

If the combine step needs to look at everything again in a costly way, return more information from each part, as the wind summary does. If the parts overlap and repeat, cache them: that is [dynamic programming](/learn/dynamic-programming), not divide and conquer.
