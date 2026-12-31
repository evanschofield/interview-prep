---
id: lesson-058
slug: bit-manipulation
title: Bit manipulation
section: algorithms
order: 19
summary: Store small sets in the bits of an integer, use the standard bit tricks, and handle width, sign and shift rules in each language.
minutes: 8
has_code: true
related_lessons: [backtracking, dynamic-programming, hash-tables, complexity-analysis]
related_problems: []
rapid_fire_topics: [bit-manipulation]
self_check:
  - question: What do x & (x - 1) and x & -x give?
    answer: The first clears the lowest set bit of x. The second keeps only that bit.
  - question: Every value in a list appears twice except one. How do you find it in O(1) extra space?
    answer: Combine all values with exclusive or. Equal values cancel, and the order doesn't matter, so only the single value remains.
  - question: How do you visit every non-empty subset of the bits in a mask?
    answer: Start with sub = mask and repeat sub = (sub - 1) & mask while sub is not zero.
  - question: What is 1 << 32 in a Java int, and why?
    answer: It is 1. Java uses only the low five bits of the shift count for an int, so shifting by 32 shifts by 0. Use 1L for a long.
---

**Bit manipulation** works directly on the binary digits of integers with and, or, exclusive or, not and shifts.

Interviewers ask about it because it shows whether you know how numbers are stored, and because a **mask**, an integer used as a set, makes some searches and tables much smaller.

## Intuition

A lifeboat station needs to know who can cover which of the 14 half-days in a week. A list of shift names per volunteer works, but 14 yes-or-no facts fit in the bits of one integer. Bit 0 stands for Monday morning, bit 1 for Monday afternoon, and so on.

Then "when are both Ana and Ben free?" is one instruction, `ana & ben`, and "which shifts have nobody?" is `ALL & ~(ana | ben | cam)`.

## How it works

### The operators

| Task | Expression |
|---|---|
| The set with only item i | `1 << i` |
| Add item i | `mask \| (1 << i)` |
| Remove item i | `mask & ~(1 << i)` |
| Flip item i | `mask ^ (1 << i)` |
| Is item i in it? | `(mask & (1 << i)) != 0` |
| Union, intersection, difference | `a \| b`, `a & b`, `a & ~b` |
| All n items | `(1 << n) - 1` |

For all n items, n must be smaller than the width, and at most 30 in JavaScript, where the subtraction leaves 32 bits. For a full word use `-1` or `~0`. Python has no width.

Keep the parentheses. In C++, Java, JavaScript and TypeScript, `==` and `!=` bind tighter than `&`, so `x & 1 == 0` means `x & (1 == 0)`. Java and TypeScript reject it; C++ and JavaScript run it and give 0. Python reads it as `(x & 1) == 0`.

### Negative numbers

Fixed-width integers use **two's complement**: `-x` is `~x + 1`, and the top bit marks a negative value. From that:

```text
x          = 0 1 0 1 1 0 0 0
x - 1      = 0 1 0 1 0 1 1 1
x & (x-1)  = 0 1 0 1 0 0 0 0     lowest set bit cleared
-x         = 1 0 1 0 1 0 0 0
x & -x     = 0 0 0 0 1 0 0 0     lowest set bit alone
```

So `x > 0 && (x & (x - 1)) == 0` tests for a power of two, and clearing the lowest bit until nothing is left counts the set bits in as many steps as there are bits.

### Exclusive or

`a ^ a` is 0, `a ^ 0` is a, and the order doesn't matter. So the exclusive or of a list in which everything appears twice except one value is that value. If two values appear once, the total is their exclusive or. Take one set bit of it, split the list by that bit, and solve each half.

### Subsets

The masks from 0 to `(1 << n) - 1` are all subsets of n items, an alternative to [backtracking](/learn/backtracking). To visit only the subsets of one mask, use `sub = (sub - 1) & mask`. Subsets also serve as [dynamic programming](/learn/dynamic-programming) states. A route through n cities needs the set visited and the last city: n · 2ⁿ states and O(n² · 2ⁿ) time. At n = 20 that is about 21 million states and 420 million steps, which is slow in Python.

### Adding without a plus sign

`a ^ b` adds each column without carrying, and `(a & b) << 1` is the carries. Repeat until no carry remains. In 32 bits this ends within 32 rounds, since each round pushes the lowest carry further left.

### Width and shifts in each language

