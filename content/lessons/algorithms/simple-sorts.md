---
id: lesson-040
slug: simple-sorts
title: Simple sorts
section: algorithms
order: 1
summary: Insertion, selection and bubble sort, what stability means, and why fast libraries still use insertion sort for short ranges.
minutes: 8
has_code: true
visualization: insertion-sort
related_lessons: [complexity-analysis, arrays, merge-sort, quicksort]
related_problems: []
rapid_fire_topics: [sorting, complexity]
self_check:
  - question: Why is insertion sort fast on data that is almost sorted?
    answer: It takes about n steps plus one shift for each inversion, a pair in the wrong order. Almost sorted data has few inversions.
  - question: Why is the usual selection sort unstable?
    answer: It swaps the smallest remaining item with the item at the front of the unsorted part. That swap can carry the front item past another item with an equal key.
  - question: Which of the three sorts needs the fewest writes to the array in the worst case, and how many?
    answer: Selection sort. It swaps at most once per pass, so at most n - 1 swaps, although it still makes about n²/2 comparisons.
  - question: What does bubble sort need to finish in linear time on sorted input?
    answer: A flag that records whether a pass swapped anything. A pass without a swap proves that the list is sorted, so the loop can stop.
---

**Insertion sort**, **selection sort** and **bubble sort** order a list by moving items within it. Each takes quadratic time in the worst case, so you don't use them on large random data.

Interviewers ask about them because they test whether you can state what a loop keeps true, and tell a best case from a worst case. Insertion sort also runs inside many fast library sorts.

## Intuition

A bakery writes each order on a slip and gets the slips in the order in which customers call. You want them sorted by pickup hour.

- **Insertion sort:** take the next slip and slide it left past every slip with a later hour.
- **Selection sort:** search the unsorted slips for the earliest hour, and swap that slip into the next position.
- **Bubble sort:** walk along the row and swap any two neighbors in the wrong order. Repeat until a walk changes nothing.

## How it works

Each sort grows a finished part, and its **invariant**, the statement that holds after every pass, says what "finished" means.

| Sort | After pass k |
|---|---|
| Insertion | The first k + 1 items are in order among themselves |
| Selection | The first k positions hold the k smallest items, in their final places |
| Bubble | The last k positions hold the k largest items, in their final places |

Insertion sort on the hours `9 14 11 8`:

```text
start      9 | 14 11 8
insert 14  9 14 | 11 8      no shift
insert 11  9 11 14 | 8      14 shifts
insert 8   8 9 11 14 |      14, 11 and 9 shift
```

### Stability

A sort is **stable** if items with equal keys keep their original order. It matters when an item carries more than its key: a stable sort by hour leaves two 11 o'clock orders in the order in which they arrived. You can also sort by a second key first and then stably by the main key.

Insertion sort is stable because it shifts only items that are strictly later. Bubble sort is stable because it swaps only neighbors that are strictly out of order. Selection sort, as usually written, isn't: its swap jumps over the items in between. Shifting those items instead of swapping makes it stable, at the price of more writes.

You can make any sort stable by using the original position as a tie-breaker, which costs O(n) extra memory.

### Inversions

An **inversion** is a pair of items in the wrong order. One swap of two neighbors that are in the wrong order removes exactly one inversion. So insertion sort shifts, and bubble sort swaps, exactly as many times as the input has inversions. A reversed list of n distinct items has n(n - 1)/2 of them, and a sorted list has none.

This gives insertion sort a running time of O(n + d) for d inversions. If every item starts at most k places from its sorted position, d is O(nk), so the sort takes O(n + nk) time.

## Code

Each function sorts a copy of the orders by hour and counts comparisons of hours. The second set of lines runs the same sorts on input that is already sorted.

```python
def insertion_sort(orders):
    a, comparisons = list(orders), 0
    for i in range(1, len(a)):
        item, j = a[i], i - 1
        while j >= 0:
            comparisons += 1
            if a[j][1] <= item[1]:
                break
            a[j + 1] = a[j]
            j -= 1
        a[j + 1] = item
    return a, comparisons


def selection_sort(orders):
    a, comparisons = list(orders), 0
    for i in range(len(a) - 1):
        best = i
        for j in range(i + 1, len(a)):
            comparisons += 1
            if a[j][1] < a[best][1]:
                best = j
        a[i], a[best] = a[best], a[i]
    return a, comparisons


def bubble_sort(orders):
    a, comparisons = list(orders), 0
    for end in range(len(a) - 1, 0, -1):
        swapped = False
        for j in range(end):
            comparisons += 1
            if a[j][1] > a[j + 1][1]:
                a[j], a[j + 1] = a[j + 1], a[j]
                swapped = True
        if not swapped:
            break
    return a, comparisons


def show(label, result):
    orders, comparisons = result
    print(f"{label}: {' '.join(name for name, _ in orders)} ({comparisons})")


orders = [("Ines", 11), ("Wim", 11), ("Pia", 9), ("Otto", 14), ("Lena", 9), ("Ruud", 8)]
show("insertion", insertion_sort(orders))
show("selection", selection_sort(orders))
show("bubble", bubble_sort(orders))
done = insertion_sort(orders)[0]
show("insertion again", insertion_sort(done))
show("selection again", selection_sort(done))
show("bubble again", bubble_sort(done))
```

