---
id: lesson-023
slug: fenwick-trees
title: Fenwick trees
section: data-structures
order: 16
summary: Keep prefix sums that stay current under updates, using one array and the lowest set bit of each index.
minutes: 8
has_code: true
related_lessons: [segment-trees, arrays, complexity-analysis]
related_problems: []
rapid_fire_topics: [trees]
self_check:
  - question: Which block of values does position 12 of a Fenwick tree cover?
    answer: Positions 9 to 12. In binary 12 is 1100, its lowest set bit is 4, so the block has length 4 and ends at 12.
  - question: Why can a Fenwick tree answer range sums but not, in its plain form, range maximums?
    answer: A range is the difference of two prefixes. Sum has an inverse, subtraction, but knowing two prefix maximums does not determine the maximum of the values between them.
  - question: Why does a prefix query take O(log n)?
    answer: Each step removes the lowest set bit of the index, and an index up to n has at most floor(log2 n) + 1 set bits.
  - question: How do you set a position to a new value in a sum tree?
    answer: Keep the current values, and add the difference between the new and the old value.
---

A **Fenwick tree**, or **binary indexed tree**, answers prefix questions over an array that changes. It does so with one extra array of n entries and two loops of a few lines each.

Interviewers ask for running totals with updates, counting inversions (pairs that are out of order), and how this differs from a segment tree.

## Intuition

A cashier totals a day's takings from a few subtotals: one for a block of eight receipts, one for a block of four, one for the last receipt. Thirteen receipts are 8 + 4 + 1, the binary digits of 13. A Fenwick tree stores subtotals for exactly such blocks.

## How it works

Number positions from 1. The **lowest set bit** of i, written `i & -i`, is the largest power of two that divides i. Entry `tree[i]` holds the sum of that many values ending at position i:

```text
position      1    2    3    4    5    6    7    8
binary      001  010  011  100  101  110  111 1000
lowest bit    1    2    1    4    1    2    1    8

tree[1]       1
tree[2]       1----2
tree[3]                 3
tree[4]       1--------------4
tree[5]                           5
tree[6]                           5----6
tree[7]                                     7
tree[8]       1----------------------------------8
```

**Prefix sum** of the first 7 values: take `tree[7]` (position 7), then drop its lowest bit to reach 6, take `tree[6]` (positions 5 to 6), then 4, take `tree[4]` (positions 1 to 4). Three blocks, no overlap.

**Add** to position 5: update `tree[5]`, then add the lowest bit to reach 6, then 8. These are all the blocks that contain position 5.

```text
query:   i -= i & -i   until i is 0
update:  i += i & -i   until i passes n
```

The expression `i & -i` works because negating a two's complement number flips every bit and adds 1, which leaves only the lowest set bit in common.

### Which operations need an inverse

A prefix query combines blocks. An update pushes a change into the blocks that contain a position. Neither needs to undo anything, so an operation such as sum, maximum or greatest common divisor works. It must be associative and commutative, which means that neither the grouping nor the order of the values changes the result. That is enough for **prefix queries where updates only combine** a new value into a position.

You need an inverse for two things:

- **A range that doesn't start at the first position.** The sum from `low` to `high` is one prefix minus another. That uses subtraction.
- **Replacing a value.** To set a position to x, you add x minus the old value. That uses subtraction too.

Maximum has no inverse. A plain Fenwick tree of maximums can answer "largest value among the first k" and can raise values, but it can't lower one or answer an arbitrary range. Use a segment tree there. Sum, exclusive or, and addition modulo a number all have inverses. Multiplication doesn't when a value can be zero.

### Counting inversions

An inversion is a pair of positions whose values are in the wrong order. Checking every pair takes O(n²). Instead, first replace each value by its **rank**, its position among the sorted distinct values, which also handles large, negative and non-integer values. Then read the array from right to left. For each value, count the smaller ranks already seen with a prefix query, and add 1 at its rank. The total takes O(n log n) time and O(n) space.

## Code

The program builds a sum tree, reads a prefix and a range, sets one position to a new value, and reads again. Ranges include `low` and exclude `high`, with positions from 0 on the outside.

```python
class Fenwick:
    def __init__(self, values):
        self.n = len(values)
        self.tree = [0] + list(values)  # position 0 is unused
        for i in range(1, self.n + 1):
            parent = i + (i & -i)
            if parent <= self.n:
                self.tree[parent] += self.tree[i]

    def add(self, index, delta):
        i = index + 1
        while i <= self.n:
            self.tree[i] += delta
            i += i & -i

    def prefix(self, count):
        """Return the sum of the first count values."""
        total = 0
        while count > 0:
            total += self.tree[count]
            count -= count & -count
        return total

    def range_sum(self, low, high):
        """Return the sum of positions low to high - 1."""
        return self.prefix(high) - self.prefix(low)


values = [3, 2, -1, 6, 5, 4]
tree = Fenwick(values)
print(tree.prefix(3))
print(tree.range_sum(1, 5))
tree.add(2, 4 - values[2])  # set position 2 to 4
values[2] = 4
print(tree.range_sum(1, 5))
print(tree.prefix(len(values)))
```

