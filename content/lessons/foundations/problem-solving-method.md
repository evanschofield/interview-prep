---
id: lesson-004
slug: problem-solving-method
title: Problem-solving method
section: foundations
order: 4
summary: Follow the same steps every time to get from a problem statement to tested code, and catch a wrong idea before you type it.
minutes: 8
has_code: true
related_lessons: [complexity-analysis, recursion]
related_problems: [shortest-return, seat-holds]
rapid_fire_topics: [interview-skills]
self_check:
  - question: The statement says that n is at most 100,000. What does that tell you about the running time to aim for?
    answer: Aim for O(n log n) or better. An O(n^2) method does about 10^10 steps, which is too slow for typical time limits.
  - question: In the ticket problem, which input shows that counting distinct 90-minute clock blocks is wrong?
    answer: Taps at minutes 80 and 100. They fall in two different blocks, but one ticket bought at minute 80 lasts until minute 170 and covers both.
  - question: Why do you try your idea by hand on an example before you write code?
    answer: A wrong idea costs a few minutes to disprove on paper and much longer to disprove after you have written and debugged it.
---

A **problem-solving method** is a fixed order of steps that takes you from a statement to tested code. It gives you something to do when you don't see the answer at once.

Interviewers watch the method as much as the result. A candidate who asks about edge cases, says what an idea costs and checks it on an example is easier to trust than one who starts typing.

## The steps

1. **Restate** the task in your own words: what goes in, what comes out.
2. **Ask** about what the statement leaves open: order, duplicates, empty input, size limits.
3. **Work examples** by hand, including an awkward one.
4. **Set a target** for time and space from the limits.
5. **Find an idea**, starting with the simplest, and try to break it.
6. **Plan** in a few lines, then **code**.
7. **Test** by tracing the code, then run edge cases.
8. **State the complexity** and what you would change with different constraints.

## The problem

A tram ticket starts when a rider taps without a valid ticket, and lasts 90 minutes. A ticket bought at minute `t` covers taps from `t` up to, but not including, `t + 90`. You get the times of one rider's taps, in minutes since the card was issued. Return how many tickets the rider pays for.

### Restate and ask

Count the tickets needed to cover every tap. Useful questions, with the answers used here:

- Are the taps in order? **No.**
- Can two taps have the same minute? **Yes.**
- Can the list be empty? **Yes**, and the answer is 0.
- How many taps? **Up to 100,000**, with minutes from 0 to 10^9.

### Work examples

For taps `[100, 170, 185, 300, 95]`, sort first: 95, 100, 170, 185, 300.

```text
tap 95   buy, valid for [95, 185)
tap 100  covered
tap 170  covered
tap 185  not covered (the end is excluded): buy, [185, 275)
tap 300  buy, [300, 390)
tickets: 3
```

### Set a target

With 100,000 taps, comparing every pair means about five billion comparisons. Sorting costs O(n log n), which is comfortably fast, so there is room to sort.

### A wrong first idea

"A ticket lasts 90 minutes, so divide each minute by 90 and count the distinct results." It is short, needs no sorting, and gives 3 for the example above.

One passing example proves little. Look for an input where the idea and the rules part ways. The blocks have fixed edges at 0, 90 and 180, but a ticket starts whenever the rider taps. Put two close taps on either side of an edge:

```text
taps 80, 100
blocks:  80 / 90 = 0,  100 / 90 = 1   -> 2 tickets
rules:   buy at 80, valid until 170   -> 1 ticket
```

The idea is wrong. A second tempting idea, "buy when the gap to the previous tap is at least 90", fails on `[0, 60, 120]`: every gap is 60, but the ticket from minute 0 ends before 120.

Both failures point to the same fact: what matters is when the current ticket ends.

### Plan and code

```text
sort the taps
end = the minute when the current ticket stops, none at first
for each tap:
    if there is no ticket, or tap >= end:
        count one ticket
        end = tap + 90
```

You never choose when to buy, because the rules buy a ticket at the first uncovered tap. Processing taps in time order therefore reproduces what happens.

Starting `end` at 0 is safe here because minutes aren't negative: the test `tap >= 0` buys a ticket at the first tap.

## Code

The program keeps the wrong idea next to the correct one and runs both on the same cases.

```python
def by_blocks(taps):
    return len({tap // 90 for tap in taps})


def tickets(taps):
    count = 0
    end = 0
    for tap in sorted(taps):
        if tap >= end:
            count += 1
            end = tap + 90
    return count


cases = [
    ("empty", []),
    ("close pair", [80, 100]),
    ("exact end", [0, 90]),
    ("small gaps", [0, 60, 120]),
    ("unsorted", [100, 170, 185, 300, 95]),
]
for name, taps in cases:
    print(f"{name}: blocks={by_blocks(taps)} correct={tickets(taps)}")
```