```java
public class Main {
    record Order(String name, int hour) {}

    static int comparisons;

    static Order[] insertionSort(Order[] orders) {
        Order[] a = orders.clone();
        comparisons = 0;
        for (int i = 1; i < a.length; i++) {
            Order item = a[i];
            int j = i - 1;
            while (j >= 0) {
                comparisons++;
                if (a[j].hour() <= item.hour()) break;
                a[j + 1] = a[j];
                j--;
            }
            a[j + 1] = item;
        }
        return a;
    }

    static Order[] selectionSort(Order[] orders) {
        Order[] a = orders.clone();
        comparisons = 0;
        for (int i = 0; i < a.length - 1; i++) {
            int best = i;
            for (int j = i + 1; j < a.length; j++) {
                comparisons++;
                if (a[j].hour() < a[best].hour()) best = j;
            }
            Order held = a[i];
            a[i] = a[best];
            a[best] = held;
        }
        return a;
    }

    static Order[] bubbleSort(Order[] orders) {
        Order[] a = orders.clone();
        comparisons = 0;
        for (int end = a.length - 1; end > 0; end--) {
            boolean swapped = false;
            for (int j = 0; j < end; j++) {
                comparisons++;
                if (a[j].hour() > a[j + 1].hour()) {
                    Order held = a[j];
                    a[j] = a[j + 1];
                    a[j + 1] = held;
                    swapped = true;
                }
            }
            if (!swapped) break;
        }
        return a;
    }

    static void show(String label, Order[] result) {
        var line = new StringBuilder(label + ":");
        for (Order order : result) line.append(' ').append(order.name());
        System.out.println(line + " (" + comparisons + ")");
    }

    public static void main(String[] args) {
        Order[] orders = {
            new Order("Ines", 11), new Order("Wim", 11), new Order("Pia", 9),
            new Order("Otto", 14), new Order("Lena", 9), new Order("Ruud", 8)
        };
        show("insertion", insertionSort(orders));
        show("selection", selectionSort(orders));
        show("bubble", bubbleSort(orders));
        Order[] done = insertionSort(orders);
        show("insertion again", insertionSort(done));
        show("selection again", selectionSort(done));
        show("bubble again", bubbleSort(done));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

struct Order {
    std::string name;
    int hour;
};

struct Result {
    std::vector<Order> orders;
    int comparisons = 0;
};

Result insertion_sort(std::vector<Order> a) {
    int comparisons = 0;
    for (std::size_t i = 1; i < a.size(); ++i) {
        Order item = a[i];
        std::size_t j = i;  // the free position
        while (j > 0) {
            ++comparisons;
            if (a[j - 1].hour <= item.hour) break;
            a[j] = a[j - 1];
            --j;
        }
        a[j] = item;
    }
    return {a, comparisons};
}

Result selection_sort(std::vector<Order> a) {
    int comparisons = 0;
    for (std::size_t i = 0; i + 1 < a.size(); ++i) {
        std::size_t best = i;
        for (std::size_t j = i + 1; j < a.size(); ++j) {
            ++comparisons;
            if (a[j].hour < a[best].hour) best = j;
        }
        std::swap(a[i], a[best]);
    }
    return {a, comparisons};
}

Result bubble_sort(std::vector<Order> a) {
    int comparisons = 0;
    for (std::size_t end = a.size(); end > 1; --end) {
        bool swapped = false;
        for (std::size_t j = 0; j + 1 < end; ++j) {
            ++comparisons;
            if (a[j].hour > a[j + 1].hour) {
                std::swap(a[j], a[j + 1]);
                swapped = true;
            }
        }
        if (!swapped) break;
    }
    return {a, comparisons};
}

void show(const std::string& label, const Result& result) {
    std::cout << label << ":";
    for (const Order& order : result.orders) std::cout << ' ' << order.name;
    std::cout << " (" << result.comparisons << ")\n";
}

int main() {
    std::vector<Order> orders{{"Ines", 11}, {"Wim", 11}, {"Pia", 9}, {"Otto", 14}, {"Lena", 9}, {"Ruud", 8}};
    show("insertion", insertion_sort(orders));
    show("selection", selection_sort(orders));
    show("bubble", bubble_sort(orders));
    auto done = insertion_sort(orders).orders;
    show("insertion again", insertion_sort(done));
    show("selection again", selection_sort(done));
    show("bubble again", bubble_sort(done));
}
```

