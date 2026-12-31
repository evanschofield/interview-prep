---
id: lesson-053
slug: greedy
title: Greedy algorithms
section: algorithms
order: 14
summary: Take the best-looking choice and never revisit it, prove that this is safe with an exchange argument, and find the inputs where it isn't.
minutes: 8
has_code: true
related_lessons: [intervals, minimum-spanning-trees, heaps, shortest-paths, dynamic-programming]
related_problems: []
rapid_fire_topics: [greedy-and-intervals]
self_check:
  - question: What are the steps of an exchange argument?
    answer: Take any solution that differs from the greedy one, change one choice toward the greedy one, show that the result is no worse, and repeat until the two match.
  - question: Jobs run one at a time and each charges a fee per hour until it finishes. In which order do you run them?
    answer: By hours divided by fee, smallest first, with fees of zero last. Compare a and b with a.hours * b.fee < b.hours * a.fee.
  - question: Why does taking the best value per kilogram fail for whole items with a weight limit?
    answer: An item with a good ratio can leave a gap that nothing fills, while two slightly worse items would use the whole capacity.
  - question: Does passing many random tests prove that a greedy rule is right?
    answer: No. It only fails to find a counterexample. Testing is good for rejecting rules; a proof is needed to accept one.
---

A **greedy algorithm** builds an answer one choice at a time, takes whatever looks best by a fixed rule, and never takes a choice back.

Interviewers ask because greedy code is short and fast while the reasoning is the hard part. Many plausible rules are wrong, and they want to see you tell them apart.

## Intuition

A harbor has one crane and a row of loaded barges. Each barge needs some hours under the crane, and its owner charges a fee for every hour until it is empty, waiting time included. In which order do you unload them?

The quickest barge first sounds good. So does the most expensive one first. Each rule ignores half of the data.

## How it works

### Find a rule, then attack it

Think about two barges, x and y, unloaded one after the other. Whichever goes first, both finish by the same time, and every other barge is unaffected. If x goes first, y waits an extra `x.hours` and you pay `x.hours * y.fee` for that. If y goes first, you pay `y.hours * x.fee`. So x should go first when

```text
x.hours * y.fee  <  y.hours * x.fee        (that is, x.hours / x.fee < y.hours / y.fee)
```

Sort by hours per unit of fee, smallest first. In scheduling theory this is **Smith's rule**. With a fee of zero the ratio would divide by zero: such barges go last, and the multiplied form puts them there.

### Prove it with an exchange argument

Take any order that doesn't follow the ratio. Somewhere two neighbors are the wrong way around: the first has the strictly larger ratio. Swapping them lowers the total by the difference between the two products, which is positive, and changes nothing else.

So an order with such a pair can't be optimal. There are finitely many orders, so one is cheapest, and it has no such pair. All orders without one differ only in how equal ratios are arranged, and swapping equal neighbors costs nothing. Every sorted order is therefore optimal.

This is the shape of an **exchange argument**: turn any other solution into the greedy one, step by step, without ever making it worse. The related **staying ahead** argument compares step by step instead. To accept as many non-overlapping [intervals](/learn/intervals) as possible, take, among those that don't collide with your earlier picks, the one that ends first. After k picks, your k-th end is no later than the k-th end of any other selection, so whatever it can still add, you can too.

### Where greed fails

Now load a launch that carries 900 kg with whole crates, to get the most value aboard. The natural rule is the best value per kilogram first.

```text
generator   500 kg   1100     2.2 per kg
pallet A    450 kg    900     2.0 per kg
pallet B    450 kg    900     2.0 per kg
```

Greed takes the generator, after which neither pallet fits: 1100. The two pallets together give 1800. An exchange argument breaks here, because you can't swap a generator for a pallet without changing how much room is left. This is the **0/1 knapsack** problem, which you solve with [dynamic programming](/learn/dynamic-programming) over the capacity. If you could cut crates and load fractions, the ratio rule would be optimal.

### Choosing between greedy and something else

Ask these in order:

1. What is the smallest input on which the rule could be wrong? Try two or three items with near-equal keys.
2. Can you swap your choice into any optimal solution? Say the swap aloud.
3. If not, do you need to remember something about earlier choices? Then use dynamic programming, or search all choices.

