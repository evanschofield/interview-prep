---
id: lesson-092
slug: memory
title: Memory
section: core-cs
order: 3
summary: Where a program's data lives, how it is freed by hand, by counting or by tracing, and what goes wrong.
minutes: 9
has_code: true
related_lessons: [processes-and-threads, concurrency, arrays, recursion, lru-cache]
related_problems: []
rapid_fire_topics: [operating-systems]
self_check:
  - question: Two objects refer to each other, and nothing else refers to either. Why does plain reference counting never free them, and why does tracing?
    answer: Each still holds one reference to the other, so neither count reaches zero. Tracing starts from the roots and follows references. It never arrives at the pair, so it treats both as garbage.
  - question: A Java service's memory grows for days although Java has a garbage collector. What is a likely cause?
    answer: Objects stay reachable after the program is done with them, for example in a cache or list that only grows, or as listeners that are never removed. The collector frees only what is unreachable.
  - question: What is a page fault, and is it an error?
    answer: It is an interruption that happens when a program touches a page that has no usable mapping to physical memory yet. Most are normal, such as the first use of new memory or reading a page back from disk. The operating system handles it and resumes the program. An invalid access ends the program instead.
  - question: Why can low + high overflow when you compute a midpoint in Java or C++, and what do you write instead?
    answer: The sum of two valid 32-bit indexes can exceed the largest int. Java wraps to a negative number, and in C++ the behavior is undefined. Write low + (high - low) / 2, which stays in range when 0 <= low <= high.
---

A program's **memory** holds its code and data while it runs. Managing it means deciding where each value lives and when its space can be used again.

Interviewers ask because leaks, crashes and slow programs often start here, and because the answers differ sharply between C++ and languages with automatic memory management.

## Intuition

A self-storage site rents lockers. A locker can hold belongings and also keys to other lockers. The front desk holds the keys of current customers. When may the staff empty a locker?

Lockers are objects, keys are **references**, and the keys at the desk are the **roots**: the variables that the program can reach directly, such as local and global variables.

```text
desk:  [tent]   [canoe]   [skis]
          |        |         |
          v        v         v
        tent     canoe     skis
          |       |  ^
          v       v  |
        stove    paddle
```

Suppose the desk gives up the keys to the tent and canoe lockers. Staff can use two rules.

- **Count the keys.** Empty a locker when no key to it exists anywhere. The tent locker's count drops to zero, and emptying it removes the only key to the stove locker. The canoe and paddle lockers hold each other's keys, so their counts stay at one forever.
- **Trace from the desk.** Start with the desk's keys, open each locker they reach and follow the keys inside. Empty every locker that you didn't visit. This clears the canoe and paddle lockers too.

## How it works

### Virtual memory

Each process sees its own **virtual address space**, divided into fixed-size **pages**. A page table maps each page to a physical frame, or records that it has none yet. The processor caches recent translations in the **translation lookaside buffer** (TLB).

Touching a page without a usable mapping causes a **page fault**. The operating system can then allocate a physical frame on first use (**demand paging**), read the page from a file or from swap space, or end the program if the access is invalid. When memory runs short, Linux reclaims pages, and as a last resort its **OOM killer** ends a process.

A program that keeps needing pages that were just moved out spends its time waiting for the disk. This is **thrashing**.

### Stack and heap

| | Stack | Heap |
|---|---|---|
| Holds | A stack frame per active call: parameters, locals, return address | Data that can outlive the call that created it |
| Allocation | Moving a pointer | Finding free space, or also moving a pointer in many managed runtimes |
| Freed | When the function returns | Explicitly, or by a memory manager |
| Size | Limited per thread | Usually far larger |

- **C++** lets you choose. A local object is on the stack, and `new` or a container such as `std::vector` uses the heap for its contents.
- **Java** keeps local primitives and references in stack frames, and objects on the heap. The compiler may avoid a heap allocation, but your program can't tell.
- **Python** puts every object on the heap. A variable is a name that refers to one.
- **TypeScript** runs as JavaScript, where objects live on a garbage-collected heap.

Deep [recursion](/learn/recursion) fills the stack. Python raises `RecursionError` at its recursion limit, Java throws `StackOverflowError`, JavaScript engines typically throw a `RangeError`, and C++ has undefined behavior, usually a crash.

### Who frees the heap

- **C++** has no garbage collector. A destructor runs when an object's lifetime ends, so wrap each resource in an object (**RAII**, resource acquisition is initialization). `std::unique_ptr` has one owner. `std::shared_ptr` counts owners, so two of them in a cycle leak, and a `std::weak_ptr`, which refers without owning, breaks the cycle.
- **CPython** counts references and frees most objects as soon as the count reaches zero. A separate **cycle collector**, in the `gc` module, finds unreachable cycles.
- **Java** traces from roots. The HotSpot virtual machine offers several collectors that trade throughput against pause time. Its collectors are generational too.
- **V8**, the engine in Node, also traces. It is **generational**: most objects die young, so it collects new objects often and old ones rarely.