```java
import java.util.Arrays;
import java.util.HashSet;

public class Main {
    static int byBlocks(int[] taps) {
        var blocks = new HashSet<Integer>();
        for (int tap : taps) blocks.add(tap / 90);
        return blocks.size();
    }

    static int tickets(int[] taps) {
        int[] ordered = taps.clone();
        Arrays.sort(ordered);
        int count = 0;
        int end = 0;
        for (int tap : ordered) {
            if (tap >= end) {
                count++;
                end = tap + 90;
            }
        }
        return count;
    }

    static void show(String name, int... taps) {
        System.out.println(name + ": blocks=" + byBlocks(taps) + " correct=" + tickets(taps));
    }

    public static void main(String[] args) {
        show("empty");
        show("close pair", 80, 100);
        show("exact end", 0, 90);
        show("small gaps", 0, 60, 120);
        show("unsorted", 100, 170, 185, 300, 95);
    }
}
```

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <unordered_set>
#include <vector>

int by_blocks(const std::vector<int>& taps) {
    std::unordered_set<int> blocks;
    for (int tap : taps) blocks.insert(tap / 90);
    return static_cast<int>(blocks.size());
}

int tickets(std::vector<int> taps) {
    std::sort(taps.begin(), taps.end());
    int count = 0;
    int end = 0;
    for (int tap : taps) {
        if (tap >= end) {
            ++count;
            end = tap + 90;
        }
    }
    return count;
}

void show(const std::string& name, const std::vector<int>& taps) {
    std::cout << name << ": blocks=" << by_blocks(taps) << " correct=" << tickets(taps) << "\n";
}

int main() {
    show("empty", {});
    show("close pair", {80, 100});
    show("exact end", {0, 90});
    show("small gaps", {0, 60, 120});
    show("unsorted", {100, 170, 185, 300, 95});
}
```

```typescript
function byBlocks(taps: number[]): number {
  return new Set(taps.map((tap) => Math.floor(tap / 90))).size;
}

function tickets(taps: number[]): number {
  let count = 0;
  let end = 0;
  // Without a comparator, sort() compares numbers as text.
  for (const tap of [...taps].sort((a, b) => a - b)) {
    if (tap >= end) {
      count++;
      end = tap + 90;
    }
  }
  return count;
}

const cases: [string, number[]][] = [
  ["empty", []],
  ["close pair", [80, 100]],
  ["exact end", [0, 90]],
  ["small gaps", [0, 60, 120]],
  ["unsorted", [100, 170, 185, 300, 95]],
];
for (const [name, taps] of cases) {
  console.log(`${name}: blocks=${byBlocks(taps)} correct=${tickets(taps)}`);
}
```

All four print:

```text
empty: blocks=0 correct=0
close pair: blocks=2 correct=1
exact end: blocks=2 correct=2
small gaps: blocks=2 correct=2
unsorted: blocks=3 correct=3
```

### Test

The wrong idea agrees on four of the five cases. Only the case built to attack it exposes it. Choose tests for a reason: empty input, one item, values exactly on a boundary, duplicates, unsorted input, and whatever your idea assumes.

Trace `[0, 90]` through the code: tap 0 buys a ticket with `end = 90`, then `90 >= 90` buys another. That matches the rule that the end is excluded.

The largest minute plus 90 is about 1,000,000,090, which fits in a signed 32-bit integer. Check this kind of limit in Java and C++.

## Complexity

Sorting takes O(n log n) time, and the loop takes O(n), so the total is O(n log n). The code sorts a copy and leaves the caller's list unchanged, which costs O(n) extra space. Sorting in place saves the copy, but changes the input, so ask first. The sort itself may use extra memory, depending on the language.

If the taps already arrive in order, skip the sort: the method runs in O(n) time and O(1) space and works on a stream.

## Common mistakes

- **Coding before you have traced the idea.** Typing doesn't make a wrong idea right.
- **Going silent.** Say what you are trying, even when it fails. The interviewer can help only with what they hear.
- **Testing only the given examples.** They often miss the case that matters.
- **Holding on to an idea.** When a counterexample breaks it, ask what information the idea ignored.

## When you're stuck

- Solve a smaller case by hand and watch what you do.
- State the brute force (the direct method that checks every possibility) and its cost, then find the repeated work.
- Sort the input, or ask what a map of earlier values would give you.
- Think about which structure makes the slow step fast.

The method suits coding rounds. For a short factual question, answer directly. For a system design round, you also restate and ask first, but you compare trade-offs rather than test code.
