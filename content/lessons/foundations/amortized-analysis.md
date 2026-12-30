---
id: lesson-003
slug: amortized-analysis
title: Amortized analysis
section: foundations
order: 3
summary: Bound the total cost of a whole sequence of operations, so that a rare expensive step doesn't mislead you.
minutes: 9
has_code: true
related_lessons: [complexity-analysis, arrays, queues, hash-tables]
related_problems: []
rapid_fire_topics: [complexity]
self_check:
  - question: One append to a dynamic array can cost O(n). Why do you still call append O(1) amortized?
    answer: With geometric growth, all resizes over n appends copy fewer than a constant times n elements. The total is O(n), so the cost per operation averaged over the sequence is constant.
  - question: What happens to the total cost if the array grows by a fixed 100 slots instead of doubling?
    answer: There are about n/100 resizes, and each copies the whole array, so the copies add up to about n^2/200. Appends become O(n) amortized.
  - question: How does amortized cost differ from expected cost?
    answer: Amortized cost is a worst-case guarantee about a sequence of operations and involves no probability. Expected cost is a mean over random choices made by the algorithm.
  - question: An array halves its capacity as soon as it is only half full and doubles when it must append to a full array. What goes wrong?
    answer: Just after it grows, a pop shrinks it and the next push grows it again. Alternating them resizes every time, so each costs O(n). Shrinking only at a quarter full leaves room between the two thresholds.
---

**Amortized analysis** bounds the total cost of a sequence of operations and then shares it out among them. Use it when most operations are cheap and a few are expensive, but the expensive ones can't happen often.

Interviewers ask about it when you say that appending to a list is constant time. They want to hear why that is true although some appends copy everything, and what it doesn't promise.

## Intuition

You keep books on a shelf. When the shelf is full, you buy one twice as long and move every book. Moving 64 books is a lot of work, but you won't move again until you have 128. The more expensive a move is, the longer you wait for the next one.

A **dynamic array** works this way. Its **capacity** is the number of slots it has, and its **size** is the number in use. An append into a free slot costs one write. An append into a full array allocates a larger block, copies the elements, then writes.

```text
size 4, capacity 4:  [a b c d]
append e:            copy 4, then write
size 5, capacity 8:  [a b c d e _ _ _]
```

## How it works

Three methods prove the same bound. Below, the array starts with capacity 0, grows to 1 on the first append and then doubles. A write costs 1 and each copied element costs 1.

### Aggregate method

Add up the total cost and divide. Over n appends there are n writes. The resizes copy 1, 2, 4, 8 and so on, up to the largest power of two below n. A sum of doubling terms is less than twice its last term, so there are fewer than 2n copies. The total is under 3n, and each append costs O(1) amortized.

The same method shows that n increments of a binary counter that starts at zero flip fewer than 2n bits, although one increment can flip all of them: the lowest bit flips every time, the next every second time, and so on.

### Accounting method

Charge each operation a fixed price, and save what it doesn't spend as credit on the data. The price is valid if the credit never goes negative.

Charge 3 units for an append. One pays for the write. Keep 2 on the new element. When an array of capacity m fills up, the elements added since the last resize are at least half of the m, so they hold at least m units. That pays for copying all m elements.

### Potential method

Define a **potential** Φ, a number computed from the state of the structure, that measures the saved-up work. The amortized cost of an operation is:

```text
amortized = actual cost + Φ after - Φ before
```

Over a sequence, the potential terms cancel except for the first and last. So if Φ starts at 0 and never goes below 0, the total amortized cost is at least the total actual cost.

For the array, take Φ = 2 × size − capacity. It is 0 at the start, and at least 1 after an append, because a doubling array stays more than half full.

| Append | Actual cost | Capacity after | Φ before → after | Amortized |
|---|---|---|---|---|
| 1st | 1 | 1 | 0 → 1 | 2 |
| 2nd | 2 | 2 | 1 → 2 | 3 |
| 3rd | 3 | 4 | 2 → 2 | 3 |
| 4th | 1 | 4 | 2 → 4 | 3 |
| 5th | 5 | 8 | 4 → 2 | 3 |

The fifth append costs 5, but the potential drops by 2, so its amortized cost is still 3.

### Growth factor and shrinking

The argument needs capacity to grow by a factor greater than 1. A smaller factor wastes less memory and copies more often. Real libraries choose differently: CPython adds about one eighth plus a small constant, and OpenJDK's `ArrayList` grows by half. These are implementation details. Java's documentation and the C++ standard promise amortized constant time for adding at the end, not a particular factor.

If the array also shrinks, halve it when it falls to a quarter full, not to half. That gap stops alternating pushes and pops from resizing every time.

### Amortized, average and expected

| Term | Averaged over | Uses probability |
|---|---|---|
| Amortized | The operations in any sequence, worst case | No |
| Average case | Inputs drawn from an assumed distribution | Yes |
| Expected | Random choices that the algorithm makes | Yes |

They can combine. Inserting into a hash table that resizes is expected amortized constant time if the table picks its hash function at random from a suitable family: "expected" covers that choice, and "amortized" covers the resizes. With a fixed hash function, you instead assume that the keys spread evenly, and "average" is then the stricter word.

## Code

The program simulates appends without a real array. It counts the elements copied under doubling and under a fixed step of 4, and reports the largest amortized cost that the potential method sees.

