---
id: lesson-042
slug: quicksort
title: Quicksort
section: algorithms
order: 3
summary: Sort in place by partitioning around a pivot, survive equal keys and bad pivots, and select the k-th item without sorting.
minutes: 9
has_code: true
visualization: quicksort-partition
related_lessons: [simple-sorts, merge-sort, recursion, complexity-analysis]
related_problems: []
rapid_fire_topics: [sorting, complexity]
self_check:
  - question: Why does Lomuto partitioning take quadratic time when all keys are equal, even with a random pivot?
    answer: Every key compares the same way with the pivot, so all of them land on one side. Each partition removes only the pivot, whichever position it came from.
  - question: How do you keep the call stack at O(log n) even when the pivots are bad?
    answer: Recurse into the smaller part and loop on the larger one. Each recursive call then gets at most half of the current range.
  - question: Why is quickselect faster than sorting when you need one order statistic?
    answer: After a partition it continues only in the part that contains position k. With random pivots the expected work is O(n), a shrinking series, though the worst case stays O(n²).
  - question: Does the C++ standard promise that std::sort is stable?
    answer: No. It promises O(n log n) comparisons. Use std::stable_sort when equal items must keep their order.
---

**Quicksort** picks one item as the **pivot**, moves smaller items before it and larger items after it, and then sorts those two parts.

Interviewers ask about it because it's short to describe and full of consequences: the pivot, equal keys, the worst case and the stack depth all change how it behaves. Its partition step also solves "find the k-th largest".

## Intuition

A seed bank has a tray of envelopes to put in order of harvest year. Pull one out. Move every older envelope to its left and every newer one to its right. The envelope you pulled now stands in its final place, and the two groups can be sorted separately, without ever being compared with each other.

## How it works

### Partitioning

**Lomuto partitioning** takes one item as the pivot and scans once, keeping the smaller items at the front. It is easy to write. **Hoare partitioning** moves two pointers inward and swaps pairs that are on the wrong sides. It usually swaps less, but its boundaries are easier to get wrong. Its pointers must also stop on keys equal to the pivot and swap them. That spreads equal keys over both sides.

The step-through figure shows Lomuto with the last value as the pivot, and values equal to it go left. The program below takes the middle value and sends equal ones right.

**Three-way partitioning** makes three groups: smaller, equal and larger. During the scan the range looks like this:

```text
| smaller | equal | not seen yet | larger |
lo        lt      i              gt       hi
```

Look at the item at `i`. If it is smaller than the pivot, swap it to `lt` and advance `lt` and `i`. If it is larger, move `gt` down and swap the item there, then look at `i` again, because the arrival hasn't been seen. If it is equal, advance `i`.

The equal group is finished. With many duplicate keys, that removes a large part of the range at once, and a range of identical keys is done after one pass.

### Choosing the pivot

The best pivot splits the range in half. Taking the first or last item fails badly on sorted input, which is common. Lomuto moves the chosen pivot to the end of the range before it scans. A **random** pivot makes a long run of bad splits unlikely for every input with distinct keys. The median of the first, middle and last items is cheaper, but someone who knows the rule can build an input that defeats it.

The programs below take the middle item, so that all four languages do the same steps. It handles sorted input well, but it is also a fixed rule: on the 2,000 items `0, 1, ..., 999, 999, ..., 1, 0`, the three-way sort below compares 1,001,000 items with a pivot.

### Stack depth

A chain of bad splits can nest n calls, which can overflow the stack on large inputs. Recurse into the smaller part and continue with the larger part in a loop. Each recursive call gets at most half, so the depth stays O(log n). The running time doesn't change.

### Quickselect

To find the item that would be at position k after sorting, partition once and keep only the part that contains k. If k falls in the equal group, the pivot is the answer.

In a list of n items counting from 0, the k-th largest is at position n - k. After quickselect for that position, the top k are the items from there to the end, in no particular order, in expected O(n) time with random pivots.

