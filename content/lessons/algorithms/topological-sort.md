---
id: lesson-049
slug: topological-sort
title: Topological sort
section: algorithms
order: 10
summary: Order tasks so that every prerequisite comes first, by in-degrees or depth-first search, and detect when no order exists.
minutes: 8
has_code: true
visualization: topological-sort
related_lessons: [depth-first-search, breadth-first-search, shortest-paths]
related_problems: [marble-run-guarantee]
rapid_fire_topics: [graphs]
self_check:
  - question: How does the in-degree method tell you that the graph has a cycle?
    answer: It outputs fewer than all the nodes. Nodes on a cycle never reach in-degree 0, and neither do nodes that depend on them.
  - question: In the depth-first method, why is the order of finishing reversed?
    answer: A node finishes after everything reachable from it has finished, so dependents finish first. Reversing puts every node before the nodes it points to.
  - question: When is the topological order of an acyclic graph unique?
    answer: When at every step of the in-degree method exactly one node is available. Equivalently, each pair of neighbors in the order is joined by an edge.
  - question: How do you get the alphabetically smallest valid order, and what does it cost?
    answer: Keep the available nodes in a min-heap instead of a queue. The time becomes O(E + V log V).
---

A **topological sort** lists the nodes of a directed graph so that every edge points forward: if u must happen before v, then u appears first.

Interviewers ask about it because dependencies are everywhere, in builds, courses and spreadsheets, and because it tests cycle detection at the same time.

## Intuition

You're setting up an aquarium. You can't spread gravel before the tank is in place and the gravel is rinsed, and you can't add fish before the water has been warm and filtered for a while. Pick any task whose prerequisites are all done, do it, and look again. The sequence you produce is a topological order.

## How it works

Draw an edge from each prerequisite to the task that needs it. An order exists exactly when the graph is a **directed acyclic graph** (DAG), one without a directed cycle. On a cycle, each task would have to come before itself.

```text
tank          ->  gravel, filter
rinse         ->  gravel
gravel        ->  plant  ->  fill
fill          ->  heat
filter, fill  ->  start
start, heat   ->  settle  ->  fish
```

Here `start` means starting the filter, and `settle` means letting the running tank settle before the fish arrive.

### In-degrees (Kahn's algorithm)

The **in-degree** of a node is the number of edges that point to it.

1. Count the in-degree of every node.
2. Put all nodes with in-degree 0 in a queue.
3. Remove one, append it to the order, and lower the in-degree of each node it points to.
4. Add the nodes that reach 0, and repeat.

If the order ends up shorter than the number of nodes, there is a cycle. The missing nodes are those on cycles *and* those that a cycle leads to, so don't report all of them as the cycle.

### Depth-first search

Run [depth-first search](/learn/depth-first-search) from every new node. Append each node when it **finishes**, then reverse the list. When a node finishes, everything it points to has already finished, so it lands in front of all of them after reversing.

An edge to a node that is still active on the current path means a cycle. Without that check, this method returns a wrong order instead of failing.

### Uniqueness

Most graphs have many valid orders. If two nodes are available at once, either can go first. The order is unique exactly when one node is available at every step.

For the smallest order by name or number, replace the queue with a min-heap. Picking the smallest available node each time is safe, because an available node can always go next.

### What the order is good for

Process nodes in topological order and every prerequisite's answer is ready when you need it. That is **dynamic programming** on a DAG: the longest chain, the number of paths, or shortest paths even with negative edge costs.

For tasks that can run side by side, a task's earliest round is one more than the latest round among its prerequisites. The largest round is the minimum number of rounds, given enough helpers and tasks of equal length.

## Code

The program orders the setup tasks both ways, reports whether the order is forced, computes rounds, and then adds a rule that creates a cycle.