```python
def doubling(n):
    size = capacity = copies = potential = worst = 0
    for _ in range(n):
        cost = 1
        if size == capacity:
            cost += size
            copies += size
            capacity = max(1, capacity * 2)
        size += 1
        new_potential = 2 * size - capacity
        worst = max(worst, cost + new_potential - potential)
        potential = new_potential
    return copies, worst


def fixed_step(n, step):
    size = capacity = copies = 0
    for _ in range(n):
        if size == capacity:
            copies += size
            capacity += step
        size += 1
    return copies


for n in (1000, 2000, 4000):
    copies, worst = doubling(n)
    print(f"n={n} doubling={copies} worst={worst} step4={fixed_step(n, 4)}")
```

```java
public class Main {
    static long[] doubling(int n) {
        long size = 0, capacity = 0, copies = 0, potential = 0, worst = 0;
        for (int i = 0; i < n; i++) {
            long cost = 1;
            if (size == capacity) {
                cost += size;
                copies += size;
                capacity = Math.max(1, capacity * 2);
            }
            size++;
            long newPotential = 2 * size - capacity;
            worst = Math.max(worst, cost + newPotential - potential);
            potential = newPotential;
        }
        return new long[] {copies, worst};
    }

    static long fixedStep(int n, int step) {
        long size = 0, capacity = 0, copies = 0;
        for (int i = 0; i < n; i++) {
            if (size == capacity) {
                copies += size;
                capacity += step;
            }
            size++;
        }
        return copies;
    }

    public static void main(String[] args) {
        for (int n : new int[] {1000, 2000, 4000}) {
            long[] result = doubling(n);
            System.out.println("n=" + n + " doubling=" + result[0] + " worst=" + result[1] + " step4=" + fixedStep(n, 4));
        }
    }
}
```

```cpp
#include <algorithm>
#include <iostream>
#include <utility>

std::pair<long long, long long> doubling(int n) {
    long long size = 0, capacity = 0, copies = 0, potential = 0, worst = 0;
    for (int i = 0; i < n; ++i) {
        long long cost = 1;
        if (size == capacity) {
            cost += size;
            copies += size;
            capacity = std::max(1LL, capacity * 2);
        }
        ++size;
        long long new_potential = 2 * size - capacity;
        worst = std::max(worst, cost + new_potential - potential);
        potential = new_potential;
    }
    return {copies, worst};
}

long long fixed_step(int n, int step) {
    long long size = 0, capacity = 0, copies = 0;
    for (int i = 0; i < n; ++i) {
        if (size == capacity) {
            copies += size;
            capacity += step;
        }
        ++size;
    }
    return copies;
}

int main() {
    for (int n : {1000, 2000, 4000}) {
        auto [copies, worst] = doubling(n);
        std::cout << "n=" << n << " doubling=" << copies << " worst=" << worst << " step4=" << fixed_step(n, 4) << "\n";
    }
}
```

```typescript
function doubling(n: number): [number, number] {
  let size = 0, capacity = 0, copies = 0, potential = 0, worst = 0;
  for (let i = 0; i < n; i++) {
    let cost = 1;
    if (size === capacity) {
      cost += size;
      copies += size;
      capacity = Math.max(1, capacity * 2);
    }
    size++;
    const newPotential = 2 * size - capacity;
    worst = Math.max(worst, cost + newPotential - potential);
    potential = newPotential;
  }
  return [copies, worst];
}

function fixedStep(n: number, step: number): number {
  let size = 0, capacity = 0, copies = 0;
  for (let i = 0; i < n; i++) {
    if (size === capacity) {
      copies += size;
      capacity += step;
    }
    size++;
  }
  return copies;
}

for (const n of [1000, 2000, 4000]) {
  const [copies, worst] = doubling(n);
  console.log(`n=${n} doubling=${copies} worst=${worst} step4=${fixedStep(n, 4)}`);
}
```

All four print:

```text
n=1000 doubling=1023 worst=3 step4=124500
n=2000 doubling=2047 worst=3 step4=499000
n=4000 doubling=4095 worst=3 step4=1998000
```

Doubling n roughly doubles the copies in the first column and quadruples them in the last.

## Complexity

| Structure and operation | Worst single operation | Amortized |
|---|---|---|
| Dynamic array, append | O(n) | O(1) |
| Dynamic array, append with a fixed growth step | O(n) | O(n) |
| Binary counter of k bits, increment from zero | O(k) | O(1) |
| Queue built from two stacks, remove | O(n) | O(1) |
| Monotonic stack, process one item | O(n) | O(1) |

A **queue built from two stacks** adds to one stack and removes from the other, refilling the second when it is empty. A **monotonic stack** keeps its items in sorted order by popping those that a new item puts out of order.

The last two rest on one argument: each item enters and leaves each stack at most once, so n items cause at most a fixed number of times n stack operations in total.

The program itself runs in O(n) time and O(1) space, because it keeps only counters. A real dynamic array uses O(n) space, and during a resize the old and new blocks exist together.

## Common mistakes

- **Promising a fast single operation.** Amortized constant time says nothing about the latency of one call. A real-time audio loop can miss a deadline during a resize. Reserve the capacity in advance if you know it.
- **Ignoring deletions.** A bound proved for appends only doesn't cover mixed pushes, pops and resizes.
- **A potential that can go negative.** Then the amortized total no longer bounds the actual total.
- **Returning to an old state.** The bound assumes that each operation starts from the result of the one before. A persistent structure keeps old versions. If you can return in O(1) to a version whose array is full, every append from it copies all the elements.

## When to use it

Use amortized analysis to judge total running time: a loop that appends n times is O(n), whatever single appends cost. It also explains why a loop with an inner `while` can be linear, when the inner loop only removes things that were added once.

Don't use it where each operation has its own deadline. There you need a worst-case bound, perhaps from preallocation or from a structure that spreads a resize over many operations.