```typescript
type Order = [name: string, hour: number];
type Result = [orders: Order[], comparisons: number];

function insertionSort(orders: Order[]): Result {
  const a = [...orders];
  let comparisons = 0;
  for (let i = 1; i < a.length; i++) {
    const item = a[i]!;
    let j = i - 1;
    while (j >= 0) {
      comparisons++;
      if (a[j]![1] <= item[1]) break;
      a[j + 1] = a[j]!;
      j--;
    }
    a[j + 1] = item;
  }
  return [a, comparisons];
}

function selectionSort(orders: Order[]): Result {
  const a = [...orders];
  let comparisons = 0;
  for (let i = 0; i < a.length - 1; i++) {
    let best = i;
    for (let j = i + 1; j < a.length; j++) {
      comparisons++;
      if (a[j]![1] < a[best]![1]) best = j;
    }
    [a[i], a[best]] = [a[best]!, a[i]!];
  }
  return [a, comparisons];
}

function bubbleSort(orders: Order[]): Result {
  const a = [...orders];
  let comparisons = 0;
  for (let end = a.length - 1; end > 0; end--) {
    let swapped = false;
    for (let j = 0; j < end; j++) {
      comparisons++;
      if (a[j]![1] > a[j + 1]![1]) {
        [a[j], a[j + 1]] = [a[j + 1]!, a[j]!];
        swapped = true;
      }
    }
    if (!swapped) break;
  }
  return [a, comparisons];
}

function show(label: string, [orders, comparisons]: Result): void {
  console.log(`${label}: ${orders.map(([name]) => name).join(" ")} (${comparisons})`);
}

const orders: Order[] = [["Ines", 11], ["Wim", 11], ["Pia", 9], ["Otto", 14], ["Lena", 9], ["Ruud", 8]];
show("insertion", insertionSort(orders));
show("selection", selectionSort(orders));
show("bubble", bubbleSort(orders));
const done = insertionSort(orders)[0];
show("insertion again", insertionSort(done));
show("selection again", selectionSort(done));
show("bubble again", bubbleSort(done));
```

All four print:

```text
insertion: Ruud Pia Lena Ines Wim Otto (13)
selection: Ruud Pia Lena Wim Ines Otto (15)
bubble: Ruud Pia Lena Ines Wim Otto (15)
insertion again: Ruud Pia Lena Ines Wim Otto (5)
selection again: Ruud Pia Lena Ines Wim Otto (15)
bubble again: Ruud Pia Lena Ines Wim Otto (5)
```

Selection sort lists Wim before Ines, although Ines called first. On its first pass it swapped her slip with Ruud's, which moved it behind Wim's.

## Complexity

| Sort | Best | Average and worst | Swaps or shifts | Extra space |
|---|---|---|---|---|
| Insertion | O(n) | O(n²) | One shift per inversion | O(1) |
| Selection | O(n²) | O(n²) | At most n - 1 swaps | O(1) |
| Bubble with the flag | O(n) | O(n²) | One swap per inversion | O(1) |

- **Insertion:** item i is compared at most i times, which adds up to n(n - 1)/2. A random order of distinct items has n(n - 1)/4 inversions on average, half the maximum, so the average is still quadratic.
- **Selection:** the inner loop never stops early. It makes n(n - 1)/2 comparisons on every input.
- **Bubble:** sorted input ends after one pass. One small item at the far end moves only one place per pass, so `2 3 4 5 1` still needs the maximum number of passes.

The space figures are for the sort itself. The programs above copy the input first, which takes O(n).

### Why libraries use insertion sort

For a handful of items, the constant factors matter more than the growth rate. Insertion sort is a short loop over neighboring memory, needs no recursion or buffer, and finishes early on ordered data. Fast sorts therefore hand short ranges to it:

- GCC's `std::sort` leaves ranges of up to 16 elements for a final insertion sort.
- CPython's sort and V8's array sort extend short sorted runs with **binary insertion sort**.
- OpenJDK sorts short ranges with insertion sort variants, both for primitives and for objects.

These are details of current implementations, not promises of the languages. Binary insertion sort finds each position by [binary search](/learn/binary-search), so it makes O(n log n) comparisons, but the shifting is still quadratic.

## Common mistakes

- **Using `>=` in the shifting test.** Equal items then move past each other, and the sort is no longer stable.
- **Overwriting the item being inserted.** Save it before the first shift.
- **Running every bubble pass in full.** Without the flag, sorted input costs as much as reversed input.
- **Quoting one complexity.** Say which case you mean and which input causes it.
- **Forgetting the empty list.** Loops bounded by `size() - 1` wrap around in C++, because `size()` is unsigned.

## When to use it

Use insertion sort for short or almost sorted data, and to keep a small list in order as items arrive. Selection sort fits when writing an item costs far more than comparing two, and stability doesn't matter. Bubble sort is mainly a teaching tool, since insertion sort moves items as often as bubble sort swaps them, usually with fewer comparisons.

For large inputs, use your language's sort, or an O(n log n) method such as [merge sort](/learn/merge-sort) or [quicksort](/learn/quicksort).
