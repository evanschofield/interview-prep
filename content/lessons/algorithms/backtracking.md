---
id: lesson-054
slug: backtracking
title: Backtracking
section: algorithms
order: 15
summary: Build candidates one choice at a time, undo each choice, cut dead branches early, and count what the search really costs.
minutes: 8
has_code: true
related_lessons: [recursion, depth-first-search, greedy, complexity-analysis, dynamic-programming, bit-manipulation]
related_problems: []
rapid_fire_topics: [backtracking]
self_check:
  - question: Why do you copy the current choices when you record a result?
    answer: The same list keeps changing. Storing a reference to it leaves every result showing its final state, which is empty here.
  - question: With sorted input that has repeated values, which choices do you skip to avoid duplicate results?
    answer: A value equal to the one before it at the same depth, that is, when i > start. Using both copies along one branch is still allowed.
  - question: Why does recording all permutations of n distinct items take O(n times n!) time?
    answer: There are n! results and each is n long, and the search tree above them has fewer than e times n! nodes, with e about 2.72, each with a loop over n items.
  - question: When is it wrong to stop the loop at the first choice that exceeds the remaining budget?
    answer: When the choices aren't sorted, since a later one may be smaller, or when values can be negative, since adding more can bring the sum back.
---

**Backtracking** searches all candidate solutions by extending a partial one, one choice at a time, and undoing the choice before trying the next. A branch that can no longer succeed is abandoned at once.

Interviewers ask for it when the answer is "all the ways", or when no shortcut is known and the input is small. They check that you restore state correctly, avoid duplicates and can say how large the search is.

## Intuition

An aquarium shop has a row of tanks and one species for each. Some neighbors stress each other through the glass: a betta beside a gourami is a bad week for both. Which orders of the species are acceptable?

Fill the tanks from left to right. When the next species clashes with its left neighbor, don't put it there. Every order that starts that way is rejected in one step.

## How it works

The partial solutions form a tree. The search is a [depth-first](/learn/depth-first-search) walk of it that builds the tree as it goes.

```text
                 (empty)
         /          |          \
        B           C           D  ...
      /   \      /  |  \
    BC     BL   CB  CD  CG

    BD, BG and CL are never built
```

### The shape of the code

```text
search(state):
    if state is complete:  record a copy
    for each choice that is allowed here:
        apply the choice
        search(state)
        undo the choice
```

To design one, answer three questions: what is a partial solution, which choices extend it, and when is it complete?

### Three common families

- **Subsets and combinations.** Order doesn't matter, so pass a `start` index and only choose items at or after it. You then build each set once, in one order.
- **Permutations.** Order matters, so every position may take any item that isn't used yet. Keep a `used` flag per item.
- **Constraint searches**, such as filling a grid or tracing a word through letters. Mark a cell when you enter it and unmark it when you leave.

### Duplicates

If the input repeats a value, two branches can produce the same result. Sort first. Then, within one loop, skip a value equal to the one just tried: `i > start and a[i] == a[i - 1]`. The condition is about siblings, so one branch may still use both copies.

For permutations with repeats, skip an item if the equal item before it is unused. That forces the copies to be taken left to right.

### Pruning

**Pruning** means rejecting a partial solution that can't be completed. It is safe only when no extension could repair the problem. A clash between two placed neighbors stays forever. An overspent budget stays overspent only if prices can't be negative.

Better pruning looks ahead: stop if the items left can't reach the target even when you take all of them. It costs a little at each node and can remove large subtrees. It doesn't, in general, lower the worst case.

If you only need the number of solutions, or the best one, look for repeated states first. Then [dynamic programming](/learn/dynamic-programming) may avoid listing anything.

## Code

The program lists the acceptable orders of five species, with and without early pruning. Then it finds every way to spend exactly 15 on plant bundles, each bought at most once.

