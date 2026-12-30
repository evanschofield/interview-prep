---
id: lesson-014
slug: deques
title: Deques
section: data-structures
order: 7
summary: Add and remove at both ends in constant time, and keep a sliding window's maximum with a monotonic deque.
minutes: 8
has_code: true
related_lessons: [queues, stacks, arrays, amortized-analysis]
related_problems: []
rapid_fire_topics: [stacks-and-queues, two-pointers-and-windows]
self_check:
  - question: In the sliding window maximum, why is it safe to discard a smaller value at the back when a larger one arrives?
    answer: The older, smaller value leaves the window before the newer one does, so while it is in the window the newer, larger value is there too. It can never be the maximum again.
  - question: The window loop has two while or if steps inside it. Why is the whole algorithm O(n)?
    answer: Each index is added to the deque once and removed at most once, from one end or the other, so all removals together cost O(n).
  - question: Why do you store indexes, not values, in that deque?
    answer: The index tells you when the front has left the window, and you can still read the value from the array.
  - question: Is reading the middle of a deque constant time?
    answer: It depends on the implementation. C++ std::deque promises constant-time indexing, Python's deque is O(n) in the middle, and Java's ArrayDeque offers no indexing at all.
---

A **deque** (double-ended queue, said "deck") lets you add and remove at both the front and the back. It works as a stack, as a queue, or as both at once.

Interviewers often ask about deques for one technique, the **monotonic deque** that finds the maximum of every sliding window. They also ask how to build a structure with fast operations at both ends.

## Intuition

A browser keeps your recent pages. You add each new page at one end and step back from that same end. When the history gets too long, you drop the oldest page from the other end. A stack can't drop from the bottom, and a queue can't step back.

## How it works

```text
pushFront ->                    <- pushBack
              [ A ][ B ][ C ]
popFront  <-                    -> popBack
```

### Implementations

- A **ring buffer** with a head index and a size. Moving the head back by one, modulo the capacity, adds at the front. Java's `ArrayDeque` is a resizable array of this kind.
- **Blocks** of elements linked or indexed together. CPython's `deque` is a doubly linked list of fixed-size blocks of 64. C++ `std::deque` is usually a table of blocks.
- A **doubly linked list**, with one node per element.

| Language | Deque | Index into the middle |
|---|---|---|
| Python | `collections.deque`: `append`, `appendleft`, `pop`, `popleft` | O(n) |
| Java | `ArrayDeque`: `addFirst`, `addLast`, `pollFirst`, `pollLast` | Not offered |
| C++ | `std::deque`: `push_front`, `push_back`, `pop_front`, `pop_back` | O(1) |
| TypeScript | None built in. `Array.unshift` and `shift` are specified to move elements | O(1) if you write a ring buffer |

`deque(maxlen=k)` in Python drops an item from the far end when you add to a full one, which keeps the last k items. Java's `ArrayDeque` rejects `null` elements.

In C++, adding at either end of a `std::deque` keeps references to existing elements valid but invalidates iterators.

### Sliding window maximum

You have a list and a window of width k that moves right one step at a time. Report the largest value in each window.

Checking every window costs O(nk). Instead, keep a deque of indexes whose values decrease from front to back. These are the only values that can still become a maximum.

For each new index:

1. **Back:** remove indexes whose value is not larger than the new one. They are older and no larger, so they can never win again.
2. **Add** the new index at the back.
3. **Front:** remove the front if it has left the window.
4. The front is now the maximum.

```text
values [5, 3, 4, 1], k = 2

read 5   deque [5]
read 3   deque [5, 3]     window 5 3 -> 5
read 4   3 goes (back)
         5 leaves (front)
         deque [4]        window 3 4 -> 4
read 1   deque [4, 1]     window 4 1 -> 4
```

The deque is shown with values, but it stores indexes. Both ends matter: the back keeps the order, and the front expires old items. That is why this method needs a deque. A different method, a queue made of two stacks that each track their maximum, also takes O(n).

For a minimum, keep the values increasing instead.

### Other uses

A palindrome check can pop from both ends and compare. **0-1 breadth-first search** handles graphs whose edges cost 0 or 1: a node reached by a free edge goes to the front, and one reached by a costly edge goes to the back.

## Code

The program prints the maximum of each window of width 3. The TypeScript version uses an array for the back and a head index for the front, which is enough here because nothing is ever added at the front.

```python
from collections import deque


def window_max(values, k):
    """Returns the maximum of each window of width k. k must be at least 1."""
    best = deque()
    result = []
    for i, value in enumerate(values):
        while best and values[best[-1]] <= value:
            best.pop()
        best.append(i)
        if best[0] <= i - k:
            best.popleft()
        if i >= k - 1:
            result.append(values[best[0]])
    return result


print(*window_max([2, 6, 1, 5, 3, 4, 2, 2], 3))
print(*window_max([9, 8, 7, 6], 3))
print(*window_max([1, 2, 3, 4], 3))
```

