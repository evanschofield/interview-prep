---
id: lesson-057
slug: dynamic-programming-in-two-dimensions
title: Dynamic programming in two dimensions
section: algorithms
order: 18
summary: Fill tables indexed by two positions, such as two sequences or a grid, recover the choices, and cut the memory to one row.
minutes: 8
has_code: true
visualization: dp-table
related_lessons: [dynamic-programming, strings, shortest-paths, recursion]
related_problems: []
rapid_fire_topics: [dynamic-programming]
self_check:
  - question: In the longest common subsequence table, what does a cell stand for, and what do you do when the two last items match?
    answer: The length for the first i items of one sequence and the first j of the other. On a match, add 1 to the diagonal cell; otherwise take the larger of above and left.
  - question: What are the first row and column of an edit distance table?
    answer: The cost of deleting every item of the first prefix, and of inserting every item of the second. They are zero only if those operations are free.
  - question: When you keep a single row, which value must you save before you overwrite a cell?
    answer: The old value of that cell, because it is the diagonal neighbor of the next one.
  - question: How much memory does reconstructing a longest common subsequence need with a plain table?
    answer: O(nm), because the walk back reads cells from all rows. Keeping two rows gives only the length.
---

Some problems need two numbers to name a subproblem: a position in each of two sequences, a row and a column, or an item count and a budget. [Dynamic programming](/learn/dynamic-programming) then fills a table.

Interviewers ask about it because comparing two strings and walking a grid are classic tests of defining a state, getting the borders right and saving memory.

## Intuition

Two scanners record the places a delivery van passes. Each misses some stops and logs some out of order. What is the longest series of stops, in order, that both report?

A **subsequence** keeps the order of items but may skip some. So you want the **longest common subsequence**. Look at the last stop in each log. If they are equal, that stop can end the shared series. If not, at least one of the two isn't its end, so you drop one or the other and see which does better.

## How it works

### Two sequences

Let `shared[i][j]` be the answer for the first i items of `a` and the first j items of `b`.

- If `a[i - 1] == b[j - 1]`: `shared[i - 1][j - 1] + 1`.
- Otherwise: the larger of `shared[i - 1][j]` and `shared[i][j - 1]`.
- Row 0 and column 0 are 0, since an empty sequence shares nothing.

The step-through figure fills this table for the words PLANE and PANEL:

```text
        -  P  A  N  E  L
    -   0  0  0  0  0  0
    P   0  1  1  1  1  1
    L   0  1  1  1  1  2
    A   0  1  2  2  2  2
    N   0  1  2  3  3  3
    E   0  1  2  3  4  4
```

To **recover** the letters, start at the bottom right. On a match, keep the letter and move diagonally. Otherwise move to the neighbor with the larger value. Here, as in the figure, a tie goes up. The result is PANE. Several longest answers can exist, and the tie rule picks one.

### Edit distance

**Edit distance** is the cheapest way to turn one string into another by inserting, deleting and replacing characters. The cell for two prefixes is the cheapest of three moves:

- delete the last character of `a`: the cell above, plus the delete cost;
- insert the last character of `b`: the cell to the left, plus the insert cost;
- match or replace: the diagonal cell, plus 0 on a match and the replace cost otherwise.

The borders aren't zero: turning i characters into nothing costs i deletions. With all costs 1, this is the **Levenshtein distance**.

### Grids

Moving only right or down, the cheapest way into a cell is its own cost plus the cheaper of the ways into the cell above and the cell to the left. Counting paths is the same recurrence with a sum. A blocked cell has no paths. If you may also move up or left, the cells depend on each other in cycles, and you need a [shortest path](/learn/shortest-paths) algorithm instead.

### Saving memory

Each row depends only on itself and the row above. So one array is enough for the value: before you overwrite a cell, it still holds "above", and the cell to its left already holds "left". For the two sequence problems, save the old value in a variable, since it is the next cell's diagonal.

You lose the walk back. **Hirschberg's algorithm** recovers a longest common subsequence in linear space, by splitting the problem in half, at the same O(nm) time.

### Other two-index shapes

- **Knapsack:** items by capacity.
- **Intervals:** `best[i][j]` for a stretch of one sequence, filled by increasing length. Trying every split point costs O(n³).
- **A budget on the side:** a grid where you may break up to k walls has the state (row, column, walls used), a third dimension.

## Code

The program compares the two van logs and the figure's words, computes edit distances with two price lists, and crosses a grid of tile costs.