## Code

The program sorts with Lomuto and with three-way partitioning, and counts how many items are compared with a pivot. It then selects the median.

```python
def lomuto(a, lo, hi, stats):
    """Sorts a[lo:hi] with Lomuto partitioning. 0 <= lo <= hi <= len(a)."""
    while hi - lo > 1:
        mid = lo + (hi - lo) // 2
        a[mid], a[hi - 1] = a[hi - 1], a[mid]
        pivot, store = a[hi - 1], lo
        for i in range(lo, hi - 1):
            stats[0] += 1
            if a[i] < pivot:
                a[store], a[i] = a[i], a[store]
                store += 1
        a[store], a[hi - 1] = a[hi - 1], a[store]
        if store - lo < hi - store - 1:
            lomuto(a, lo, store, stats)
            lo = store + 1
        else:
            lomuto(a, store + 1, hi, stats)
            hi = store


def partition3(a, lo, hi, stats):
    """Returns lt and gt: a[lt:gt] holds the items equal to the pivot. 0 <= lo < hi <= len(a)."""
    pivot = a[lo + (hi - lo) // 2]
    lt, i, gt = lo, lo, hi
    while i < gt:
        stats[0] += 1
        if a[i] < pivot:
            a[lt], a[i] = a[i], a[lt]
            lt, i = lt + 1, i + 1
        elif a[i] > pivot:
            gt -= 1
            a[gt], a[i] = a[i], a[gt]
        else:
            i += 1
    return lt, gt


def quicksort(a, lo, hi, stats):
    """Sorts a[lo:hi]. 0 <= lo <= hi <= len(a)."""
    while hi - lo > 1:
        lt, gt = partition3(a, lo, hi, stats)
        if lt - lo < hi - gt:
            quicksort(a, lo, lt, stats)
            lo = gt
        else:
            quicksort(a, gt, hi, stats)
            hi = lt


def select(a, k):
    """Returns the item at position k of the sorted list. 0 <= k < len(a). Reorders a."""
    lo, hi = 0, len(a)
    while True:
        lt, gt = partition3(a, lo, hi, [0])
        if k < lt:
            hi = lt
        elif k >= gt:
            lo = gt
        else:
            return a[k]


def compare(label, values):
    for name, sort in (("Lomuto", lomuto), ("three-way", quicksort)):
        a, stats = list(values), [0]
        sort(a, 0, len(a), stats)
        assert a == sorted(values)
        print(f"{label}, {name}: {stats[0]}")


compare("1000 equal keys", [7] * 1000)
compare("1000 keys, 5 distinct", [i * 3 % 5 for i in range(1000)])
waits = [42, 7, 19, 3, 88, 19, 54, 11, 30]
print("median wait:", select(list(waits), len(waits) // 2))
```