```python
from collections import deque


def kahn(n, edges):
    """Returns the order and whether only one order exists.

    n >= 0, and every edge joins two of the nodes 0 to n - 1.
    """
    graph, degree = [[] for _ in range(n)], [0] * n
    for a, b in edges:
        graph[a].append(b)
        degree[b] += 1
    ready = deque(v for v in range(n) if degree[v] == 0)
    order, forced = [], True
    while ready:
        if len(ready) > 1:
            forced = False
        node = ready.popleft()
        order.append(node)
        for other in graph[node]:
            degree[other] -= 1
            if degree[other] == 0:
                ready.append(other)
    return order, forced and len(order) == n


def dfs_order(n, edges):
    """Returns an order, or None if there is a cycle.

    n >= 0, and every edge joins two of the nodes 0 to n - 1.
    """
    graph = [[] for _ in range(n)]
    for a, b in edges:
        graph[a].append(b)
    state, finished = [0] * n, []  # 0 new, 1 active, 2 done

    def visit(node):  # recursive: fine for small graphs
        state[node] = 1
        for other in graph[node]:
            if state[other] == 1 or (state[other] == 0 and not visit(other)):
                return False
        state[node] = 2
        finished.append(node)
        return True

    for start in range(n):
        if state[start] == 0 and not visit(start):
            return None
    return finished[::-1]


def rounds(order, edges):
    """The earliest round of each task. order must be a complete topological order."""
    result = [1] * len(order)
    for node in order:
        for a, b in edges:  # O(VE), which is fine for a handful of tasks
            if a == node:
                result[b] = max(result[b], result[a] + 1)
    return result


names = ["tank", "rinse", "gravel", "plant", "filter", "fill", "start", "heat", "settle", "fish"]
edges = [(0, 2), (1, 2), (2, 3), (0, 4), (3, 5), (4, 6), (5, 6), (5, 7), (6, 8), (7, 8), (8, 9)]
order, forced = kahn(len(names), edges)
print("in-degrees:", *(names[v] for v in order))
print("depth-first:", *(names[v] for v in dfs_order(len(names), edges)))
print("only one order:", "yes" if forced else "no")
print("rounds needed:", max(rounds(order, edges)))
broken = edges + [(8, 2)]
done = kahn(len(names), broken)[0]
print("with a cycle, stuck:", *(names[v] for v in range(len(names)) if v not in done))
print("depth-first finds a cycle:", "yes" if dfs_order(len(names), broken) is None else "no")
```