```java
import java.util.ArrayDeque;
import java.util.StringJoiner;

public class Main {
    /** Returns the maximum of each window of width k. k must be at least 1. */
    static int[] windowMax(int[] values, int k) {
        int[] result = new int[Math.max(0, values.length - k + 1)];
        var best = new ArrayDeque<Integer>();
        for (int i = 0; i < values.length; i++) {
            while (!best.isEmpty() && values[best.peekLast()] <= values[i]) best.pollLast();
            best.addLast(i);
            if (best.peekFirst() <= i - k) best.pollFirst();
            if (i >= k - 1) result[i - k + 1] = values[best.peekFirst()];
        }
        return result;
    }

    static void show(int... values) {
        var line = new StringJoiner(" ");
        for (int value : windowMax(values, 3)) line.add(String.valueOf(value));
        System.out.println(line);
    }

    public static void main(String[] args) {
        show(2, 6, 1, 5, 3, 4, 2, 2);
        show(9, 8, 7, 6);
        show(1, 2, 3, 4);
    }
}
```

```cpp
#include <cstddef>
#include <deque>
#include <iostream>
#include <vector>

// Returns the maximum of each window of width k. k must be at least 1.
std::vector<int> window_max(const std::vector<int>& values, int k) {
    std::deque<int> best;
    std::vector<int> result;
    for (int i = 0; i < static_cast<int>(values.size()); ++i) {
        while (!best.empty() && values[best.back()] <= values[i]) best.pop_back();
        best.push_back(i);
        if (best.front() <= i - k) best.pop_front();
        if (i >= k - 1) result.push_back(values[best.front()]);
    }
    return result;
}

void show(const std::vector<int>& values) {
    auto result = window_max(values, 3);
    for (std::size_t i = 0; i < result.size(); ++i) std::cout << (i ? " " : "") << result[i];
    std::cout << "\n";
}

int main() {
    show({2, 6, 1, 5, 3, 4, 2, 2});
    show({9, 8, 7, 6});
    show({1, 2, 3, 4});
}
```

```typescript
/** Returns the maximum of each window of width k. k must be at least 1. */
function windowMax(values: number[], k: number): number[] {
  const best: number[] = [];
  let head = 0; // entries before head have left the window
  const result: number[] = [];
  values.forEach((value, i) => {
    while (best.length > head && values[best[best.length - 1]] <= value) best.pop();
    best.push(i);
    if (best[head] <= i - k) head++;
    if (i >= k - 1) result.push(values[best[head]]);
  });
  return result;
}

console.log(windowMax([2, 6, 1, 5, 3, 4, 2, 2], 3).join(" "));
console.log(windowMax([9, 8, 7, 6], 3).join(" "));
console.log(windowMax([1, 2, 3, 4], 3).join(" "));
```

All four print:

```text
6 6 5 5 4 4
9 8
3 4
```

## Complexity

| Operation | Cost |
|---|---|
| Add or remove at either end | O(1), amortized for a resizing ring buffer such as `ArrayDeque` |
| Read either end | O(1) |
| Search | O(n) |
| Insert or remove in the middle | O(n) |
| Sliding window maximum | O(n) time, O(min(n, k)) space for the deque |

**Why the window is O(n).** One value can cause many removals, so a single step can cost O(k). But each index enters the deque once and leaves at most once. Over n values, there are at most n additions and n removals.

**Space.** The deque holds only indexes inside the window, so at most k, apart from the moment before the front expires. The result takes another O(n - k + 1). In the TypeScript version, the array keeps the expired entries before `head`, so it can grow to O(n) entries.

A heap also solves the window problem, in O(n log n) time if you delete expired entries only when they reach the top. The deque is faster because the window moves in one direction, so an older, smaller value is never needed again.

## Common mistakes

- **Storing values instead of indexes.** You can't tell reliably when a value expired, especially with duplicates.
- **Reporting too early.** The first full window ends at index `k - 1`.
- **Expiring by the wrong bound.** The window ending at `i` covers `i - k + 1` to `i`, so index `i - k` is out.
- **Reading an empty deque.** Check before you look at either end.

Test `k = 1`, `k` equal to the length, a strictly increasing list, a strictly decreasing list and all-equal values. When `k` exceeds the length, decide what to return. This code returns nothing.

## When to use it

Use a deque when you work at both ends: a sliding window extreme, a bounded history, 0-1 breadth-first search, or **work stealing**, where a worker takes new tasks from one end and idle workers take old ones from the other.

For one-ended work, a dynamic array is simpler for a stack. If you need fast access by position in the middle, check your language's deque, or use an array. A plain `std::deque` or ring buffer also isn't safe to share between threads without synchronization.
