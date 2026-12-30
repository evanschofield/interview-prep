---
id: lesson-002
slug: recursion
title: Recursion
section: foundations
order: 2
summary: Solve a problem by solving smaller copies of it, and replace the call stack with your own stack when the depth gets too large.
minutes: 9
has_code: true
related_lessons: [complexity-analysis, stacks]
related_problems: [larger-than-parent]
rapid_fire_topics: [complexity]
self_check:
  - question: A function calls itself twice on inputs of size n - 1 and does constant work otherwise. How much time and stack space does it use?
    answer: The number of calls doubles at each level, so the time is O(2^n). Only one chain of calls is active at once, so the stack holds at most about n frames, which is O(n) space.
  - question: Why can a recursive function that is correct on small inputs crash on a long chain?
    answer: Every unfinished call keeps a frame on the call stack, and the stack has a limited size. A chain of n items needs n frames at once, which can exceed the limit.
  - question: When you replace recursion with an explicit stack, what makes the "after the children" work harder than the "before the children" work?
    answer: A loop doesn't come back to an item by itself. You push the item a second time with a mark that says its children are done, or you record the order and process it in reverse.
  - question: Does adding memoization to naive Fibonacci change the stack space?
    answer: Not its order. It cuts the number of calls from exponential to linear, but the first chain of calls still goes n deep, so the stack stays O(n) and a large n can still overflow.
---

**Recursion** is a function solving a problem by calling itself on smaller inputs. A **base case** is an input it answers directly. A **recursive case** reduces the problem and combines the results of the smaller calls.

Interviewers ask about it because trees, backtracking, divide and conquer and dynamic programming all build on it. They expect you to state the base case, show that each call moves toward it, and count the memory that the calls use.

## Intuition

You want the total size of a folder. You don't need to see the whole disk at once. Add the sizes of the files directly inside it to the total of each subfolder, and get each of those totals the same way.

```text
home (1)
├── docs (2)
│   ├── a (10)
│   └── b (20)
└── pics (3)
    └── c (30)
```

A folder with no subfolders is the base case: its total is its own size. Trust the smaller call to return the right total, and check only how you use it.

## How it works

### The call stack

Each call gets a **frame** that holds its parameters, local variables and the place to continue afterward. Frames pile up on the **call stack** until a call returns.

```text
total(home)
  total(docs)
    total(a)   <- three frames are active
```

The number of active frames is the **depth**. Space for recursion is the deepest depth times the size of one frame, plus anything each frame allocates. It isn't the total number of calls, because finished frames are gone.

For a tree, the depth is its height: about log n for a balanced tree, and n for a tree that is one long chain.

### Depth limits

The limit depends on the language, its settings and the size of each frame:

| Language | Default behavior | Too deep |
|---|---|---|
| Python (CPython) | Recursion limit of 1000, read it with `sys.getrecursionlimit()` | Raises `RecursionError` |
| Java | Thread stack size set by `-Xss`, 1024 KB on Linux x64 | Throws `StackOverflowError` |
| C++ | No limit in the language. The operating system sets the stack size: often 8 MB on Linux, and 1 MB by default for Windows programs built with Microsoft's linker | Undefined by the language, usually a crash that you can't catch |
| TypeScript on Node.js | Stack limit of V8, its JavaScript engine, slightly under 1 MB by default | Throws `RangeError` |

A very small function reached about 22,000 frames in Java 25 and 12,500 in Node 24 with default settings on Linux. Treat those as one measurement, not a guarantee. This app's sandbox gives Node.js a larger stack than the default, so depth that works here can fail on another judge.

You can raise the limits: `sys.setrecursionlimit` in Python, `-Xss` in Java or `--stack-size` in Node.js. In Node.js, a limit higher than the real stack can hold turns an error that you can catch into a crash. Python's documentation warns of the same risk. Recent CPython versions keep the frames of plain Python functions off the C stack, so runaway recursion may use up memory instead.

### Tail calls don't save you

A **tail call** is a call whose result the function returns unchanged. Some languages reuse the frame for it. CPython doesn't, and Java doesn't promise to. A C++ compiler may, but the language doesn't require it. The JavaScript specification describes proper tail calls, but V8 doesn't provide them. Write a loop instead.

### Turn recursion into a loop

Keep your own stack of pending work. It lives on the **heap**, the memory area for data that isn't tied to one call, so it can grow as large as memory allows.

