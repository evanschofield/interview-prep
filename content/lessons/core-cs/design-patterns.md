---
id: lesson-100
slug: design-patterns
title: Design patterns
section: core-cs
order: 11
summary: Learn adapter, strategy and observer through changing requirements, and tell when a plain function does the job.
minutes: 7
has_code: true
related_lessons: [object-oriented-design, testing]
related_problems: []
rapid_fire_topics: [object-oriented-design]
self_check:
  - question: A new operator sends departure times as text such as "10:20 Harbor". Where does the parsing belong?
    answer: In an adapter at the boundary, which turns the operator's format into your own type and rejects malformed input. The board and its rules never see the foreign format.
  - question: In a language with first-class functions, when is a strategy worth a class?
    answer: When the rule needs its own configuration or state, or has several related operations. A single rule with no state is a function.
  - question: A listener unsubscribes itself while the subject is looping over its listeners. What can go wrong, and what is one fix?
    answer: Changing a list during iteration can skip a listener or raise an error, depending on the language. Loop over a copy taken before the first call.
  - question: Why is a singleton often a problem in tests?
    answer: It is global state that survives from one test to the next and can't easily be replaced by a test double. Create one instance at startup and pass it to whatever needs it.
---

A **design pattern** is a named, reusable shape for a design problem that keeps coming back. It is a way to talk about code, not a library.

Interviewers ask to see whether you can spot which part of a design will change, and whether you avoid machinery that the problem doesn't need.

## Intuition

A ferry pier has a departure sign. It starts simple: print the sailings of one operator in time order. A function and a list do that.

Then the requirements change:

1. A second operator, BayBoats, also uses the pier, and sends lines of text instead of records.
2. Some screens show every sailing, and others only the next one to each destination.
3. A delay must update the sign and, sometimes, a loudspeaker.

Each change shows where the design needs a seam, a place where one part can vary without editing the others.

## How it works

| What varies | Pattern | Idea |
|---|---|---|
| The format of an outside source | **Adapter** | Convert it to your own interface at the edge |
| The rule for one step | **Strategy** | Pass the rule in, so that callers can swap it |
| Who needs to hear about an event | **Observer** | Let listeners register, and notify them all |

```text
NorthLine records --> adapter --\
                                 >--> [ Pier ] -- choose rule --> screen
BayBoats text ----> adapter ----/        |
                                         +-- "delayed" --> sign, speaker
```

## Code

An adapter and a strategy are functions here, because neither needs state. An operator client with a connection and several methods would make a class adapter worth it. To unsubscribe, C++ returns a key, because two `std::function` objects can't be compared to find one in a list.

Times are minutes after the start of the service day, 0 or more, and a delay adds 0 or more. A time after midnight prints as 24:10 and later. `delay` changes the first sailing that matches, and fails if none does.

```python
import re
from dataclasses import dataclass


@dataclass(frozen=True)
class Sailing:
    to: str
    minute: int


def clock(minute):
    return f"{minute // 60:02}:{minute % 60:02}"


# Adapters: one per operator format.
def from_northline(record):
    return Sailing(record["dest"], record["minute"])


def from_bayboats(line):
    match = re.fullmatch(r"([01][0-9]|2[0-3]):([0-5][0-9]) (.+)", line)
    if not match:
        raise ValueError(f"bad line: {line!r}")
    return Sailing(match[3], int(match[1]) * 60 + int(match[2]))


# Strategies: which upcoming sailings to show.
def every(sailings):
    return sailings


def next_to_each(sailings):
    first = {}
    for sailing in sailings:
        first.setdefault(sailing.to, sailing)
    return list(first.values())


class Pier:
    def __init__(self, sailings):
        self._sailings = sorted(sailings, key=lambda s: s.minute)
        self._listeners = {}
        self._next_key = 0

    def subscribe(self, listener):
        key = self._next_key
        self._next_key += 1
        self._listeners[key] = listener
        return lambda: self._listeners.pop(key, None)  # unsubscribes

    def board(self, now, choose):
        upcoming = [s for s in self._sailings if s.minute >= now]
        return ", ".join(f"{s.to} {clock(s.minute)}" for s in choose(upcoming))

    def delay(self, to, minute, by):
        i = self._sailings.index(Sailing(to, minute))
        self._sailings[i] = Sailing(to, minute + by)
        self._sailings.sort(key=lambda s: s.minute)
        for listener in list(self._listeners.values()):  # a copy
            listener(to, minute, minute + by)


north = [{"dest": "Isle", "minute": 605}, {"dest": "Isle", "minute": 640}]
bay = ["10:20 Harbor", "09:50 Harbor"]
pier = Pier([from_northline(r) for r in north] + [from_bayboats(t) for t in bay])

print("all:", pier.board(600, every))
print("each:", pier.board(600, next_to_each))
pier.subscribe(lambda to, old, new: print(f"sign: {to} {clock(old)} now {clock(new)}"))
mute = pier.subscribe(lambda to, old, new: print(f"speaker: {to} boat leaves at {clock(new)}"))
pier.delay("Isle", 605, 20)
mute()
pier.delay("Harbor", 620, 10)
print("all:", pier.board(600, every))
```

