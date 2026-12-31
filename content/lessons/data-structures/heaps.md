---
id: lesson-018
slug: heaps
title: Heaps
section: data-structures
order: 11
summary: Keep the smallest or largest item ready in an array, which powers priority queues, top k and merging.
minutes: 9
has_code: true
visualization: heap-operations
related_lessons: [trees, arrays, amortized-analysis, complexity-analysis]
related_problems: []
rapid_fire_topics: [heaps]
self_check:
  - question: Why does building a heap by sifting down take O(n) and not O(n log n)?
    answer: A node sifts down at most its own height. About half the nodes are leaves with height 0, a quarter have height 1, and so on, so the total work is a constant times n.
  - question: To find the k largest of n values with little memory, which heap do you use and why?
    answer: A min-heap of size k. Its top is the weakest of the current winners, so each new value needs one comparison to decide whether it gets in. It takes O(n log k) time and O(k) space.
  - question: Is a binary heap sorted?
    answer: No. Each parent is ordered against its children only. Siblings and cousins can be in any order, so only the top is known to be the extreme.
  - question: A priority in the heap changes. The library has no decrease-key operation. What can you do?
    answer: Push a new entry and remember the current priority of each item. When you pop an outdated entry, discard it.
---

A **heap** is a tree that keeps one rule: each parent comes before its children in some order. In a **min-heap** the parent is less than or equal to each child, so the minimum is at the root. In a **max-heap** it is greater or equal. Heaps are the usual way to build a **priority queue**, where you repeatedly take the most urgent item.

Interviewers ask for the k largest items, the merge of sorted lists, the median of a stream, scheduling, and why building a heap is linear.

## Intuition

A hospital waiting room treats the most urgent patient next. The nurse doesn't keep everyone in a fully sorted line. It is enough to know who is first, and to find the next one quickly after that.

## How it works

A **binary heap** is a complete binary tree: every level is full except perhaps the last, which fills from the left. That shape fits an array without any links:

```text
array:  [2, 5, 3, 9, 8, 4]

               2              index 0
            /     \
           5       3          indexes 1, 2
          / \     /
         9   8   4            indexes 3, 4, 5
```

For index i, the children are at 2i + 1 and 2i + 2, and the parent is at (i - 1) / 2, rounded down.

- **Push:** append the item, then **sift up**: swap it with its parent while it is smaller.
- **Pop:** take the root, move the last item to the root, then **sift down**: swap it with its smaller child while that child is smaller.
- **Peek:** read index 0.

### Building in O(n)

To turn an unordered array into a heap, sift down every node that has a child, from the last one back to the root. Each sift down costs at most the height of that node. At most n / 2^(h+1), rounded up, nodes have height h. So the total is about n × (1/4 + 2/8 + 3/16 + ...), and that series adds up to 1. The work is O(n).

Pushing n items one at a time can cost O(n log n), because most nodes are near the bottom and each may climb the whole height.

### Top k

To keep the k largest values, use a **min-heap** of size k. Its root is the smallest of the current winners. A new value larger than the root replaces it. Any other value is ignored. This also works on a stream that doesn't fit in memory.

### Merging sorted lists

Put the first item of each list in a min-heap. Pop the smallest, output it, and push the next item from the same list. The heap never holds more than one item per list.

### Median of a stream

The **median** is the middle value in sorted order, or the average of the two middle values. To keep it current while numbers arrive, split them into two halves:

- `low`, a max-heap with the smaller half
- `high`, a min-heap with the larger half

For each new number, push it to `low` if `low` is empty or the number is at most the top of `low`, and to `high` otherwise. Then rebalance so that `low` holds as many items as `high`, or one more: if one heap has grown past that, move its top to the other.

```text
add    low (top first)    high (top first)    median
 7     7                                      7
 2     2                  7                   4.5    (7 moved to high)
 9     7 2                9                   7      (7 moved back to low)
```

Each insertion takes O(log n), reading the median takes O(1), and the two heaps use O(n) space.

### Scheduling

To run repeating jobs, keep a min-heap of (next run time, job). Take the root, run the job, and push it back with its following time. With n jobs, finding the next one takes O(1), and each run costs O(log n).

### What languages provide

| Language | Default | For the other order |
|---|---|---|
| Python `heapq` (functions on a list) | Min-heap | `heappush_max` and related functions from Python 3.14, or negate numbers |
| Java `PriorityQueue` | Min-heap | Pass `Collections.reverseOrder()` |
| C++ `std::priority_queue` | Max-heap | Pass `std::greater` |
| JavaScript and TypeScript | No heap | Write one or add a package |

## Code

The program finds the three largest values and merges four sorted lists, one of them empty. The libraries do the heap work, except in TypeScript.