```java
public class Main {
    static class Fenwick {
        private final int n;
        private final long[] tree; // position 0 is unused

        Fenwick(int[] values) {
            n = values.length;
            tree = new long[n + 1];
            for (int i = 1; i <= n; i++) {
                tree[i] += values[i - 1];
                int parent = i + (i & -i);
                if (parent <= n) tree[parent] += tree[i];
            }
        }

        void add(int index, long delta) {
            for (int i = index + 1; i <= n; i += i & -i) tree[i] += delta;
        }

        /** Sum of the first count values. */
        long prefix(int count) {
            long total = 0;
            for (; count > 0; count -= count & -count) total += tree[count];
            return total;
        }

        /** Sum of positions low to high - 1. */
        long rangeSum(int low, int high) {
            return prefix(high) - prefix(low);
        }
    }

    public static void main(String[] args) {
        int[] values = {3, 2, -1, 6, 5, 4};
        var tree = new Fenwick(values);
        System.out.println(tree.prefix(3));
        System.out.println(tree.rangeSum(1, 5));
        tree.add(2, 4 - values[2]); // set position 2 to 4
        values[2] = 4;
        System.out.println(tree.rangeSum(1, 5));
        System.out.println(tree.prefix(values.length));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <vector>

class Fenwick {
public:
    explicit Fenwick(const std::vector<int>& values) : tree(values.size() + 1) {  // position 0 is unused
        for (std::size_t i = 1; i < tree.size(); ++i) {
            tree[i] += values[i - 1];
            std::size_t parent = i + low_bit(i);
            if (parent < tree.size()) tree[parent] += tree[i];
        }
    }

    void add(std::size_t index, long long delta) {
        for (std::size_t i = index + 1; i < tree.size(); i += low_bit(i)) tree[i] += delta;
    }

    // Sum of the first count values.
    long long prefix(std::size_t count) const {
        long long total = 0;
        for (; count > 0; count -= low_bit(count)) total += tree[count];
        return total;
    }

    // Sum of positions low to high - 1.
    long long range_sum(std::size_t low, std::size_t high) const { return prefix(high) - prefix(low); }

private:
    std::vector<long long> tree;

    // Unsigned negation wraps around, which keeps exactly the lowest set bit.
    static std::size_t low_bit(std::size_t i) { return i & (0 - i); }
};

int main() {
    std::vector<int> values = {3, 2, -1, 6, 5, 4};
    Fenwick tree(values);
    std::cout << tree.prefix(3) << "\n";
    std::cout << tree.range_sum(1, 5) << "\n";
    tree.add(2, 4 - values[2]);  // set position 2 to 4
    values[2] = 4;
    std::cout << tree.range_sum(1, 5) << "\n";
    std::cout << tree.prefix(values.size()) << "\n";
}
```

```typescript
// Numbers stay exact while every sum is between -(2 ** 53) and 2 ** 53.
class Fenwick {
  private tree: number[];

  constructor(values: number[]) {
    this.tree = [0, ...values]; // position 0 is unused
    for (let i = 1; i < this.tree.length; i++) {
      const parent = i + (i & -i);
      if (parent < this.tree.length) this.tree[parent] += this.tree[i];
    }
  }

  add(index: number, delta: number): void {
    for (let i = index + 1; i < this.tree.length; i += i & -i) this.tree[i] += delta;
  }

  /** Sum of the first count values. */
  prefix(count: number): number {
    let total = 0;
    for (; count > 0; count -= count & -count) total += this.tree[count];
    return total;
  }

  /** Sum of positions low to high - 1. */
  rangeSum(low: number, high: number): number {
    return this.prefix(high) - this.prefix(low);
  }
}

const values = [3, 2, -1, 6, 5, 4];
const tree = new Fenwick(values);
console.log(tree.prefix(3));
console.log(tree.rangeSum(1, 5));
tree.add(2, 4 - values[2]); // set position 2 to 4
values[2] = 4;
console.log(tree.rangeSum(1, 5));
console.log(tree.prefix(values.length));
```

All four print:

```text
4
12
17
24
```

The outside interface counts from 0 and the inside from 1. Keeping position 0 out of the tree matters: its lowest bit is 0, so an update loop that started there would never advance.

The constructor builds in O(n): each entry adds itself once to the next larger block that contains it.

## Complexity

| Operation | Time |
|---|---|
| Build from n values | O(n), or O(n log n) by adding one at a time |
| Add at one position | O(log n) |
| Prefix sum | O(log n) |
| Range sum | O(log n) |

A query removes one set bit per step, and an index up to n has at most floor(log2 n) + 1 bits. An update at least doubles the lowest set bit at every step, so it also stops after at most that many.

**Space** is n + 1 entries, plus n more if you keep the original values in order to replace them. You can instead recover one value with `range_sum(i, i + 1)` in O(log n). A segment tree in array form needs 2n entries, which include the values.

## Fenwick tree or segment tree

A segment tree stores a node for every half of every block and works from the two ends of a range. It handles any associative operation, including minimum with arbitrary updates, and range updates with lazy propagation. A Fenwick tree keeps only the blocks that prefix queries need. It is shorter and smaller, and limited to what prefixes can express.

Range updates have a special case: to add to a whole range and read single positions, store differences between neighbors. Add d at the range start and subtract d after its end. A prefix sum then gives the current value.

## Common mistakes

- **Mixing up 0-based and 1-based positions.**
- **Passing a new value where the update expects a difference.**
- **Overflow.** Sums can exceed 32 bits even when each value fits. The Java and C++ versions store 64-bit totals.
- **Reading `tree[i]` as the value at i.** It is a block sum.
- **Using maximum and subtracting prefixes.** The result is meaningless.

Test with n = 0, n = 1, and random operations compared with a plain array.

## When to use it

Use it for sums or counts with point updates: live rankings, frequency tables, inversion counts.

Use plain prefix sums when data doesn't change, and a segment tree when you need minimum or maximum over arbitrary ranges or general range updates.