```java
import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.function.UnaryOperator;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import java.util.stream.Collectors;

public class Main {
    record Sailing(String to, int minute) {}

    record NorthLine(String dest, int minute) {}

    interface Listener {
        void delayed(String to, int from, int until);
    }

    static String clock(int minute) {
        return String.format("%02d:%02d", minute / 60, minute % 60);
    }

    // Adapters: one per operator format.
    static Sailing fromNorthLine(NorthLine record) {
        return new Sailing(record.dest(), record.minute());
    }

    static final Pattern LINE = Pattern.compile("([01][0-9]|2[0-3]):([0-5][0-9]) (.+)");

    static Sailing fromBayBoats(String line) {
        Matcher match = LINE.matcher(line);
        if (!match.matches()) throw new IllegalArgumentException("bad line: " + line);
        int minute = Integer.parseInt(match.group(1)) * 60 + Integer.parseInt(match.group(2));
        return new Sailing(match.group(3), minute);
    }

    // Strategies: which upcoming sailings to show.
    static List<Sailing> every(List<Sailing> sailings) {
        return sailings;
    }

    static List<Sailing> nextToEach(List<Sailing> sailings) {
        Map<String, Sailing> first = new LinkedHashMap<>();
        for (Sailing sailing : sailings) first.putIfAbsent(sailing.to(), sailing);
        return List.copyOf(first.values());
    }

    static final class Pier {
        private final List<Sailing> sailings;
        private final Map<Integer, Listener> listeners = new LinkedHashMap<>();
        private int nextKey = 0;

        Pier(List<Sailing> initial) {
            sailings = new ArrayList<>(initial);
            sailings.sort(Comparator.comparingInt(Sailing::minute));
        }

        /** Returns an action that unsubscribes. */
        Runnable subscribe(Listener listener) {
            int key = nextKey++;
            listeners.put(key, listener);
            return () -> listeners.remove(key);
        }

        String board(int now, UnaryOperator<List<Sailing>> choose) {
            List<Sailing> upcoming = sailings.stream().filter(s -> s.minute() >= now).toList();
            return choose.apply(upcoming).stream()
                    .map(s -> s.to() + " " + clock(s.minute()))
                    .collect(Collectors.joining(", "));
        }

        void delay(String to, int minute, int by) {
            int i = sailings.indexOf(new Sailing(to, minute));
            sailings.set(i, new Sailing(to, minute + by)); // Fails if i is -1.
            sailings.sort(Comparator.comparingInt(Sailing::minute));
            for (Listener listener : List.copyOf(listeners.values())) {
                listener.delayed(to, minute, minute + by);
            }
        }
    }

    public static void main(String[] args) {
        List<Sailing> all = new ArrayList<>();
        all.add(fromNorthLine(new NorthLine("Isle", 605)));
        all.add(fromNorthLine(new NorthLine("Isle", 640)));
        all.add(fromBayBoats("10:20 Harbor"));
        all.add(fromBayBoats("09:50 Harbor"));
        Pier pier = new Pier(all);

        System.out.println("all: " + pier.board(600, Main::every));
        System.out.println("each: " + pier.board(600, Main::nextToEach));
        pier.subscribe((to, from, until) ->
                System.out.println("sign: " + to + " " + clock(from) + " now " + clock(until)));
        Runnable mute = pier.subscribe((to, from, until) ->
                System.out.println("speaker: " + to + " boat leaves at " + clock(until)));
        pier.delay("Isle", 605, 20);
        mute.run();
        pier.delay("Harbor", 620, 10);
        System.out.println("all: " + pier.board(600, Main::every));
    }
}
```