| Language | What to know |
|---|---|
| Java | `int` is 32 bits and `long` 64. Shift counts wrap: `1 << 32` is 1. Write `1L << 40`. `>>` copies the sign bit; `>>>` shifts in zeros |
| C++ | Shifting by the width or more, or by a negative count, is undefined. Use unsigned types for bit work, and `std::popcount` from `<bit>` |
| JavaScript | Bit operators convert to 32-bit signed. Shift counts wrap at 32, so `1 << 32` is 1. `1 << 31` is negative and `2 ** 32 \| 0` is 0. `>>> 0` reads the bits as unsigned. Use `BigInt` for wider masks |
| Python | Integers have no width. `~5` is -6, `-5 >> 1` is -3, and you apply `& 0xFFFFFFFF` yourself to imitate 32 bits |

## Code

The program answers questions about three volunteers, finds the tag that was taken out and never returned, and adds two numbers using bit operators only.

```python
DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
ALL = (1 << 14) - 1


def shift(day, half):
    """One shift as a mask. 0 <= day <= 6; half is 0 (morning) or 1."""
    return 1 << (2 * day + half)


def names(mask):
    """The shifts in a mask, 0 <= mask <= ALL."""
    found = []
    while mask:
        low = mask & -mask
        index = low.bit_length() - 1
        found.append(f"{DAYS[index // 2]}-{'am' if index % 2 == 0 else 'pm'}")
        mask ^= low
    return " ".join(found)


def count(mask):
    """Set bits of a mask >= 0. A negative mask would loop forever here."""
    total = 0
    while mask:
        mask &= mask - 1
        total += 1
    return total


def splits(open_shifts, first, second):
    """Ways to give each open shift to one of two free people. Masks up to ALL."""
    ways, sub = 0, open_shifts
    while True:
        if sub & ~first == 0 and (open_shifts ^ sub) & ~second == 0:
            ways += 1
        if sub == 0:
            return ways
        sub = (sub - 1) & open_shifts


def lone(tags):
    """The tag that occurs once when all others occur twice."""
    result = 0
    for tag in tags:
        result ^= tag
    return result


def add(a, b):
    """32-bit sum with wraparound. a and b must fit a signed 32-bit integer."""
    low = 0xFFFFFFFF
    a, b = a & low, b & low
    while b:
        a, b = a ^ b, ((a & b) << 1) & low
    return a - (1 << 32) if a >> 31 else a


ana = shift(0, 0) | shift(1, 1) | shift(3, 0) | shift(5, 0) | shift(5, 1)
ben = shift(1, 1) | shift(2, 0) | shift(4, 1) | shift(5, 0) | shift(6, 0)
cam = shift(0, 1) | shift(2, 0) | shift(3, 0) | shift(3, 1) | shift(6, 1)
print("Ana has", count(ana), "shifts")
print("Ana and Ben:", names(ana & ben))
gaps = ALL & ~(ana | ben | cam)
print("nobody:", names(gaps))
print("first gap:", names(gaps & -gaps))
weekend = shift(5, 0) | shift(5, 1) | shift(6, 0)
print("weekend splits:", splits(weekend, ana, ben))
print("tag still out:", lone([317, 902, 455, 317, 640, 455, 902]))
print("sums:", add(-7, 3), add(2147483647, 1))
```

