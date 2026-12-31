---
id: lesson-050
slug: shortest-paths
title: Shortest paths
section: algorithms
order: 11
summary: Choose between breadth-first search, Dijkstra and Bellman-Ford, handle stale heap entries, negative edges and negative cycles.
minutes: 9
has_code: true
visualization: dijkstra
related_lessons: [breadth-first-search, deques, topological-sort]
related_problems: []
rapid_fire_topics: [graphs, heaps]
self_check:
  - question: What is a stale heap entry in Dijkstra's algorithm, and what do you do with it?
    answer: An older, larger distance for a node that was later improved. When it is popped, the node is already settled or the distance exceeds the best known one, so skip it.
  - question: Why can a negative edge make Dijkstra's algorithm wrong?
    answer: It settles the nearest unsettled node on the assumption that no later path can be shorter. A negative edge from a farther node can break that assumption.
  - question: How does Bellman-Ford detect a negative cycle, and which cycles can it find?
    answer: If an edge can still be relaxed after V - 1 rounds, there is one. It finds only cycles reachable from the source.
  - question: Which method do you use when all edge weights are non-negative and unequal, and which when the graph is acyclic?
    answer: Dijkstra's algorithm for non-negative weights. For an acyclic graph, relax edges in topological order, which takes O(V + E) and allows negative weights.
---

A **shortest path** between two nodes is one whose edge weights add up to the smallest total. The weights can be minutes, money or energy.

Interviewers ask about it because choosing the method shows that you know what each one assumes, and because many problems are shortest paths in disguise.

## Intuition

A courier rides a cargo bike through a hilly town. Each street costs some battery energy, and a downhill street with regenerative braking gives a little back. The route that uses the least energy isn't the one with the fewest streets, and the downhill streets have negative weights.

All the methods here share one step. To **relax** an edge from u to v with weight w means: if `dist[u] + w < dist[v]`, set `dist[v]` to that sum. They differ in the order in which they relax edges.

## How it works

### All edges equal: breadth-first search

When every edge has the same positive weight, [breadth-first search](/learn/breadth-first-search) reaches nodes in order of distance. It takes O(V + E).

If every weight is 0 or 1, use a [deque](/learn/deques): push across a free edge to the front, and across the others to the back.

### Non-negative weights: Dijkstra

**Dijkstra's algorithm** keeps the unfinished nodes in a min-heap ordered by their best known distance. It takes the nearest one, declares it **settled**, meaning its distance is final, and relaxes its edges. No other path can beat it, because any such path leaves the settled nodes through a node that is already at least as far, and can only add to that.

The step-through figure keeps one entry for each node and lowers it. Many library heaps can't lower the key of an entry. So push a new entry each time a distance improves. The old one is now **stale**. When you pop a node that is settled, or an entry larger than `dist` of its node, skip it.

### Negative edges

The argument above needs "can only add". Here are four streets, with energy in watt-hours:

```text
depot -> bridge   30        depot -> hilltop  45
hilltop -> bridge -20       bridge -> market  25
```

Dijkstra settles `bridge` at 30 and gives `market` 55. It then reaches `hilltop` at 45 and finds that `bridge` costs only 25. But `bridge` is settled and its edges won't be looked at again, so `market` stays 55 instead of 50.

Without any settled mark, skipping only larger entries, the code would put `bridge` back and get this graph right. That variant gives correct answers when there is no negative cycle, but it can take exponential time. Adding a constant to all weights doesn't help either: it penalizes paths with more edges.

### Bellman-Ford

**Bellman-Ford** relaxes every edge, V - 1 times over. A shortest path without a repeated node has at most V - 1 edges, and after round k every path of up to k edges has been taken into account. You can stop as soon as a round changes nothing.

A **negative cycle** is a loop whose weights add up to less than zero. Going around it again always helps, so no shortest walk exists to the nodes it leads to. If a further round, the V-th, still improves something, a negative cycle is reachable from the source. Real hills can't create one, but a wrong measurement can.

For "the cheapest route with at most k edges", run exactly k rounds, each reading the previous round's distances from a copy. A round copies V distances and reads E edges, so this takes O(k(V + E)).

### Every pair

**Floyd-Warshall** keeps a table of distances, which starts with the edge weights, 0 on the diagonal and infinity elsewhere. It applies `dist[i][j] = min(dist[i][j], dist[i][k] + dist[k][j])` for every i and j. The intermediate node k must be the outermost loop: after its turn, each entry covers the paths that pass only through the nodes tried so far.

### Choosing