```cpp
#include <algorithm>
#include <format>
#include <functional>
#include <iostream>
#include <map>
#include <regex>
#include <stdexcept>
#include <string>
#include <utility>
#include <vector>

struct Sailing {
    std::string to;
    int minute;
    bool operator==(const Sailing&) const = default;
};

struct NorthLine {
    std::string dest;
    int minute;
};

std::string clock_text(int minute) {
    return std::format("{:02}:{:02}", minute / 60, minute % 60);
}

// Adapters: one per operator format.
Sailing from_northline(const NorthLine& record) {
    return {record.dest, record.minute};
}

Sailing from_bayboats(const std::string& line) {
    static const std::regex pattern("([01][0-9]|2[0-3]):([0-5][0-9]) (.+)");
    std::smatch match;
    if (!std::regex_match(line, match, pattern)) throw std::invalid_argument("bad line: " + line);
    return {match[3].str(), std::stoi(match[1].str()) * 60 + std::stoi(match[2].str())};
}

using Sailings = std::vector<Sailing>;

// Strategies: which upcoming sailings to show.
Sailings every(const Sailings& sailings) {
    return sailings;
}

Sailings next_to_each(const Sailings& sailings) {
    Sailings first;
    for (const Sailing& sailing : sailings) {
        if (std::ranges::find(first, sailing.to, &Sailing::to) == first.end()) first.push_back(sailing);
    }
    return first;
}

class Pier {
public:
    using Listener = std::function<void(const std::string&, int, int)>;
    using Choose = std::function<Sailings(const Sailings&)>;

    explicit Pier(Sailings sailings) : sailings_(std::move(sailings)) { sort(); }

    // Returns a key for unsubscribe.
    int subscribe(Listener listener) {
        listeners_.emplace(next_key_, std::move(listener));
        return next_key_++;
    }

    void unsubscribe(int key) { listeners_.erase(key); }

    std::string board(int now, const Choose& choose) const {
        Sailings upcoming;
        for (const Sailing& s : sailings_) {
            if (s.minute >= now) upcoming.push_back(s);
        }
        std::string text;
        for (const Sailing& s : choose(upcoming)) {
            if (!text.empty()) text += ", ";
            text += s.to + " " + clock_text(s.minute);
        }
        return text;
    }

    // The name is taken by value, so that a caller may pass one that lives in this pier.
    void delay(std::string to, int minute, int by) {
        const auto found = std::ranges::find(sailings_, Sailing{to, minute});
        if (found == sailings_.end()) throw std::invalid_argument("no such sailing");
        found->minute = minute + by;
        sort();
        const auto snapshot = listeners_;  // a copy
        for (const auto& [key, listener] : snapshot) listener(to, minute, minute + by);
    }

private:
    void sort() { std::ranges::stable_sort(sailings_, {}, &Sailing::minute); }

    Sailings sailings_;
    std::map<int, Listener> listeners_;
    int next_key_ = 0;
};

int main() {
    Pier pier({from_northline({"Isle", 605}), from_northline({"Isle", 640}),
               from_bayboats("10:20 Harbor"), from_bayboats("09:50 Harbor")});

    std::cout << "all: " << pier.board(600, every) << '\n';
    std::cout << "each: " << pier.board(600, next_to_each) << '\n';
    pier.subscribe([](const std::string& to, int from, int until) {
        std::cout << "sign: " << to << ' ' << clock_text(from) << " now " << clock_text(until) << '\n';
    });
    const int speaker = pier.subscribe([](const std::string& to, int, int until) {
        std::cout << "speaker: " << to << " boat leaves at " << clock_text(until) << '\n';
    });
    pier.delay("Isle", 605, 20);
    pier.unsubscribe(speaker);
    pier.delay("Harbor", 620, 10);
    std::cout << "all: " << pier.board(600, every) << '\n';
}
```