```python
def arrangements(names, clashes, prune=True):
    """Orders of the distinct one-letter names with no clashing neighbors.

    clashes holds two-letter strings. len(names) <= 8. Returns (orders, calls).
    """
    bad = set(clashes) | {pair[::-1] for pair in clashes}
    found, row, used, calls = [], [], [False] * len(names), 0

    def allowed():
        return all(a + b not in bad for a, b in zip(row, row[1:]))

    def place():
        nonlocal calls
        calls += 1
        if len(row) == len(names):
            if prune or allowed():
                found.append("".join(row))
            return
        for i, name in enumerate(names):
            if used[i] or (prune and row and row[-1] + name in bad):
                continue
            used[i] = True
            row.append(name)
            place()
            row.pop()
            used[i] = False

    place()
    return found, calls


def spends(prices, budget):
    """The distinct multisets of prices that total budget. Prices >= 1, budget >= 0."""
    prices = sorted(prices)
    found, picked = [], []

    def choose(start, left):
        if left == 0:
            found.append(list(picked))
            return
        for i in range(start, len(prices)):
            if i > start and prices[i] == prices[i - 1]:
                continue  # the same choice as a sibling
            if prices[i] > left:
                break  # the rest cost at least as much
            picked.append(prices[i])
            choose(i + 1, left - prices[i])
            picked.pop()

    choose(0, budget)
    return found


clashes = ["BD", "BG", "CL", "DG"]
orders, calls = arrangements("BCDGL", clashes)
print(f"acceptable orders: {len(orders)}, calls: {calls}")
print("first three:", *orders[:3])
late, late_calls = arrangements("BCDGL", clashes, prune=False)
print(f"checking at the end: {len(late)}, calls: {late_calls}")
bundles = spends([7, 4, 9, 4, 6, 5, 6], 15)
print("ways to spend 15:", ", ".join("+".join(map(str, way)) for way in bundles))
```

