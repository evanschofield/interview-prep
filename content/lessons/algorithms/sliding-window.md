---
id: lesson-045
slug: sliding-window
title: Sliding window
section: algorithms
order: 6
summary: Keep a running answer for a stretch of consecutive items, grow and shrink it in linear time, and know when that is unsafe.
minutes: 8
has_code: true
visualization: sliding-window
related_lessons: [two-pointers, deques, hash-tables, prefix-sums]
related_problems: []
rapid_fire_topics: [two-pointers-and-windows, arrays-and-strings]
self_check:
  - question: In the longest-window pattern, what property of the condition makes it safe to drop the left item and never come back?
    answer: Every part of a valid window is valid. So once a window is too big, every longer window with the same left end is too big, and that left end is finished.
  - question: Why can negative numbers break the sum version?
    answer: Adding an item can then lower the sum, so a window that is over the limit can become valid again by growing. The loop has already dropped its left item.
  - question: The loop has a while inside a for. Why is it still O(n)?
    answer: The left pointer only moves forward and never passes the right end plus one. It makes at most n steps over the whole run, not n per turn.
  - question: How do you count the subarrays with exactly k distinct values using windows?
    answer: Count those with at most k distinct values, count those with at most k - 1, and subtract. Exactly k isn't closed under shrinking, but at most k is.
---

A **sliding window** is a stretch of consecutive items that you move through a sequence, updating its summary as items enter and leave instead of recomputing it.

Interviewers ask about it because "find the longest, shortest or best contiguous part" is a common question, and the obvious solution checks O(n²) parts.

## Intuition

You restore an old boat and write down what you spend each week. Your budget for any unbroken stretch of work is 500. How many weeks in a row can you go without exceeding it?

Walk forward through the weeks, adding each to a total. When the total passes 500, drop weeks from the start until it fits again. You never add up a stretch from scratch.

## How it works

### Fixed size

For the best total of k weeks in a row, add the entering week and subtract the one that left k weeks ago.

### Variable size

For the **longest** valid window, move the right end one step at a time. While the window is invalid, move the left end. Then record the length.

```text
costs 200 150 300 40, limit 500

right=0  [200]                total 200   length 1
right=1  [200 150]            total 350   length 2
right=2  [200 150 300]        total 650   too much, drop 200
             [150 300]        total 450   length 2
right=3      [150 300 40]     total 490   length 3
```

The step-through figure solves a related problem, the longest run without a repeated letter, with the same two moving ends.

### When shrinking is safe

The left end never moves back, so a dropped position must be useless for good. That holds when **every part of a valid window is also valid**. Then, if the window from `left` to `right` is invalid, every longer window starting at `left` contains it and is invalid too.

Sums of non-negative numbers against an upper limit have this property. So do "at most k different values" and "no value appears twice".

For the **shortest** valid window, you need the mirror property: every window that contains a valid one is valid, as with "sum at least S" over non-negative numbers, or "contains all these letters". Grow until valid, then shrink for as long as it stays valid, recording as you go. This needs S > 0: an empty window already reaches a sum of 0 or less, so the shrinking loop would run past the right end. To track required letters, keep a count per letter and the number of letters still missing, so that each check takes constant time.

### Counting windows

When every part of a valid window is valid, the valid windows ending at `right` are those starting at `left` through `right`. Add `right - left + 1`. For "exactly k distinct values", with k of at least 1, subtract the count for at most k - 1 from the count for at most k. With k = 0, the shrinking loop for at most -1 would run past the right end.

### Negative numbers

Suppose a week with a refund counts as negative spending. With the limit 500 and the weeks `600, -200`, the two weeks together total 400. The loop drops 600 as soon as it reads it, so it never sees that stretch.

Exact totals with negatives call for [prefix sums](/learn/prefix-sums) with a hash map. For the longest stretch with a total at most a non-negative limit, let `P[i]` be the total of the first `i` items. For each end `r`, you need the first `l` with `P[l] >= P[r] - limit`. The running maximum of P never decreases, so [binary search](/learn/binary-search) on it finds that `l`.

## Code

The program finds the dearest three weeks and the longest affordable stretch. It then adds refunds, shows the window loop giving a wrong answer, and applies the prefix method.

