---
id: lesson-044
slug: two-pointers
title: Two pointers
section: algorithms
order: 5
summary: Move two indexes through data so that each step safely rules out candidates, turning many quadratic searches into one pass.
minutes: 8
has_code: true
visualization: two-pointers
related_lessons: [binary-search, sliding-window, linked-lists, simple-sorts]
related_problems: []
rapid_fire_topics: [two-pointers-and-windows, arrays-and-strings]
self_check:
  - question: In a search for the largest pair sum within a limit, the two end values add up to more than the limit. Which one can you discard, and why?
    answer: The larger one. Even with the smallest remaining partner it is over the limit, so it can't belong to any fitting pair among the remaining values.
  - question: When the two end values fit within the limit, why can you discard the smaller one after recording the sum?
    answer: Its best partner is the largest remaining value, which you just used. Every other partner gives a sum that is no larger.
  - question: How do you count all pairs within the limit in one pass over sorted data?
    answer: When values[lo] + values[hi] fits, every partner between lo and hi also fits with values[lo], so add hi - lo and advance lo. Otherwise move hi down.
  - question: What must be true of the data for the opposite-ends method, and what does it cost if you have to arrange that?
    answer: It must be ordered so that moving a pointer changes the sum in a known direction. Sorting first costs O(n log n), which then dominates the linear pass.
---

The **two pointers** technique keeps two positions in a sequence and moves them by a rule, so that one pass does the work of a nested loop.

Interviewers ask about it because the code is short and the reasoning isn't. You're expected to say why a move can't skip the answer.

## Intuition

A potter has a kiln shelf 62 cm wide and wants to fire two pots side by side, leaving as little of the shelf empty as possible. The pots are already lined up from narrowest to widest.

Try the narrowest with the widest. If they don't fit together, the widest pot fits with nothing, because every other partner is at least as wide as the narrowest. Put it aside. If they do fit, note the total. The narrowest pot can't do better, because it just had the widest partner available. Put it aside. Either way, one pot leaves the line.

## How it works

### Opposite ends

Start `lo` at the first index and `hi` at the last, and loop while `lo < hi`, so that a pot is never paired with itself.

Picture every pair as a cell in a table, with `lo` choosing the row and `hi` the column. There are about n²/2 cells. Each move rules out a whole row or a whole column:

```text
pot widths 14 19 25 33 45, shelf 62

14 + 45 = 59  fits      -> drop 14, no partner beats 45
19 + 45 = 64  too wide  -> drop 45, no partner is narrower than 19
19 + 33 = 52  fits      -> drop 19
25 + 33 = 58  fits      -> drop 25
one pot left: the best total was 59
```

The **invariant**, a statement that stays true on every turn, is: the best pair has either been recorded already, or both its pots are still between `lo` and `hi`. A move discards a pot only after showing that no unrecorded pair with it can beat the record. When fewer than two pots remain, the record is the answer.

The step-through figure searches for an exact sum, not the best sum within a limit. It discards an end by the same kind of argument.

This is the argument to give in an interview. "The sum is too big, so I move the right pointer" states the rule but not why it is safe.

The same shape handles these:

- **A pair with an exact sum** in sorted data: discard the end that can't reach it.
- **Three values with a given sum:** sort, fix each value in turn, and search the rest with two pointers, which takes O(n²).
- **A container between two walls**, where the area is the distance times the lower wall: move the lower wall. Any narrower container that keeps it is no taller, so it can't be larger. When the walls are equal, either one can move.
- **A palindrome check:** compare the two ends and move both inward.

### Same direction

Both pointers start at the front. A **read** pointer visits every item, and a **write** pointer marks where the next kept item goes. Everything before the write pointer is the finished answer, and it never overtakes the read pointer, so you can work in place.

Other forms give the pointers different speeds, such as finding a cycle in a [linked list](/learn/linked-lists), or walk one pointer through each of two sorted lists to merge or intersect them. A [sliding window](/learn/sliding-window) is two same-direction pointers with the range between them.

## Code

The program finds the fullest shelf, counts the pairs that fit, and then thins a list of kiln temperature readings in place: it keeps a reading only if it differs from the last kept one by at least 5 degrees.