A tracing collector gives no promise about *when* an object is freed. Close files and connections explicitly, with `with` in Python, try-with-resources in Java, destructors in C++ and `finally` in TypeScript.

### Fixed-width integers

| Language | What happens past the largest value |
|---|---|
| Python | `int` grows as needed |
| Java | `int` and `long` wrap around silently; `Math.addExact` throws instead |
| C++ | Signed overflow is undefined behavior; unsigned arithmetic wraps |
| TypeScript | `number` is a 64-bit float, safe for integers up to 2^53 - 1, then loses precision; `bigint` grows |

A signed 32-bit integer ends at 2,147,483,647. A midpoint written as `(low + high) / 2` can pass it although both indexes are valid. `low + (high - low) / 2` stays in range when `0 <= low <= high`.

### Locality

Memory reaches the processor in **cache lines** of neighboring bytes. Reading [array](/learn/arrays) elements in order therefore tends to be much faster than following pointers scattered over the heap, even when both are O(n).

## Code

The program applies both rules to the lockers after the two keys are returned.

```python
inside = {"tent": ["stove"], "stove": [], "canoe": ["paddle"],
          "paddle": ["canoe"], "skis": []}
desk = ["tent", "canoe", "skis"]
returned = ["tent", "canoe"]


def clear_by_counting():
    count = {locker: 0 for locker in inside}
    for key in desk + [key for keys in inside.values() for key in keys]:
        count[key] += 1
    cleared = []
    pending = list(reversed(returned))
    while pending:
        locker = pending.pop()
        count[locker] -= 1
        if count[locker] == 0:
            cleared.append(locker)
            pending.extend(inside[locker])
    return cleared


def clear_by_tracing():
    reached = set()
    pending = [key for key in desk if key not in returned]
    while pending:
        locker = pending.pop()
        if locker not in reached:
            reached.add(locker)
            pending.extend(inside[locker])
    return [locker for locker in inside if locker not in reached]


print("counting clears:", ", ".join(clear_by_counting()))
print("tracing clears:", ", ".join(clear_by_tracing()))
```

```java
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

public class Main {
    static final Map<String, List<String>> inside = new LinkedHashMap<>();
    static final List<String> desk = List.of("tent", "canoe", "skis");
    static final List<String> returned = List.of("tent", "canoe");

    static List<String> clearByCounting() {
        Map<String, Integer> count = new HashMap<>();
        for (String key : desk) count.merge(key, 1, Integer::sum);
        for (List<String> keys : inside.values()) {
            for (String key : keys) count.merge(key, 1, Integer::sum);
        }
        List<String> cleared = new ArrayList<>();
        Deque<String> pending = new ArrayDeque<>(returned);
        while (!pending.isEmpty()) {
            String locker = pending.pop();
            if (count.merge(locker, -1, Integer::sum) == 0) {
                cleared.add(locker);
                inside.get(locker).forEach(pending::push);
            }
        }
        return cleared;
    }

    static List<String> clearByTracing() {
        Set<String> reached = new HashSet<>();
        Deque<String> pending = new ArrayDeque<>(desk);
        pending.removeAll(returned);
        while (!pending.isEmpty()) {
            String locker = pending.pop();
            if (reached.add(locker)) inside.get(locker).forEach(pending::push);
        }
        return inside.keySet().stream().filter(locker -> !reached.contains(locker)).toList();
    }

    public static void main(String[] args) {
        inside.put("tent", List.of("stove"));
        inside.put("stove", List.of());
        inside.put("canoe", List.of("paddle"));
        inside.put("paddle", List.of("canoe"));
        inside.put("skis", List.of());
        System.out.println("counting clears: " + String.join(", ", clearByCounting()));
        System.out.println("tracing clears: " + String.join(", ", clearByTracing()));
    }
}
```

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <unordered_map>
#include <unordered_set>
#include <vector>

using Names = std::vector<std::string>;

const Names lockers{"tent", "stove", "canoe", "paddle", "skis"};
const std::unordered_map<std::string, Names> inside{
    {"tent", {"stove"}}, {"stove", {}}, {"canoe", {"paddle"}},
    {"paddle", {"canoe"}}, {"skis", {}}};
const Names desk{"tent", "canoe", "skis"};
const Names returned{"tent", "canoe"};

