---
id: lesson-001
slug: complexity-analysis
title: Complexity analysis
section: foundations
order: 1
summary: Describe how time and memory grow with input size, and say which inputs and which kind of bound you mean.
minutes: 18
has_code: true
related_lessons: [hash-tables, binary-search]
related_problems: [shortest-return]
rapid_fire_topics: [complexity]
self_check:
  - question: A loop runs i from 1 to n, doubling i each time, and does n steps of work inside each iteration. What is the running time?
    answer: O(n log n). The outer loop runs about log n times because i doubles, and each iteration costs n. Nesting multiplies the two.
  - question: A loop over n words checks each word with "if word in seen", where seen is a list that grows. Why is this not linear?
    answer: A membership test on a list scans it, so it costs up to its current length. If all words differ, the lengths add up to about n squared over 2, so the loop is O(n^2) comparisons. A hash set makes each test constant on average.
  - question: Is it correct to say that a linear search is O(n^2)?
    answer: It is true but not useful, because O is only an upper bound. Say that the worst case is Theta(n) when you mean that the bound is tight.
  - question: Two algorithms are O(n) and O(n^2). Can the second be faster?
    answer: Yes, for small inputs. The notation drops constant factors, so it describes what happens once n is large enough, not which program wins at a given size.
---

**Complexity analysis** describes how the time and memory that an algorithm needs grow as its input grows. You count steps as a function of the input size, so the result doesn't depend on your computer.

Interviewers ask for it after almost every solution. It shows whether you can predict that code which works on ten items fails on a million, and whether you understand what your library calls cost.

## Intuition

You want to know whether a guest list of n names contains a name twice.

- You can compare every name with every later name. Ten names need 45 comparisons. A thousand names need 499,500.
- You can read the list once and write each name into a set, checking first whether the set already has it. A thousand names need 1,000 checks.

Doubling the list roughly quadruples the work of the first method and doubles the work of the second. That **rate of growth** is what complexity analysis captures.

## How it works

### Count basic operations

Choose an input size n, such as the length of a list. Count operations whose cost doesn't depend on n: a comparison, an addition, reading one array element. If the input has two independent sizes, keep both, for example O(n + m) for two lists or O(rows × cols) for a grid.

### The three bounds

For functions that are never negative:

- **Big O** is an upper bound. `f(n)` is O(g(n)) if there are constants c > 0 and n0 such that `f(n) <= c * g(n)` for every n >= n0.
- **Big Omega** (Ω) is a lower bound: `f(n) >= c * g(n)` from some n0 on, for a constant c > 0.
- **Big Theta** (Θ) means both, so the bound is tight.

For example, `3n^2 + 5n + 2` is O(n^2), because for n >= 1 it is at most `3n^2 + 5n^2 + 2n^2 = 10n^2`. It is also Ω(n^2), because it is at least `3n^2`. So it is Θ(n^2). This is why you drop constant factors and smaller terms.

In interviews people often say "O" when they mean the tight bound. Give the tightest bound you can.

### Which inputs you mean

The bound and the case are separate choices. First pick the function, then bound it.

| Case | Meaning |
|---|---|
| Worst case | The largest cost over all inputs of size n |
| Best case | The smallest cost over all inputs of size n |
| Average or expected case | The mean cost under a stated assumption about random inputs or random choices |
| Amortized | The worst-case total for a sequence of operations, divided by the number of operations |

A linear search has a best case of Θ(1) and a worst case of Θ(n). An average needs an assumption: if the target is present and every position is equally likely, the search checks (n + 1) / 2 elements.

**Amortized** is not the same as average. It involves no probability. A dynamic array is the usual example: most appends cost O(1), one that resizes costs O(n), and any n appends together cost O(n). Each append is therefore O(1) amortized.

### Rules for reading code

- **Sequence.** Add the costs. O(n) followed by O(n^2) is O(n^2).
- **Nested loops.** Add up the inner cost over all outer iterations. An inner loop from `i + 1` to n runs `(n - 1) + (n - 2) + ... + 0 = n(n - 1) / 2` times in total, which is Θ(n^2).
- **Halving.** A loop that halves the remaining range runs Θ(log n) times. The base of the logarithm only changes a constant factor.
- **Hidden loops.** In Python, `x in some_list` and slicing are not constant time. Copying, comparing and joining strings cost time in proportion to their length.
- **Recursion.** Add up the work of all calls. Merge sort makes two calls on halves and then merges in O(n). Each level of the recursion does O(n) work in total and there are about log n levels, so it is O(n log n). A function that calls itself twice on `n - 1` makes 2^n - 1 calls for n >= 1, which is Θ(2^n).

### What the growth rates mean

Approximate step counts for n = 1,000,000:

| Growth | Steps |
|---|---|
| O(1) | 1 |
| O(log n) | 20 |
| O(n) | 1,000,000 |
| O(n log n) | 20,000,000 |
| O(n^2) | 1,000,000,000,000 |

Use the input limits in a problem to choose a target. As a rough guide, a compiled program does hundreds of millions of simple steps per second and Python does far fewer, so a quadratic solution for a million items is too slow in any language. Exponential algorithms only finish for a few dozen items.

### Space

**Auxiliary space** is the memory an algorithm uses beyond its input. Say whether you count the output. The call stack counts: a recursion that goes n calls deep uses O(n) space even if it creates no data structure.

