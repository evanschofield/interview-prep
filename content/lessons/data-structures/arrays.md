---
id: lesson-008
slug: arrays
title: Arrays
section: data-structures
order: 1
summary: Keep elements in one contiguous block to read any index in constant time, and pay for it when you insert in the middle.
minutes: 8
has_code: true
related_lessons: [complexity-analysis, amortized-analysis, linked-lists, strings]
related_problems: [shortest-return]
rapid_fire_topics: [arrays-and-strings]
self_check:
  - question: Why can an array read element i in constant time?
    answer: The elements are equally sized and contiguous, so the address is the start plus i times the slot size. That is one calculation, whatever the length.
  - question: You remove all zeros from an array by deleting each one as you find it. What does this cost, and what is better?
    answer: Each deletion shifts the later elements, so the worst case is O(n^2). Copy the elements that you keep forward with a write index, then cut off the tail, for O(n) time and O(1) extra space.
  - question: In Python, what does grid = [[0] * 3] * 2 create?
    answer: A list that holds the same inner list twice. Changing grid[0][0] also changes grid[1][0]. Use [[0] * 3 for _ in range(2)] to make two rows.
  - question: How do you rotate an array right by k places with constant extra space?
    answer: Take k modulo the length, reverse the whole array, then reverse the first k elements and the rest separately. Each element moves at most twice, so it takes O(n) time.
---

An **array** stores elements one after another in a single block of memory, and you reach each one by its **index**, its position counted from 0. A **static array** has a fixed length. A **dynamic array** grows when you append.

Interviewers ask about arrays very often, because hash tables, heaps, stacks and dynamic programming tables are often built on them. The questions test whether you can work in place and keep your indexes right. Many of them use two pointers (two indexes that move through the array), prefix sums (running totals) or a sliding window (a range whose ends move forward).

## Intuition

Picture a row of numbered lockers of equal width. To open locker 40 you walk straight to it, because you know where the row starts and how wide each locker is. To squeeze a new locker between 2 and 3, you must move every later one along.

## How it works

```text
index:     0     1     2     3     4
        +-----+-----+-----+-----+-----+
value:  |  7  |  3  |  9  |  4  |     |   size 4, capacity 5
        +-----+-----+-----+-----+-----+
address:  start + index * slot size
```

A dynamic array separates **size**, the elements in use, from **capacity**, the slots it has allocated. When an append finds no free slot, it allocates a larger block and copies everything. Capacity grows by a constant factor, so appending is O(1) amortized.

### Insert and delete

Inserting at index i shifts everything from i to the end one place right. Deleting shifts it left. At the end nothing shifts.

To delete many elements, don't delete them one at a time. Keep a **write index**: scan with a read position, and copy each element you keep to the write index. Then treat the write index as the new length.

```text
remove -1:  [7, -1, 3, 9, -1, 4]
read:        keep skip keep keep skip keep
result:     [7, 3, 9, 4 | left over]
```

### Reverse and rotate

To reverse, swap the two ends and move inward. Three reversals rotate right by k without a second array:

```text
start            [7, 3, 9, 4]    k = 2
reverse all      [4, 9, 3, 7]
reverse first 2  [9, 4, 3, 7]
reverse rest     [9, 4, 7, 3]
```

### Two dimensions

A grid is often an array of rows. `grid[r][c]` reads row r, then column c. Visiting row by row follows memory order within a row, which processor caches reward. In C++, one vector of `rows * cols` elements, indexed by `r * cols + c`, keeps the whole grid contiguous.

### In each language

| Language | Fixed length | Dynamic | What a slot holds |
|---|---|---|---|
| Python | `tuple` can't change | `list` | A reference to an object |
| Java | `int[]`, `String[]` | `ArrayList` | A primitive value, or a reference. `ArrayList<Integer>` holds references to boxed numbers, objects that wrap a primitive |
| C++ | `std::array`, built-in arrays | `std::vector` | The value itself |
| TypeScript | Typed arrays such as `Int32Array` | `Array` | Any value. Engines choose the memory layout |

The last row matters: a JavaScript `Array` is an object with numbered properties. Engines store a dense one compactly, but the language doesn't promise a layout.

Copies have a cost and a meaning. A Python slice creates a new list of references. `Arrays.copyOf` and a C++ vector copy allocate too. In all cases of references, the copy is **shallow**: both arrays point to the same objects.

## Code

The program removes a marker value in place, rotates the result, and creates a grid whose rows are independent.