```java
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Set;
import java.util.HashSet;

public class Main {
    static final class Arranger {
        final String names;
        final boolean prune;
        final Set<String> bad = new HashSet<>();
        final List<String> found = new ArrayList<>();
        final StringBuilder row = new StringBuilder();
        final boolean[] used;
        int calls;

        /** names are distinct letters, at most 8; clashes are two-letter strings. */
        Arranger(String names, String[] clashes, boolean prune) {
            this.names = names;
            this.prune = prune;
            used = new boolean[names.length()];
            for (String pair : clashes) {
                bad.add(pair);
                bad.add(new StringBuilder(pair).reverse().toString());
            }
            place();
        }

        private boolean allowed() {
            for (int i = 1; i < row.length(); i++) {
                if (bad.contains(row.substring(i - 1, i + 1))) return false;
            }
            return true;
        }

        private void place() {
            calls++;
            if (row.length() == names.length()) {
                if (prune || allowed()) found.add(row.toString());
                return;
            }
            for (int i = 0; i < names.length(); i++) {
                char name = names.charAt(i);
                if (used[i] || (prune && !row.isEmpty()
                        && bad.contains("" + row.charAt(row.length() - 1) + name))) continue;
                used[i] = true;
                row.append(name);
                place();
                row.deleteCharAt(row.length() - 1);
                used[i] = false;
            }
        }
    }

    /** The distinct multisets of prices that total budget. Prices >= 1, budget >= 0. */
    static List<List<Integer>> spends(int[] prices, int budget) {
        int[] sorted = prices.clone();
        Arrays.sort(sorted);
        List<List<Integer>> found = new ArrayList<>();
        choose(sorted, 0, budget, new ArrayList<>(), found);
        return found;
    }

    static void choose(int[] prices, int start, int left, List<Integer> picked, List<List<Integer>> found) {
        if (left == 0) {
            found.add(new ArrayList<>(picked));
            return;
        }
        for (int i = start; i < prices.length; i++) {
            if (i > start && prices[i] == prices[i - 1]) continue; // the same choice as a sibling
            if (prices[i] > left) break; // the rest cost at least as much
            picked.add(prices[i]);
            choose(prices, i + 1, left - prices[i], picked, found);
            picked.remove(picked.size() - 1);
        }
    }

    public static void main(String[] args) {
        String[] clashes = {"BD", "BG", "CL", "DG"};
        var early = new Arranger("BCDGL", clashes, true);
        System.out.println("acceptable orders: " + early.found.size() + ", calls: " + early.calls);
        System.out.println("first three: " + String.join(" ", early.found.subList(0, 3)));
        var late = new Arranger("BCDGL", clashes, false);
        System.out.println("checking at the end: " + late.found.size() + ", calls: " + late.calls);
        var ways = new ArrayList<String>();
        for (List<Integer> way : spends(new int[] {7, 4, 9, 4, 6, 5, 6}, 15)) {
            ways.add(String.join("+", way.stream().map(String::valueOf).toList()));
        }
        System.out.println("ways to spend 15: " + String.join(", ", ways));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <set>
#include <string>
#include <vector>

struct Arranger {
    std::string names;
    bool prune;
    std::set<std::string> bad;
    std::vector<std::string> found;
    std::string row;
    std::vector<bool> used;
    int calls = 0;

    // names are distinct letters, at most 8; clashes are two-letter strings.
    Arranger(std::string letters, const std::vector<std::string>& clashes, bool early)
        : names(std::move(letters)), prune(early), used(names.size()) {
        for (const std::string& pair : clashes) {
            bad.insert(pair);
            bad.insert({pair[1], pair[0]});
        }
        place();
    }

    bool allowed() const {
        for (std::size_t i = 1; i < row.size(); ++i) {
            if (bad.count(row.substr(i - 1, 2))) return false;
        }
        return true;
    }

    void place() {
        ++calls;
        if (row.size() == names.size()) {
            if (prune || allowed()) found.push_back(row);
            return;
        }
        for (std::size_t i = 0; i < names.size(); ++i) {
            if (used[i] || (prune && !row.empty() && bad.count({row.back(), names[i]}))) continue;
            used[i] = true;
            row.push_back(names[i]);
            place();
            row.pop_back();
            used[i] = false;
        }
    }
};

using Ways = std::vector<std::vector<int>>;

void choose(const std::vector<int>& prices, std::size_t start, int left,
            std::vector<int>& picked, Ways& found) {
    if (left == 0) {
        found.push_back(picked);  // copies
        return;
    }
    for (std::size_t i = start; i < prices.size(); ++i) {
        if (i > start && prices[i] == prices[i - 1]) continue;  // the same choice as a sibling
        if (prices[i] > left) break;  // the rest cost at least as much
        picked.push_back(prices[i]);
        choose(prices, i + 1, left - prices[i], picked, found);
        picked.pop_back();
    }
}

// The distinct multisets of prices that total budget. Prices >= 1, budget >= 0.
Ways spends(std::vector<int> prices, int budget) {
    std::sort(prices.begin(), prices.end());
    std::vector<int> picked;
    Ways found;
    choose(prices, 0, budget, picked, found);
    return found;
}

int main() {
    std::vector<std::string> clashes{"BD", "BG", "CL", "DG"};
    Arranger early("BCDGL", clashes, true);
    std::cout << "acceptable orders: " << early.found.size() << ", calls: " << early.calls << "\n";
    std::cout << "first three: " << early.found[0] << ' ' << early.found[1] << ' ' << early.found[2] << "\n";
    Arranger late("BCDGL", clashes, false);
    std::cout << "checking at the end: " << late.found.size() << ", calls: " << late.calls << "\n";
    std::cout << "ways to spend 15:";
    const char* gap = " ";
    for (const auto& way : spends({7, 4, 9, 4, 6, 5, 6}, 15)) {
        std::cout << gap;
        for (std::size_t i = 0; i < way.size(); ++i) std::cout << (i ? "+" : "") << way[i];
        gap = ", ";
    }
    std::cout << "\n";
}
```