If you only need to visit every item, pop one, handle it and push its children. To sum the folder tree, that is enough, because addition works in any order.

If a result depends on the children's results, you need to return to the parent after them. Push each item with a flag. The first time you pop it, push it back marked as expanded, then push its children. The second time, its children are done.

```text
push (home, false)
pop (home, false) -> push (home, true), (pics, false), (docs, false)
pop (docs, false) -> push (docs, true), (b, false), (a, false)
pop (a, false)    -> push (a, true)
pop (a, true)     -> total[a] = 10
```

Push the children in reverse order so that the first child comes off first.

You can also record the items in the order you pop them, without flags, and then process that list in reverse. Every parent is popped before its children, so in reverse every child comes before its parent.

### Memoization

Naive Fibonacci, with `fib(0) = 0` and `fib(1) = 1`, computes the same values again and again. **Memoization** stores each result the first time, so later calls look it up. It is the top-down form of dynamic programming.

## Code

The program computes the total of every folder recursively and with a loop, counts Fibonacci calls with and without a memo, and sums a chain 100,000 folders deep without recursion.

```python
class Folder:
    def __init__(self, name, size, children=()):
        self.name = name
        self.size = size
        self.children = list(children)


def total_recursive(folder, out):
    total = folder.size
    for child in folder.children:
        total += total_recursive(child, out)
    out.append(f"{folder.name}={total}")
    return total


def total_loop(root, out):
    totals = {}
    stack = [(root, False)]
    while stack:
        folder, expanded = stack.pop()
        if expanded:
            totals[folder] = folder.size + sum(totals[c] for c in folder.children)
            out.append(f"{folder.name}={totals[folder]}")
        else:
            stack.append((folder, True))
            for child in reversed(folder.children):
                stack.append((child, False))
    return totals[root]


def fib(n, memo, calls):
    calls[0] += 1
    if n < 2:
        return n
    if memo is not None and n in memo:
        return memo[n]
    result = fib(n - 1, memo, calls) + fib(n - 2, memo, calls)
    if memo is not None:
        memo[n] = result
    return result


docs = Folder("docs", 2, [Folder("a", 10), Folder("b", 20)])
home = Folder("home", 1, [docs, Folder("pics", 3, [Folder("c", 30)])])
for solve in (total_recursive, total_loop):
    out = []
    solve(home, out)
    print(" ".join(out))

for memo in (None, {}):
    calls = [0]
    value = fib(20, memo, calls)
    print(f"fib(20)={value} calls={calls[0]}")

chain = Folder("leaf", 1)
for _ in range(99_999):
    chain = Folder("link", 1, [chain])
total = 0
pending = [chain]
while pending:
    folder = pending.pop()
    total += folder.size
    pending.extend(folder.children)
print(f"chain total={total}")
```

```java
import java.util.ArrayDeque;
import java.util.HashMap;
import java.util.IdentityHashMap;
import java.util.List;
import java.util.Map;
import java.util.StringJoiner;

public class Main {
    record Folder(String name, int size, List<Folder> children) {}

    record Frame(Folder folder, boolean expanded) {}

    static int totalRecursive(Folder folder, StringJoiner out) {
        int total = folder.size();
        for (Folder child : folder.children()) total += totalRecursive(child, out);
        out.add(folder.name() + "=" + total);
        return total;
    }

    static int totalLoop(Folder root, StringJoiner out) {
        // A record's hash code would walk the whole subtree, so compare folders by identity.
        Map<Folder, Integer> totals = new IdentityHashMap<>();
        var stack = new ArrayDeque<Frame>();
        stack.push(new Frame(root, false));
        while (!stack.isEmpty()) {
            Frame frame = stack.pop();
            Folder folder = frame.folder();
            if (frame.expanded()) {
                int total = folder.size();
                for (Folder child : folder.children()) total += totals.get(child);
                totals.put(folder, total);
                out.add(folder.name() + "=" + total);
            } else {
                stack.push(new Frame(folder, true));
                for (int i = folder.children().size() - 1; i >= 0; i--) {
                    stack.push(new Frame(folder.children().get(i), false));
                }
            }
        }
        return totals.get(root);
    }

    static int calls;

    static int fib(int n, Map<Integer, Integer> memo) {
        calls++;
        if (n < 2) return n;
        if (memo != null && memo.containsKey(n)) return memo.get(n);
        int result = fib(n - 1, memo) + fib(n - 2, memo);
        if (memo != null) memo.put(n, result);
        return result;
    }

    static void report(Map<Integer, Integer> memo) {
        calls = 0;
        int value = fib(20, memo);
        System.out.println("fib(20)=" + value + " calls=" + calls);
    }

    static Folder folder(String name, int size, Folder... children) {
        return new Folder(name, size, List.of(children));
    }

    public static void main(String[] args) {
        Folder docs = folder("docs", 2, folder("a", 10), folder("b", 20));
        Folder home = folder("home", 1, docs, folder("pics", 3, folder("c", 30)));
        var first = new StringJoiner(" ");
        totalRecursive(home, first);
        System.out.println(first);
        var second = new StringJoiner(" ");
        totalLoop(home, second);
        System.out.println(second);

        report(null);
        report(new HashMap<>());

        Folder chain = folder("leaf", 1);
        for (int i = 0; i < 99_999; i++) chain = folder("link", 1, chain);
        int total = 0;
        var pending = new ArrayDeque<Folder>();
        pending.push(chain);
        while (!pending.isEmpty()) {
            Folder next = pending.pop();
            total += next.size();
            for (Folder child : next.children()) pending.push(child);
        }
        System.out.println("chain total=" + total);
    }
}
```