| Graph | Method | Time |
|---|---|---|
| Equal positive weights | Breadth-first search | O(V + E) |
| Weights 0 or 1 | 0-1 breadth-first search | O(V + E) |
| Non-negative weights | Dijkstra with a binary heap | O((V + E) log V) |
| Directed acyclic, any weights | [Topological order](/learn/topological-sort) | O(V + E) |
| Negative edges | Bellman-Ford | O(VE) |
| At most k edges | k rounds of Bellman-Ford, with a copy | O(k(V + E)) |
| Every pair, dense graph | Floyd-Warshall | O(V³) |

To recover a route, store for each node the edge that last improved it, and walk back from the target. **A\*** is Dijkstra guided by an estimate of the remaining distance. With an estimate that never exceeds the truth, and that drops by no more than an edge's weight across that edge, it stays exact and usually explores less.

## Code

The program runs Dijkstra and Bellman-Ford on the four streets, then on the same streets with a faulty reading that creates a negative cycle.

```python
import heapq


def dijkstra(n, edges, source):
    """Correct only when no weight is negative.

    0 <= source < n, and every edge joins two of the nodes 0 to n - 1.
    """
    graph = [[] for _ in range(n)]
    for a, b, w in edges:
        graph[a].append((b, w))
    dist, settled = [None] * n, [False] * n
    dist[source] = 0
    heap = [(0, source)]
    while heap:
        d, node = heapq.heappop(heap)
        if settled[node] or d > dist[node]:
            continue  # a stale entry
        settled[node] = True
        for other, weight in graph[node]:
            if dist[other] is None or d + weight < dist[other]:
                dist[other] = d + weight
                heapq.heappush(heap, (dist[other], other))
    return dist


def bellman_ford(n, edges, source):
    """Returns the distances, or None if a negative cycle is reachable.

    0 <= source < n, and every edge joins two of the nodes 0 to n - 1.
    """
    dist = [None] * n
    dist[source] = 0
    for _ in range(n):
        changed = False
        for a, b, w in edges:
            if dist[a] is not None and (dist[b] is None or dist[a] + w < dist[b]):
                dist[b] = dist[a] + w
                changed = True
        if not changed:
            return dist
    return None


def show(label, dist):
    if dist is None:
        print(f"{label}: negative cycle")
    else:
        print(f"{label}:", *("-" if d is None else d for d in dist))


# 0 depot, 1 bridge, 2 hilltop, 3 market, 4 closed yard
streets = [(0, 1, 30), (0, 2, 45), (2, 1, -20), (1, 3, 25)]
show("dijkstra", dijkstra(5, streets, 0))
show("bellman-ford", bellman_ford(5, streets, 0))
show("with a faulty reading", bellman_ford(5, streets + [(1, 2, 15)], 0))
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.PriorityQueue;

public class Main {
    static final long NONE = Long.MAX_VALUE;

    record Entry(long distance, int node) {}

    /** Correct only when no weight is negative. 0 <= source < n, and every edge joins two of the nodes 0 to n - 1. */
    static long[] dijkstra(int n, int[][] edges, int source) {
        List<List<int[]>> graph = new ArrayList<>();
        for (int i = 0; i < n; i++) graph.add(new ArrayList<>());
        for (int[] e : edges) graph.get(e[0]).add(e);
        long[] dist = new long[n];
        java.util.Arrays.fill(dist, NONE);
        boolean[] settled = new boolean[n];
        dist[source] = 0;
        var heap = new PriorityQueue<Entry>((x, y) -> Long.compare(x.distance(), y.distance()));
        heap.add(new Entry(0, source));
        while (!heap.isEmpty()) {
            Entry top = heap.remove();
            int node = top.node();
            if (settled[node] || top.distance() > dist[node]) continue; // a stale entry
            settled[node] = true;
            for (int[] e : graph.get(node)) {
                long candidate = top.distance() + e[2];
                if (candidate < dist[e[1]]) {
                    dist[e[1]] = candidate;
                    heap.add(new Entry(candidate, e[1]));
                }
            }
        }
        return dist;
    }

    /** Returns the distances, or null if a negative cycle is reachable. 0 <= source < n, and every edge joins two of the nodes 0 to n - 1. */
    static long[] bellmanFord(int n, int[][] edges, int source) {
        long[] dist = new long[n];
        java.util.Arrays.fill(dist, NONE);
        dist[source] = 0;
        for (int round = 0; round < n; round++) {
            boolean changed = false;
            for (int[] e : edges) {
                if (dist[e[0]] != NONE && dist[e[0]] + e[2] < dist[e[1]]) {
                    dist[e[1]] = dist[e[0]] + e[2];
                    changed = true;
                }
            }
            if (!changed) return dist;
        }
        return null;
    }

    static void show(String label, long[] dist) {
        if (dist == null) {
            System.out.println(label + ": negative cycle");
            return;
        }
        var line = new StringBuilder(label + ":");
        for (long d : dist) line.append(' ').append(d == NONE ? "-" : String.valueOf(d));
        System.out.println(line);
    }

    public static void main(String[] args) {
        // 0 depot, 1 bridge, 2 hilltop, 3 market, 4 closed yard
        int[][] streets = {{0, 1, 30}, {0, 2, 45}, {2, 1, -20}, {1, 3, 25}};
        show("dijkstra", dijkstra(5, streets, 0));
        show("bellman-ford", bellmanFord(5, streets, 0));
        int[][] faulty = {{0, 1, 30}, {0, 2, 45}, {2, 1, -20}, {1, 3, 25}, {1, 2, 15}};
        show("with a faulty reading", bellmanFord(5, faulty, 0));
    }
}
```