```python
def common_subsequence(a, b):
    """One longest common subsequence, as a list. Each length is at most 2_000."""
    shared = [[0] * (len(b) + 1) for _ in range(len(a) + 1)]
    for i in range(1, len(a) + 1):
        for j in range(1, len(b) + 1):
            if a[i - 1] == b[j - 1]:
                shared[i][j] = shared[i - 1][j - 1] + 1
            else:
                shared[i][j] = max(shared[i - 1][j], shared[i][j - 1])
    result, i, j = [], len(a), len(b)
    while i and j:
        if a[i - 1] == b[j - 1]:
            result.append(a[i - 1])
            i, j = i - 1, j - 1
        elif shared[i - 1][j] >= shared[i][j - 1]:
            i -= 1
        else:
            j -= 1
    return result[::-1]


def edit_distance(a, b, insert=1, delete=1, replace=1):
    """ASCII strings of at most 2_000 characters; 0 <= each cost <= 1_000_000."""
    row = [j * insert for j in range(len(b) + 1)]
    for i in range(1, len(a) + 1):
        diagonal, row[0] = row[0], i * delete
        for j in range(1, len(b) + 1):
            swap = diagonal + (0 if a[i - 1] == b[j - 1] else replace)
            diagonal = row[j]
            row[j] = min(row[j] + delete, row[j - 1] + insert, swap)
    return row[-1]


def cheapest_crossing(grid):
    """Right and down moves only. A rectangle of at least 1 by 1, at most
    1_000 by 1_000, with every cost between -1_000_000_000 and 1_000_000_000."""
    row = [float("inf")] * len(grid[0])
    row[0] = 0
    for costs in grid:
        for j, cost in enumerate(costs):
            if j:
                row[j] = min(row[j], row[j - 1])
            row[j] += cost
    return row[-1]


first = ["depot", "mill", "quay", "ferry", "hill", "market", "school"]
second = ["depot", "quay", "mill", "ferry", "market", "park", "school"]
print("both report:", *common_subsequence(first, second))
print("figure:", "".join(common_subsequence("PLANE", "PANEL")))
print("lantern to latrn:", edit_distance("lantern", "latrn"))
print("quay to qauy:", edit_distance("quay", "qauy"))
print("with dear replacing:", edit_distance("tram", "trim", replace=5))
tiles = [[4, 7, 2, 9], [3, 8, 1, 4], [6, 2, 5, 3], [1, 9, 4, 2]]
print("cheapest crossing:", cheapest_crossing(tiles))
```

```java
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

public class Main {
    /** One longest common subsequence. Each length is at most 2_000. */
    static <T> List<T> commonSubsequence(List<T> a, List<T> b) {
        int[][] shared = new int[a.size() + 1][b.size() + 1];
        for (int i = 1; i <= a.size(); i++) {
            for (int j = 1; j <= b.size(); j++) {
                shared[i][j] = a.get(i - 1).equals(b.get(j - 1))
                    ? shared[i - 1][j - 1] + 1
                    : Math.max(shared[i - 1][j], shared[i][j - 1]);
            }
        }
        List<T> result = new ArrayList<>();
        for (int i = a.size(), j = b.size(); i > 0 && j > 0; ) {
            if (a.get(i - 1).equals(b.get(j - 1))) {
                result.add(a.get(i - 1));
                i--;
                j--;
            } else if (shared[i - 1][j] >= shared[i][j - 1]) {
                i--;
            } else {
                j--;
            }
        }
        Collections.reverse(result);
        return result;
    }

    /** ASCII strings of at most 2_000 characters; 0 <= each cost <= 1_000_000. */
    static long editDistance(String a, String b, long insert, long delete, long replace) {
        long[] row = new long[b.length() + 1];
        for (int j = 0; j <= b.length(); j++) row[j] = j * insert;
        for (int i = 1; i <= a.length(); i++) {
            long diagonal = row[0];
            row[0] = i * delete;
            for (int j = 1; j <= b.length(); j++) {
                long swap = diagonal + (a.charAt(i - 1) == b.charAt(j - 1) ? 0 : replace);
                diagonal = row[j];
                row[j] = Math.min(Math.min(row[j] + delete, row[j - 1] + insert), swap);
            }
        }
        return row[b.length()];
    }

    /** Right and down moves. 1 to 1_000 rows and columns; each cost within 1_000_000_000 of zero. */
    static long cheapestCrossing(int[][] grid) {
        long[] row = new long[grid[0].length];
        java.util.Arrays.fill(row, Long.MAX_VALUE);
        row[0] = 0;
        for (int[] costs : grid) {
            for (int j = 0; j < costs.length; j++) {
                if (j > 0) row[j] = Math.min(row[j], row[j - 1]);
                row[j] += costs[j];
            }
        }
        return row[row.length - 1];
    }

    static List<String> letters(String word) {
        return List.of(word.split(""));
    }

    public static void main(String[] args) {
        List<String> first = List.of("depot", "mill", "quay", "ferry", "hill", "market", "school");
        List<String> second = List.of("depot", "quay", "mill", "ferry", "market", "park", "school");
        System.out.println("both report: " + String.join(" ", commonSubsequence(first, second)));
        System.out.println("figure: " + String.join("", commonSubsequence(letters("PLANE"), letters("PANEL"))));
        System.out.println("lantern to latrn: " + editDistance("lantern", "latrn", 1, 1, 1));
        System.out.println("quay to qauy: " + editDistance("quay", "qauy", 1, 1, 1));
        System.out.println("with dear replacing: " + editDistance("tram", "trim", 1, 1, 5));
        int[][] tiles = {{4, 7, 2, 9}, {3, 8, 1, 4}, {6, 2, 5, 3}, {1, 9, 4, 2}};
        System.out.println("cheapest crossing: " + cheapestCrossing(tiles));
    }
}
```