```python
def best_fill(widths, shelf):
    """Returns the largest width of two pots that fit, or None. widths is sorted ascending."""
    lo, hi, best = 0, len(widths) - 1, None
    while lo < hi:
        total = widths[lo] + widths[hi]
        if total > shelf:
            hi -= 1
        else:
            if best is None or total > best:
                best = total
            lo += 1
    return best


def count_fitting(widths, shelf):
    """Counts the pairs that fit. widths is sorted ascending."""
    lo, hi, count = 0, len(widths) - 1, 0
    while lo < hi:
        if widths[lo] + widths[hi] > shelf:
            hi -= 1
        else:
            count += hi - lo
            lo += 1
    return count


def thin(readings, step):
    """Moves the kept readings to the front and returns how many there are.

    With step <= 0, every reading is kept.
    """
    write = 0
    for read in range(len(readings)):
        if write == 0 or abs(readings[read] - readings[write - 1]) >= step:
            readings[write] = readings[read]
            write += 1
    return write


widths = [14, 19, 21, 25, 33, 38, 45, 47]
print("fullest shelf:", best_fill(widths, 62))
print("fitting pairs:", count_fitting(widths, 62))
readings = [20, 22, 27, 29, 41, 43, 39, 36, 36, 30]
kept = thin(readings, 5)
print("kept readings:", *readings[:kept])
```

```java
public class Main {
    /** Returns the largest width of two pots that fit, or -1. widths is sorted ascending and positive. */
    static long bestFill(int[] widths, int shelf) {
        int lo = 0, hi = widths.length - 1;
        long best = -1;
        while (lo < hi) {
            long total = (long) widths[lo] + widths[hi];
            if (total > shelf) {
                hi--;
            } else {
                best = Math.max(best, total);
                lo++;
            }
        }
        return best;
    }

    /** Counts the pairs that fit. widths is sorted ascending. */
    static long countFitting(int[] widths, int shelf) {
        int lo = 0, hi = widths.length - 1;
        long count = 0;
        while (lo < hi) {
            if ((long) widths[lo] + widths[hi] > shelf) hi--;
            else count += hi - lo++;
        }
        return count;
    }

    /** Moves the kept readings to the front and returns how many there are. With step <= 0, all are kept. */
    static int thin(int[] readings, int step) {
        int write = 0;
        for (int value : readings) {
            if (write == 0 || Math.abs((long) value - readings[write - 1]) >= step) readings[write++] = value;
        }
        return write;
    }

    public static void main(String[] args) {
        int[] widths = {14, 19, 21, 25, 33, 38, 45, 47};
        System.out.println("fullest shelf: " + bestFill(widths, 62));
        System.out.println("fitting pairs: " + countFitting(widths, 62));
        int[] readings = {20, 22, 27, 29, 41, 43, 39, 36, 36, 30};
        int kept = thin(readings, 5);
        var line = new StringBuilder("kept readings:");
        for (int i = 0; i < kept; i++) line.append(' ').append(readings[i]);
        System.out.println(line);
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <cstdlib>
#include <iostream>
#include <vector>

// Returns the largest width of two pots that fit, or -1. widths is sorted ascending and positive.
long long best_fill(const std::vector<int>& widths, int shelf) {
    int lo = 0, hi = static_cast<int>(widths.size()) - 1;
    long long best = -1;
    while (lo < hi) {
        long long total = static_cast<long long>(widths[lo]) + widths[hi];
        if (total > shelf) {
            --hi;
        } else {
            best = std::max(best, total);
            ++lo;
        }
    }
    return best;
}

// Counts the pairs that fit. widths is sorted ascending.
long long count_fitting(const std::vector<int>& widths, int shelf) {
    int lo = 0, hi = static_cast<int>(widths.size()) - 1;
    long long count = 0;
    while (lo < hi) {
        if (static_cast<long long>(widths[lo]) + widths[hi] > shelf) --hi;
        else count += hi - lo++;
    }
    return count;
}

// Moves the kept readings to the front and returns how many there are. With step <= 0, all are kept.
std::size_t thin(std::vector<int>& readings, int step) {
    std::size_t write = 0;
    for (int value : readings) {
        if (write == 0 || std::abs(static_cast<long long>(value) - readings[write - 1]) >= step) readings[write++] = value;
    }
    return write;
}

int main() {
    std::vector<int> widths{14, 19, 21, 25, 33, 38, 45, 47};
    std::cout << "fullest shelf: " << best_fill(widths, 62) << "\n";
    std::cout << "fitting pairs: " << count_fitting(widths, 62) << "\n";
    std::vector<int> readings{20, 22, 27, 29, 41, 43, 39, 36, 36, 30};
    std::size_t kept = thin(readings, 5);
    std::cout << "kept readings:";
    for (std::size_t i = 0; i < kept; ++i) std::cout << ' ' << readings[i];
    std::cout << "\n";
}
```