```java
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

public class Main {
    record Sorted(List<Integer> order, boolean forced) {}

    static List<List<Integer>> build(int n, int[][] edges) {
        List<List<Integer>> graph = new ArrayList<>();
        for (int i = 0; i < n; i++) graph.add(new ArrayList<>());
        for (int[] e : edges) graph.get(e[0]).add(e[1]);
        return graph;
    }

    /** n >= 0, and every edge joins two of the nodes 0 to n - 1. */
    static Sorted kahn(int n, int[][] edges) {
        var graph = build(n, edges);
        int[] degree = new int[n];
        for (int[] e : edges) degree[e[1]]++;
        var ready = new ArrayDeque<Integer>();
        for (int v = 0; v < n; v++)
            if (degree[v] == 0) ready.add(v);
        var order = new ArrayList<Integer>();
        boolean forced = true;
        while (!ready.isEmpty()) {
            if (ready.size() > 1) forced = false;
            int node = ready.remove();
            order.add(node);
            for (int other : graph.get(node))
                if (--degree[other] == 0) ready.add(other);
        }
        return new Sorted(order, forced && order.size() == n);
    }

    static boolean visit(List<List<Integer>> graph, int node, int[] state, List<Integer> finished) {
        state[node] = 1; // 0 new, 1 active, 2 done
        for (int other : graph.get(node))
            if (state[other] == 1 || (state[other] == 0 && !visit(graph, other, state, finished))) return false;
        state[node] = 2;
        finished.add(node);
        return true;
    }

    /** Returns an order, or null if there is a cycle. Recursive: fine for small graphs. n >= 0, and every edge joins two of the nodes 0 to n - 1. */
    static List<Integer> dfsOrder(int n, int[][] edges) {
        var graph = build(n, edges);
        int[] state = new int[n];
        var finished = new ArrayList<Integer>();
        for (int start = 0; start < n; start++)
            if (state[start] == 0 && !visit(graph, start, state, finished)) return null;
        Collections.reverse(finished);
        return finished;
    }

    /** The earliest round of each task. order must be a complete topological order. */
    static int[] rounds(List<Integer> order, int[][] edges) {
        int[] result = new int[order.size()];
        java.util.Arrays.fill(result, 1);
        for (int node : order)
            for (int[] e : edges) // O(VE), which is fine for a handful of tasks
                if (e[0] == node) result[e[1]] = Math.max(result[e[1]], result[node] + 1);
        return result;
    }

    static String join(String label, String[] names, List<Integer> nodes) {
        var line = new StringBuilder(label);
        for (int v : nodes) line.append(' ').append(names[v]);
        return line.toString();
    }

    public static void main(String[] args) {
        String[] names = {"tank", "rinse", "gravel", "plant", "filter", "fill", "start", "heat", "settle", "fish"};
        int[][] edges = {{0, 2}, {1, 2}, {2, 3}, {0, 4}, {3, 5}, {4, 6}, {5, 6}, {5, 7}, {6, 8}, {7, 8}, {8, 9}};
        Sorted sorted = kahn(names.length, edges);
        System.out.println(join("in-degrees:", names, sorted.order()));
        System.out.println(join("depth-first:", names, dfsOrder(names.length, edges)));
        System.out.println("only one order: " + (sorted.forced() ? "yes" : "no"));
        System.out.println("rounds needed: " + java.util.Arrays.stream(rounds(sorted.order(), edges)).max().getAsInt());
        int[][] broken = java.util.Arrays.copyOf(edges, edges.length + 1);
        broken[edges.length] = new int[] {8, 2};
        var done = kahn(names.length, broken).order();
        var stuck = new ArrayList<Integer>();
        for (int v = 0; v < names.length; v++)
            if (!done.contains(v)) stuck.add(v);
        System.out.println(join("with a cycle, stuck:", names, stuck));
        System.out.println("depth-first finds a cycle: " + (dfsOrder(names.length, broken) == null ? "yes" : "no"));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <optional>
#include <string>
#include <utility>
#include <vector>

using Edges = std::vector<std::pair<int, int>>;
using Graph = std::vector<std::vector<int>>;

Graph build(int n, const Edges& edges) {
    Graph graph(n);
    for (auto [a, b] : edges) graph[a].push_back(b);
    return graph;
}

// Returns the order and whether only one order exists.
// n >= 0, and every edge joins two of the nodes 0 to n - 1.
std::pair<std::vector<int>, bool> kahn(int n, const Edges& edges) {
    Graph graph = build(n, edges);
    std::vector<int> degree(n), order;
    for (auto [a, b] : edges) ++degree[b];
    for (int v = 0; v < n; ++v)
        if (degree[v] == 0) order.push_back(v);
    bool forced = true;
    // order doubles as the queue: entries from head onward are waiting.
    for (std::size_t head = 0; head < order.size(); ++head) {
        if (order.size() - head > 1) forced = false;
        for (int other : graph[order[head]])
            if (--degree[other] == 0) order.push_back(other);
    }
    return {order, forced && std::ssize(order) == n};
}

bool visit(const Graph& graph, int node, std::vector<int>& state, std::vector<int>& finished) {
    state[node] = 1;  // 0 new, 1 active, 2 done
    for (int other : graph[node])
        if (state[other] == 1 || (state[other] == 0 && !visit(graph, other, state, finished))) return false;
    state[node] = 2;
    finished.push_back(node);
    return true;
}

// Returns an order, or nothing if there is a cycle. Recursive: fine for small graphs.
// n >= 0, and every edge joins two of the nodes 0 to n - 1.
std::optional<std::vector<int>> dfs_order(int n, const Edges& edges) {
    Graph graph = build(n, edges);
    std::vector<int> state(n), finished;
    for (int start = 0; start < n; ++start)
        if (state[start] == 0 && !visit(graph, start, state, finished)) return std::nullopt;
    std::reverse(finished.begin(), finished.end());
    return finished;
}

// The earliest round of each task. order must be a complete topological order.
std::vector<int> rounds(const std::vector<int>& order, const Edges& edges) {
    std::vector<int> result(order.size(), 1);
    for (int node : order)
        for (auto [a, b] : edges)  // O(VE), which is fine for a handful of tasks
            if (a == node) result[b] = std::max(result[b], result[a] + 1);
    return result;
}

void show(const std::string& label, const std::vector<std::string>& names, const std::vector<int>& nodes) {
    std::cout << label;
    for (int v : nodes) std::cout << ' ' << names[v];
    std::cout << "\n";
}

int main() {
    std::vector<std::string> names{"tank", "rinse", "gravel", "plant", "filter", "fill", "start", "heat", "settle", "fish"};
    Edges edges{{0, 2}, {1, 2}, {2, 3}, {0, 4}, {3, 5}, {4, 6}, {5, 6}, {5, 7}, {6, 8}, {7, 8}, {8, 9}};
    int n = static_cast<int>(names.size());
    auto [order, forced] = kahn(n, edges);
    show("in-degrees:", names, order);
    show("depth-first:", names, *dfs_order(n, edges));
    std::cout << "only one order: " << (forced ? "yes" : "no") << "\n";
    auto earliest = rounds(order, edges);
    std::cout << "rounds needed: " << *std::max_element(earliest.begin(), earliest.end()) << "\n";
    Edges broken = edges;
    broken.push_back({8, 2});
    auto done = kahn(n, broken).first;
    std::vector<int> stuck;
    for (int v = 0; v < n; ++v)
        if (std::find(done.begin(), done.end(), v) == done.end()) stuck.push_back(v);
    show("with a cycle, stuck:", names, stuck);
    std::cout << "depth-first finds a cycle: " << (dfs_order(n, broken) ? "no" : "yes") << "\n";
}
```

