---
id: lesson-041
slug: merge-sort
title: Merge sort
section: algorithms
order: 2
summary: Sort by splitting and merging in O(n log n) time, keep equal items in order, sort linked lists and count inversions.
minutes: 10
has_code: true
visualization: merge-sort
related_lessons: [simple-sorts, quicksort, linked-lists, recursion]
related_problems: []
rapid_fire_topics: [sorting, complexity, linked-lists]
self_check:
  - question: Which single comparison in the merge step makes merge sort stable?
    answer: When the two front items have equal keys, take the one from the left half. Take from the right only if it is strictly smaller.
  - question: Why does merge sort suit a linked list better than an array does, in terms of memory?
    answer: Merging lists only relinks existing nodes, so no buffer of n items is needed. The recursive version still uses O(log n) call stack.
  - question: While merging, you take an item from the right half. How many inversions does that account for?
    answer: One for each item still waiting in the left half, because each of them is larger and stood before it. This holds when ties are taken from the left.
  - question: How much time does it take to count the inversions of n items with merge sort, and what type should hold the count?
    answer: O(n log n). The count can reach n(n - 1)/2, which exceeds a 32-bit integer from n = 65,537, so use a 64-bit type in Java and C++.
---

**Merge sort** splits a list into halves, sorts each half the same way, and merges the two sorted halves into one.

Interviewers ask about it because its cost is easy to prove, its merge step appears in many other problems, and a small change makes it count how disordered a list is.

## Intuition

Two friends have each sorted a pile of exam papers by score. To combine the piles, you look only at the two top papers, move the lower one to the output, and repeat. No paper is looked at again once it has moved. Merge sort gets its sorted piles by doing the same thing to smaller piles, down to single papers.

## How it works

```text
              27 14 31 14 9
           27 14        31 14 9
         27     14    31     14 9
                             14   9
                               9 14
         14 27          9 14 31
              9 14 14 27 31
```

The top part splits until each piece has at most one item, which is sorted by definition. The bottom part merges pieces back.

To merge, keep one position in each half. Take the right item only if it is strictly smaller than the left one, and otherwise take the left item. When one half runs out, append the rest of the other.

That tie rule makes the sort **stable**: items with equal keys keep their original order.

### Sorting a linked list

A list has no cheap access to its middle, but it has cheap relinking. Find the middle with a slow and a fast pointer, cut the list there, sort both parts and merge by changing `next` pointers. No item is copied.

A **bottom-up** merge sort avoids recursion: it merges runs of length 1, then 2, then 4, and so on. On a linked list this needs only O(1) extra memory.

### Counting inversions

An **inversion** is a pair of positions i < j where the item at i is larger than the item at j. Checking every pair costs O(n²). Merge sort sees all pairs in groups.

Each pair lies in the left half, in the right half, or across the two. The recursive calls count the first two kinds. For a cross pair, watch the merge: when you take an item from the right half, every item still waiting in the left half is larger than it and stood before it. Add the number of waiting items. Equal items aren't an inversion, which the tie rule already respects.

For example, merging the left half `14 27` with the right half `9 14 31`:

```text
take 9   from the right, 14 and 27 wait   +2
take 14  from the left (tie)
take 14  from the right, 27 waits         +1
take 27, then 31                           +0
```

### Data that doesn't fit in memory

Sort chunks that fit, write each to disk, then merge the sorted files. With a heap of the k front items, merging k files of n items in total takes O(n log k) time. Reading each file front to back is what disks do well.

## Code

The program takes the run times of a ski race, listed in starting order. It sorts the racers by time, counts the pairs in which the later starter was faster, and sorts the same times as a linked list.

