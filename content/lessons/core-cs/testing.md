---
id: lesson-101
slug: testing
title: Testing
section: core-cs
order: 12
summary: Choose test cases that can fail, replace slow or unpredictable parts with doubles, and explain your tests aloud.
minutes: 8
has_code: true
related_lessons: [problem-solving-method, object-oriented-design, git, concurrency]
related_problems: []
rapid_fire_topics: [testing-and-git]
self_check:
  - question: A window runs from 23:00 to 07:00 and includes its start but not its end. Which times would you test first?
    answer: Both sides of each boundary, 22:59, 23:00, 06:59 and 07:00, then midnight and a time in the middle of the day. Add a window that doesn't cross midnight and one where start equals end.
  - question: What is the difference between a stub and a spy?
    answer: A stub supplies answers that the code under test asks for, such as the current time. A spy also records how it was called, so the test can check that the porter was paged.
  - question: A test passes alone and fails when the whole suite runs. What do you suspect?
    answer: State shared between tests, such as a global variable, a file or a database row, so that the order matters. Give each test its own state and reset what can't be avoided.
  - question: A property test checks that the window from start to end and the window from end to start never overlap and cover the day. Why isn't it enough on its own?
    answer: A version that includes the end and excludes the start also has that property. Examples at the boundaries are still needed to say which end is included.
---

A **test** runs code with chosen input and checks that the result is what you expect.

Interviewers ask "how would you test this?" to learn whether you can find your own mistakes, and whether your code is built so that it can be checked.

## Intuition

A hostel's front door has a bell. By day it rings at the desk. From 23:00 up to, but not including, 07:00 it pages the night porter.

The obvious code, `start <= now < end`, reads well. It is wrong: no time is both at least 23:00 and before 07:00, so the porter is never paged. A test at noon passes anyway. A test at midnight finds the bug.

## How it works

### Choose cases

Say the rule first, including its edges. Then pick:

1. **A normal case** for each kind of behavior. Inputs that the code treats alike form one **equivalence class**, and one of them stands for the rest.
2. **Boundaries:** both sides of each limit, here 22:59 and 23:00, 06:59 and 07:00.
3. **Special values:** empty, zero, one, duplicates, the largest size, a window of no length.
4. **Invalid input**, with the behavior that you promise for it.
5. **One case for each bug** you fix, so that it stays fixed.

A useful test can fail. Run it against the bug, or break the code on purpose, and watch it turn red.

### Levels

A **unit test** checks a small part on its own. An **integration test** checks that parts work together, such as your code and a real database. An **end-to-end test** drives the whole system. Larger tests find wiring mistakes but are slower and harder to diagnose, so most suites have many small ones and fewer large ones. Common frameworks for unit tests are pytest (Python), JUnit (Java), GoogleTest (C++) and Vitest (TypeScript).

### Test doubles

A **double** stands in for a real dependency in a test.

| Kind | Does |
|---|---|
| Dummy | Fills a parameter and is never used |
| Stub | Returns prepared answers |
| Spy | A stub that also records its calls |
| Mock | Is told the expected calls in advance and checks them |
| Fake | A working but simplified version, such as an in-memory store |

People often say "mock" for all of them. To use a double, the code must accept its dependencies from outside. Here the bell takes a clock and a pager, so a test can set the time and see who was paged.

Don't double everything. A test that only repeats which calls the code makes breaks on every refactoring and proves little. A fake or stub also encodes your belief about the real thing, so keep some tests against it.

### Property-based tests

An **example test** states one input and its output. A **property-based test** states a rule that holds for all inputs, and a tool generates many of them. Here: if start and end differ, each minute lies in exactly one of the window from start to end and the window from end to start.

Libraries such as Hypothesis (Python), fast-check (TypeScript), jqwik (Java; in maintenance mode as of December 2026) and RapidCheck (C++) generate inputs and **shrink** a failure to a smaller one. The program below needs no library, because it can try every combination of whole-hour limits and minutes.

## Code

Times are minutes after midnight, from 0 to 1439. A window whose start equals its end is empty. The naive version is kept to show the tests failing.

