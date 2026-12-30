---
id: lesson-043
slug: binary-search
title: Binary search
section: algorithms
order: 4
summary: Find a boundary in ordered data by halving the range, with a loop invariant that prevents off-by-one errors.
minutes: 10
has_code: true
visualization: binary-search
related_lessons: [complexity-analysis]
related_problems: []
rapid_fire_topics: [binary-search]
self_check:
  - question: In a half-open search for the first value that is at least x, why can hi become mid but lo must become mid + 1?
    answer: If the value at mid is at least x, mid itself can be the answer, and hi is the position the answer can't exceed. If it is smaller, mid can't be the answer, so lo moves past it. That also guarantees that the range shrinks.
  - question: How do you count the copies of x in a sorted array in O(log n) time?
    answer: Find the first index with a value at least x and the first index with a value greater than x. The difference is the count, and it is 0 when x is absent.
  - question: What property must a yes-or-no question have so that binary search finds where its answer changes from no to yes?
    answer: It must be monotone over the candidates. All the answers on one side of some boundary are no, and all on the other side are yes.
  - question: Is it worth sorting an array to answer a single membership question with binary search?
    answer: No. Sorting by comparisons costs O(n log n) and a linear scan costs O(n). It pays off when you ask many questions about the same data.
---

**Binary search** finds a position in ordered data by checking the middle of a range and discarding the half that can't contain the answer.

Interviewers ask about it because the idea takes one sentence but a correct loop takes care: the boundaries, the termination and the duplicates all invite mistakes. It also solves problems that don't look like searches.

## Intuition

A friend picks a number from 1 to 100 and answers "too low", "too high" or "correct". Guessing 50 removes half of the numbers, whatever the answer. The next guess removes half of what remains. You need at most 7 guesses, because a range of 100 can only be halved 6 times before one number is left.

## How it works

The most useful form doesn't ask "where is x?". It asks "where is the first element that is at least x?". This position is called the **lower bound**. It answers several questions at once: whether x is present, where its first copy is, and where to insert it.

Use a **half-open range** `[lo, hi)`, which includes `lo` and excludes `hi`. Start with `lo = 0` and `hi = n`. Keep this **invariant**, a statement that stays true on every turn of the loop:

- every element before `lo` is smaller than x
- every element from `hi` onward is at least x

Both hold at the start, because both sets are empty. While `lo < hi`, look at the middle:

- If `values[mid] < x`, then `mid` and everything before it are too small, so set `lo = mid + 1`.
- Otherwise `mid` and everything after it are large enough, so set `hi = mid`.

The range shrinks on every turn. When `lo == hi`, the two parts of the invariant meet, so `lo` is the lower bound. It equals n when every element is smaller than x.

Search for 7 in `[2, 3, 7, 7, 7, 9, 12]`:

```text
index:  0  1  2  3  4  5  6
value:  2  3  7  7  7  9  12

lo=0 hi=7  mid=3  value 7 >= 7  ->  hi=3
lo=0 hi=3  mid=1  value 3 <  7  ->  lo=2
lo=2 hi=3  mid=2  value 7 >= 7  ->  hi=2
lo=2 hi=2  stop: first 7 is at index 2
```

Change the test from `<` to `<=` and you get the **upper bound**, the first element greater than x. The upper bound minus the lower bound is the number of copies of x.

### Search on the answer

Binary search needs no array. The usual case is a yes-or-no question whose answers, over an ordered range of candidates, are all "no" and then all "yes" (or the reverse). Such a question is **monotone**.

To find the square root of n rounded down, ask of each k from 1 upward: "is k squared greater than n?". The answers switch from no to yes once. The first yes, minus one, is the root.

The same pattern fits "the smallest capacity that is enough" or "the earliest time at which the condition holds", as long as more capacity or more time never turns a yes back into a no.

### When the data isn't monotone

Monotonicity is enough, but not required. What you need is a test that tells you which half surely keeps an answer.

- **A peak** is an element larger than its neighbors. If neighbors always differ and you search the closed range of indices, `values[mid] < values[mid + 1]` means that a peak lies to the right of `mid`. Otherwise one lies at `mid` or to its left.
- **In a rotated sorted array** of distinct values, such as `[7, 9, 2, 3]`, a middle value greater than the last one puts the minimum to the right of `mid`. Otherwise it is at `mid` or to its left.