```cpp
#include <functional>
#include <iostream>
#include <optional>
#include <queue>
#include <string>
#include <utility>
#include <vector>

struct Edge {
    int from, to, weight;
};

using Distances = std::vector<std::optional<long long>>;

// Correct only when no weight is negative.
// 0 <= source < n, and every edge joins two of the nodes 0 to n - 1.
Distances dijkstra(int n, const std::vector<Edge>& edges, int source) {
    std::vector<std::vector<Edge>> graph(n);
    for (const Edge& e : edges) graph[e.from].push_back(e);
    Distances dist(n);
    std::vector<bool> settled(n);
    dist[source] = 0;
    using Entry = std::pair<long long, int>;
    std::priority_queue<Entry, std::vector<Entry>, std::greater<>> heap;
    heap.push({0, source});
    while (!heap.empty()) {
        auto [d, node] = heap.top();
        heap.pop();
        if (settled[node] || d > *dist[node]) continue;  // a stale entry
        settled[node] = true;
        for (const Edge& e : graph[node]) {
            long long candidate = d + e.weight;
            if (!dist[e.to] || candidate < *dist[e.to]) {
                dist[e.to] = candidate;
                heap.push({candidate, e.to});
            }
        }
    }
    return dist;
}

// Returns the distances, or nothing if a negative cycle is reachable.
// 0 <= source < n, and every edge joins two of the nodes 0 to n - 1.
std::optional<Distances> bellman_ford(int n, const std::vector<Edge>& edges, int source) {
    Distances dist(n);
    dist[source] = 0;
    for (int round = 0; round < n; ++round) {
        bool changed = false;
        for (const Edge& e : edges) {
            if (dist[e.from] && (!dist[e.to] || *dist[e.from] + e.weight < *dist[e.to])) {
                dist[e.to] = *dist[e.from] + e.weight;
                changed = true;
            }
        }
        if (!changed) return dist;
    }
    return std::nullopt;
}

void show(const std::string& label, const std::optional<Distances>& dist) {
    if (!dist) {
        std::cout << label << ": negative cycle\n";
        return;
    }
    std::cout << label << ":";
    for (const auto& d : *dist) std::cout << ' ' << (d ? std::to_string(*d) : "-");
    std::cout << "\n";
}

int main() {
    // 0 depot, 1 bridge, 2 hilltop, 3 market, 4 closed yard
    std::vector<Edge> streets{{0, 1, 30}, {0, 2, 45}, {2, 1, -20}, {1, 3, 25}};
    show("dijkstra", dijkstra(5, streets, 0));
    show("bellman-ford", bellman_ford(5, streets, 0));
    streets.push_back({1, 2, 15});
    show("with a faulty reading", bellman_ford(5, streets, 0));
}
```