```python
def check(*minutes):
    if any(not 0 <= m < 1440 for m in minutes):
        raise ValueError("minute out of range")


def naive(now, start, end):
    check(now, start, end)
    return start <= now < end


def in_window(now, start, end):
    check(now, start, end)
    if start <= end:
        return start <= now < end
    return now >= start or now < end  # crosses midnight


def clock_text(m):
    return f"{m // 60:02}:{m % 60:02}"


def press(clock, page):
    """clock returns the current minute; page calls the porter."""
    now = clock()
    if in_window(now, 23 * 60, 7 * 60):
        page(clock_text(now))


# Example tests at the boundaries of 23:00 to 07:00.
CASES = [(1379, False), (1380, True), (0, True), (419, True), (420, False), (720, False)]
for name, rule in (("naive", naive), ("fixed", in_window)):
    failed = sum(rule(now, 1380, 420) != expected for now, expected in CASES)
    print(f"{name}: {failed} of {len(CASES)} cases fail")


# Property test over every whole-hour start and end.
def counterexample(rule):
    for start in range(0, 1440, 60):
        for end in range(0, 1440, 60):
            for now in range(1440):
                if start != end and rule(now, start, end) == rule(now, end, start):
                    return start, end, now
    return None


print("fixed breaks the property:", "no" if counterexample(in_window) is None else "yes")
start, end, now = counterexample(naive)
print(f"naive breaks it: start {clock_text(start)}, end {clock_text(end)}, time {clock_text(now)}")

# A stub clock and a spy pager.
paged = []
for minute in (30, 720):
    press(lambda: minute, paged.append)
print("paged at:", ", ".join(paged))

try:
    in_window(1440, 1380, 420)
except ValueError as error:
    print("rejected:", error)
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;
import java.util.function.IntSupplier;

public class Main {
    interface Rule {
        boolean test(int now, int start, int end);
    }

    static void check(int... minutes) {
        for (int m : minutes) {
            if (m < 0 || m >= 1440) throw new IllegalArgumentException("minute out of range");
        }
    }

    static boolean naive(int now, int start, int end) {
        check(now, start, end);
        return start <= now && now < end;
    }

    static boolean inWindow(int now, int start, int end) {
        check(now, start, end);
        if (start <= end) return start <= now && now < end;
        return now >= start || now < end; // crosses midnight
    }

    static String clockText(int m) {
        return String.format("%02d:%02d", m / 60, m % 60);
    }

    /** clock returns the current minute; page calls the porter. */
    static void press(IntSupplier clock, Consumer<String> page) {
        int now = clock.getAsInt();
        if (inWindow(now, 23 * 60, 7 * 60)) page.accept(clockText(now));
    }

    static int failures(Rule rule, int[] times, boolean[] expected) {
        int failed = 0;
        for (int i = 0; i < times.length; i++) {
            if (rule.test(times[i], 1380, 420) != expected[i]) failed++;
        }
        return failed;
    }

    /** Returns {start, end, now}, or null if the property holds. */
    static int[] counterexample(Rule rule) {
        for (int start = 0; start < 1440; start += 60) {
            for (int end = 0; end < 1440; end += 60) {
                for (int now = 0; now < 1440; now++) {
                    if (start != end && rule.test(now, start, end) == rule.test(now, end, start)) {
                        return new int[] {start, end, now};
                    }
                }
            }
        }
        return null;
    }

    public static void main(String[] args) {
        // Example tests at the boundaries of 23:00 to 07:00.
        int[] times = {1379, 1380, 0, 419, 420, 720};
        boolean[] expected = {false, true, true, true, false, false};
        System.out.println("naive: " + failures(Main::naive, times, expected) + " of " + times.length + " cases fail");
        System.out.println("fixed: " + failures(Main::inWindow, times, expected) + " of " + times.length + " cases fail");

        // Property test over every whole-hour start and end.
        System.out.println("fixed breaks the property: " + (counterexample(Main::inWindow) == null ? "no" : "yes"));
        int[] bad = counterexample(Main::naive);
        System.out.println("naive breaks it: start " + clockText(bad[0]) + ", end " + clockText(bad[1])
                + ", time " + clockText(bad[2]));

        // A stub clock and a spy pager.
        List<String> paged = new ArrayList<>();
        for (int minute : new int[] {30, 720}) press(() -> minute, paged::add);
        System.out.println("paged at: " + String.join(", ", paged));

        try {
            inWindow(1440, 1380, 420);
        } catch (IllegalArgumentException error) {
            System.out.println("rejected: " + error.getMessage());
        }
    }
}
```