```python
def merge_sort(items, key):
    """Returns the items in stable order of key, and the number of inversions."""
    if len(items) <= 1:
        return list(items), 0
    mid = len(items) // 2
    left, a = merge_sort(items[:mid], key)
    right, b = merge_sort(items[mid:], key)
    merged, count, i, j = [], a + b, 0, 0
    while i < len(left) and j < len(right):
        if key(right[j]) < key(left[i]):
            merged.append(right[j])
            count += len(left) - i
            j += 1
        else:
            merged.append(left[i])
            i += 1
    merged += left[i:] + right[j:]
    return merged, count


class Node:
    def __init__(self, value, next=None):
        self.value, self.next = value, next


def sort_list(head):
    if head is None or head.next is None:
        return head
    slow, fast = head, head.next
    while fast and fast.next:
        slow, fast = slow.next, fast.next.next
    second, slow.next = slow.next, None
    return merge(sort_list(head), sort_list(second))


def merge(a, b):
    dummy = tail = Node(0)
    while a and b:
        if b.value < a.value:
            tail.next, b = b, b.next
        else:
            tail.next, a = a, a.next
        tail = tail.next
    tail.next = a or b
    return dummy.next


times = [5812, 5640, 5720, 5640, 5533, 5761]  # hundredths of a second
bibs = range(len(times))
standings, overtaken = merge_sort(bibs, key=lambda bib: times[bib])
print("standings by bib:", *(bib + 1 for bib in standings))
print("pairs where the later starter was faster:", overtaken)

head = None
for time in reversed(times):
    head = Node(time, head)
node, sorted_times = sort_list(head), []
while node:
    sorted_times.append(node.value)
    node = node.next
print("linked list:", *sorted_times)
```

```java
public class Main {
    /**
     * Sorts bibs[lo, hi) by time, stably, and returns the number of inversions.
     * Needs 0 <= lo <= hi <= bibs.length and buffer.length >= hi.
     */
    static long mergeSort(int[] bibs, int[] buffer, int[] times, int lo, int hi) {
        if (hi - lo <= 1) return 0;
        int mid = lo + (hi - lo) / 2;
        long count = mergeSort(bibs, buffer, times, lo, mid) + mergeSort(bibs, buffer, times, mid, hi);
        int i = lo, j = mid;
        for (int out = lo; out < hi; out++) {
            if (i < mid && (j == hi || times[bibs[j]] >= times[bibs[i]])) {
                buffer[out] = bibs[i++];
            } else {
                count += mid - i;
                buffer[out] = bibs[j++];
            }
        }
        System.arraycopy(buffer, lo, bibs, lo, hi - lo);
        return count;
    }

    static class Node {
        final int value;
        Node next;

        Node(int value, Node next) {
            this.value = value;
            this.next = next;
        }
    }

    static Node sortList(Node head) {
        if (head == null || head.next == null) return head;
        Node slow = head, fast = head.next;
        while (fast != null && fast.next != null) {
            slow = slow.next;
            fast = fast.next.next;
        }
        Node second = slow.next;
        slow.next = null;
        return merge(sortList(head), sortList(second));
    }

    static Node merge(Node a, Node b) {
        Node dummy = new Node(0, null), tail = dummy;
        while (a != null && b != null) {
            if (b.value < a.value) {
                tail.next = b;
                b = b.next;
            } else {
                tail.next = a;
                a = a.next;
            }
            tail = tail.next;
        }
        tail.next = a != null ? a : b;
        return dummy.next;
    }

    public static void main(String[] args) {
        int[] times = {5812, 5640, 5720, 5640, 5533, 5761}; // hundredths of a second
        int[] bibs = new int[times.length];
        for (int i = 0; i < bibs.length; i++) bibs[i] = i;
        long overtaken = mergeSort(bibs, new int[bibs.length], times, 0, bibs.length);
        var line = new StringBuilder("standings by bib:");
        for (int bib : bibs) line.append(' ').append(bib + 1);
        System.out.println(line);
        System.out.println("pairs where the later starter was faster: " + overtaken);

        Node head = null;
        for (int i = times.length - 1; i >= 0; i--) head = new Node(times[i], head);
        line = new StringBuilder("linked list:");
        for (Node node = sortList(head); node != null; node = node.next) line.append(' ').append(node.value);
        System.out.println(line);
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <vector>

// Sorts bibs[lo, hi) by time, stably, and returns the number of inversions.
// Needs 0 <= lo <= hi <= bibs.size() and buffer.size() >= hi.
long long merge_sort(std::vector<int>& bibs, std::vector<int>& buffer,
                     const std::vector<int>& times, std::size_t lo, std::size_t hi) {
    if (hi - lo <= 1) return 0;
    std::size_t mid = lo + (hi - lo) / 2;
    long long count = merge_sort(bibs, buffer, times, lo, mid) + merge_sort(bibs, buffer, times, mid, hi);
    std::size_t i = lo, j = mid;
    for (std::size_t out = lo; out < hi; ++out) {
        if (i < mid && (j == hi || times[bibs[j]] >= times[bibs[i]])) {
            buffer[out] = bibs[i++];
        } else {
            count += static_cast<long long>(mid - i);
            buffer[out] = bibs[j++];
        }
    }
    std::copy(buffer.begin() + lo, buffer.begin() + hi, bibs.begin() + lo);
    return count;
}

struct Node {
    int value;
    Node* next;
};

Node* merge(Node* a, Node* b) {
    Node dummy{0, nullptr};
    Node* tail = &dummy;
    while (a && b) {
        Node*& smaller = b->value < a->value ? b : a;
        tail->next = smaller;
        tail = smaller;
        smaller = smaller->next;
    }
    tail->next = a ? a : b;
    return dummy.next;
}

Node* sort_list(Node* head) {
    if (!head || !head->next) return head;
    Node* slow = head;
    Node* fast = head->next;
    while (fast && fast->next) {
        slow = slow->next;
        fast = fast->next->next;
    }
    Node* second = slow->next;
    slow->next = nullptr;
    return merge(sort_list(head), sort_list(second));
}

int main() {
    std::vector<int> times{5812, 5640, 5720, 5640, 5533, 5761};  // hundredths of a second
    std::vector<int> bibs{0, 1, 2, 3, 4, 5};
    std::vector<int> buffer(bibs.size());
    long long overtaken = merge_sort(bibs, buffer, times, 0, bibs.size());
    std::cout << "standings by bib:";
    for (int bib : bibs) std::cout << ' ' << bib + 1;
    std::cout << "\npairs where the later starter was faster: " << overtaken << "\n";

    std::vector<Node> nodes;  // owns the nodes
    for (int time : times) nodes.push_back({time, nullptr});
    for (std::size_t i = 0; i + 1 < nodes.size(); ++i) nodes[i].next = &nodes[i + 1];
    std::cout << "linked list:";
    for (Node* node = sort_list(&nodes[0]); node; node = node->next) std::cout << ' ' << node->value;
    std::cout << "\n";
}
```