Both take O(log n) time.

### Library functions

| Language | Functions | Note |
|---|---|---|
| Python | `bisect.bisect_left`, `bisect.bisect_right` | Lower and upper bound |
| Java | `Arrays.binarySearch`, `Collections.binarySearch` | With duplicates, no promise about which one. A missing key gives `-(insertion point) - 1` |
| C++ | `std::lower_bound`, `std::upper_bound`, `std::binary_search` | The last one returns only true or false |
| JavaScript | None for arrays | `indexOf` and `includes` scan linearly |

## Code

The program writes the two bounds and the square root search by hand.

```python
def lower_bound(values, x):
    lo, hi = 0, len(values)
    while lo < hi:
        mid = lo + (hi - lo) // 2
        if values[mid] < x:
            lo = mid + 1
        else:
            hi = mid
    return lo


def upper_bound(values, x):
    lo, hi = 0, len(values)
    while lo < hi:
        mid = lo + (hi - lo) // 2
        if values[mid] <= x:
            lo = mid + 1
        else:
            hi = mid
    return lo


def square_root(n):
    lo, hi = 1, n + 1
    while lo < hi:
        mid = lo + (hi - lo) // 2
        if mid * mid > n:  # Python integers don't overflow.
            hi = mid
        else:
            lo = mid + 1
    return lo - 1


values = [2, 3, 7, 7, 7, 9, 12]
print(f"first 7 at index {lower_bound(values, 7)}")
print(f"7 appears {upper_bound(values, 7) - lower_bound(values, 7)} times")
print(f"8 would go at index {lower_bound(values, 8)}")
print(f"square root of 2000000000 rounds down to {square_root(2_000_000_000)}")
```

```java
public class Main {
    static int lowerBound(int[] values, int x) {
        int lo = 0, hi = values.length;
        while (lo < hi) {
            int mid = lo + (hi - lo) / 2;
            if (values[mid] < x) lo = mid + 1;
            else hi = mid;
        }
        return lo;
    }

    static int upperBound(int[] values, int x) {
        int lo = 0, hi = values.length;
        while (lo < hi) {
            int mid = lo + (hi - lo) / 2;
            if (values[mid] <= x) lo = mid + 1;
            else hi = mid;
        }
        return lo;
    }

    // Requires 0 <= n < Integer.MAX_VALUE, so that n + 1 fits.
    static int squareRoot(int n) {
        int lo = 1, hi = n + 1;
        while (lo < hi) {
            int mid = lo + (hi - lo) / 2;
            if (mid > n / mid) hi = mid; // mid * mid would overflow an int
            else lo = mid + 1;
        }
        return lo - 1;
    }

    public static void main(String[] args) {
        int[] values = {2, 3, 7, 7, 7, 9, 12};
        System.out.println("first 7 at index " + lowerBound(values, 7));
        System.out.println("7 appears " + (upperBound(values, 7) - lowerBound(values, 7)) + " times");
        System.out.println("8 would go at index " + lowerBound(values, 8));
        System.out.println("square root of 2000000000 rounds down to " + squareRoot(2_000_000_000));
    }
}
```

```cpp
#include <iostream>
#include <vector>

int lower_index(const std::vector<int>& values, int x) {
    int lo = 0, hi = static_cast<int>(values.size());
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        if (values[mid] < x) lo = mid + 1;
        else hi = mid;
    }
    return lo;
}

int upper_index(const std::vector<int>& values, int x) {
    int lo = 0, hi = static_cast<int>(values.size());
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        if (values[mid] <= x) lo = mid + 1;
        else hi = mid;
    }
    return lo;
}

// Requires 0 <= n < INT_MAX, so that n + 1 fits.
int square_root(int n) {
    int lo = 1, hi = n + 1;
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        if (mid > n / mid) hi = mid;  // mid * mid would overflow an int
        else lo = mid + 1;
    }
    return lo - 1;
}

int main() {
    std::vector<int> values{2, 3, 7, 7, 7, 9, 12};
    std::cout << "first 7 at index " << lower_index(values, 7) << "\n";
    std::cout << "7 appears " << upper_index(values, 7) - lower_index(values, 7) << " times\n";
    std::cout << "8 would go at index " << lower_index(values, 8) << "\n";
    std::cout << "square root of 2000000000 rounds down to " << square_root(2'000'000'000) << "\n";
}
```