Time and space often trade against each other. The set in the guest list example spends O(n) memory to save time.

## Code

This program counts the work of both duplicate checks on lists with no duplicates, which is the worst case for each.

```python
def pairwise(values):
    comparisons = 0
    for i in range(len(values)):
        for j in range(i + 1, len(values)):
            comparisons += 1
            if values[i] == values[j]:
                return comparisons
    return comparisons


def with_set(values):
    lookups = 0
    seen = set()
    for value in values:
        lookups += 1
        if value in seen:
            return lookups
        seen.add(value)
    return lookups


for n in (1000, 2000, 4000):
    values = list(range(n))
    print(f"n={n} pairs={pairwise(values)} set={with_set(values)}")
```

```java
import java.util.HashSet;
import java.util.Set;

public class Main {
    static long pairwise(int[] values) {
        long comparisons = 0;
        for (int i = 0; i < values.length; i++) {
            for (int j = i + 1; j < values.length; j++) {
                comparisons++;
                if (values[i] == values[j]) return comparisons;
            }
        }
        return comparisons;
    }

    static long withSet(int[] values) {
        long lookups = 0;
        Set<Integer> seen = new HashSet<>();
        for (int value : values) {
            lookups++;
            if (!seen.add(value)) return lookups;
        }
        return lookups;
    }

    public static void main(String[] args) {
        for (int n : new int[] {1000, 2000, 4000}) {
            int[] values = new int[n];
            for (int i = 0; i < n; i++) values[i] = i;
            System.out.println("n=" + n + " pairs=" + pairwise(values) + " set=" + withSet(values));
        }
    }
}
```

```cpp
#include <iostream>
#include <numeric>
#include <unordered_set>
#include <vector>

long long pairwise(const std::vector<int>& values) {
    long long comparisons = 0;
    for (std::size_t i = 0; i < values.size(); ++i) {
        for (std::size_t j = i + 1; j < values.size(); ++j) {
            ++comparisons;
            if (values[i] == values[j]) return comparisons;
        }
    }
    return comparisons;
}

long long with_set(const std::vector<int>& values) {
    long long lookups = 0;
    std::unordered_set<int> seen;
    for (int value : values) {
        ++lookups;
        if (!seen.insert(value).second) return lookups;
    }
    return lookups;
}

int main() {
    for (int n : {1000, 2000, 4000}) {
        std::vector<int> values(n);
        std::iota(values.begin(), values.end(), 0);
        std::cout << "n=" << n << " pairs=" << pairwise(values) << " set=" << with_set(values) << "\n";
    }
}
```

```typescript
function pairwise(values: number[]): number {
  let comparisons = 0;
  for (let i = 0; i < values.length; i++) {
    for (let j = i + 1; j < values.length; j++) {
      comparisons++;
      if (values[i] === values[j]) return comparisons;
    }
  }
  return comparisons;
}

function withSet(values: number[]): number {
  let lookups = 0;
  const seen = new Set<number>();
  for (const value of values) {
    lookups++;
    if (seen.has(value)) return lookups;
    seen.add(value);
  }
  return lookups;
}

for (const n of [1000, 2000, 4000]) {
  const values = Array.from({ length: n }, (_, i) => i);
  console.log(`n=${n} pairs=${pairwise(values)} set=${withSet(values)}`);
}
```

All four print:

```text
n=1000 pairs=499500 set=1000
n=2000 pairs=1999000 set=2000
n=4000 pairs=7998000 set=4000
```

Each time n doubles, the pair count grows by a factor close to 4 and the set count by exactly 2.

## Complexity

| Method | Time | Auxiliary space |
|---|---|---|
| Compare all pairs | Θ(n^2) worst case | O(1) |
| Hash set | O(n) expected, O(n^2) worst case | O(n) |

The pair method makes n(n - 1) / 2 comparisons when no two values match. It needs only two indices.

The set method makes n lookups and at most n insertions. Each costs O(1) on average if the hash function spreads the values well, and insertion is amortized because the table sometimes resizes. If many values collide, one operation can cost O(n). The counter in the program counts lookups, not the work inside each lookup, so it can't show that case.

Sorting a copy first is a third choice: O(n log n) time with a comparison sort, then one pass over neighbors. Its extra memory depends on the sort.

## Common mistakes

- **Ignoring library costs.** `list.insert(0, x)` in Python shifts every element, so calling it n times is O(n^2).
- **Multiplying loops by reflex.** Two nested loops aren't always quadratic. If the inner loop only moves a pointer forward and never resets, it runs at most n times in total.
- **Using one n for two sizes.** Comparing every word in one list with every word in another is O(n × m) comparisons, and each comparison also depends on the word length.
- **Forgetting the call stack** when you claim O(1) space for a recursive solution.
- **Calling an expected bound a guarantee.** Hash table operations are fast on average, not in the worst case.
- **Treating numbers as constant size.** Arithmetic on very large integers, such as Python's unbounded `int`, costs more as the number of digits grows.

## When to use it

Use complexity analysis to compare approaches before you write code, to check a plan against the input limits, and to find the part of a program that dominates.

Don't use it alone to choose between algorithms with the same bound, or when inputs stay small. Constant factors and memory access patterns then decide, and you measure. Many library sorts switch to insertion sort, which is quadratic, for short ranges.

In an interview, state the time, the space, what n means and which case you mean. For example: "O(n) expected time and O(n) extra space, where n is the number of names."