```cpp
#include <algorithm>
#include <climits>
#include <cstddef>
#include <iostream>
#include <string>
#include <vector>

// One longest common subsequence. Each length is at most 2'000.
template <typename T>
std::vector<T> common_subsequence(const std::vector<T>& a, const std::vector<T>& b) {
    std::vector<std::vector<int>> shared(a.size() + 1, std::vector<int>(b.size() + 1));
    for (std::size_t i = 1; i <= a.size(); ++i) {
        for (std::size_t j = 1; j <= b.size(); ++j) {
            shared[i][j] = a[i - 1] == b[j - 1] ? shared[i - 1][j - 1] + 1
                                                : std::max(shared[i - 1][j], shared[i][j - 1]);
        }
    }
    std::vector<T> result;
    for (std::size_t i = a.size(), j = b.size(); i > 0 && j > 0;) {
        if (a[i - 1] == b[j - 1]) {
            result.push_back(a[i - 1]);
            --i;
            --j;
        } else if (shared[i - 1][j] >= shared[i][j - 1]) {
            --i;
        } else {
            --j;
        }
    }
    std::reverse(result.begin(), result.end());
    return result;
}

// ASCII strings of at most 2'000 characters; 0 <= each cost <= 1'000'000.
long long edit_distance(const std::string& a, const std::string& b,
                        long long insert = 1, long long erase = 1, long long replace = 1) {
    std::vector<long long> row(b.size() + 1);
    for (std::size_t j = 0; j <= b.size(); ++j) row[j] = static_cast<long long>(j) * insert;
    for (std::size_t i = 1; i <= a.size(); ++i) {
        long long diagonal = row[0];
        row[0] = static_cast<long long>(i) * erase;
        for (std::size_t j = 1; j <= b.size(); ++j) {
            long long swap = diagonal + (a[i - 1] == b[j - 1] ? 0 : replace);
            diagonal = row[j];
            row[j] = std::min({row[j] + erase, row[j - 1] + insert, swap});
        }
    }
    return row.back();
}

// Right and down moves. 1 to 1'000 rows and columns; each cost within 1'000'000'000 of zero.
long long cheapest_crossing(const std::vector<std::vector<int>>& grid) {
    std::vector<long long> row(grid[0].size(), LLONG_MAX);
    row[0] = 0;
    for (const auto& costs : grid) {
        for (std::size_t j = 0; j < costs.size(); ++j) {
            if (j > 0) row[j] = std::min(row[j], row[j - 1]);
            row[j] += costs[j];
        }
    }
    return row.back();
}

int main() {
    std::vector<std::string> first{"depot", "mill", "quay", "ferry", "hill", "market", "school"};
    std::vector<std::string> second{"depot", "quay", "mill", "ferry", "market", "park", "school"};
    std::cout << "both report:";
    for (const auto& stop : common_subsequence(first, second)) std::cout << ' ' << stop;
    std::string plane = "PLANE", panel = "PANEL";
    auto letters = common_subsequence(std::vector<char>(plane.begin(), plane.end()),
                                      std::vector<char>(panel.begin(), panel.end()));
    std::cout << "\nfigure: " << std::string(letters.begin(), letters.end()) << "\n";
    std::cout << "lantern to latrn: " << edit_distance("lantern", "latrn") << "\n";
    std::cout << "quay to qauy: " << edit_distance("quay", "qauy") << "\n";
    std::cout << "with dear replacing: " << edit_distance("tram", "trim", 1, 1, 5) << "\n";
    std::vector<std::vector<int>> tiles{{4, 7, 2, 9}, {3, 8, 1, 4}, {6, 2, 5, 3}, {1, 9, 4, 2}};
    std::cout << "cheapest crossing: " << cheapest_crossing(tiles) << "\n";
}
```