```typescript
type Sailing = Readonly<{ to: string; minute: number }>;
type Choose = (sailings: Sailing[]) => Sailing[];
type Listener = (to: string, from: number, until: number) => void;

const two = (n: number): string => String(n).padStart(2, "0");
const clock = (minute: number): string => `${two(Math.floor(minute / 60))}:${two(minute % 60)}`;

// Adapters: one per operator format.
function fromNorthLine(record: { dest: string; minute: number }): Sailing {
  return { to: record.dest, minute: record.minute };
}

function fromBayBoats(line: string): Sailing {
  const match = /^([01][0-9]|2[0-3]):([0-5][0-9]) (.+)$/.exec(line);
  if (!match) throw new Error(`bad line: ${line}`);
  return { to: match[3], minute: Number(match[1]) * 60 + Number(match[2]) };
}

// Strategies: which upcoming sailings to show.
const every: Choose = (sailings) => sailings;

const nextToEach: Choose = (sailings) => {
  const first = new Map<string, Sailing>();
  for (const sailing of sailings) {
    if (!first.has(sailing.to)) first.set(sailing.to, sailing);
  }
  return [...first.values()];
};

class Pier {
  #sailings: Sailing[];
  #listeners = new Map<number, Listener>();
  #nextKey = 0;

  constructor(sailings: Sailing[]) {
    this.#sailings = [...sailings].sort((a, b) => a.minute - b.minute);
  }

  /** Returns a function that unsubscribes. */
  subscribe(listener: Listener): () => void {
    const key = this.#nextKey++;
    this.#listeners.set(key, listener);
    return () => {
      this.#listeners.delete(key);
    };
  }

  board(now: number, choose: Choose): string {
    const upcoming = this.#sailings.filter((s) => s.minute >= now);
    return choose(upcoming)
      .map((s) => `${s.to} ${clock(s.minute)}`)
      .join(", ");
  }

  delay(to: string, minute: number, by: number): void {
    const i = this.#sailings.findIndex((s) => s.to === to && s.minute === minute);
    if (i < 0) throw new Error("no such sailing");
    this.#sailings[i] = { to, minute: minute + by };
    this.#sailings.sort((a, b) => a.minute - b.minute);
    for (const listener of [...this.#listeners.values()]) listener(to, minute, minute + by); // a copy
  }
}

const north = [{ dest: "Isle", minute: 605 }, { dest: "Isle", minute: 640 }];
const bay = ["10:20 Harbor", "09:50 Harbor"];
const pier = new Pier([...north.map(fromNorthLine), ...bay.map(fromBayBoats)]);

console.log("all:", pier.board(600, every));
console.log("each:", pier.board(600, nextToEach));
pier.subscribe((to, from, until) => console.log(`sign: ${to} ${clock(from)} now ${clock(until)}`));
const mute = pier.subscribe((to, _from, until) => console.log(`speaker: ${to} boat leaves at ${clock(until)}`));
pier.delay("Isle", 605, 20);
mute();
pier.delay("Harbor", 620, 10);
console.log("all:", pier.board(600, every));
```

All four print:

```text
all: Isle 10:05, Harbor 10:20, Isle 10:40
each: Isle 10:05, Harbor 10:20
sign: Isle 10:05 now 10:25
speaker: Isle boat leaves at 10:25
sign: Harbor 10:20 now 10:30
all: Isle 10:25, Harbor 10:30, Isle 10:40
```

## Cost

With n sailings and m listeners, `board` takes O(n) time with these rules, on average where `next_to_each` uses a hash map. The C++ version searches a list instead, so it takes O(nd) for d destinations. `delay` sorts, in at most O(n log n), then makes m calls, plus O(m) to copy the listeners.

Patterns cost indirection. With observer you can no longer see, at the call, what happens next.

## Observer follow-ups

- **A listener that throws** stops the ones after it. Decide whether to catch and log per listener.
- **A slow listener** delays everyone. A queue per listener separates them.
- **A forgotten unsubscribe** keeps the listener, and all it refers to, alive as long as the pier.
- **Changes during notification:** without a copy, a Python list skips the next listener when one removes itself, and Java's `ArrayList` can throw `ConcurrentModificationException`. With the copy, a listener added now hears only the next event, and one removed now still hears this one.

## Patterns to name in a sentence

| Pattern | Use it when | The catch |
|---|---|---|
| Factory | Which type to create depends on input | Pointless when a constructor call is enough |
| State | Behavior differs by stage, with rules for moving between stages | A few flags or an enum may be clearer |
| Decorator | You add behavior, such as logging, around the same interface | Deep stacks are hard to follow |
| Singleton | Exactly one instance must exist | Hidden global state. Prefer creating one and passing it in |

## Common mistakes

- **Starting from a pattern** instead of from what varies.
- **An interface with one implementation and no test that needs a substitute.**
- **Letting the foreign format leak** past the adapter.
- **Calling listeners while holding a lock**, so that a listener that calls back can deadlock.

## When to use it

Add a pattern when the second case arrives, or when the interviewer says that it will. Before that, write the direct code and say which seam you would add. A `match` or `switch` over three fixed cases often beats three classes.