```java
import java.util.Arrays;

public class Main {
    static long compared;

    static void swap(int[] a, int i, int j) {
        int held = a[i];
        a[i] = a[j];
        a[j] = held;
    }

    /** Sorts a[lo, hi) with Lomuto partitioning. 0 <= lo <= hi <= a.length. */
    static void lomuto(int[] a, int lo, int hi) {
        while (hi - lo > 1) {
            swap(a, lo + (hi - lo) / 2, hi - 1);
            int pivot = a[hi - 1], store = lo;
            for (int i = lo; i < hi - 1; i++) {
                compared++;
                if (a[i] < pivot) swap(a, store++, i);
            }
            swap(a, store, hi - 1);
            if (store - lo < hi - store - 1) {
                lomuto(a, lo, store);
                lo = store + 1;
            } else {
                lomuto(a, store + 1, hi);
                hi = store;
            }
        }
    }

    /** Returns {lt, gt}: a[lt, gt) holds the items equal to the pivot. 0 <= lo < hi <= a.length. */
    static int[] partition3(int[] a, int lo, int hi) {
        int pivot = a[lo + (hi - lo) / 2];
        int lt = lo, i = lo, gt = hi;
        while (i < gt) {
            compared++;
            if (a[i] < pivot) swap(a, lt++, i++);
            else if (a[i] > pivot) swap(a, --gt, i);
            else i++;
        }
        return new int[] {lt, gt};
    }

    /** Sorts a[lo, hi). 0 <= lo <= hi <= a.length. */
    static void quicksort(int[] a, int lo, int hi) {
        while (hi - lo > 1) {
            int[] equal = partition3(a, lo, hi);
            if (equal[0] - lo < hi - equal[1]) {
                quicksort(a, lo, equal[0]);
                lo = equal[1];
            } else {
                quicksort(a, equal[1], hi);
                hi = equal[0];
            }
        }
    }

    /** Returns the item at position k of the sorted array. 0 <= k < a.length. Reorders a. */
    static int select(int[] a, int k) {
        int lo = 0, hi = a.length;
        while (true) {
            int[] equal = partition3(a, lo, hi);
            if (k < equal[0]) hi = equal[0];
            else if (k >= equal[1]) lo = equal[1];
            else return a[k];
        }
    }

    static void compare(String label, int[] values) {
        int[] expected = values.clone();
        Arrays.sort(expected);
        for (boolean threeWay : new boolean[] {false, true}) {
            int[] a = values.clone();
            compared = 0;
            if (threeWay) quicksort(a, 0, a.length);
            else lomuto(a, 0, a.length);
            if (!Arrays.equals(a, expected)) throw new AssertionError();
            System.out.println(label + ", " + (threeWay ? "three-way" : "Lomuto") + ": " + compared);
        }
    }

    public static void main(String[] args) {
        int[] equal = new int[1000], few = new int[1000];
        Arrays.fill(equal, 7);
        for (int i = 0; i < few.length; i++) few[i] = i * 3 % 5;
        compare("1000 equal keys", equal);
        compare("1000 keys, 5 distinct", few);
        int[] waits = {42, 7, 19, 3, 88, 19, 54, 11, 30};
        System.out.println("median wait: " + select(waits.clone(), waits.length / 2));
    }
}
```

```cpp
#include <algorithm>
#include <cassert>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

long long compared = 0;

// Sorts a[lo, hi) with Lomuto partitioning. 0 <= lo <= hi <= a.size().
void lomuto(std::vector<int>& a, int lo, int hi) {
    while (hi - lo > 1) {
        std::swap(a[lo + (hi - lo) / 2], a[hi - 1]);
        int pivot = a[hi - 1], store = lo;
        for (int i = lo; i < hi - 1; ++i) {
            ++compared;
            if (a[i] < pivot) std::swap(a[store++], a[i]);
        }
        std::swap(a[store], a[hi - 1]);
        if (store - lo < hi - store - 1) {
            lomuto(a, lo, store);
            lo = store + 1;
        } else {
            lomuto(a, store + 1, hi);
            hi = store;
        }
    }
}

// The items equal to the pivot end up in a[first, second). 0 <= lo < hi <= a.size().
std::pair<int, int> partition3(std::vector<int>& a, int lo, int hi) {
    int pivot = a[lo + (hi - lo) / 2];
    int lt = lo, i = lo, gt = hi;
    while (i < gt) {
        ++compared;
        if (a[i] < pivot) std::swap(a[lt++], a[i++]);
        else if (a[i] > pivot) std::swap(a[--gt], a[i]);
        else ++i;
    }
    return {lt, gt};
}

// Sorts a[lo, hi). 0 <= lo <= hi <= a.size().
void quicksort(std::vector<int>& a, int lo, int hi) {
    while (hi - lo > 1) {
        auto [lt, gt] = partition3(a, lo, hi);
        if (lt - lo < hi - gt) {
            quicksort(a, lo, lt);
            lo = gt;
        } else {
            quicksort(a, gt, hi);
            hi = lt;
        }
    }
}

// Returns the item at position k of the sorted sequence. 0 <= k < a.size(). Reorders a.
int select_kth(std::vector<int>& a, int k) {
    int lo = 0, hi = static_cast<int>(a.size());
    while (true) {
        auto [lt, gt] = partition3(a, lo, hi);
        if (k < lt) hi = lt;
        else if (k >= gt) lo = gt;
        else return a[k];
    }
}

void compare(const std::string& label, const std::vector<int>& values) {
    std::vector<int> expected = values;
    std::sort(expected.begin(), expected.end());
    int n = static_cast<int>(values.size());
    for (bool three_way : {false, true}) {
        std::vector<int> a = values;
        compared = 0;
        if (three_way) quicksort(a, 0, n);
        else lomuto(a, 0, n);
        assert(a == expected);
        std::cout << label << ", " << (three_way ? "three-way" : "Lomuto") << ": " << compared << "\n";
    }
}

int main() {
    std::vector<int> equal(1000, 7), few(1000);
    for (int i = 0; i < 1000; ++i) few[i] = i * 3 % 5;
    compare("1000 equal keys", equal);
    compare("1000 keys, 5 distinct", few);
    std::vector<int> waits{42, 7, 19, 3, 88, 19, 54, 11, 30};
    std::cout << "median wait: " << select_kth(waits, static_cast<int>(waits.size()) / 2) << "\n";
}
```