```typescript
/** One longest common subsequence. Each length is at most 2_000. */
function commonSubsequence<T>(a: ArrayLike<T>, b: ArrayLike<T>): T[] {
  const shared = Array.from({ length: a.length + 1 }, () => Array<number>(b.length + 1).fill(0));
  for (let i = 1; i <= a.length; i++) {
    for (let j = 1; j <= b.length; j++) {
      shared[i]![j] =
        a[i - 1] === b[j - 1]
          ? shared[i - 1]![j - 1]! + 1
          : Math.max(shared[i - 1]![j]!, shared[i]![j - 1]!);
    }
  }
  const result: T[] = [];
  for (let i = a.length, j = b.length; i > 0 && j > 0; ) {
    if (a[i - 1] === b[j - 1]) {
      result.push(a[i - 1]!);
      i--;
      j--;
    } else if (shared[i - 1]![j]! >= shared[i]![j - 1]!) {
      i--;
    } else {
      j--;
    }
  }
  return result.reverse();
}

/** ASCII strings of at most 2_000 characters; 0 <= each cost <= 1_000_000. */
function editDistance(a: string, b: string, insert = 1, erase = 1, replace = 1): number {
  const row = Array.from({ length: b.length + 1 }, (_, j) => j * insert);
  for (let i = 1; i <= a.length; i++) {
    let diagonal = row[0]!;
    row[0] = i * erase;
    for (let j = 1; j <= b.length; j++) {
      const swap = diagonal + (a[i - 1] === b[j - 1] ? 0 : replace);
      diagonal = row[j]!;
      row[j] = Math.min(row[j]! + erase, row[j - 1]! + insert, swap);
    }
  }
  return row[b.length]!;
}

/** Right and down moves. 1 to 1_000 rows and columns; each cost within 1_000_000_000 of zero. */
function cheapestCrossing(grid: number[][]): number {
  const row = Array<number>(grid[0]!.length).fill(Infinity);
  row[0] = 0;
  for (const costs of grid) {
    costs.forEach((cost, j) => {
      if (j > 0) row[j] = Math.min(row[j]!, row[j - 1]!);
      row[j] = row[j]! + cost;
    });
  }
  return row[row.length - 1]!;
}

const first = ["depot", "mill", "quay", "ferry", "hill", "market", "school"];
const second = ["depot", "quay", "mill", "ferry", "market", "park", "school"];
console.log(`both report: ${commonSubsequence(first, second).join(" ")}`);
console.log(`figure: ${commonSubsequence("PLANE", "PANEL").join("")}`);
console.log(`lantern to latrn: ${editDistance("lantern", "latrn")}`);
console.log(`quay to qauy: ${editDistance("quay", "qauy")}`);
console.log(`with dear replacing: ${editDistance("tram", "trim", 1, 1, 5)}`);
const tiles = [[4, 7, 2, 9], [3, 8, 1, 4], [6, 2, 5, 3], [1, 9, 4, 2]];
console.log(`cheapest crossing: ${cheapestCrossing(tiles)}`);
```

All four print:

```text
both report: depot mill ferry market school
figure: PANE
lantern to latrn: 2
quay to qauy: 2
with dear replacing: 2
cheapest crossing: 23
```

Swapping two neighboring characters, as in "qauy", costs two operations here. A variant that counts it as one is the **Damerau-Levenshtein distance**. With replacing at 5, "tram" becomes "trim" by one deletion and one insertion for 2.

Costs add up to billions at the largest sizes, so Java and C++ use 64 bits. The sentinel for "no way here" is never added to, because a cell beside an unreached one takes the finite value on its other side first.

## Complexity

n and m are the two lengths, or the grid's sides.

| Function | Time | Extra space |
|---|---|---|
| Common subsequence with recovery | O(nm) | O(nm), at most min(n, m) items in the result |
| Edit distance, one row | O(nm) | O(m) |
| Grid crossing, one row | O(nm) | O(m) |

Each cell takes constant work, if comparing two items does. Stop names of length L make each comparison O(L) in the worst case. To use the shorter sequence as the row, swap the inputs, and swap the insert and delete costs with them.

## Common mistakes

- **Building the Python table with `[[0] * m] * n`.** All rows are the same list. Here the PLANE table gives a wrong word.
- **Zero borders in edit distance.** Leading characters then cost nothing: `abc` to `c` comes out as 0 instead of 2.
- **Overwriting the diagonal before you save it.** If `diagonal = row[j]` runs before the line that computes `swap`, "lantern" to "latrn" costs 7 instead of 2.
- **Letting the diagonal plus 1 compete on a mismatch.** The figure's words then give only P.
- **Confusing substring with subsequence.** A common substring must be contiguous: reset the cell to 0 on a mismatch and take the largest cell.

## When to use it

Use a two-dimensional table when two independent indices describe what remains: comparing versions of a file, matching DNA, or aligning two recordings. With lengths around 10⁴, the 10⁸ cells are slow but possible with one row. At 10⁶ each, you need another method.