```java
public class Main {
    static final String[] DAYS = {"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"};
    static final int ALL = (1 << 14) - 1;

    /** One shift as a mask. 0 <= day <= 6; half is 0 (morning) or 1. */
    static int shift(int day, int half) {
        return 1 << (2 * day + half);
    }

    /** The shifts in a mask, 0 <= mask <= ALL. */
    static String names(int mask) {
        var found = new StringBuilder();
        for (; mask != 0; mask &= mask - 1) {
            int index = Integer.numberOfTrailingZeros(mask);
            if (!found.isEmpty()) found.append(' ');
            found.append(DAYS[index / 2]).append(index % 2 == 0 ? "-am" : "-pm");
        }
        return found.toString();
    }

    /** Set bits of any int, the sign bit included. */
    static int count(int mask) {
        int total = 0;
        for (; mask != 0; mask &= mask - 1) total++;
        return total;
    }

    /** Ways to give each open shift to one of two free people. Masks up to ALL. */
    static int splits(int open, int first, int second) {
        int ways = 0;
        for (int sub = open; ; sub = (sub - 1) & open) {
            if ((sub & ~first) == 0 && ((open ^ sub) & ~second) == 0) ways++;
            if (sub == 0) return ways;
        }
    }

    /** The tag that occurs once when all others occur twice. */
    static int lone(int[] tags) {
        int result = 0;
        for (int tag : tags) result ^= tag;
        return result;
    }

    /** 32-bit sum with wraparound. */
    static int add(int a, int b) {
        while (b != 0) {
            int carry = (a & b) << 1;
            a ^= b;
            b = carry;
        }
        return a;
    }

    public static void main(String[] args) {
        int ana = shift(0, 0) | shift(1, 1) | shift(3, 0) | shift(5, 0) | shift(5, 1);
        int ben = shift(1, 1) | shift(2, 0) | shift(4, 1) | shift(5, 0) | shift(6, 0);
        int cam = shift(0, 1) | shift(2, 0) | shift(3, 0) | shift(3, 1) | shift(6, 1);
        System.out.println("Ana has " + count(ana) + " shifts");
        System.out.println("Ana and Ben: " + names(ana & ben));
        int gaps = ALL & ~(ana | ben | cam);
        System.out.println("nobody: " + names(gaps));
        System.out.println("first gap: " + names(gaps & -gaps));
        int weekend = shift(5, 0) | shift(5, 1) | shift(6, 0);
        System.out.println("weekend splits: " + splits(weekend, ana, ben));
        System.out.println("tag still out: " + lone(new int[] {317, 902, 455, 317, 640, 455, 902}));
        System.out.println("sums: " + add(-7, 3) + " " + add(Integer.MAX_VALUE, 1));
    }
}
```

```cpp
#include <bit>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

const std::string DAYS[] = {"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"};
constexpr unsigned ALL = (1u << 14) - 1;

// One shift as a mask. 0 <= day <= 6; half is 0 (morning) or 1.
unsigned shift(int day, int half) {
    return 1u << (2 * day + half);
}

// The shifts in a mask, 0 <= mask <= ALL.
std::string names(unsigned mask) {
    std::string found;
    for (; mask != 0; mask &= mask - 1) {
        int index = std::countr_zero(mask);
        if (!found.empty()) found += ' ';
        found += DAYS[index / 2] + (index % 2 == 0 ? "-am" : "-pm");
    }
    return found;
}

// Set bits of any 32-bit mask. std::popcount does the same.
int count(std::uint32_t mask) {
    int total = 0;
    for (; mask != 0; mask &= mask - 1) ++total;
    return total;
}

// Ways to give each open shift to one of two free people. Masks up to ALL.
int splits(unsigned open, unsigned first, unsigned second) {
    int ways = 0;
    for (unsigned sub = open;; sub = (sub - 1) & open) {
        if ((sub & ~first) == 0 && ((open ^ sub) & ~second) == 0) ++ways;
        if (sub == 0) return ways;
    }
}

// The tag that occurs once when all others occur twice.
int lone(const std::vector<int>& tags) {
    int result = 0;
    for (int tag : tags) result ^= tag;
    return result;
}

// 32-bit sum with wraparound. Unsigned arithmetic keeps the shifts well defined.
std::int32_t add(std::int32_t a, std::int32_t b) {
    auto x = static_cast<std::uint32_t>(a), y = static_cast<std::uint32_t>(b);
    while (y != 0) {
        std::uint32_t carry = (x & y) << 1;
        x ^= y;
        y = carry;
    }
    return static_cast<std::int32_t>(x);  // modular since C++20
}

int main() {
    unsigned ana = shift(0, 0) | shift(1, 1) | shift(3, 0) | shift(5, 0) | shift(5, 1);
    unsigned ben = shift(1, 1) | shift(2, 0) | shift(4, 1) | shift(5, 0) | shift(6, 0);
    unsigned cam = shift(0, 1) | shift(2, 0) | shift(3, 0) | shift(3, 1) | shift(6, 1);
    std::cout << "Ana has " << count(ana) << " shifts\n";
    std::cout << "Ana and Ben: " << names(ana & ben) << "\n";
    unsigned gaps = ALL & ~(ana | ben | cam);
    std::cout << "nobody: " << names(gaps) << "\n";
    std::cout << "first gap: " << names(gaps & -gaps) << "\n";
    unsigned weekend = shift(5, 0) | shift(5, 1) | shift(6, 0);
    std::cout << "weekend splits: " << splits(weekend, ana, ben) << "\n";
    std::cout << "tag still out: " << lone({317, 902, 455, 317, 640, 455, 902}) << "\n";
    std::cout << "sums: " << add(-7, 3) << ' ' << add(INT32_MAX, 1) << "\n";
}
```