```cpp
#include <format>
#include <functional>
#include <initializer_list>
#include <iostream>
#include <optional>
#include <stdexcept>
#include <string>
#include <utility>
#include <vector>

void check(std::initializer_list<int> minutes) {
    for (int m : minutes) {
        if (m < 0 || m >= 1440) throw std::invalid_argument("minute out of range");
    }
}

bool naive(int now, int start, int end) {
    check({now, start, end});
    return start <= now && now < end;
}

bool in_window(int now, int start, int end) {
    check({now, start, end});
    if (start <= end) return start <= now && now < end;
    return now >= start || now < end;  // crosses midnight
}

std::string clock_text(int m) {
    return std::format("{:02}:{:02}", m / 60, m % 60);
}

// clock returns the current minute; page calls the porter.
void press(const std::function<int()>& clock, const std::function<void(const std::string&)>& page) {
    const int now = clock();
    if (in_window(now, 23 * 60, 7 * 60)) page(clock_text(now));
}

using Rule = bool (*)(int, int, int);

struct Failure {
    int start, end, now;
};

std::optional<Failure> counterexample(Rule rule) {
    for (int start = 0; start < 1440; start += 60) {
        for (int end = 0; end < 1440; end += 60) {
            for (int now = 0; now < 1440; ++now) {
                if (start != end && rule(now, start, end) == rule(now, end, start)) {
                    return Failure{start, end, now};
                }
            }
        }
    }
    return std::nullopt;
}

int main() {
    // Example tests at the boundaries of 23:00 to 07:00.
    const std::vector<std::pair<int, bool>> cases{
        {1379, false}, {1380, true}, {0, true}, {419, true}, {420, false}, {720, false}};
    const std::vector<std::pair<std::string, Rule>> rules{{"naive", naive}, {"fixed", in_window}};
    for (const auto& [name, rule] : rules) {
        int failed = 0;
        for (const auto& [now, expected] : cases) failed += rule(now, 1380, 420) != expected;
        std::cout << name << ": " << failed << " of " << cases.size() << " cases fail\n";
    }

    // Property test over every whole-hour start and end.
    std::cout << "fixed breaks the property: " << (counterexample(in_window) ? "yes" : "no") << '\n';
    const Failure bad = counterexample(naive).value();
    std::cout << "naive breaks it: start " << clock_text(bad.start) << ", end " << clock_text(bad.end)
              << ", time " << clock_text(bad.now) << '\n';

    // A stub clock and a spy pager.
    std::vector<std::string> paged;
    for (int minute : {30, 720}) {
        press([minute] { return minute; }, [&](const std::string& at) { paged.push_back(at); });
    }
    std::cout << "paged at: ";
    for (std::size_t i = 0; i < paged.size(); ++i) std::cout << (i ? ", " : "") << paged[i];
    std::cout << '\n';

    try {
        in_window(1440, 1380, 420);
    } catch (const std::invalid_argument& error) {
        std::cout << "rejected: " << error.what() << '\n';
    }
}
```