```python
from bisect import bisect_left


def dearest(costs, k):
    """Returns the largest total of k consecutive items. 1 <= k <= len(costs)."""
    total = best = sum(costs[:k])
    for right in range(k, len(costs)):
        total += costs[right] - costs[right - k]
        best = max(best, total)
    return best


def longest_window(costs, limit):
    """Correct only when no cost is negative and limit >= 0."""
    left = total = best = 0
    for right, cost in enumerate(costs):
        total += cost
        while total > limit:
            total -= costs[left]
            left += 1
        best = max(best, right - left + 1)
    return best


def longest_prefix(costs, limit):
    """Correct for any costs, when limit >= 0."""
    total, best, highest = 0, 0, [0]
    for end, cost in enumerate(costs, start=1):
        total += cost
        highest.append(max(highest[-1], total))
        start = bisect_left(highest, total - limit)
        best = max(best, end - start)
    return best


costs = [120, 310, 90, 40, 260, 70, 30, 410]
print("dearest three weeks:", dearest(costs, 3))
print("longest stretch:", longest_window(costs, 500))
net = [450, 120, -300, 80, 90, 40, 500, -450]
print("with refunds, window loop:", longest_window(net, 500))
print("with refunds, prefix method:", longest_prefix(net, 500))
```

```java
public class Main {
    /** Returns the largest total of k consecutive items. 1 <= k <= costs.length. */
    static long dearest(int[] costs, int k) {
        long total = 0;
        for (int i = 0; i < k; i++) total += costs[i];
        long best = total;
        for (int right = k; right < costs.length; right++) {
            total += costs[right];
            total -= costs[right - k];
            best = Math.max(best, total);
        }
        return best;
    }

    /** Correct only when no cost is negative and limit >= 0. */
    static int longestWindow(int[] costs, long limit) {
        int left = 0, best = 0;
        long total = 0;
        for (int right = 0; right < costs.length; right++) {
            total += costs[right];
            while (total > limit) total -= costs[left++];
            best = Math.max(best, right - left + 1);
        }
        return best;
    }

    /** Correct for any costs, when limit >= 0. */
    static int longestPrefix(int[] costs, long limit) {
        long total = 0;
        long[] highest = new long[costs.length + 1];
        int best = 0;
        for (int end = 1; end <= costs.length; end++) {
            total += costs[end - 1];
            highest[end] = Math.max(highest[end - 1], total);
            int lo = 0, hi = end;
            while (lo < hi) {
                int mid = (lo + hi) >>> 1;
                if (highest[mid] < total - limit) lo = mid + 1;
                else hi = mid;
            }
            best = Math.max(best, end - lo);
        }
        return best;
    }

    public static void main(String[] args) {
        int[] costs = {120, 310, 90, 40, 260, 70, 30, 410};
        System.out.println("dearest three weeks: " + dearest(costs, 3));
        System.out.println("longest stretch: " + longestWindow(costs, 500));
        int[] net = {450, 120, -300, 80, 90, 40, 500, -450};
        System.out.println("with refunds, window loop: " + longestWindow(net, 500));
        System.out.println("with refunds, prefix method: " + longestPrefix(net, 500));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <vector>

// Returns the largest total of k consecutive items. 1 <= k <= costs.size().
long long dearest(const std::vector<int>& costs, std::size_t k) {
    long long total = 0;
    for (std::size_t i = 0; i < k; ++i) total += costs[i];
    long long best = total;
    for (std::size_t right = k; right < costs.size(); ++right) {
        total += costs[right];
        total -= costs[right - k];
        best = std::max(best, total);
    }
    return best;
}

// Correct only when no cost is negative and limit >= 0.
int longest_window(const std::vector<int>& costs, long long limit) {
    int left = 0, best = 0;
    long long total = 0;
    for (int right = 0; right < static_cast<int>(costs.size()); ++right) {
        total += costs[right];
        while (total > limit) total -= costs[left++];
        best = std::max(best, right - left + 1);
    }
    return best;
}

// Correct for any costs, when limit >= 0.
int longest_prefix(const std::vector<int>& costs, long long limit) {
    long long total = 0;
    std::vector<long long> highest{0};
    int best = 0;
    for (int end = 1; end <= static_cast<int>(costs.size()); ++end) {
        total += costs[end - 1];
        highest.push_back(std::max(highest.back(), total));
        auto first = std::lower_bound(highest.begin(), highest.end(), total - limit);
        best = std::max(best, end - static_cast<int>(first - highest.begin()));
    }
    return best;
}

int main() {
    std::vector<int> costs{120, 310, 90, 40, 260, 70, 30, 410};
    std::cout << "dearest three weeks: " << dearest(costs, 3) << "\n";
    std::cout << "longest stretch: " << longest_window(costs, 500) << "\n";
    std::vector<int> net{450, 120, -300, 80, 90, 40, 500, -450};
    std::cout << "with refunds, window loop: " << longest_window(net, 500) << "\n";
    std::cout << "with refunds, prefix method: " << longest_prefix(net, 500) << "\n";
}
```