```typescript
function lowerBound(values: number[], x: number): number {
  let lo = 0;
  let hi = values.length;
  while (lo < hi) {
    const mid = lo + Math.floor((hi - lo) / 2);
    if (values[mid]! < x) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

function upperBound(values: number[], x: number): number {
  let lo = 0;
  let hi = values.length;
  while (lo < hi) {
    const mid = lo + Math.floor((hi - lo) / 2);
    if (values[mid]! <= x) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

function squareRoot(n: number): number {
  let lo = 1;
  let hi = n + 1;
  while (lo < hi) {
    const mid = lo + Math.floor((hi - lo) / 2);
    if (mid > Math.floor(n / mid)) hi = mid;
    else lo = mid + 1;
  }
  return lo - 1;
}

const values = [2, 3, 7, 7, 7, 9, 12];
console.log(`first 7 at index ${lowerBound(values, 7)}`);
console.log(`7 appears ${upperBound(values, 7) - lowerBound(values, 7)} times`);
console.log(`8 would go at index ${lowerBound(values, 8)}`);
console.log(`square root of 2000000000 rounds down to ${squareRoot(2_000_000_000)}`);
```

All four print:

```text
first 7 at index 2
7 appears 3 times
8 would go at index 5
square root of 2000000000 rounds down to 44721
```

The square root test differs by language. Python compares `mid * mid` with n, because its integers grow as needed. Java and C++ divide because the product can overflow an `int`. TypeScript divides to stay within the range where its numbers are exact integers.

## Complexity

| Task | Time | Space |
|---|---|---|
| Lower or upper bound in an array | O(log n) | O(1) |
| The same, written recursively | O(log n) | O(log n) stack |
| Search on the answer over m candidates | O(log m × c) | The memory of one check |

**Why it is logarithmic.** Each turn leaves at most half of the range, rounded down. A range of n elements is therefore empty after at most ⌊log2 n⌋ + 1 turns, for n >= 1. For a million elements that is 20. For the bounds, the best case is also Θ(log n), because the loop doesn't stop early when it meets x.

**Cost of a check.** In a search on the answer, c is the cost of one test. If the test scans n items, the total is O(n log m).

**It needs random access.** On a linked list, reaching the middle takes linear time. Java's `Collections.binarySearch` and C++'s `std::lower_bound` still make O(log n) comparisons on linked lists, but the traversal is O(n).

**Sorting and inserting cost extra.** A comparison sort is O(n log n), so for q queries the total is O(n log n + q log n), against O(qn) for q linear scans. Inserting into a sorted array is O(n) even though finding the place is O(log n), because later elements shift.

## Common mistakes

- **Searching unsorted data.** You get no error, only a meaningless result, and in C++ calling `std::lower_bound` on data that isn't partitioned by the comparison is undefined behavior. The order must match the comparison that the search uses.
- **Mixing conventions.** A closed range `[lo, hi]` needs `while lo <= hi` and `hi = mid - 1`. Pick one convention and write its invariant.
- **A range that stops shrinking.** With `mid` rounded down, `lo = mid` loops forever when `hi = lo + 1`.
- **Overflow in the midpoint.** In Java and C++, `(lo + hi) / 2` can exceed the integer type. Write `lo + (hi - lo) / 2`. Python integers don't overflow.
- **Overflow in the test.** In Java and C++, `mid * mid` overflows too. Compare `mid` with `n / mid`, or use a wider type.
- **Fractions in JavaScript.** `/` doesn't truncate, so round the midpoint down.
- **Assuming the key is found.** A lower bound can be n. Check `i < n` before you read `values[i]`.

Test with an empty array, one element, x below and above every value, and all elements equal.

## When to use it

Use binary search on sorted data that you query repeatedly, on the boundary of any monotone condition, and when a problem asks for the smallest or largest value that works.

Choose something else when:

- The data is unsorted and you ask once. Scan it.
- You only test membership. A hash set answers in constant time on average.
- Items are inserted and removed all the time. A balanced tree keeps them ordered without shifting.
- No test tells you which half keeps an answer. Halving can then discard it.
