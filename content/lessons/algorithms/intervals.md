---
id: lesson-052
slug: intervals
title: Intervals
section: algorithms
order: 13
summary: Merge overlapping ranges, count how many run at once, and find free and shared time by sorting the ends in the right order.
minutes: 8
has_code: true
related_lessons: [two-pointers, prefix-sums, heaps, balanced-trees, segment-trees, greedy]
related_problems: []
rapid_fire_topics: [greedy-and-intervals]
self_check:
  - question: When do two non-empty half-open intervals [a, b) and [c, d) overlap?
    answer: Exactly when a < d and c < b. For closed intervals, which include both ends, use <= in both places.
  - question: After sorting by start, why is it enough to compare each interval with the last merged block?
    answer: Earlier blocks end before the last one starts, and the new interval starts no earlier than that. So it can't reach them.
  - question: In a sweep for the peak number of bookings, which comes first at the same time, an end or a start?
    answer: With half-open intervals, the end. The room is free at that instant, so processing the start first counts one room too many.
  - question: In the intersection of two sorted lists of disjoint intervals, which pointer do you advance?
    answer: The one whose current interval ends first. It can't overlap anything later in the other list, while the other interval still might.
---

An **interval** is a range with a start and an end, such as a booking from 9 to 11. Questions about them ask which ones collide, what time they cover, how many are active at once and what is left free.

Interviewers ask because calendars, reservations, memory ranges and version ranges are all intervals, and because one missed boundary case gives a wrong answer.

## Intuition

A community radio station has a few recording booths, and volunteers hand in the hours they want. Draw each request as a bar over the day:

```text
hour    9  10  11  12  13  14  15  16  17  18  19  20
        [=======)
            [===)
            [=======)
                    [===)
                            [===========)
                                [===)
                                            [=======)
```

The questions are all visible. Where is at least one bar? How many bars are stacked at the worst moment? Where is there none? Sorting by time lets you answer each in one pass.

## How it works

### Say what the ends mean

A **half-open** interval `[start, end)` includes its start and not its end. A booking from 9 to 11 and one from 11 to 12 then don't collide. A **closed** interval includes both ends, so those two share the instant 11. Ask which one the question means.

Two non-empty half-open intervals overlap exactly when each starts before the other ends: `a.start < b.end` and `b.start < a.end`.

### Merging

Sort by start. Keep a list of **blocks**, the merged intervals so far. If the next interval starts at or before the end of the last block, stretch that block to the larger of the two ends. Otherwise, start a new block. Earlier blocks ended before the last one began, so the new interval can't reach them.

The `<=` also joins intervals that only touch. That suits "when is the studio in use". To keep them apart, use `<`.

### Peak overlap

Turn each interval into two **events**, `+1` at its start and `-1` at its end. Sort the events and keep a running count. This is a **sweep line**: you move across time and track what is active. The highest count is the number of booths you need.

At equal times, put `-1` before `+1`, so that a booth is freed before it is taken again. For closed intervals, reverse that.

That many booths is also enough. Hand out booths in order of start time, reusing any that has become free. You only open a new one when all the others are busy, and then that many requests really do overlap. To record who gets which booth, keep a [min-heap](/learn/heaps) of `(end, booth)`.

If times are small integers, such as hours of one week, add the `+1` and `-1` into an array and take [prefix sums](/learn/prefix-sums) instead of sorting.

### Gaps, inserting and intersecting

- **Free time:** walk the merged blocks with a cursor that starts at opening time. Whatever lies between the cursor and the next block is free.
- **Inserting** one interval into an already merged, sorted list takes one pass: copy the blocks that end before it starts, absorb every block that starts at or before its end, then copy the rest. It costs O(n), with no sort.
- **Shared time** of two sorted lists of disjoint intervals uses [two pointers](/learn/two-pointers). The overlap of the current pair runs from the later start to the earlier end. Then advance the one that ends first.

A different question, the most bookings you can accept without any two colliding, sorts by end time and picks [greedily](/learn/greedy).

### Bookings that arrive one at a time

To accept or refuse each request as it comes, keep the accepted, disjoint bookings in a [balanced search tree](/learn/balanced-trees) ordered by start, such as Java's `TreeMap` or C++'s `std::map`. A new one can only collide with the last booking that starts before it and the first that starts at or after it. Each request costs O(log n).

