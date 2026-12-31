---
id: lesson-022
slug: segment-trees
title: Segment trees
section: data-structures
order: 15
summary: Answer range questions such as the minimum of a slice, while values keep changing, in logarithmic time.
minutes: 8
has_code: true
related_lessons: [fenwick-trees, trees, arrays, recursion]
related_problems: []
rapid_fire_topics: [trees]
self_check:
  - question: Why are prefix sums not enough when values change?
    answer: Changing one value changes every later prefix sum, so an update costs O(n). A segment tree changes only the nodes above that value, O(log n) of them.
  - question: What property must the operation of a segment tree have?
    answer: It must be associative, so that answers for adjacent blocks can be combined in any grouping. It does not need an inverse.
  - question: Why does a range query touch only O(log n) nodes?
    answer: At each level it takes at most one node from each end of the range, and there are O(log n) levels.
  - question: What does lazy propagation solve?
    answer: Updating a whole range. A node covered by the range records a pending change and passes it down only when a later operation needs its children.
---

A **segment tree** stores summaries of blocks of an array, so that it can answer a question about any range and still accept updates. The summary can be a minimum, maximum, sum, greatest common divisor or anything else that combines two adjacent blocks.

Interviewers ask for range minimum or sum with updates, and for why a segment tree beats scanning or prefix sums. Some follow up with range updates.

## Intuition

A store chain wants the worst daily sales figure between any two days, and figures get corrected. If someone already wrote down the minimum of each week, you combine a few whole weeks with a few single days. A correction changes only the week that contains it. A segment tree does this with blocks of 1, 2, 4 and more.

## How it works

The operation that combines two summaries must be **associative**: (a ∘ b) ∘ c equals a ∘ (b ∘ c), so you can group blocks in any way. It is also **commutative** if a ∘ b equals b ∘ a, so the order of the parts doesn't matter. Minimum and sum are both. Joining strings is associative but not commutative.

For the values 5, 2, 8 and 6, each parent holds the minimum of its two children:

```text
                 [2]                 tree[1]: positions 0-3
              /       \
          [2]           [6]          tree[2], tree[3]
         /   \         /   \
       [5]   [2]     [8]   [6]       tree[4] to tree[7]: the values
```

In the array form, the values sit at indexes n to 2n - 1, and node i has children 2i and 2i + 1. Index 0 is unused.

**Update:** write the new value at its leaf, then recompute each parent up to the root.

**Query** of positions `low` to `high - 1`: start with both ends at the leaf level. If `low` is a right child (an odd index), its parent reaches outside the range, so take the node itself and move `low` past it. Do the mirror image for `high`. Then move both ends up one level and repeat until they meet.

This loop works for any n, not only powers of two. When n isn't a power of two, some nodes near the top join the end of the array to its start. The loop still takes only nodes that cover a block inside the queried range.

### Order matters for some operations

For an operation that isn't commutative, such as string concatenation or matrix multiplication, keep two partial results, one from the left end and one from the right, and combine them at the end.

### Range updates

To add 10 to every value in a range, calling `update` once per leaf costs O(n log n) for a range of about n values. **Lazy propagation** records the addition on the few nodes that cover the range and pushes it down to children only when a later operation visits them. Each node then holds a summary and a pending change. It is usually written recursively, over node ranges, and needs an array of about 4n entries.

## Code

The program builds a minimum tree over six values, queries it, changes one value and queries again. Ranges include `low` and exclude `high`.

```python
class MinTree:
    def __init__(self, values):
        self.n = len(values)
        self.tree = [float("inf")] * self.n + list(values)
        for i in range(self.n - 1, 0, -1):
            self.tree[i] = min(self.tree[2 * i], self.tree[2 * i + 1])

    def update(self, index, value):
        i = index + self.n
        self.tree[i] = value
        while i > 1:
            i //= 2
            self.tree[i] = min(self.tree[2 * i], self.tree[2 * i + 1])

    def query(self, low, high):
        """Return the minimum of positions low to high - 1, or infinity if the range is empty."""
        best = float("inf")
        low += self.n
        high += self.n
        while low < high:
            if low % 2 == 1:
                best = min(best, self.tree[low])
                low += 1
            if high % 2 == 1:
                high -= 1
                best = min(best, self.tree[high])
            low //= 2
            high //= 2
        return best


tree = MinTree([5, 2, 8, 6, 3, 7])
print(tree.query(0, 6))
print(tree.query(2, 5))
tree.update(1, 9)
print(tree.query(0, 3))
print(tree.query(0, 6))
```