```typescript
/** Returns the items in stable order of key, and the number of inversions. */
function mergeSort<T>(items: T[], key: (item: T) => number): [T[], number] {
  if (items.length <= 1) return [[...items], 0];
  const mid = Math.floor(items.length / 2);
  const [left, a] = mergeSort(items.slice(0, mid), key);
  const [right, b] = mergeSort(items.slice(mid), key);
  const merged: T[] = [];
  let count = a + b;
  let i = 0;
  let j = 0;
  while (i < left.length && j < right.length) {
    if (key(right[j]!) < key(left[i]!)) {
      merged.push(right[j++]!);
      count += left.length - i;
    } else {
      merged.push(left[i++]!);
    }
  }
  return [merged.concat(left.slice(i), right.slice(j)), count];
}

type ListNode = { value: number; next: ListNode | null };

function sortList(head: ListNode | null): ListNode | null {
  if (!head || !head.next) return head;
  let slow = head;
  let fast: ListNode | null = head.next;
  while (fast && fast.next) {
    slow = slow.next!;
    fast = fast.next.next;
  }
  const second = slow.next;
  slow.next = null;
  return merge(sortList(head), sortList(second));
}

function merge(a: ListNode | null, b: ListNode | null): ListNode | null {
  const dummy: ListNode = { value: 0, next: null };
  let tail = dummy;
  while (a && b) {
    if (b.value < a.value) {
      tail.next = b;
      tail = b;
      b = b.next;
    } else {
      tail.next = a;
      tail = a;
      a = a.next;
    }
  }
  tail.next = a ?? b;
  return dummy.next;
}

const times = [5812, 5640, 5720, 5640, 5533, 5761]; // hundredths of a second
const bibs = times.map((_, i) => i);
const [standings, overtaken] = mergeSort(bibs, (bib) => times[bib]!);
console.log(`standings by bib: ${standings.map((bib) => bib + 1).join(" ")}`);
console.log(`pairs where the later starter was faster: ${overtaken}`);

let head: ListNode | null = null;
for (let i = times.length - 1; i >= 0; i--) head = { value: times[i]!, next: head };
const sortedTimes: number[] = [];
for (let node = sortList(head); node; node = node.next) sortedTimes.push(node.value);
console.log(`linked list: ${sortedTimes.join(" ")}`);
```