```typescript
let compared = 0;

function swap(a: number[], i: number, j: number): void {
  const held = a[i]!;
  a[i] = a[j]!;
  a[j] = held;
}

/** Sorts a[lo, hi) with Lomuto partitioning. 0 <= lo <= hi <= a.length. */
function lomuto(a: number[], lo: number, hi: number): void {
  while (hi - lo > 1) {
    swap(a, lo + Math.floor((hi - lo) / 2), hi - 1);
    const pivot = a[hi - 1]!;
    let store = lo;
    for (let i = lo; i < hi - 1; i++) {
      compared++;
      if (a[i]! < pivot) swap(a, store++, i);
    }
    swap(a, store, hi - 1);
    if (store - lo < hi - store - 1) {
      lomuto(a, lo, store);
      lo = store + 1;
    } else {
      lomuto(a, store + 1, hi);
      hi = store;
    }
  }
}

/** Returns [lt, gt]: a[lt, gt) holds the items equal to the pivot. 0 <= lo < hi <= a.length. */
function partition3(a: number[], lo: number, hi: number): [number, number] {
  const pivot = a[lo + Math.floor((hi - lo) / 2)]!;
  let lt = lo;
  let i = lo;
  let gt = hi;
  while (i < gt) {
    compared++;
    if (a[i]! < pivot) swap(a, lt++, i++);
    else if (a[i]! > pivot) swap(a, --gt, i);
    else i++;
  }
  return [lt, gt];
}

/** Sorts a[lo, hi). 0 <= lo <= hi <= a.length. */
function quicksort(a: number[], lo: number, hi: number): void {
  while (hi - lo > 1) {
    const [lt, gt] = partition3(a, lo, hi);
    if (lt - lo < hi - gt) {
      quicksort(a, lo, lt);
      lo = gt;
    } else {
      quicksort(a, gt, hi);
      hi = lt;
    }
  }
}

/** Returns the item at position k of the sorted array. 0 <= k < a.length. Reorders a. */
function select(a: number[], k: number): number {
  let lo = 0;
  let hi = a.length;
  while (true) {
    const [lt, gt] = partition3(a, lo, hi);
    if (k < lt) hi = lt;
    else if (k >= gt) lo = gt;
    else return a[k]!;
  }
}

function compare(label: string, values: number[]): void {
  const expected = [...values].sort((x, y) => x - y).join();
  for (const [name, sort] of [["Lomuto", lomuto], ["three-way", quicksort]] as const) {
    const a = [...values];
    compared = 0;
    sort(a, 0, a.length);
    if (a.join() !== expected) throw new Error("not sorted");
    console.log(`${label}, ${name}: ${compared}`);
  }
}

compare("1000 equal keys", Array<number>(1000).fill(7));
compare("1000 keys, 5 distinct", Array.from({ length: 1000 }, (_, i) => (i * 3) % 5));
const waits = [42, 7, 19, 3, 88, 19, 54, 11, 30];
console.log(`median wait: ${select([...waits], Math.floor(waits.length / 2))}`);
```