## Code

The program merges one day's requests, finds the free hours between 8 and 22, intersects them with the hours a repair crew can come, and counts the booths needed.

```python
def merge(spans):
    """Merges half-open (start, end) pairs with start < end; touching pairs join."""
    blocks = []
    for start, end in sorted(spans):
        if blocks and start <= blocks[-1][1]:
            blocks[-1][1] = max(blocks[-1][1], end)
        else:
            blocks.append([start, end])
    return blocks


def gaps(blocks, opening, closing):
    """Free parts of [opening, closing). blocks comes from merge; opening <= closing."""
    free, cursor = [], opening
    for start, end in blocks:
        if start > cursor and cursor < closing:
            free.append([cursor, min(start, closing)])
        cursor = max(cursor, end)
    if cursor < closing:
        free.append([cursor, closing])
    return free


def common(a, b):
    """Shared parts of two sorted lists of disjoint, non-empty half-open pairs."""
    shared, i, j = [], 0, 0
    while i < len(a) and j < len(b):
        low, high = max(a[i][0], b[j][0]), min(a[i][1], b[j][1])
        if low < high:
            shared.append([low, high])
        if a[i][1] < b[j][1]:
            i += 1
        else:
            j += 1
    return shared


def peak(spans):
    """The largest number of half-open (start, end) pairs, start < end, active at once."""
    events = []
    for start, end in spans:
        events += [(start, 1), (end, -1)]
    active = best = 0
    for _, change in sorted(events):  # -1 sorts before +1 at the same time
        active += change
        best = max(best, active)
    return best


def show(label, spans):
    print(f"{label}:", *(f"{s}-{e}" for s, e in spans))


requests = [(14, 17), (9, 11), (10, 12), (12, 13), (18, 20), (10, 11), (15, 16)]
busy = merge(requests)
free = gaps(busy, 8, 22)
show("in use", busy)
print("hours in use:", sum(end - start for start, end in busy))
show("free", free)
show("crew can come", common(free, [(8, 14), (17, 21)]))
print("booths needed:", peak(requests))
```