```python
def remove_all(values, target):
    write = 0
    for value in values:
        if value != target:
            values[write] = value
            write += 1
    del values[write:]


def reverse(values, left, right):
    while left < right:
        values[left], values[right] = values[right], values[left]
        left += 1
        right -= 1


def rotate_right(values, k):
    """Rotates in place. k must not be negative."""
    if not values:
        return
    k %= len(values)
    reverse(values, 0, len(values) - 1)
    reverse(values, 0, k - 1)
    reverse(values, k, len(values) - 1)


readings = [7, -1, 3, 9, -1, 4]
remove_all(readings, -1)
print(*readings)
rotate_right(readings, 2)
print(*readings)
grid = [[0] * 3 for _ in range(2)]
grid[0][0] = 1
for row in grid:
    print(*row)
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.StringJoiner;

public class Main {
    static void removeAll(List<Integer> values, int target) {
        int write = 0;
        for (int value : values) {
            if (value != target) values.set(write++, value);
        }
        values.subList(write, values.size()).clear();
    }

    static void reverse(List<Integer> values, int left, int right) {
        while (left < right) {
            int held = values.get(left);
            values.set(left++, values.get(right));
            values.set(right--, held);
        }
    }

    /** Rotates in place. k must not be negative. */
    static void rotateRight(List<Integer> values, int k) {
        if (values.isEmpty()) return;
        k %= values.size();
        reverse(values, 0, values.size() - 1);
        reverse(values, 0, k - 1);
        reverse(values, k, values.size() - 1);
    }

    static void show(List<?> values) {
        var parts = new StringJoiner(" ");
        for (Object value : values) parts.add(value.toString());
        System.out.println(parts);
    }

    public static void main(String[] args) {
        var readings = new ArrayList<>(List.of(7, -1, 3, 9, -1, 4));
        removeAll(readings, -1);
        show(readings);
        rotateRight(readings, 2);
        show(readings);
        int[][] grid = new int[2][3];
        grid[0][0] = 1;
        for (int[] row : grid) System.out.println(row[0] + " " + row[1] + " " + row[2]);
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <utility>
#include <vector>

void remove_all(std::vector<int>& values, int target) {
    std::size_t write = 0;
    for (int value : values) {
        if (value != target) values[write++] = value;
    }
    values.resize(write);
}

// Reverses the half-open range [left, right), which also works when it is empty.
void reverse(std::vector<int>& values, std::size_t left, std::size_t right) {
    while (left + 1 < right) std::swap(values[left++], values[--right]);
}

void rotate_right(std::vector<int>& values, std::size_t k) {
    if (values.empty()) return;
    k %= values.size();
    reverse(values, 0, values.size());
    reverse(values, 0, k);
    reverse(values, k, values.size());
}

void show(const std::vector<int>& values) {
    for (std::size_t i = 0; i < values.size(); ++i) std::cout << (i ? " " : "") << values[i];
    std::cout << "\n";
}

int main() {
    std::vector<int> readings{7, -1, 3, 9, -1, 4};
    remove_all(readings, -1);
    show(readings);
    rotate_right(readings, 2);
    show(readings);
    std::vector<std::vector<int>> grid(2, std::vector<int>(3, 0));
    grid[0][0] = 1;
    for (const auto& row : grid) show(row);
}
```

```typescript
function removeAll(values: number[], target: number): void {
  let write = 0;
  for (const value of values) {
    if (value !== target) values[write++] = value;
  }
  values.length = write;
}

function reverse(values: number[], left: number, right: number): void {
  while (left < right) {
    [values[left], values[right]] = [values[right], values[left]];
    left++;
    right--;
  }
}

/** Rotates in place. k must not be negative. */
function rotateRight(values: number[], k: number): void {
  if (values.length === 0) return;
  k %= values.length;
  reverse(values, 0, values.length - 1);
  reverse(values, 0, k - 1);
  reverse(values, k, values.length - 1);
}

const readings = [7, -1, 3, 9, -1, 4];
removeAll(readings, -1);
console.log(readings.join(" "));
rotateRight(readings, 2);
console.log(readings.join(" "));
const grid = Array.from({ length: 2 }, () => new Array<number>(3).fill(0));
grid[0][0] = 1;
for (const row of grid) console.log(row.join(" "));
```

All four print:

```text
7 3 9 4
9 4 7 3
1 0 0
0 0 0
```

## Complexity

For a dynamic array of n elements:

| Operation | Time | Why |
|---|---|---|
| Read or write by index | O(1) | One address calculation |
| Append | O(1) amortized, O(n) worst | A resize copies everything |
| Remove the last element | O(1) | Nothing shifts. Some implementations shrink the block now and then, which keeps it O(1) amortized |
| Insert or delete at index i | O(n - i), plus any resize | Later elements shift |
| Search unsorted | O(n) | It may check every element |
| Search sorted | O(log n) | Binary search |
| Copy or slice of length k | O(k) | Each element is copied |

Removing with a write index and rotating by reversal take O(n) time and O(1) extra space: each element moves a fixed number of times. Rotating with slices, such as `values[-k:] + values[:-k]`, is also O(n) time but allocates O(n) space. Building the grid costs O(rows × cols) time and space.

The array itself uses space in proportion to its capacity, which can exceed its size.

## Common mistakes

- **Off-by-one bounds.** The last index is `n - 1`. Decide whether each range includes its end, and stay consistent.
- **Negative indexes.** Python reads `values[-1]` as the last element, so a bug passes silently. Java throws, C++ has undefined behavior and TypeScript returns `undefined`.
- **Repeated rows.** `[[0] * 3] * 2` in Python and `new Array(2).fill([0, 0, 0])` in JavaScript put one row in every slot.
- **Changing length while iterating.** Deleting from a list inside a loop over it skips elements or raises an error.
- **Holding a C++ reference across growth.** A `push_back` that resizes invalidates every pointer, reference and iterator into the vector.

Test an empty array, one element, `k` larger than the length, and a value that appears everywhere or nowhere.

## When to use it

Use an array when you read by position, scan in order or sort. It is the default choice, with little memory overhead per element in a primitive or value array.

Choose another structure when you insert or remove at the front often (a deque), look up by key (a hash table), keep data sorted while it changes (a balanced tree), or repeatedly take the smallest or largest item (a heap).