```python
import heapq


def top_k(values, k):
    if k <= 0:
        return []
    heap = []  # the k largest so far, with the smallest of them at heap[0]
    for value in values:
        if len(heap) < k:
            heapq.heappush(heap, value)
        elif value > heap[0]:
            heapq.heapreplace(heap, value)
    return sorted(heap, reverse=True)


def merge(lists):
    heap = [(items[0], i, 0) for i, items in enumerate(lists) if items]
    heapq.heapify(heap)
    merged = []
    while heap:
        value, i, j = heapq.heappop(heap)
        merged.append(value)
        if j + 1 < len(lists[i]):
            heapq.heappush(heap, (lists[i][j + 1], i, j + 1))
    return merged


print(*top_k([5, 1, 9, 3, 14, 8, 2], 3))
print(*merge([[1, 4, 9], [2, 3, 11], [], [5]]))
```

```java
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.PriorityQueue;
import java.util.stream.Collectors;

public class Main {
    static List<Integer> topK(int[] values, int k) {
        if (k <= 0) return List.of();
        var heap = new PriorityQueue<Integer>(); // smallest of the k largest on top
        for (int value : values) {
            if (heap.size() < k) {
                heap.add(value);
            } else if (value > heap.peek()) {
                heap.poll();
                heap.add(value);
            }
        }
        var result = new ArrayList<>(heap);
        result.sort(Collections.reverseOrder());
        return result;
    }

    record Entry(int value, int list, int index) {}

    static List<Integer> merge(int[][] lists) {
        var heap = new PriorityQueue<Entry>((a, b) -> Integer.compare(a.value(), b.value()));
        for (int i = 0; i < lists.length; i++) {
            if (lists[i].length > 0) heap.add(new Entry(lists[i][0], i, 0));
        }
        var merged = new ArrayList<Integer>();
        while (!heap.isEmpty()) {
            Entry entry = heap.poll();
            merged.add(entry.value());
            int next = entry.index() + 1;
            if (next < lists[entry.list()].length) {
                heap.add(new Entry(lists[entry.list()][next], entry.list(), next));
            }
        }
        return merged;
    }

    static String join(List<Integer> values) {
        return values.stream().map(String::valueOf).collect(Collectors.joining(" "));
    }

    public static void main(String[] args) {
        System.out.println(join(topK(new int[] {5, 1, 9, 3, 14, 8, 2}, 3)));
        System.out.println(join(merge(new int[][] {{1, 4, 9}, {2, 3, 11}, {}, {5}})));
    }
}
```

```cpp
#include <cstddef>
#include <functional>
#include <iostream>
#include <queue>
#include <tuple>
#include <vector>

// std::greater turns the default max-heap into a min-heap.
template <typename T>
using MinHeap = std::priority_queue<T, std::vector<T>, std::greater<T>>;

std::vector<int> top_k(const std::vector<int>& values, std::size_t k) {
    if (k == 0) return {};
    MinHeap<int> heap;  // smallest of the k largest on top
    for (int value : values) {
        if (heap.size() < k) {
            heap.push(value);
        } else if (value > heap.top()) {
            heap.pop();
            heap.push(value);
        }
    }
    std::vector<int> result(heap.size());
    for (std::size_t i = result.size(); i > 0; --i) {
        result[i - 1] = heap.top();
        heap.pop();
    }
    return result;
}

std::vector<int> merge(const std::vector<std::vector<int>>& lists) {
    using Entry = std::tuple<int, std::size_t, std::size_t>;  // value, list, index
    MinHeap<Entry> heap;
    for (std::size_t i = 0; i < lists.size(); ++i) {
        if (!lists[i].empty()) heap.emplace(lists[i][0], i, 0);
    }
    std::vector<int> merged;
    while (!heap.empty()) {
        auto [value, i, j] = heap.top();
        heap.pop();
        merged.push_back(value);
        if (j + 1 < lists[i].size()) heap.emplace(lists[i][j + 1], i, j + 1);
    }
    return merged;
}

void show(const std::vector<int>& values) {
    for (std::size_t i = 0; i < values.size(); ++i) std::cout << (i ? " " : "") << values[i];
    std::cout << "\n";
}

int main() {
    show(top_k({5, 1, 9, 3, 14, 8, 2}, 3));
    show(merge({{1, 4, 9}, {2, 3, 11}, {}, {5}}));
}
```