```cpp
#include <iostream>
#include <string>
#include <unordered_map>
#include <utility>
#include <vector>

struct Folder {
    std::string name;
    int size;
    std::vector<const Folder*> children;
};

int total_recursive(const Folder* folder, std::string& out) {
    int total = folder->size;
    for (const Folder* child : folder->children) total += total_recursive(child, out);
    out += folder->name + "=" + std::to_string(total) + " ";
    return total;
}

int total_loop(const Folder* root, std::string& out) {
    std::unordered_map<const Folder*, int> totals;
    std::vector<std::pair<const Folder*, bool>> stack{{root, false}};
    while (!stack.empty()) {
        auto [folder, expanded] = stack.back();
        stack.pop_back();
        if (expanded) {
            int total = folder->size;
            for (const Folder* child : folder->children) total += totals[child];
            totals[folder] = total;
            out += folder->name + "=" + std::to_string(total) + " ";
        } else {
            stack.push_back({folder, true});
            for (auto it = folder->children.rbegin(); it != folder->children.rend(); ++it) {
                stack.push_back({*it, false});
            }
        }
    }
    return totals[root];
}

int fib(int n, std::unordered_map<int, int>* memo, int& calls) {
    ++calls;
    if (n < 2) return n;
    if (memo) {
        auto found = memo->find(n);
        if (found != memo->end()) return found->second;
    }
    int result = fib(n - 1, memo, calls) + fib(n - 2, memo, calls);
    if (memo) (*memo)[n] = result;
    return result;
}

void print_trimmed(std::string line) {
    line.pop_back();
    std::cout << line << "\n";
}

int main() {
    Folder a{"a", 10, {}}, b{"b", 20, {}}, c{"c", 30, {}};
    Folder docs{"docs", 2, {&a, &b}};
    Folder pics{"pics", 3, {&c}};
    Folder home{"home", 1, {&docs, &pics}};
    std::string first, second;
    total_recursive(&home, first);
    print_trimmed(first);
    total_loop(&home, second);
    print_trimmed(second);

    std::unordered_map<int, int> memo;
    for (auto* m : {static_cast<std::unordered_map<int, int>*>(nullptr), &memo}) {
        int calls = 0;
        int value = fib(20, m, calls);
        std::cout << "fib(20)=" << value << " calls=" << calls << "\n";
    }

    // The vector owns the chain. It never grows after construction, so the pointers stay valid.
    std::vector<Folder> chain(100000, Folder{"link", 1, {}});
    for (std::size_t i = 1; i < chain.size(); ++i) chain[i].children.push_back(&chain[i - 1]);
    int total = 0;
    std::vector<const Folder*> pending{&chain.back()};
    while (!pending.empty()) {
        const Folder* folder = pending.back();
        pending.pop_back();
        total += folder->size;
        pending.insert(pending.end(), folder->children.begin(), folder->children.end());
    }
    std::cout << "chain total=" << total << "\n";
}
```