```typescript
type Edge = [from: number, to: number, weight: number];
type Entry = [distance: number, node: number];

class MinHeap {
  private items: Entry[] = [];

  get size(): number {
    return this.items.length;
  }

  push(entry: Entry): void {
    let i = this.items.push(entry) - 1;
    while (i > 0) {
      const parent = (i - 1) >> 1;
      if (this.items[parent]![0] <= entry[0]) break;
      this.items[i] = this.items[parent]!;
      i = parent;
    }
    this.items[i] = entry;
  }

  /** Removes the smallest entry. The heap must not be empty. */
  pop(): Entry {
    const top = this.items[0]!;
    const last = this.items.pop()!;
    if (this.items.length === 0) return top;
    let i = 0;
    while (2 * i + 1 < this.items.length) {
      let child = 2 * i + 1;
      if (child + 1 < this.items.length && this.items[child + 1]![0] < this.items[child]![0]) child++;
      if (this.items[child]![0] >= last[0]) break;
      this.items[i] = this.items[child]!;
      i = child;
    }
    this.items[i] = last;
    return top;
  }
}

/** Correct only when no weight is negative. 0 <= source < n, and every edge joins two of the nodes 0 to n - 1. */
function dijkstra(n: number, edges: Edge[], source: number): number[] {
  const graph = Array.from({ length: n }, (): Edge[] => []);
  for (const edge of edges) graph[edge[0]]!.push(edge);
  const dist = Array<number>(n).fill(Infinity);
  const settled = Array<boolean>(n).fill(false);
  dist[source] = 0;
  const heap = new MinHeap();
  heap.push([0, source]);
  while (heap.size > 0) {
    const [d, node] = heap.pop();
    if (settled[node] || d > dist[node]!) continue; // a stale entry
    settled[node] = true;
    for (const [, other, weight] of graph[node]!) {
      if (d + weight < dist[other]!) {
        dist[other] = d + weight;
        heap.push([d + weight, other]);
      }
    }
  }
  return dist;
}

/** Returns the distances, or null if a negative cycle is reachable. 0 <= source < n, and every edge joins two of the nodes 0 to n - 1. */
function bellmanFord(n: number, edges: Edge[], source: number): number[] | null {
  const dist = Array<number>(n).fill(Infinity);
  dist[source] = 0;
  for (let round = 0; round < n; round++) {
    let changed = false;
    for (const [a, b, w] of edges) {
      if (dist[a]! + w < dist[b]!) {
        dist[b] = dist[a]! + w;
        changed = true;
      }
    }
    if (!changed) return dist;
  }
  return null;
}

function show(label: string, dist: number[] | null): void {
  const text = dist === null ? "negative cycle" : dist.map((d) => (d === Infinity ? "-" : d)).join(" ");
  console.log(`${label}: ${text}`);
}

// 0 depot, 1 bridge, 2 hilltop, 3 market, 4 closed yard
const streets: Edge[] = [[0, 1, 30], [0, 2, 45], [2, 1, -20], [1, 3, 25]];
show("dijkstra", dijkstra(5, streets, 0));
show("bellman-ford", bellmanFord(5, streets, 0));
show("with a faulty reading", bellmanFord(5, [...streets, [1, 2, 15]], 0));
```

All four print:

```text
dijkstra: 0 25 45 55 -
bellman-ford: 0 25 45 50 -
with a faulty reading: negative cycle
```

The `-` marks the closed yard, which no street reaches. Note that Dijkstra reports 25 for the bridge, which is right, and 55 for the market, which is not. The faulty street from bridge to hilltop at 15 makes a loop that totals -5.

Python's `heapq` and C++'s `priority_queue` offer no method for lowering a key, and neither does Java's `PriorityQueue`. TypeScript has no built-in heap at all.

## Complexity

- **Breadth-first search and topological order:** O(V + E) time, O(V) space apart from the graph.
- **Dijkstra with stale entries:** each node's edges are relaxed once, so at most E + 1 entries are pushed. Each heap operation costs O(log E), which is O(log V) without parallel edges. Total O((V + E) log V) time, and O(V + E) space for the heap and distances.
- **Bellman-Ford:** up to V rounds of E relaxations, O(VE) time and O(V) space. With early stopping, a lucky edge order finishes after two rounds.
- **At most k edges:** O(k(V + E)) time and O(V) space.
- **Floyd-Warshall:** three nested loops over the nodes, O(V³) time, O(V²) space.

## Common mistakes

- **Marking a node settled when you push it.** A cheaper route found later is then ignored. Settle on removal, unlike in breadth-first search.
- **Adding to "infinity".** The largest integer plus a weight overflows: Java wraps around, and in C++ a signed overflow is undefined. Check for it first.
- **Stopping Bellman-Ford after V - 1 rounds and reporting no cycle** without testing one more.
- **Reading k-limited results from a single array,** which lets one round follow several edges.
- **Stopping when the target is pushed.** Stop when Dijkstra pops it.

## When to use it

First ask what the weights can be, whether cycles exist, and whether you need one target, all targets or all pairs. Then take the cheapest method whose assumption holds. A grid with a cost per cell, a puzzle with priced moves and a schedule with waiting times are all shortest paths once you name the states.

It isn't the tool for connecting all nodes as cheaply as possible, which is a minimum spanning tree, nor for longest simple paths in graphs with cycles, which is NP-hard.