```typescript
// JavaScript has no built-in heap, so you write one.
class MinHeap<T> {
  private items: T[];
  private less: (a: T, b: T) => boolean;

  constructor(less: (a: T, b: T) => boolean, items: T[] = []) {
    this.less = less;
    this.items = [...items];
    // Sift down from the last parent to the root. This builds the heap in O(n).
    for (let i = (this.items.length >> 1) - 1; i >= 0; i--) this.siftDown(i);
  }

  get size(): number {
    return this.items.length;
  }

  peek(): T | undefined {
    return this.items[0];
  }

  push(item: T): void {
    const items = this.items;
    let i = items.push(item) - 1;
    while (i > 0) {
      const parent = (i - 1) >> 1;
      if (!this.less(item, items[parent])) break;
      items[i] = items[parent];
      i = parent;
    }
    items[i] = item;
  }

  pop(): T | undefined {
    const top = this.items[0];
    const last = this.items.pop();
    if (this.items.length > 0) {
      this.items[0] = last!;
      this.siftDown(0);
    }
    return top;
  }

  private siftDown(i: number): void {
    const items = this.items;
    while (2 * i + 1 < items.length) {
      let child = 2 * i + 1;
      if (child + 1 < items.length && this.less(items[child + 1], items[child])) child++;
      if (!this.less(items[child], items[i])) return;
      [items[i], items[child]] = [items[child], items[i]];
      i = child;
    }
  }
}

function topK(values: number[], k: number): number[] {
  if (k <= 0) return [];
  const heap = new MinHeap<number>((a, b) => a < b); // smallest of the k largest on top
  for (const value of values) {
    if (heap.size < k) {
      heap.push(value);
    } else if (value > heap.peek()!) {
      heap.pop();
      heap.push(value);
    }
  }
  const result: number[] = [];
  while (heap.size > 0) result.push(heap.pop()!);
  return result.reverse();
}

type Entry = [value: number, list: number, index: number];

function merge(lists: number[][]): number[] {
  const first: Entry[] = [];
  lists.forEach((items, i) => {
    if (items.length > 0) first.push([items[0], i, 0]);
  });
  const heap = new MinHeap<Entry>((a, b) => a[0] < b[0], first);
  const merged: number[] = [];
  while (heap.size > 0) {
    const [value, i, j] = heap.pop()!;
    merged.push(value);
    if (j + 1 < lists[i].length) heap.push([lists[i][j + 1], i, j + 1]);
  }
  return merged;
}

console.log(topK([5, 1, 9, 3, 14, 8, 2], 3).join(" "));
console.log(merge([[1, 4, 9], [2, 3, 11], [], [5]]).join(" "));
```

All four print:

```text
14 9 8
1 2 3 4 5 9 11
```

The entries for merging carry the list number and position along with the value. In Python and C++, the list number also breaks ties.

## Complexity

| Operation | Time |
|---|---|
| Peek | O(1) |
| Push, pop | O(log n) |
| Build from n items | O(n) |
| Find or remove an arbitrary item | O(n) |

Push and pop move along one path, and a complete tree with n nodes has height log2 n, rounded down. A push also pays for the array growing, which is O(1) amortized. To find an arbitrary item you must scan, because the heap order says nothing about where it is.

**Top k** takes O(n log k) time and O(k) space for n values and k ≥ 2. Building a max-heap of all values and popping k times takes O(n + k log n) time, and O(n) space if you copy the input. Quickselect finds the k-th largest in O(n) average time, but needs all the data at once. Its worst case is O(n²), which a random pivot makes unlikely.

**Merging** k ≥ 2 lists with N items in total takes O(N log k) time, plus O(k) to set up. The heap uses O(k) space, and the output O(N).

Sorting by popping everything, **heapsort**, takes O(n log n) in the worst case. It isn't stable: equal items can change their relative order.

The `PriorityQueue` documentation says that `offer` and `poll` take O(log n) and `remove(Object)` takes linear time. The C++ standard says that `make_heap` uses at most 3n comparisons.

## Common mistakes

- **Using the wrong heap for top k.** A max-heap of size k can't tell you cheaply which winner to drop.
- **Forgetting the default order.** C++ gives the largest item first, Python and Java the smallest.
- **Iterating a heap and expecting sorted output.** Only repeated popping gives order.
- **Changing an item inside the heap.** The heap doesn't notice. Push a new entry in O(log n) and skip outdated ones when you pop them. The heap then grows with the number of changes, not only the number of items.
- **Comparing tuples that tie.** In Python, two entries with equal priority compare their next fields, which raises `TypeError` for objects without an order. Add a counter before the object.

Test with an empty heap, k = 0, k larger than the input, and duplicate values.

## When to use it

Use a heap when items arrive over time and you keep taking the smallest or largest: task scheduling, shortest paths, event simulation.

Sort instead when you have all the data and want all of it in order. Use a balanced tree when you also need to delete arbitrary keys or find neighbors. For only the single maximum of fixed data, one scan is enough.