```typescript
const DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
const ALL = (1 << 14) - 1;

/** One shift as a mask. 0 <= day <= 6; half is 0 (morning) or 1. */
function shift(day: number, half: number): number {
  return 1 << (2 * day + half);
}

/** The shifts in a mask, 0 <= mask <= ALL. */
function names(mask: number): string {
  const found: string[] = [];
  for (; mask !== 0; mask &= mask - 1) {
    const index = 31 - Math.clz32(mask & -mask);
    found.push(`${DAYS[index >> 1]}-${index % 2 === 0 ? "am" : "pm"}`);
  }
  return found.join(" ");
}

/** Set bits of the low 32 bits of an integer. */
function count(mask: number): number {
  let total = 0;
  for (mask |= 0; mask !== 0; mask &= mask - 1) total++;
  return total;
}

/** Ways to give each open shift to one of two free people. Masks up to ALL. */
function splits(open: number, first: number, second: number): number {
  let ways = 0;
  for (let sub = open; ; sub = (sub - 1) & open) {
    if ((sub & ~first) === 0 && ((open ^ sub) & ~second) === 0) ways++;
    if (sub === 0) return ways;
  }
}

/** The tag that occurs once when all others occur twice. Tags fit 32 signed bits. */
function lone(tags: number[]): number {
  return tags.reduce((result, tag) => result ^ tag, 0);
}

/** 32-bit sum with wraparound. a and b must fit a signed 32-bit integer. */
function add(a: number, b: number): number {
  while (b !== 0) {
    const carry = (a & b) << 1;
    a ^= b;
    b = carry;
  }
  return a | 0;
}

const ana = shift(0, 0) | shift(1, 1) | shift(3, 0) | shift(5, 0) | shift(5, 1);
const ben = shift(1, 1) | shift(2, 0) | shift(4, 1) | shift(5, 0) | shift(6, 0);
const cam = shift(0, 1) | shift(2, 0) | shift(3, 0) | shift(3, 1) | shift(6, 1);
console.log(`Ana has ${count(ana)} shifts`);
console.log(`Ana and Ben: ${names(ana & ben)}`);
const gaps = ALL & ~(ana | ben | cam);
console.log(`nobody: ${names(gaps)}`);
console.log(`first gap: ${names(gaps & -gaps)}`);
const weekend = shift(5, 0) | shift(5, 1) | shift(6, 0);
console.log(`weekend splits: ${splits(weekend, ana, ben)}`);
console.log(`tag still out: ${lone([317, 902, 455, 317, 640, 455, 902])}`);
console.log(`sums: ${add(-7, 3)} ${add(2147483647, 1)}`);
```

All four print:

```text
Ana has 5 shifts
Ana and Ben: Tue-pm Sat-am
nobody: Tue-am Wed-pm Fri-am
first gap: Tue-am
weekend splits: 2
tag still out: 640
sums: -4 -2147483648
```

The second sum wraps to the smallest 32-bit integer. Python has to be told to do that; the other three do it through their 32-bit types or operators.

## Complexity

One operation on a machine-sized integer is O(1). A Python integer of b bits costs O(b) per operation.

- **Counting or listing bits:** O(k) loop steps for k set bits, at most 32 or 64 in a fixed width.
- **`splits`:** visits all 2ᵏ subsets of a mask with k bits.
- **All subsets of every mask of n items:** O(3ⁿ) in total, because each item is outside the mask, in the mask only, or in both.
- **`lone`:** O(n) time and O(1) space for n values.

A mask saves memory and time by a constant factor. It doesn't make an exponential search polynomial.

## Common mistakes

- **Leaving out the parentheses** around `&` in a comparison.
- **`1 << i` in an `int` for i of 31 or more,** even if you store the result in a 64-bit variable.
- **Using `>>` on a negative value in a loop that waits for 0.** The sign bit keeps arriving, and the loop never ends.
- **Forgetting the empty subset.** The loop `while sub != 0` skips it, the case where the first person takes nothing. Splitting Sunday morning alone then gives 0 ways instead of 1.
- **Assuming `x & -x` is safe for the smallest `int` in C++.** Negating it overflows; use an unsigned type.

## When to use it

Use masks for sets of up to 64 known items, for flags, and for subset states when n is at most about 20, fewer if each state costs much work. For larger sets, use a bit set from the library, or a [hash set](/learn/hash-tables) when the items are sparse.

Don't trade clarity for tricks. A compiler already turns multiplication by 8 into a shift.