All four print:

```text
1000 equal keys, Lomuto: 499500
1000 equal keys, three-way: 1000
1000 keys, 5 distinct, Lomuto: 102493
1000 keys, 5 distinct, three-way: 2600
median wait: 19
```

With equal keys, Lomuto partitioning makes 1000 × 999 / 2 comparisons and three-way makes 1000.

## Complexity

| Task | Expected, random pivot | Worst | Extra space |
|---|---|---|---|
| Quicksort | O(n log n) | O(n²) | O(log n) stack with smaller-side recursion |
| Quickselect | O(n) | O(n²) | O(1) as a loop |

- **Sorting:** balanced splits give about log n levels that each cost O(n). The expectation holds for every input with distinct keys, over the random choices. With duplicates you also need three-way or a similarly careful partition.
- **Selecting:** you follow one part only. If it shrank to half each time, the work would be n + n/2 + n/4 + ... < 2n. Random pivots don't halve every time, but the expected total is still linear.
- **Worst case:** splitting off one item per pass costs n + (n - 1) + ... + 1. A method called **median of medians** picks pivots that make selection O(n) in the worst case, at a high constant cost.

Quicksort is usually unstable, because partitioning swaps items over long distances.

## What the library sorts do

The second column is what the language promises. The third describes current implementations, which can change.

| Function | Documented | Implementation |
|---|---|---|
| Python `list.sort`, `sorted` | Stable | CPython: Timsort, an adaptive merge sort, with the powersort merge order |
| Java `Arrays.sort` on `int[]` and other primitives | Notes a dual-pivot quicksort with O(n log n) on all data sets | OpenJDK: also uses insertion sort, run merging, counting sort for small types and a heap sort fallback |
| Java `Arrays.sort` on objects | Stable; notes an adaptive iterative merge sort | OpenJDK: a Timsort variant |
| C++ `std::sort` | O(n log n) comparisons, stability not promised | GCC: introsort, which switches to heap sort when recursion gets deep |
| C++ `std::stable_sort` | Stable; O(n log n) comparisons with enough memory, else O(n log² n) | GCC: merge sort |
| C++ `std::nth_element` | Linear on average | GCC: introselect |
| JavaScript `Array.prototype.sort` | Stable; algorithm and time left to the engine | V8: a merge sort derived from Timsort |

Java's notes are labeled implementation notes, so they describe the JDK rather than bind other libraries. Without a comparator, JavaScript sorts by string order: pass `(a, b) => a - b` for numbers.

## Common mistakes

- **A part that still contains the pivot's final position** and never shrinks. Exclude finished items from both recursive calls.
- **Advancing `i` after swapping from the `gt` side.** The new item hasn't been compared.
- **Expecting a random pivot to fix equal keys.** It can't, with Lomuto partitioning.
- **Claiming O(log n) space for any quicksort.** Recursing into both parts can nest n deep.
- **Forgetting that quickselect reorders its input.** Copy first if the caller needs the order.

## When to use it

Use a quicksort variant for in-memory arrays when stability doesn't matter, and quickselect for medians and top-k on data you hold entirely. In real code, call the library.

Choose [merge sort](/learn/merge-sort) for stability, linked lists or files. Choose heap sort for a worst-case O(n log n) in place. For the top k of a stream, keep a heap of k items.