```typescript
type Rule = (now: number, start: number, end: number) => boolean;

function check(...minutes: number[]): void {
  if (minutes.some((m) => !Number.isInteger(m) || m < 0 || m >= 1440)) {
    throw new RangeError("minute out of range");
  }
}

const naive: Rule = (now, start, end) => {
  check(now, start, end);
  return start <= now && now < end;
};

const inWindow: Rule = (now, start, end) => {
  check(now, start, end);
  if (start <= end) return start <= now && now < end;
  return now >= start || now < end; // crosses midnight
};

const two = (n: number): string => String(n).padStart(2, "0");
const clockText = (m: number): string => `${two(Math.floor(m / 60))}:${two(m % 60)}`;

/** clock returns the current minute; page calls the porter. */
function press(clock: () => number, page: (at: string) => void): void {
  const now = clock();
  if (inWindow(now, 23 * 60, 7 * 60)) page(clockText(now));
}

// Example tests at the boundaries of 23:00 to 07:00.
const cases: [number, boolean][] = [[1379, false], [1380, true], [0, true], [419, true], [420, false], [720, false]];
const rules: [string, Rule][] = [["naive", naive], ["fixed", inWindow]];
for (const [name, rule] of rules) {
  const failed = cases.filter(([now, expected]) => rule(now, 1380, 420) !== expected).length;
  console.log(`${name}: ${failed} of ${cases.length} cases fail`);
}

// Property test over every whole-hour start and end.
function counterexample(rule: Rule): [number, number, number] | null {
  for (let start = 0; start < 1440; start += 60) {
    for (let end = 0; end < 1440; end += 60) {
      for (let now = 0; now < 1440; now++) {
        if (start !== end && rule(now, start, end) === rule(now, end, start)) return [start, end, now];
      }
    }
  }
  return null;
}

console.log("fixed breaks the property:", counterexample(inWindow) === null ? "no" : "yes");
const [start, end, now] = counterexample(naive)!;
console.log(`naive breaks it: start ${clockText(start)}, end ${clockText(end)}, time ${clockText(now)}`);

// A stub clock and a spy pager.
const paged: string[] = [];
for (const minute of [30, 720]) press(() => minute, (at) => paged.push(at));
console.log("paged at:", paged.join(", "));

try {
  inWindow(1440, 1380, 420);
} catch (error) {
  console.log("rejected:", (error as Error).message);
}
```

All four print:

```text
naive: 3 of 6 cases fail
fixed: 0 of 6 cases fail
fixed breaks the property: no
naive breaks it: start 00:00, end 01:00, time 01:00
paged at: 00:30
rejected: minute out of range
```

The property has a blind spot. A rule that includes the end and excludes the start satisfies it too, so the boundary examples stay.

## Cost

One call takes O(1). The property test makes at most s(s - 1)n pairs of calls, for s start and end values and n minutes: 24 × 23 × 1440 = 794,880 here. Stepping every minute instead of every hour would make about 3 billion pairs, so you would sample random cases and print the random seed. When a case fails, replay it with the seed, fix the bug, and keep that case as an example test.

For a whole suite, the cost is time and trust. Slow tests get run less often, and tests that fail at random get ignored.

## Flaky tests

A **flaky** test passes and fails without a change to the code.

| Cause | Remedy |
|---|---|
| Reading the real clock or time zone | Pass in the clock and the zone |
| Sleeping and hoping that work has finished | Wait for a signal or a condition, with a time limit |
| State shared between tests | Fresh state for each test |
| Relying on an order that isn't promised | Sort before comparing, or compare as sets |
| Random input without a recorded seed | Print the seed |
| Real network services | A double, plus a few separate integration tests |
| A race in the code itself | Fix it. See [concurrency](/learn/concurrency) |

Retrying until green hides the last one. Quarantine a flaky test only with an owner and a date.

## Say it aloud

After you write a solution, spend a minute on this:

1. Trace one small normal input line by line.
2. Name the boundaries: empty, one element, all equal, the largest size.
3. Predict each result before you trace it.
4. Say what you would check automatically, and what you would fake.

Then, if something fails, say what you expected, what happened and where they first differ.

## Common mistakes

- **Testing only the happy path.**
- **Computing the expected value the same way as the code**, so both share the bug.
- **One test that checks many behaviors**, so a failure says little.
- **Treating coverage as proof.** It shows which lines ran, not whether anything checked them.

## When to use it

Test what is likely to break or costly if it does: rules, boundaries, money, permissions and past bugs. A throwaway script may need only a look at its output. Code that only passes values along is better covered by one integration test than by mocks of every step.