Names clear_by_counting() {
    std::unordered_map<std::string, int> count;
    for (const auto& key : desk) ++count[key];
    for (const auto& [locker, keys] : inside) {
        for (const auto& key : keys) ++count[key];
    }
    Names cleared;
    Names pending(returned.rbegin(), returned.rend());
    while (!pending.empty()) {
        std::string locker = pending.back();
        pending.pop_back();
        if (--count[locker] == 0) {
            cleared.push_back(locker);
            for (const auto& key : inside.at(locker)) pending.push_back(key);
        }
    }
    return cleared;
}

Names clear_by_tracing() {
    std::unordered_set<std::string> reached;
    Names pending;
    for (const auto& key : desk) {
        if (std::ranges::find(returned, key) == returned.end()) pending.push_back(key);
    }
    while (!pending.empty()) {
        std::string locker = pending.back();
        pending.pop_back();
        if (reached.insert(locker).second) {
            for (const auto& key : inside.at(locker)) pending.push_back(key);
        }
    }
    Names cleared;
    for (const auto& locker : lockers) {
        if (!reached.contains(locker)) cleared.push_back(locker);
    }
    return cleared;
}

void print(const std::string& label, const Names& names) {
    std::cout << label;
    for (std::size_t i = 0; i < names.size(); ++i) std::cout << (i ? ", " : "") << names[i];
    std::cout << "\n";
}

int main() {
    print("counting clears: ", clear_by_counting());
    print("tracing clears: ", clear_by_tracing());
}
```

```typescript
const inside = new Map<string, string[]>([
  ["tent", ["stove"]],
  ["stove", []],
  ["canoe", ["paddle"]],
  ["paddle", ["canoe"]],
  ["skis", []],
]);
const desk = ["tent", "canoe", "skis"];
const returned = ["tent", "canoe"];

function clearByCounting(): string[] {
  const count = new Map<string, number>();
  for (const key of [...desk, ...[...inside.values()].flat()]) {
    count.set(key, (count.get(key) ?? 0) + 1);
  }
  const cleared: string[] = [];
  const pending = returned.toReversed();
  let locker: string | undefined;
  while ((locker = pending.pop()) !== undefined) {
    const left = count.get(locker)! - 1;
    count.set(locker, left);
    if (left === 0) {
      cleared.push(locker);
      pending.push(...inside.get(locker)!);
    }
  }
  return cleared;
}

function clearByTracing(): string[] {
  const reached = new Set<string>();
  const pending = desk.filter((key) => !returned.includes(key));
  let locker: string | undefined;
  while ((locker = pending.pop()) !== undefined) {
    if (!reached.has(locker)) {
      reached.add(locker);
      pending.push(...inside.get(locker)!);
    }
  }
  return [...inside.keys()].filter((name) => !reached.has(name));
}

console.log(`counting clears: ${clearByCounting().join(", ")}`);
console.log(`tracing clears: ${clearByTracing().join(", ")}`);
```

All four print:

```text
counting clears: tent, stove
tracing clears: tent, stove, canoe, paddle
```

## Complexity

Let n be the number of lockers and k the number of keys, at the desk and inside lockers.

**Counting** pays as it goes: each key that is created or dropped changes one count, which is O(1). Dropping one key can still start a long cascade, which costs O(number of objects freed plus their references). The program first computes all counts, which is O(n + k). The tracing function also checks each of the d desk keys against the list of r returned keys, which adds O(dr).

**Tracing** visits each reachable object and follows each of its references once. A mark-and-sweep collector then scans the whole heap, so its work is O(live objects and their references + size of the heap). A copying collector moves only the survivors, which is why collecting young objects is cheap when few survive.

Both programs use O(n + k) extra space at most, for counts, visited names and pending keys.

## Common mistakes

- **Believing that a garbage collector prevents leaks.** A cache without a limit, or a listener that is never removed, keeps objects reachable.
- **Using memory after freeing it in C++**, including a reference into a `vector` that a `push_back` has reallocated.
- **Freeing twice**, or mixing `new[]` with `delete`. Containers and smart pointers avoid both.
- **Checking for overflow after it happened in C++.** The compiler may assume that signed overflow never occurs, so test the operands first.
- **Confusing virtual size with memory in use.** Reserved pages that were never touched may take no physical memory.

To find a leak, check that memory keeps growing after collections, compare two heap snapshots taken apart in time, and follow the references that hold what grew. Tools include `tracemalloc` in Python, `jcmd <pid> GC.class_histogram` in Java, `v8.writeHeapSnapshot` in Node and LeakSanitizer for C++.

## When to use it

Prefer automatic lifetimes: stack objects and containers in C++, and ordinary scoping elsewhere. Then measure with a profiler before you tune anything.

Reduce allocations or reuse objects when a profiler shows that allocation or collection dominates. Add a size limit and an eviction rule to every cache, such as in an [LRU cache](/learn/lru-cache). Choose C++ or another language without a tracing collector when you need control over when memory is freed.