```typescript
/** Returns the largest total of k consecutive items. 1 <= k <= costs.length. */
function dearest(costs: number[], k: number): number {
  let total = costs.slice(0, k).reduce((sum, cost) => sum + cost, 0);
  let best = total;
  for (let right = k; right < costs.length; right++) {
    total += costs[right]! - costs[right - k]!;
    best = Math.max(best, total);
  }
  return best;
}

/** Correct only when no cost is negative and limit >= 0. */
function longestWindow(costs: number[], limit: number): number {
  let left = 0;
  let total = 0;
  let best = 0;
  for (let right = 0; right < costs.length; right++) {
    total += costs[right]!;
    while (total > limit) total -= costs[left++]!;
    best = Math.max(best, right - left + 1);
  }
  return best;
}

/** Correct for any costs, when limit >= 0. */
function longestPrefix(costs: number[], limit: number): number {
  let total = 0;
  let best = 0;
  const highest = [0];
  for (let end = 1; end <= costs.length; end++) {
    total += costs[end - 1]!;
    highest.push(Math.max(highest[end - 1]!, total));
    let lo = 0;
    let hi = end;
    while (lo < hi) {
      const mid = Math.floor((lo + hi) / 2);
      if (highest[mid]! < total - limit) lo = mid + 1;
      else hi = mid;
    }
    best = Math.max(best, end - lo);
  }
  return best;
}

const costs = [120, 310, 90, 40, 260, 70, 30, 410];
console.log(`dearest three weeks: ${dearest(costs, 3)}`);
console.log(`longest stretch: ${longestWindow(costs, 500)}`);
const net = [450, 120, -300, 80, 90, 40, 500, -450];
console.log(`with refunds, window loop: ${longestWindow(net, 500)}`);
console.log(`with refunds, prefix method: ${longestPrefix(net, 500)}`);
```

All four print:

```text
dearest three weeks: 520
longest stretch: 5
with refunds, window loop: 6
with refunds, prefix method: 7
```

## Complexity

| Method | Time | Extra space |
|---|---|---|
| Fixed window sum | O(n) | O(1) |
| Variable window sum | O(n) | O(1) |
| Window with counts | O(n) expected with a hash map | One entry per distinct value in the window |
| Prefix method with binary search | O(n log n) | O(n) |

**Why the variable window is linear.** The right end moves n times. The left end also only moves forward, and with a non-negative limit it stops at `right + 1` at the latest. That is at most 2n moves, however unevenly they are spread.

The Python version of `dearest` copies the first k items with a slice, so it uses O(k) memory there, as does TypeScript.

The effect of adding an item must be cheap to undo. A sum or a count is. A maximum isn't, because you can't tell what the next largest was. Keep a [monotonic deque](/learn/deques) for that.

## Common mistakes

- **Using the sum window on data with negatives**, or for "sum exactly S".
- **`if` instead of `while` when shrinking.** The longest length still comes out right, but the window can stay invalid. Counting then breaks, giving 5 instead of 4 for `[1, 1, 5]` with limit 5, and so does reading the window's contents.
- **Recording at the wrong moment.** For the longest window, record after shrinking. For the shortest, record inside the shrinking loop.
- **Leaving zero counts in the map**, so that its size overstates the distinct values.
- **Confusing subarray with subsequence.** A window covers consecutive items only.
- **A negative limit.** Even the empty window is then over it, and the shrinking loop runs past the right end.

## When to use it

Use a window when the answer is a contiguous stretch, the summary updates cheaply in both directions, and the condition passes to smaller or to larger windows. Check that last point aloud.

Choose prefix sums for negative numbers or exact totals, dynamic programming when you may skip items, and a heap or deque when the window needs its largest or smallest value.