```java
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

public class Main {
    record Span(int start, int end) {}

    /** Merges half-open spans with start < end; touching spans join. */
    static List<Span> merge(List<Span> spans) {
        List<Span> sorted = new ArrayList<>(spans);
        sorted.sort((x, y) -> Integer.compare(x.start(), y.start()));
        List<Span> blocks = new ArrayList<>();
        for (Span s : sorted) {
            int last = blocks.size() - 1;
            if (last >= 0 && s.start() <= blocks.get(last).end()) {
                Span b = blocks.get(last);
                blocks.set(last, new Span(b.start(), Math.max(b.end(), s.end())));
            } else {
                blocks.add(s);
            }
        }
        return blocks;
    }

    /** Free parts of [opening, closing). blocks comes from merge; opening <= closing. */
    static List<Span> gaps(List<Span> blocks, int opening, int closing) {
        List<Span> free = new ArrayList<>();
        int cursor = opening;
        for (Span b : blocks) {
            if (b.start() > cursor && cursor < closing) free.add(new Span(cursor, Math.min(b.start(), closing)));
            cursor = Math.max(cursor, b.end());
        }
        if (cursor < closing) free.add(new Span(cursor, closing));
        return free;
    }

    /** Shared parts of two sorted lists of disjoint, non-empty half-open spans. */
    static List<Span> common(List<Span> a, List<Span> b) {
        List<Span> shared = new ArrayList<>();
        for (int i = 0, j = 0; i < a.size() && j < b.size(); ) {
            int low = Math.max(a.get(i).start(), b.get(j).start());
            int high = Math.min(a.get(i).end(), b.get(j).end());
            if (low < high) shared.add(new Span(low, high));
            if (a.get(i).end() < b.get(j).end()) i++;
            else j++;
        }
        return shared;
    }

    /** The largest number of half-open spans, start < end, active at once. */
    static int peak(List<Span> spans) {
        int n = spans.size();
        int[] starts = new int[n], ends = new int[n];
        for (int i = 0; i < n; i++) {
            starts[i] = spans.get(i).start();
            ends[i] = spans.get(i).end();
        }
        Arrays.sort(starts);
        Arrays.sort(ends);
        int active = 0, best = 0;
        for (int i = 0, done = 0; i < n; i++) {
            while (done < n && ends[done] <= starts[i]) { // ends come first
                done++;
                active--;
            }
            best = Math.max(best, ++active);
        }
        return best;
    }

    static void show(String label, List<Span> spans) {
        var line = new StringBuilder(label + ":");
        for (Span s : spans) line.append(' ').append(s.start()).append('-').append(s.end());
        System.out.println(line);
    }

    public static void main(String[] args) {
        List<Span> requests = List.of(new Span(14, 17), new Span(9, 11), new Span(10, 12),
            new Span(12, 13), new Span(18, 20), new Span(10, 11), new Span(15, 16));
        List<Span> busy = merge(requests);
        List<Span> free = gaps(busy, 8, 22);
        show("in use", busy);
        long hours = 0;
        for (Span b : busy) hours += (long) b.end() - b.start();
        System.out.println("hours in use: " + hours);
        show("free", free);
        show("crew can come", common(free, List.of(new Span(8, 14), new Span(17, 21))));
        System.out.println("booths needed: " + peak(requests));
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

using Span = std::pair<int, int>;  // half-open: first is inside, second is not
using Spans = std::vector<Span>;

// Merges spans with first < second; touching spans join.
Spans merge(Spans spans) {
    std::sort(spans.begin(), spans.end());
    Spans blocks;
    for (auto [start, end] : spans) {
        if (!blocks.empty() && start <= blocks.back().second) {
            blocks.back().second = std::max(blocks.back().second, end);
        } else {
            blocks.push_back({start, end});
        }
    }
    return blocks;
}

// Free parts of [opening, closing). blocks comes from merge; opening <= closing.
Spans gaps(const Spans& blocks, int opening, int closing) {
    Spans free;
    int cursor = opening;
    for (auto [start, end] : blocks) {
        if (start > cursor && cursor < closing) free.push_back({cursor, std::min(start, closing)});
        cursor = std::max(cursor, end);
    }
    if (cursor < closing) free.push_back({cursor, closing});
    return free;
}

// Shared parts of two sorted lists of disjoint, non-empty spans.
Spans common(const Spans& a, const Spans& b) {
    Spans shared;
    for (std::size_t i = 0, j = 0; i < a.size() && j < b.size();) {
        int low = std::max(a[i].first, b[j].first);
        int high = std::min(a[i].second, b[j].second);
        if (low < high) shared.push_back({low, high});
        if (a[i].second < b[j].second) ++i;
        else ++j;
    }
    return shared;
}

// The largest number of spans, first < second, active at once.
int peak(const Spans& spans) {
    std::vector<std::pair<int, int>> events;
    for (auto [start, end] : spans) {
        events.push_back({start, 1});
        events.push_back({end, -1});
    }
    std::sort(events.begin(), events.end());  // -1 sorts before +1 at the same time
    int active = 0, best = 0;
    for (auto [time, change] : events) {
        active += change;
        best = std::max(best, active);
    }
    return best;
}

void show(const std::string& label, const Spans& spans) {
    std::cout << label << ":";
    for (auto [start, end] : spans) std::cout << ' ' << start << '-' << end;
    std::cout << "\n";
}

int main() {
    Spans requests{{14, 17}, {9, 11}, {10, 12}, {12, 13}, {18, 20}, {10, 11}, {15, 16}};
    Spans busy = merge(requests);
    Spans free = gaps(busy, 8, 22);
    show("in use", busy);
    long long hours = 0;
    for (auto [start, end] : busy) hours += static_cast<long long>(end) - start;
    std::cout << "hours in use: " << hours << "\n";
    show("free", free);
    show("crew can come", common(free, {{8, 14}, {17, 21}}));
    std::cout << "booths needed: " << peak(requests) << "\n";
}
```