```typescript
type Edge = [a: number, b: number];

function build(n: number, edges: Edge[]): number[][] {
  const graph = Array.from({ length: n }, (): number[] => []);
  for (const [a, b] of edges) graph[a]!.push(b);
  return graph;
}

/** Returns the order and whether only one order exists. n >= 0, and every edge joins two of the nodes 0 to n - 1. */
function kahn(n: number, edges: Edge[]): [order: number[], forced: boolean] {
  const graph = build(n, edges);
  const degree = Array<number>(n).fill(0);
  for (const [, b] of edges) degree[b]!++;
  const order = degree.map((_, v) => v).filter((v) => degree[v] === 0);
  let forced = true;
  // order doubles as the queue: entries from head onward are waiting.
  for (let head = 0; head < order.length; head++) {
    if (order.length - head > 1) forced = false;
    for (const other of graph[order[head]!]!) {
      if (--degree[other]! === 0) order.push(other);
    }
  }
  return [order, forced && order.length === n];
}

/** Returns an order, or null if there is a cycle. Recursive: fine for small graphs. n >= 0, and every edge joins two of the nodes 0 to n - 1. */
function dfsOrder(n: number, edges: Edge[]): number[] | null {
  const graph = build(n, edges);
  const state = Array<number>(n).fill(0); // 0 new, 1 active, 2 done
  const finished: number[] = [];
  const visit = (node: number): boolean => {
    state[node] = 1;
    for (const other of graph[node]!) {
      if (state[other] === 1 || (state[other] === 0 && !visit(other))) return false;
    }
    state[node] = 2;
    finished.push(node);
    return true;
  };
  for (let start = 0; start < n; start++) {
    if (state[start] === 0 && !visit(start)) return null;
  }
  return finished.reverse();
}

/** The earliest round of each task. order must be a complete topological order. */
function rounds(order: number[], edges: Edge[]): number[] {
  const result = Array<number>(order.length).fill(1);
  for (const node of order) {
    for (const [a, b] of edges) {
      // O(VE), which is fine for a handful of tasks
      if (a === node) result[b] = Math.max(result[b]!, result[a]! + 1);
    }
  }
  return result;
}

const names = ["tank", "rinse", "gravel", "plant", "filter", "fill", "start", "heat", "settle", "fish"];
const edges: Edge[] = [[0, 2], [1, 2], [2, 3], [0, 4], [3, 5], [4, 6], [5, 6], [5, 7], [6, 8], [7, 8], [8, 9]];
const show = (nodes: number[]) => nodes.map((v) => names[v]).join(" ");
const [order, forced] = kahn(names.length, edges);
console.log(`in-degrees: ${show(order)}`);
console.log(`depth-first: ${show(dfsOrder(names.length, edges)!)}`);
console.log(`only one order: ${forced ? "yes" : "no"}`);
console.log(`rounds needed: ${Math.max(...rounds(order, edges))}`);
const broken: Edge[] = [...edges, [8, 2]];
const done = kahn(names.length, broken)[0];
console.log(`with a cycle, stuck: ${show(names.map((_, v) => v).filter((v) => !done.includes(v)))}`);
console.log(`depth-first finds a cycle: ${dfsOrder(names.length, broken) === null ? "yes" : "no"}`);
```

All four print:

```text
in-degrees: tank rinse filter gravel plant fill start heat settle fish
depth-first: rinse tank filter gravel plant fill heat start settle fish
only one order: no
rounds needed: 7
with a cycle, stuck: gravel plant fill start heat settle fish
depth-first finds a cycle: yes
```

The two orders differ and both are valid. The extra rule says to finish settling before spreading gravel. `fish` is stuck although it isn't on the cycle: it waits for `settle`.

## Complexity

| Method | Time | Extra space |
|---|---|---|
| In-degrees with a queue | O(V + E) | O(V + E) for adjacency lists and counts |
| Depth-first search | O(V + E) | O(V + E), including up to V stack frames |
| In-degrees with a min-heap | O(E + V log V) | O(V + E) |

**Why.** Building the lists reads each edge once. Each node enters the queue or finishes once, and each edge lowers one count or is followed once. The heap version does V insertions and removals of O(log V) each. The `rounds` function above favors brevity and takes O(VE). Walking the adjacency lists instead brings it to O(V + E).

The recursive search can exceed the stack limit on a long chain. Use in-degrees or an explicit stack for large inputs.

## Common mistakes

- **Edges in the wrong direction.** "A needs B" means an edge from B to A. State your convention.
- **Forgetting nodes without edges.** They belong in the order too.
- **Reversing nothing, or reversing the wrong list,** in the depth-first version. Reverse the finishing order, not the entry order.
- **Checking uniqueness by comparing two orders.** Two methods can happen to agree when several orders exist.
- **Duplicate edges** counted once in the list but not in the in-degree, or the reverse. Treat both the same way.

## When to use it

Use it for anything with "before" rules: build steps, course plans, formula recalculation, and dynamic programming over a DAG. Choose in-degrees when you also want to know what is ready at each moment, and depth-first search when you already traverse the graph recursively or need the cycle itself from the active path.

It doesn't apply to undirected graphs. If a problem has cycles by nature, first group mutually reachable nodes into **strongly connected components**, and sort those groups.