```java
public class Main {
    static class MinTree {
        private final int n;
        private final int[] tree;

        MinTree(int[] values) {
            n = values.length;
            tree = new int[2 * n];
            System.arraycopy(values, 0, tree, n, n);
            for (int i = n - 1; i > 0; i--) tree[i] = Math.min(tree[2 * i], tree[2 * i + 1]);
        }

        void update(int index, int value) {
            int i = index + n;
            tree[i] = value;
            for (i /= 2; i > 0; i /= 2) tree[i] = Math.min(tree[2 * i], tree[2 * i + 1]);
        }

        /** Minimum of positions low to high - 1, or Integer.MAX_VALUE if the range is empty. */
        int query(int low, int high) {
            int best = Integer.MAX_VALUE;
            for (low += n, high += n; low < high; low /= 2, high /= 2) {
                if (low % 2 == 1) best = Math.min(best, tree[low++]);
                if (high % 2 == 1) best = Math.min(best, tree[--high]);
            }
            return best;
        }
    }

    public static void main(String[] args) {
        var tree = new MinTree(new int[] {5, 2, 8, 6, 3, 7});
        System.out.println(tree.query(0, 6));
        System.out.println(tree.query(2, 5));
        tree.update(1, 9);
        System.out.println(tree.query(0, 3));
        System.out.println(tree.query(0, 6));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <limits>
#include <vector>

class MinTree {
public:
    explicit MinTree(const std::vector<int>& values) : n(values.size()), tree(2 * n) {
        std::ranges::copy(values, tree.begin() + n);
        for (std::size_t i = n; i-- > 1;) tree[i] = std::min(tree[2 * i], tree[2 * i + 1]);
    }

    void update(std::size_t index, int value) {
        std::size_t i = index + n;
        tree[i] = value;
        for (i /= 2; i > 0; i /= 2) tree[i] = std::min(tree[2 * i], tree[2 * i + 1]);
    }

    // Minimum of positions low to high - 1, or the largest int if the range is empty.
    int query(std::size_t low, std::size_t high) const {
        int best = std::numeric_limits<int>::max();
        for (low += n, high += n; low < high; low /= 2, high /= 2) {
            if (low % 2 == 1) best = std::min(best, tree[low++]);
            if (high % 2 == 1) best = std::min(best, tree[--high]);
        }
        return best;
    }

private:
    std::size_t n;
    std::vector<int> tree;
};

int main() {
    MinTree tree({5, 2, 8, 6, 3, 7});
    std::cout << tree.query(0, 6) << "\n";
    std::cout << tree.query(2, 5) << "\n";
    tree.update(1, 9);
    std::cout << tree.query(0, 3) << "\n";
    std::cout << tree.query(0, 6) << "\n";
}
```

```typescript
class MinTree {
  private n: number;
  private tree: number[];

  constructor(values: number[]) {
    this.n = values.length;
    this.tree = [...new Array<number>(this.n).fill(Infinity), ...values];
    for (let i = this.n - 1; i > 0; i--) this.pull(i);
  }

  private pull(i: number): void {
    this.tree[i] = Math.min(this.tree[2 * i], this.tree[2 * i + 1]);
  }

  update(index: number, value: number): void {
    let i = index + this.n;
    this.tree[i] = value;
    for (i >>= 1; i > 0; i >>= 1) this.pull(i);
  }

  /** Minimum of positions low to high - 1, or Infinity if the range is empty. */
  query(low: number, high: number): number {
    let best = Infinity;
    for (low += this.n, high += this.n; low < high; low >>= 1, high >>= 1) {
      if (low % 2 === 1) best = Math.min(best, this.tree[low++]);
      if (high % 2 === 1) best = Math.min(best, this.tree[--high]);
    }
    return best;
  }
}

const tree = new MinTree([5, 2, 8, 6, 3, 7]);
console.log(tree.query(0, 6));
console.log(tree.query(2, 5));
tree.update(1, 9);
console.log(tree.query(0, 3));
console.log(tree.query(0, 6));
```

All four print:

```text
2
3
5
3
```

An empty range returns the **identity** of the operation, a value that changes nothing: infinity for minimum, 0 for sum. Java and C++ use the largest `int`, so a caller can't tell an empty range from a range whose minimum is that value.

## Complexity

| Operation | Time |
|---|---|
| Build | O(n) |
| Update one value | O(log n) |
| Range query | O(log n) |
| Range update with lazy propagation | O(log n) |

These bounds assume that combining two summaries takes O(1). Building computes each of the n - 1 internal nodes once. An update recomputes one node per level. A query takes at most two nodes per level.

**Space** is 2n entries for this form, and O(n) for the recursive forms.

Compare the alternatives for n values and many queries:

| Approach | Query | Update | Fits |
|---|---|---|---|
| Scan the range | O(n) | O(1) | Few queries |
| Prefix sums | O(1) | O(n) | Fixed data, sums |
| Sparse table | O(1) | rebuild, O(n log n) | Fixed data, minimum or maximum |
| Fenwick tree | O(log n) | O(log n) | Sums, less code and memory |
| Segment tree | O(log n) | O(log n) | Any associative operation, range updates |

A **sparse table** precomputes the answer for every block whose length is a power of two, and covers a query with two overlapping blocks. Overlap is harmless for minimum but counts values twice for a sum.

## Common mistakes

- **Mixing inclusive and half-open ranges.** Pick one and write it in the comment.
- **The wrong identity.** A minimum that starts at 0 returns 0 for all positive data.
- **Updating only the leaf.** Every ancestor must be recomputed.
- **Combining in the wrong order** for an operation where order matters.
- **Undersizing a recursive tree.** 2n entries may not be enough for the top-down layout when n isn't a power of two.
- **Forgetting to push pending changes** before reading children in a lazy tree.
- **Overflow** in a sum tree with 32-bit integers.

Test with n = 1, an n that isn't a power of two, an empty range and the whole range, and compare against a plain scan on random input.

## When to use it

Use a segment tree when queries and updates are interleaved and the operation has no inverse, as with minimum and maximum, or when you need range updates. The recursive form also supports a search down the tree in O(log n), such as for the first position with a value below a limit.

For plain sums with point updates, a Fenwick tree is shorter. For data that never changes, use prefix sums or a sparse table.