```typescript
type Span = [start: number, end: number]; // half-open

/** Merges spans with start < end; touching spans join. */
function merge(spans: Span[]): Span[] {
  const blocks: Span[] = [];
  for (const [start, end] of [...spans].sort((x, y) => x[0] - y[0])) {
    const last = blocks[blocks.length - 1];
    if (last && start <= last[1]) last[1] = Math.max(last[1], end);
    else blocks.push([start, end]);
  }
  return blocks;
}

/** Free parts of [opening, closing). blocks comes from merge; opening <= closing. */
function gaps(blocks: Span[], opening: number, closing: number): Span[] {
  const free: Span[] = [];
  let cursor = opening;
  for (const [start, end] of blocks) {
    if (start > cursor && cursor < closing) free.push([cursor, Math.min(start, closing)]);
    cursor = Math.max(cursor, end);
  }
  if (cursor < closing) free.push([cursor, closing]);
  return free;
}

/** Shared parts of two sorted lists of disjoint, non-empty spans. */
function common(a: Span[], b: Span[]): Span[] {
  const shared: Span[] = [];
  for (let i = 0, j = 0; i < a.length && j < b.length; ) {
    const low = Math.max(a[i]![0], b[j]![0]);
    const high = Math.min(a[i]![1], b[j]![1]);
    if (low < high) shared.push([low, high]);
    if (a[i]![1] < b[j]![1]) i++;
    else j++;
  }
  return shared;
}

/** The largest number of spans, start < end, active at once. */
function peak(spans: Span[]): number {
  const events = spans.flatMap(([start, end]) => [[start, 1], [end, -1]] as [number, number][]);
  events.sort((x, y) => x[0] - y[0] || x[1] - y[1]); // ends come first
  let active = 0;
  let best = 0;
  for (const [, change] of events) {
    active += change;
    best = Math.max(best, active);
  }
  return best;
}

function show(label: string, spans: Span[]): void {
  console.log(`${label}: ${spans.map(([s, e]) => `${s}-${e}`).join(" ")}`);
}

const requests: Span[] = [[14, 17], [9, 11], [10, 12], [12, 13], [18, 20], [10, 11], [15, 16]];
const busy = merge(requests);
const free = gaps(busy, 8, 22);
show("in use", busy);
console.log(`hours in use: ${busy.reduce((sum, [s, e]) => sum + (e - s), 0)}`);
show("free", free);
show("crew can come", common(free, [[8, 14], [17, 21]]));
console.log(`booths needed: ${peak(requests)}`);
```

All four print:

```text
in use: 9-13 14-17 18-20
hours in use: 9
free: 8-9 13-14 17-18 20-22
crew can come: 8-9 13-14 17-18 20-21
booths needed: 3
```

The lengths are added in 64 bits in Java and C++: a single interval from -2,000,000,000 to 2,000,000,000 already overflows an `int`. The Java version of `peak` sorts starts and ends separately, which gives the same count as sorting events.

## Complexity

n and m are the numbers of intervals in the inputs.

| Task | Time | Extra space, including the result |
|---|---|---|
| Merge | O(n log n) for the sort, then O(n) | O(n) |
| Peak overlap | O(n log n) | O(n) |
| Gaps in merged blocks | O(n) | O(n) |
| Insert into merged blocks | O(n) | O(n) |
| Intersect two sorted lists | O(n + m) | O(n + m) |

The intersection is linear because every step advances one pointer, and it reports at most one piece per step. If the input is already sorted, merging is O(n).

## Common mistakes

- **Taking the new end when merging** instead of the larger end. The booking 15-16 lies inside 14-17, and the block shrinks to 14-16.
- **Sorting by end before merging.** A later interval can then start before blocks that are already closed. Here the program reports the second block as 15-17 instead of 14-17.
- **Processing a start before an end at the same time.** For 9-12 and 12-13 you get 2 booths instead of 1.
- **Advancing the interval that starts first** when intersecting. A long crew visit gets dropped while free hours still fall inside it, and 13-14 and 20-21 are lost.
- **Counting the merged blocks to get the booth count.** Merging throws away how deep the stack was. Three and three match here by chance; for 9-10 and 11-12 you'd count 2 booths instead of 1.

## When to use it

Think of sorting by start for merging and grouping, sorting by end for choosing as many as possible, and sweeping events for anything about how many at once.

If intervals keep arriving and you must ask which ones cover a point, sorting once isn't enough. Then use an interval tree, or a [segment tree](/learn/segment-trees) over the coordinates.