All four print:

```text
standings by bib: 5 2 4 3 6 1
pairs where the later starter was faster: 9
linked list: 5533 5640 5640 5720 5761 5812
```

Bibs 2 and 4 have the same time. The stable sort lists bib 2 first, and the pair doesn't count as an inversion, because neither was faster.

## Complexity

| Version | Time | Extra space |
|---|---|---|
| Array, top-down with one shared buffer | O(n log n) | O(n) |
| Linked list, top-down | O(n log n) | O(log n) stack |
| Linked list, bottom-up | O(n log n) | O(1) |
| Counting inversions | O(n log n) | O(n) |

- **Time:** halving n items until single items remain gives about log2 n levels. All the merges of one level together handle n items, so each level costs O(n). The best, average and worst cases are all Θ(n log n) for the versions above, because they always split and merge. Finding list middles also costs O(n) per level.
- **Array space:** the Java and C++ versions reuse one buffer of n items, plus O(log n) stack. The Python and TypeScript versions create slices and new lists at every level. They allocate O(n log n) items over the whole run, but only O(n) are alive at once.
- **Lower bound:** a sort that learns about keys only by comparing them needs Ω(n log n) comparisons in the worst case, so merge sort's growth rate can't be improved within that model.

A simple test before merging, "is the last left item at most the first right item?", lets you skip the merge. In a version that works in one shared buffer, sorted input then costs O(n). Library sorts such as Timsort, in CPython, take this idea further by finding runs that are already ordered.

## Sorting without comparisons

The lower bound holds for sorts that only compare keys. A comparison of distinct keys has two answers, so telling n! possible orders apart takes at least log2(n!) comparisons, which is Ω(n log n). A sort that uses a key, or a digit of it, as an array index can choose among many places in one step.

### Counting sort

Seedling trays carry the week in which they were sown, from 0 to 2:

```text
input:  basil 2, leek 0, kale 2, chard 1, dill 0

week                      0   1   2
1. count each week        2   1   2
2. first output position  0   2   3    running total of the counts before it
3. place each tray, in input order, at its week's position, then add 1

output: leek 0, dill 0, chard 1, basil 2, kale 2
```

For n items with integer keys from 0 to k - 1, this takes O(n + k) time and O(n + k) extra space for the output and the counts. It is **stable**: trays of one week leave in the order in which they came.

### Radix sort

**Radix sort** handles larger keys one digit at a time. This version starts with the least significant digit (LSD) and sorts by each digit with counting sort. On four locker codes:

```text
input:        412  135  432  115
by ones:      412  432  135  115
by tens:      412  115  432  135
by hundreds:  115  135  412  432
```

Each pass after the first must be stable. In the last pass, 115 and 135 tie on the hundreds digit, and only stability keeps the order that the tens pass gave them.

With d digits in base b, it takes O(d(n + b)) time and O(n + b) extra space. A larger base means fewer digits but more counters. For non-negative integers below n³ in base n, d is at most 3, so the time is O(n).

### When not to use them

- **The key range is far larger than n.** Ten keys up to a billion would need a billion counters for counting sort.
- **The order comes from a comparison rule** that you can't turn into small integers or digits. Negative integers work after you subtract the smallest key.
- **Keys are long or n is small.** The d passes and the counters can cost more than a comparison sort.
- **Memory is tight.** Both need a second array in the forms above.

## Common mistakes

- **Taking from the right on a tie.** The sort loses stability, and the inversion count includes equal pairs.
- **Adding 1 per right-hand item.** Add the number of items left waiting in the left half.
- **Forgetting the leftovers** when one half runs out.
- **Not cutting the list.** Without setting `next` to null at the middle, the recursion never shrinks.
- **Starting `fast` at the head in this split.** With two nodes, `slow` then ends on the second one and the first part keeps both.

## When to use it

Choose merge sort when you need stability with a guaranteed O(n log n), when you sort linked lists or files, or when a problem asks you to count pairs across positions, such as "how many later values are smaller".

Choose something else when memory is tight and stability doesn't matter: heap sort runs in place in O(n log n). For arrays of numbers in memory, [quicksort](/learn/quicksort) variants are often faster in practice. For short ranges, [insertion sort](/learn/simple-sorts) wins.