```typescript
/** Orders of the distinct one-letter names with no clashing neighbors. names.length <= 8. */
function arrangements(names: string, clashes: string[], prune: boolean): { found: string[]; calls: number } {
  const bad = new Set(clashes.flatMap((pair) => [pair, pair[1]! + pair[0]!]));
  const found: string[] = [];
  const row: string[] = [];
  const used = Array<boolean>(names.length).fill(false);
  let calls = 0;

  const allowed = (): boolean => row.every((name, i) => i === 0 || !bad.has(row[i - 1]! + name));

  const place = (): void => {
    calls++;
    if (row.length === names.length) {
      if (prune || allowed()) found.push(row.join(""));
      return;
    }
    for (let i = 0; i < names.length; i++) {
      const name = names[i]!;
      if (used[i] || (prune && row.length > 0 && bad.has(row[row.length - 1]! + name))) continue;
      used[i] = true;
      row.push(name);
      place();
      row.pop();
      used[i] = false;
    }
  };

  place();
  return { found, calls };
}

/** The distinct multisets of prices that total budget. Prices >= 1, budget >= 0. */
function spends(prices: number[], budget: number): number[][] {
  const sorted = [...prices].sort((a, b) => a - b);
  const found: number[][] = [];
  const picked: number[] = [];

  const choose = (start: number, left: number): void => {
    if (left === 0) {
      found.push([...picked]);
      return;
    }
    for (let i = start; i < sorted.length; i++) {
      const price = sorted[i]!;
      if (i > start && price === sorted[i - 1]) continue; // the same choice as a sibling
      if (price > left) break; // the rest cost at least as much
      picked.push(price);
      choose(i + 1, left - price);
      picked.pop();
    }
  };

  choose(0, budget);
  return found;
}

const clashes = ["BD", "BG", "CL", "DG"];
const early = arrangements("BCDGL", clashes, true);
console.log(`acceptable orders: ${early.found.length}, calls: ${early.calls}`);
console.log(`first three: ${early.found.slice(0, 3).join(" ")}`);
const late = arrangements("BCDGL", clashes, false);
console.log(`checking at the end: ${late.found.length}, calls: ${late.calls}`);
const ways = spends([7, 4, 9, 4, 6, 5, 6], 15).map((way) => way.join("+"));
console.log(`ways to spend 15: ${ways.join(", ")}`);
```

All four print:

```text
acceptable orders: 12, calls: 72
first three: BCDLG BCGLD BLDCG
checking at the end: 12, calls: 326
ways to spend 15: 4+4+7, 4+5+6, 6+9
```

The pruned search finds the same orders with far fewer calls. Python needs `list(picked)`, TypeScript `[...picked]` and Java `new ArrayList<>(picked)` to copy a result, while C++ copies on `push_back`.

## Complexity

n is the number of items, and e is the constant of about 2.72.

| Search | Nodes in the worst case | Time to record every result |
|---|---|---|
| Subsets | 2ⁿ | O(n · 2ⁿ) |
| Permutations | fewer than e · n! | O(n · n!) |
| Tracing a word of length L from any of C cells | O(C · 3^L) | O(L · C · 3^L) |

- **Subsets:** each set is one node, and copying it costs up to n. With duplicates skipped there are fewer.
- **Permutations:** level k of the tree has n!/(n - k)! nodes, and their sum is below e · n!. Each node loops over n items, and each of n! results costs n to copy.
- **Word tracing:** this is in a grid where each cell has four neighbors. The first step has up to four directions and every later one at most three, since you can't step back onto the path. So each start visits O(3^L) nodes. Copying a path that spells the word costs L more.
- **The programs above:** `arrangements` has this bound, plus n per leaf when it checks late. `spends` makes at most 2ⁿ calls, each with a loop of up to n steps and possibly a copy, after an O(n log n) sort: O(n · 2ⁿ).
- **Space:** O(n) for the stack and the current choices, plus the results. All n! permutations take n · n! characters.

Pruning changes how much of the tree you visit, not these bounds.

## Common mistakes

- **Recording the list itself instead of a copy.** Every bundle prints as empty.
- **Forgetting to undo.** Without clearing `used[i]`, the search finds 1 of the 12 orders.
- **Writing `i > 0` for the duplicate test.** It also forbids the second 4 inside one branch, and `4+4+7` disappears.
- **Breaking out of the loop on unsorted input.** A cheaper bundle later in the list is never tried, and `4+4+7` is lost here too.
- **Restarting from 0 in a subset search.** The same set then appears in several orders, and `spends` also uses one bundle again and again: it reports `5+5+5` although only one 5 is for sale.

## When to use it

Use backtracking when you must list every solution, or when constraints are tight enough to cut most of the tree and n is small. Listing permutations is practical up to about ten items, since 10! is 3.6 million.

Don't use it where a [greedy](/learn/greedy) rule can be proved, or where many branches lead to the same state, which calls for caching.