```typescript
/** Returns the largest width of two pots that fit, or -1. widths is sorted ascending and positive. */
function bestFill(widths: number[], shelf: number): number {
  let lo = 0;
  let hi = widths.length - 1;
  let best = -1;
  while (lo < hi) {
    const total = widths[lo]! + widths[hi]!;
    if (total > shelf) {
      hi--;
    } else {
      best = Math.max(best, total);
      lo++;
    }
  }
  return best;
}

/** Counts the pairs that fit. widths is sorted ascending. */
function countFitting(widths: number[], shelf: number): number {
  let lo = 0;
  let hi = widths.length - 1;
  let count = 0;
  while (lo < hi) {
    if (widths[lo]! + widths[hi]! > shelf) hi--;
    else count += hi - lo++;
  }
  return count;
}

/** Moves the kept readings to the front and returns how many there are. With step <= 0, all are kept. */
function thin(readings: number[], step: number): number {
  let write = 0;
  for (const value of readings) {
    if (write === 0 || Math.abs(value - readings[write - 1]!) >= step) readings[write++] = value;
  }
  return write;
}

const widths = [14, 19, 21, 25, 33, 38, 45, 47];
console.log(`fullest shelf: ${bestFill(widths, 62)}`);
console.log(`fitting pairs: ${countFitting(widths, 62)}`);
const readings = [20, 22, 27, 29, 41, 43, 39, 36, 36, 30];
const kept = thin(readings, 5);
console.log(`kept readings: ${readings.slice(0, kept).join(" ")}`);
```

All four print:

```text
fullest shelf: 61
fitting pairs: 15
kept readings: 20 27 41 36 30
```

## Complexity

| Task | Time | Extra space |
|---|---|---|
| Best pair or pair count, sorted input | O(n) | O(1) |
| The same, unsorted input | O(n log n) | What the sort needs |
| Thinning in place | O(n) | O(1) |
| Three values with a given sum, one result | O(n²) | What the sort needs |

**Why it is linear.** In the opposite-ends loop, `hi - lo` shrinks by exactly 1 per turn, so there are at most n - 1 turns. In the same-direction loop, each pointer only moves forward, at most n times.

The pair count can reach n(n - 1)/2, and the sum of two large `int` values can overflow, so Java and C++ use 64-bit types for both.

For an exact pair sum in unsorted data, a hash set answers in O(n) expected time with O(n) memory, and keeps the original positions. To report the original positions, store a map from each value to its index, not just a set. Sorting can save memory but loses positions unless you sort pairs of value and index.

## Common mistakes

- **Using the method on unsorted data.** Discarding an end is justified by the order. Without it you silently miss pairs.
- **Looping while `lo <= hi`** in the best-pair search, which can pair an item with itself.
- **Stopping at the first fit.** A fitting pair needn't be the best one.
- **Repeating results** in the three-value problem. After sorting, skip equal values for the fixed item and for both pointers.
- **Testing the wrong neighbor** when thinning. Compare with the last *kept* item, not the previous one read, or a slow drift is never recorded.

## When to use it

Look for it when the input is sorted or may be sorted, and the question concerns pairs, both ends, merging, or compacting in place. Before you use it, finish the sentence "this pointer can move because every pair I give up is...". If you can't, the method may not apply: with a sum, for example, you need each move to change the total in one direction only.

Choose a hash map when order matters and you need exact matches, or [binary search](/learn/binary-search) when you have few queries into a long sorted list.