Known greedy successes include [Dijkstra's algorithm](/learn/shortest-paths) with non-negative weights and both [minimum spanning tree](/learn/minimum-spanning-trees) methods. Some need a [heap](/learn/heaps), because the best choice changes as new options appear.

## Code

The program prices three orders for the barges, checks them against all 120 orders, and then shows the launch.

```python
from functools import cmp_to_key
from itertools import permutations


def cost(order):
    """Total fees. A barge is (name, hours, fee): 1 <= hours <= 100_000,
    0 <= fee <= 100_000, and at most 1_000 barges."""
    clock = total = 0
    for _, hours, fee in order:
        clock += hours
        total += fee * clock
    return total


def smith_order(barges):
    """A cheapest order. Same ranges as cost."""
    def compare(x, y):
        return x[1] * y[2] - y[1] * x[2]

    return sorted(barges, key=cmp_to_key(compare))


def by_ratio(crates, capacity):
    """Greedy value for whole (weight, value) crates. weight >= 1, value >= 0, capacity >= 0."""
    def compare(x, y):
        return y[1] * x[0] - x[1] * y[0]

    room, value = capacity, 0
    for weight, worth in sorted(crates, key=cmp_to_key(compare)):
        if weight <= room:
            room -= weight
            value += worth
    return value


def best_load(crates, capacity):
    """Tries every subset. The same ranges, with at most 20 crates."""
    best = 0
    for mask in range(1 << len(crates)):
        chosen = [c for i, c in enumerate(crates) if mask >> i & 1]
        if sum(w for w, _ in chosen) <= capacity:
            best = max(best, sum(v for _, v in chosen))
    return best


def show(label, order):
    print(f"{label}: {''.join(name for name, _, _ in order)} costs {cost(order)}")


barges = [("B", 1, 5), ("E", 2, 14), ("A", 4, 30), ("D", 6, 50), ("C", 3, 40)]
show("shortest first", sorted(barges, key=lambda b: b[1]))
show("highest fee first", sorted(barges, key=lambda b: -b[2]))
show("hours per fee", smith_order(barges))
print("cheapest of all orders:", min(cost(p) for p in permutations(barges)))
crates = [(500, 1100), (450, 900), (450, 900)]
print("launch, value per kg:", by_ratio(crates, 900))
print("launch, best:", best_load(crates, 900))
```

```java
import java.util.Arrays;
import java.util.Comparator;

public class Main {
    record Barge(String name, int hours, int fee) {}

    record Crate(int weight, int value) {}

    /** Total fees. 1 <= hours <= 100_000, 0 <= fee <= 100_000, and at most 1_000 barges. */
    static long cost(Barge[] order) {
        long clock = 0, total = 0;
        for (Barge b : order) {
            clock += b.hours();
            total += b.fee() * clock;
        }
        return total;
    }

    static Barge[] sorted(Barge[] barges, Comparator<Barge> rule) {
        Barge[] order = barges.clone();
        Arrays.sort(order, rule);
        return order;
    }

    /** A cheapest order. Same ranges as cost. */
    static Barge[] smithOrder(Barge[] barges) {
        return sorted(barges, (x, y) ->
            Long.compare((long) x.hours() * y.fee(), (long) y.hours() * x.fee()));
    }

    /** Greedy value for whole crates. weight >= 1, 0 <= value, total value fits an int, capacity >= 0. */
    static int byRatio(Crate[] crates, int capacity) {
        Crate[] order = crates.clone();
        Arrays.sort(order, (x, y) ->
            Long.compare((long) y.value() * x.weight(), (long) x.value() * y.weight()));
        int room = capacity, value = 0;
        for (Crate c : order) {
            if (c.weight() <= room) {
                room -= c.weight();
                value += c.value();
            }
        }
        return value;
    }

    /** Tries every subset. The same ranges, with at most 20 crates. */
    static int bestLoad(Crate[] crates, int capacity) {
        int best = 0;
        for (int mask = 0; mask < 1 << crates.length; mask++) {
            long weight = 0;
            int value = 0;
            for (int i = 0; i < crates.length; i++) {
                if ((mask >> i & 1) != 0) {
                    weight += crates[i].weight();
                    value += crates[i].value();
                }
            }
            if (weight <= capacity) best = Math.max(best, value);
        }
        return best;
    }

    static long cheapest(Barge[] order, int fixed) {
        if (fixed == order.length) return cost(order);
        long best = Long.MAX_VALUE;
        for (int i = fixed; i < order.length; i++) {
            Barge[] next = order.clone();
            next[fixed] = order[i];
            next[i] = order[fixed];
            best = Math.min(best, cheapest(next, fixed + 1));
        }
        return best;
    }

    static void show(String label, Barge[] order) {
        var names = new StringBuilder();
        for (Barge b : order) names.append(b.name());
        System.out.println(label + ": " + names + " costs " + cost(order));
    }

    public static void main(String[] args) {
        Barge[] barges = {new Barge("B", 1, 5), new Barge("E", 2, 14), new Barge("A", 4, 30),
            new Barge("D", 6, 50), new Barge("C", 3, 40)};
        show("shortest first", sorted(barges, Comparator.comparingInt(Barge::hours)));
        show("highest fee first", sorted(barges, Comparator.comparingInt(Barge::fee).reversed()));
        show("hours per fee", smithOrder(barges));
        System.out.println("cheapest of all orders: " + cheapest(barges, 0));
        Crate[] crates = {new Crate(500, 1100), new Crate(450, 900), new Crate(450, 900)};
        System.out.println("launch, value per kg: " + byRatio(crates, 900));
        System.out.println("launch, best: " + bestLoad(crates, 900));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

struct Barge {
    char name;
    int hours, fee;
};

struct Crate {
    int weight, value;
};

// Total fees. 1 <= hours <= 100'000, 0 <= fee <= 100'000, and at most 1'000 barges.
long long cost(const std::vector<Barge>& order) {
    long long clock = 0, total = 0;
    for (const Barge& b : order) {
        clock += b.hours;
        total += b.fee * clock;
    }
    return total;
}

template <typename Rule>
std::vector<Barge> sorted(std::vector<Barge> barges, Rule rule) {
    std::stable_sort(barges.begin(), barges.end(), rule);
    return barges;
}

// A cheapest order. Same ranges as cost.
std::vector<Barge> smith_order(const std::vector<Barge>& barges) {
    return sorted(barges, [](const Barge& x, const Barge& y) {
        return static_cast<long long>(x.hours) * y.fee < static_cast<long long>(y.hours) * x.fee;
    });
}

// Greedy value for whole crates. weight >= 1, 0 <= value, total value fits an int, capacity >= 0.
int by_ratio(std::vector<Crate> crates, int capacity) {
    std::stable_sort(crates.begin(), crates.end(), [](const Crate& x, const Crate& y) {
        return static_cast<long long>(x.value) * y.weight > static_cast<long long>(y.value) * x.weight;
    });
    int room = capacity, value = 0;
    for (const Crate& c : crates) {
        if (c.weight <= room) {
            room -= c.weight;
            value += c.value;
        }
    }
    return value;
}

// Tries every subset. The same ranges, with at most 20 crates.
int best_load(const std::vector<Crate>& crates, int capacity) {
    int best = 0;
    for (unsigned mask = 0; mask < (1u << crates.size()); ++mask) {
        long long weight = 0;
        int value = 0;
        for (std::size_t i = 0; i < crates.size(); ++i) {
            if (mask >> i & 1) {
                weight += crates[i].weight;
                value += crates[i].value;
            }
        }
        if (weight <= capacity) best = std::max(best, value);
    }
    return best;
}

long long cheapest(std::vector<Barge> order, std::size_t fixed) {
    if (fixed == order.size()) return cost(order);
    long long best = -1;
    for (std::size_t i = fixed; i < order.size(); ++i) {
        std::swap(order[fixed], order[i]);
        long long found = cheapest(order, fixed + 1);
        if (best < 0 || found < best) best = found;
        std::swap(order[fixed], order[i]);
    }
    return best;
}

void show(const std::string& label, const std::vector<Barge>& order) {
    std::cout << label << ": ";
    for (const Barge& b : order) std::cout << b.name;
    std::cout << " costs " << cost(order) << "\n";
}

int main() {
    std::vector<Barge> barges{{'B', 1, 5}, {'E', 2, 14}, {'A', 4, 30}, {'D', 6, 50}, {'C', 3, 40}};
    show("shortest first", sorted(barges, [](auto& x, auto& y) { return x.hours < y.hours; }));
    show("highest fee first", sorted(barges, [](auto& x, auto& y) { return x.fee > y.fee; }));
    show("hours per fee", smith_order(barges));
    std::cout << "cheapest of all orders: " << cheapest(barges, 0) << "\n";
    std::vector<Crate> crates{{500, 1100}, {450, 900}, {450, 900}};
    std::cout << "launch, value per kg: " << by_ratio(crates, 900) << "\n";
    std::cout << "launch, best: " << best_load(crates, 900) << "\n";
}
```

```typescript
type Barge = { name: string; hours: number; fee: number };
type Crate = [weight: number, value: number];

/** Total fees. 1 <= hours <= 100_000, 0 <= fee <= 100_000, and at most 1_000 barges. */
function cost(order: Barge[]): number {
  let clock = 0;
  let total = 0;
  for (const barge of order) {
    clock += barge.hours;
    total += barge.fee * clock;
  }
  return total;
}

/** A cheapest order. Same ranges as cost, which keep every product exact. */
function smithOrder(barges: Barge[]): Barge[] {
  return [...barges].sort((x, y) => x.hours * y.fee - y.hours * x.fee);
}

/** Greedy value for whole crates. weight >= 1, value >= 0, capacity >= 0, products below 2^53. */
function byRatio(crates: Crate[], capacity: number): number {
  let room = capacity;
  let value = 0;
  for (const [weight, worth] of [...crates].sort((x, y) => y[1] * x[0] - x[1] * y[0])) {
    if (weight <= room) {
      room -= weight;
      value += worth;
    }
  }
  return value;
}

/** Tries every subset. The same ranges, with at most 20 crates. */
function bestLoad(crates: Crate[], capacity: number): number {
  let best = 0;
  for (let mask = 0; mask < 1 << crates.length; mask++) {
    let weight = 0;
    let value = 0;
    crates.forEach(([w, v], i) => {
      if ((mask >> i) & 1) {
        weight += w;
        value += v;
      }
    });
    if (weight <= capacity) best = Math.max(best, value);
  }
  return best;
}

function cheapest(order: Barge[], fixed: number): number {
  if (fixed === order.length) return cost(order);
  let best = Infinity;
  for (let i = fixed; i < order.length; i++) {
    const next = [...order];
    [next[fixed], next[i]] = [next[i]!, next[fixed]!];
    best = Math.min(best, cheapest(next, fixed + 1));
  }
  return best;
}

function show(label: string, order: Barge[]): void {
  console.log(`${label}: ${order.map((b) => b.name).join("")} costs ${cost(order)}`);
}

const barges: Barge[] = [
  { name: "B", hours: 1, fee: 5 },
  { name: "E", hours: 2, fee: 14 },
  { name: "A", hours: 4, fee: 30 },
  { name: "D", hours: 6, fee: 50 },
  { name: "C", hours: 3, fee: 40 },
];
show("shortest first", [...barges].sort((x, y) => x.hours - y.hours));
show("highest fee first", [...barges].sort((x, y) => y.fee - x.fee));
show("hours per fee", smithOrder(barges));
console.log(`cheapest of all orders: ${cheapest(barges, 0)}`);
const crates: Crate[] = [[500, 1100], [450, 900], [450, 900]];
console.log(`launch, value per kg: ${byRatio(crates, 900)}`);
console.log(`launch, best: ${bestLoad(crates, 900)}`);
```

All four print:

```text
shortest first: BECAD costs 1387
highest fee first: DCAEB costs 1340
hours per fee: CDAEB costs 1250
cheapest of all orders: 1250
launch, value per kg: 1100
launch, best: 1800
```

The comparisons multiply instead of dividing, which avoids rounding and a division by a zero fee. In Java and C++ each product is computed in 64 bits, because 100,000 × 100,000 doesn't fit 32.

## Complexity

n is the number of barges or crates.

- **A greedy by sorting:** O(n log n) for the sort and O(n) for one pass, with O(n) extra space for the sorted copy.
- **Checking all orders:** there are n! orders and each is priced in O(n), so O(n · n!) in Python. The other versions copy or swap along a recursion tree with fewer than e · n! nodes and price each leaf, also O(n · n!).
- **Checking all loads:** 2ⁿ subsets of up to n crates, O(n · 2ⁿ).

The two exhaustive functions are for testing a rule on small inputs, not for production.

## Common mistakes

- **Sorting by one of the two values.** Both single-key orders above cost more than the best.
- **Dividing with integers in the comparison.** Ranking by `fee // hours` gives A and E the same key, 7, so E stays ahead of A.
- **Multiplying in 32 bits.** Take barges of 1 and 50,000 hours, both with fee 50,000. One product is 2,500,000,000, which wraps to a negative number in Java and is undefined in C++. The Java version then unloads the long barge first.
- **Arguing from one example.** A rule that works on your sample can fail on three items.
- **Reusing a proof after the problem changes.** With two cranes and different fees, or barges that arrive during the day, the neighbor swap no longer settles the question, and the general problems are NP-hard. With equal fees, shortest first stays optimal on identical cranes.

## When to use it

Use greedy when you can state the rule in one sentence and prove the exchange. It is usually a sort or a heap plus one pass, so it scales to inputs where dynamic programming is too slow.

Don't use it when a choice changes what remains possible in a way that the rule can't see, as with whole items and a capacity. An interviewer is often content with a counterexample that rejects your first idea, followed by a better method.