```typescript
interface Folder {
  name: string;
  size: number;
  children: Folder[];
}

function folder(name: string, size: number, children: Folder[] = []): Folder {
  return { name, size, children };
}

function totalRecursive(node: Folder, out: string[]): number {
  let total = node.size;
  for (const child of node.children) total += totalRecursive(child, out);
  out.push(`${node.name}=${total}`);
  return total;
}

function totalLoop(root: Folder, out: string[]): number {
  const totals = new Map<Folder, number>();
  const stack: [Folder, boolean][] = [[root, false]];
  while (stack.length > 0) {
    const [node, expanded] = stack.pop()!;
    if (expanded) {
      const total = node.children.reduce((sum, child) => sum + totals.get(child)!, node.size);
      totals.set(node, total);
      out.push(`${node.name}=${total}`);
    } else {
      stack.push([node, true]);
      for (let i = node.children.length - 1; i >= 0; i--) stack.push([node.children[i], false]);
    }
  }
  return totals.get(root)!;
}

let calls = 0;

function fib(n: number, memo: Map<number, number> | null): number {
  calls++;
  if (n < 2) return n;
  const known = memo?.get(n);
  if (known !== undefined) return known;
  const result = fib(n - 1, memo) + fib(n - 2, memo);
  memo?.set(n, result);
  return result;
}

const docs = folder("docs", 2, [folder("a", 10), folder("b", 20)]);
const home = folder("home", 1, [docs, folder("pics", 3, [folder("c", 30)])]);
for (const solve of [totalRecursive, totalLoop]) {
  const out: string[] = [];
  solve(home, out);
  console.log(out.join(" "));
}

for (const memo of [null, new Map<number, number>()]) {
  calls = 0;
  const value = fib(20, memo);
  console.log(`fib(20)=${value} calls=${calls}`);
}

let chain = folder("leaf", 1);
for (let i = 0; i < 99_999; i++) chain = folder("link", 1, [chain]);
let total = 0;
const pending: Folder[] = [chain];
while (pending.length > 0) {
  const node = pending.pop()!;
  total += node.size;
  for (const child of node.children) pending.push(child);
}
console.log(`chain total=${total}`);
```

All four print:

```text
a=10 b=20 docs=32 c=30 pics=33 home=66
a=10 b=20 docs=32 c=30 pics=33 home=66
fib(20)=6765 calls=21891
fib(20)=6765 calls=39
chain total=100000
```

## Complexity

For a tree of n folders and height h:

| Version | Time | Extra space, without the output text |
|---|---|---|
| Recursive total | O(n) | O(h) stack frames |
| Loop with flags | O(n) | O(n) for the stack and the stored totals |
| Naive Fibonacci of n | O(φ^n), where φ is about 1.618 | O(n) |
| Memoized Fibonacci of n | O(n) | O(n) |

The tree versions visit each folder and each parent-to-child link a fixed number of times. The explicit stack holds waiting siblings as well as the current path, so in a very wide tree it can be larger than the recursion's O(h).

The naive Fibonacci call count is `2 * fib(n + 1) - 1`, so it grows as fast as the Fibonacci numbers. With a memo, only the first call for each value recurses, which gives `2n - 1` calls for n of at least 1. The memoized bound assumes that each memo lookup takes constant time. The arithmetic counts as constant time only while the numbers fit in a machine word.

In general, multiply the number of calls by the work in each one. When each call makes at most b further calls, for a constant b of at least 2, and the depth is d, there are O(b^d) calls. With b = 1 there are only d + 1.

## Common mistakes

- **A base case that some input skips.** If you count down and test only for `n == 0`, a negative n never stops, and neither does an odd n when you step down by two.
- **Sharing mutable state by accident.** If you append to one list during backtracking (trying a choice, then undoing it), undo the change after the call, and copy the list when you save a result.
- **Copying the input in each call.** Slicing a list in Python or copying a vector in C++ adds work and memory at every level. Pass indexes instead.
- **Forgetting the depth.** Say what the worst-case depth is before you choose recursion.

Test the empty input, a single item, and a long chain.

## When to use it

Use recursion when the data or the problem contains smaller versions of itself and the depth stays modest, such as traversing a balanced tree or merge sort. It usually gives the shortest correct code.

Use a loop when one call follows another in a straight line, as in walking a list. Use an explicit stack when the depth can reach many thousands, or when you need to pause and resume the traversal.
