---
id: lesson-051
slug: minimum-spanning-trees
title: Minimum spanning trees
section: algorithms
order: 12
summary: Connect every node as cheaply as possible with Kruskal or Prim, explain why the greedy choice is safe, and avoid mixing it up with shortest paths.
minutes: 9
has_code: true
related_lessons: [union-find, heaps, graphs, shortest-paths, greedy]
related_problems: []
rapid_fire_topics: [graphs, greedy-and-intervals]
self_check:
  - question: Why is it safe to take the cheapest edge that leaves the part you have built so far?
    answer: A spanning tree without it already crosses that boundary with another edge on the same cycle. Swapping the two keeps a spanning tree and doesn't raise the total.
  - question: Is the path between two nodes in a minimum spanning tree a shortest path between them?
    answer: Not necessarily. The tree minimizes the total of all its edges, not the distance between any pair. It does minimize the largest single edge on the way.
  - question: How do you notice that no spanning tree exists?
    answer: Count the edges you accept. A spanning tree of V nodes has exactly V - 1, so fewer means that the graph isn't connected.
  - question: When is Prim with a plain array better than Kruskal?
    answer: On a dense graph. It takes O(V² + E) time, while sorting about V² edges takes O(V² log V).
---

A **spanning tree** of a connected, undirected graph is a set of edges that joins every node without forming a cycle. With V nodes it has exactly V - 1 edges. A **minimum spanning tree** is a spanning tree whose edge weights add up to the smallest total.

Interviewers ask about it because "connect everything as cheaply as possible" turns up as cables, pipes, roads and clusters of similar points, and because a short proof shows why a greedy method solves it.

## Intuition

A wetland reserve wants dry footpaths between its gate and five bird hides. A survey lists where a boardwalk could go and how many metres each one needs. Visitors may take detours, but every hide must be reachable, and the timber budget is small.

No layout with a loop is worth building: remove any one boardwalk of the loop and everything stays reachable with less timber. So the cheapest layout is a tree.

## How it works

### Why greed works

Split the nodes into two groups in any way. An edge with one end in each group **crosses** the split. Suppose that the edges you've chosen so far all belong to some minimum spanning tree T, and that none of them crosses the split. Then you may add a cheapest crossing edge e.

Here is the reason. If T contains e, you're done. Otherwise, adding e to T closes a cycle. The cycle crosses the split at e, so it must cross back at another edge f. You haven't chosen f, because no chosen edge crosses, and f costs at least as much as e. Replace f with e: you still have a spanning tree, it holds all your edges, and it costs no more. This is an **exchange argument**, and the fact it proves is called the **cut property**.

### Kruskal: cheapest edge first

**Kruskal's algorithm** sorts all edges by weight and takes each one that doesn't close a cycle. A [union-find](/learn/union-find) structure answers that question: if both ends already have the same representative, skip the edge. The split in the proof is "the group of one end against everything else".

### Prim: grow one tree

**Prim's algorithm** starts from any node and repeatedly adds the cheapest edge from the tree to a node outside it. The split is "tree against the rest". A [min-heap](/learn/heaps) holds the candidate edges. An edge whose far end has joined the tree in the meantime is **stale**, so you discard it when you pop it.

On a dense graph, skip the heap. Keep, for every outside node, the cheapest edge that reaches it from the tree. Each step scans that array for the minimum, adds the node, and updates the entries of its neighbours.

```text
gate (0) ---70--- reed (1) ---110--- otter (3) ---120--- tern (5)
    \              /                /    \               /
     90          40               60      50           80
      \          /                /         \         /
        heron (2) ---------------'   130      dune (4)
             '---------------------------------'
```

The tree takes 40, 50, 60, 70 and 80, a total of 300 metres.

### It isn't a shortest path tree

In that tree, the walk from the gate to the tern hide runs through every other hide and is 300 metres long. A route of 270 metres exists, over heron and otter. A [shortest path](/learn/shortest-paths) tree from the gate would keep such routes, but it needs 390 metres of boardwalk. Ask which quantity you're minimizing: the total built, or each distance from one start.

### Questions that follow

- **Is the answer unique?** With all weights different, yes. With ties, several trees can exist, all with the same total.
- **The longest single stretch?** A minimum spanning tree also makes its largest edge as small as possible, and so does its path between any two nodes.
- **A maximum spanning tree?** Sort the edges in descending order.
- **Some nodes can be served directly, at a price?** Say a hide can get its own landing stage for boats. Add one extra node for "the water" with an edge to each such hide, and solve as usual. That builds at least one landing stage, so also solve without the extra node and keep the cheaper result.

## Code

The program runs both algorithms on the reserve, then adds an island hide that no boardwalk can reach.

```python
import heapq


def kruskal(n, edges):
    """Returns (total, chosen edges), or None if the graph isn't connected.

    n >= 1, and each edge (a, b, weight) has 0 <= a, b < n. Weights may be negative.
    """
    parent = list(range(n))

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]  # path halving
            x = parent[x]
        return x

    size, total, chosen = [1] * n, 0, []
    for a, b, weight in sorted(edges, key=lambda edge: edge[2]):
        big, small = find(a), find(b)
        if big == small:
            continue  # the edge would close a cycle
        if size[big] < size[small]:
            big, small = small, big
        parent[small] = big
        size[big] += size[small]
        total += weight
        chosen.append((a, b))
    return (total, chosen) if len(chosen) == n - 1 else None


def prim(n, edges):
    """The same contract as kruskal. The tree grows from node 0."""
    graph = [[] for _ in range(n)]
    for a, b, weight in edges:
        graph[a].append((weight, a, b))
        graph[b].append((weight, b, a))
    inside = [False] * n
    inside[0] = True
    heap = list(graph[0])
    heapq.heapify(heap)
    total, chosen = 0, []
    while heap:
        weight, a, b = heapq.heappop(heap)
        if inside[b]:
            continue  # a stale edge
        inside[b] = True
        total += weight
        chosen.append((a, b))
        for edge in graph[b]:
            if not inside[edge[2]]:
                heapq.heappush(heap, edge)
    return (total, chosen) if len(chosen) == n - 1 else None


def show(label, result):
    if result is None:
        print(f"{label}: not connected")
    else:
        total, chosen = result
        print(f"{label}: {total} m,", *(f"{a}-{b}" for a, b in chosen))


# 0 gate, 1 reed, 2 heron, 3 otter, 4 dune, 5 tern
walks = [(0, 1, 70), (0, 2, 90), (1, 2, 40), (1, 3, 110), (2, 3, 60),
         (2, 4, 130), (3, 4, 50), (3, 5, 120), (4, 5, 80)]
show("kruskal", kruskal(6, walks))
show("prim", prim(6, walks))
show("with an island hide", kruskal(7, walks))
```

```java
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.List;
import java.util.PriorityQueue;

public class Main {
    record Edge(int a, int b, int weight) {}

    record Tree(long total, List<Edge> chosen) {}

    static int find(int[] parent, int x) {
        while (parent[x] != x) {
            parent[x] = parent[parent[x]]; // path halving
            x = parent[x];
        }
        return x;
    }

    /** Returns the tree, or null if the graph isn't connected. n >= 1 and 0 <= a, b < n. Weights may be negative. */
    static Tree kruskal(int n, List<Edge> edges) {
        List<Edge> sorted = new ArrayList<>(edges);
        sorted.sort(Comparator.comparingInt(Edge::weight));
        int[] parent = new int[n], size = new int[n];
        for (int i = 0; i < n; i++) parent[i] = i;
        Arrays.fill(size, 1);
        long total = 0;
        List<Edge> chosen = new ArrayList<>();
        for (Edge e : sorted) {
            int big = find(parent, e.a()), small = find(parent, e.b());
            if (big == small) continue; // the edge would close a cycle
            if (size[big] < size[small]) {
                int held = big;
                big = small;
                small = held;
            }
            parent[small] = big;
            size[big] += size[small];
            total += e.weight();
            chosen.add(e);
        }
        return chosen.size() == n - 1 ? new Tree(total, chosen) : null;
    }

    /** The same contract as kruskal. The tree grows from node 0. */
    static Tree prim(int n, List<Edge> edges) {
        List<List<Edge>> graph = new ArrayList<>();
        for (int i = 0; i < n; i++) graph.add(new ArrayList<>());
        for (Edge e : edges) {
            graph.get(e.a()).add(e);
            graph.get(e.b()).add(new Edge(e.b(), e.a(), e.weight()));
        }
        boolean[] inside = new boolean[n];
        inside[0] = true;
        var heap = new PriorityQueue<Edge>(Comparator.comparingInt(Edge::weight));
        heap.addAll(graph.get(0));
        long total = 0;
        List<Edge> chosen = new ArrayList<>();
        while (!heap.isEmpty()) {
            Edge e = heap.remove();
            if (inside[e.b()]) continue; // a stale edge
            inside[e.b()] = true;
            total += e.weight();
            chosen.add(e);
            for (Edge next : graph.get(e.b())) {
                if (!inside[next.b()]) heap.add(next);
            }
        }
        return chosen.size() == n - 1 ? new Tree(total, chosen) : null;
    }

    static void show(String label, Tree tree) {
        if (tree == null) {
            System.out.println(label + ": not connected");
            return;
        }
        var line = new StringBuilder(label + ": " + tree.total() + " m,");
        for (Edge e : tree.chosen()) line.append(' ').append(e.a()).append('-').append(e.b());
        System.out.println(line);
    }

    public static void main(String[] args) {
        // 0 gate, 1 reed, 2 heron, 3 otter, 4 dune, 5 tern
        List<Edge> walks = List.of(
            new Edge(0, 1, 70), new Edge(0, 2, 90), new Edge(1, 2, 40),
            new Edge(1, 3, 110), new Edge(2, 3, 60), new Edge(2, 4, 130),
            new Edge(3, 4, 50), new Edge(3, 5, 120), new Edge(4, 5, 80));
        show("kruskal", kruskal(6, walks));
        show("prim", prim(6, walks));
        show("with an island hide", kruskal(7, walks));
    }
}
```

```cpp
#include <algorithm>
#include <iostream>
#include <numeric>
#include <optional>
#include <queue>
#include <string>
#include <utility>
#include <vector>

struct Edge {
    int a, b, weight;
};

struct Tree {
    long long total = 0;
    std::vector<Edge> chosen;
};

int find(std::vector<int>& parent, int x) {
    while (parent[x] != x) {
        parent[x] = parent[parent[x]];  // path halving
        x = parent[x];
    }
    return x;
}

// Returns the tree, or nothing if the graph isn't connected.
// n >= 1 and 0 <= a, b < n. Weights may be negative.
std::optional<Tree> kruskal(int n, std::vector<Edge> edges) {
    std::stable_sort(edges.begin(), edges.end(),
                     [](const Edge& x, const Edge& y) { return x.weight < y.weight; });
    std::vector<int> parent(n), size(n, 1);
    std::iota(parent.begin(), parent.end(), 0);
    Tree tree;
    for (const Edge& e : edges) {
        int big = find(parent, e.a), small = find(parent, e.b);
        if (big == small) continue;  // the edge would close a cycle
        if (size[big] < size[small]) std::swap(big, small);
        parent[small] = big;
        size[big] += size[small];
        tree.total += e.weight;
        tree.chosen.push_back(e);
    }
    if (static_cast<int>(tree.chosen.size()) != n - 1) return std::nullopt;
    return tree;
}

// The same contract as kruskal. The tree grows from node 0.
std::optional<Tree> prim(int n, const std::vector<Edge>& edges) {
    std::vector<std::vector<Edge>> graph(n);
    for (const Edge& e : edges) {
        graph[e.a].push_back(e);
        graph[e.b].push_back({e.b, e.a, e.weight});
    }
    std::vector<bool> inside(n);
    inside[0] = true;
    auto heavier = [](const Edge& x, const Edge& y) { return x.weight > y.weight; };
    std::priority_queue<Edge, std::vector<Edge>, decltype(heavier)> heap(heavier);
    for (const Edge& e : graph[0]) heap.push(e);
    Tree tree;
    while (!heap.empty()) {
        Edge e = heap.top();
        heap.pop();
        if (inside[e.b]) continue;  // a stale edge
        inside[e.b] = true;
        tree.total += e.weight;
        tree.chosen.push_back(e);
        for (const Edge& next : graph[e.b]) {
            if (!inside[next.b]) heap.push(next);
        }
    }
    if (static_cast<int>(tree.chosen.size()) != n - 1) return std::nullopt;
    return tree;
}

void show(const std::string& label, const std::optional<Tree>& tree) {
    if (!tree) {
        std::cout << label << ": not connected\n";
        return;
    }
    std::cout << label << ": " << tree->total << " m,";
    for (const Edge& e : tree->chosen) std::cout << ' ' << e.a << '-' << e.b;
    std::cout << "\n";
}

int main() {
    // 0 gate, 1 reed, 2 heron, 3 otter, 4 dune, 5 tern
    std::vector<Edge> walks{{0, 1, 70}, {0, 2, 90}, {1, 2, 40}, {1, 3, 110}, {2, 3, 60},
                            {2, 4, 130}, {3, 4, 50}, {3, 5, 120}, {4, 5, 80}};
    show("kruskal", kruskal(6, walks));
    show("prim", prim(6, walks));
    show("with an island hide", kruskal(7, walks));
}
```

```typescript
type Edge = [a: number, b: number, weight: number];
type Tree = { total: number; chosen: Edge[] };

/** A binary min-heap of edges, ordered by weight. */
class EdgeHeap {
  private items: Edge[] = [];

  get size(): number {
    return this.items.length;
  }

  push(edge: Edge): void {
    let i = this.items.push(edge) - 1;
    while (i > 0) {
      const parent = (i - 1) >> 1;
      if (this.items[parent]![2] <= edge[2]) break;
      this.items[i] = this.items[parent]!;
      i = parent;
    }
    this.items[i] = edge;
  }

  /** Removes the lightest edge. The heap must not be empty. */
  pop(): Edge {
    const top = this.items[0]!;
    const last = this.items.pop()!;
    if (this.items.length === 0) return top;
    let i = 0;
    while (2 * i + 1 < this.items.length) {
      let child = 2 * i + 1;
      if (child + 1 < this.items.length && this.items[child + 1]![2] < this.items[child]![2]) child++;
      if (this.items[child]![2] >= last[2]) break;
      this.items[i] = this.items[child]!;
      i = child;
    }
    this.items[i] = last;
    return top;
  }
}

/**
 * Returns the tree, or null if the graph isn't connected. n >= 1 and 0 <= a, b < n.
 * Weights may be negative. The total is exact while it stays within Number.MAX_SAFE_INTEGER.
 */
function kruskal(n: number, edges: Edge[]): Tree | null {
  const parent = Array.from({ length: n }, (_, i) => i);
  const size = Array<number>(n).fill(1);
  const find = (x: number): number => {
    while (parent[x] !== x) {
      parent[x] = parent[parent[x]!]!; // path halving
      x = parent[x]!;
    }
    return x;
  };
  const tree: Tree = { total: 0, chosen: [] };
  for (const edge of [...edges].sort((x, y) => x[2] - y[2])) {
    let big = find(edge[0]);
    let small = find(edge[1]);
    if (big === small) continue; // the edge would close a cycle
    if (size[big]! < size[small]!) [big, small] = [small, big];
    parent[small] = big;
    size[big] = size[big]! + size[small]!;
    tree.total += edge[2];
    tree.chosen.push(edge);
  }
  return tree.chosen.length === n - 1 ? tree : null;
}

/** The same contract as kruskal. The tree grows from node 0. */
function prim(n: number, edges: Edge[]): Tree | null {
  const graph = Array.from({ length: n }, (): Edge[] => []);
  for (const [a, b, weight] of edges) {
    graph[a]!.push([a, b, weight]);
    graph[b]!.push([b, a, weight]);
  }
  const inside = Array<boolean>(n).fill(false);
  inside[0] = true;
  const heap = new EdgeHeap();
  for (const edge of graph[0]!) heap.push(edge);
  const tree: Tree = { total: 0, chosen: [] };
  while (heap.size > 0) {
    const edge = heap.pop();
    const [, b, weight] = edge;
    if (inside[b]) continue; // a stale edge
    inside[b] = true;
    tree.total += weight;
    tree.chosen.push(edge);
    for (const next of graph[b]!) {
      if (!inside[next[1]]) heap.push(next);
    }
  }
  return tree.chosen.length === n - 1 ? tree : null;
}

function show(label: string, tree: Tree | null): void {
  if (tree === null) {
    console.log(`${label}: not connected`);
    return;
  }
  const names = tree.chosen.map(([a, b]) => `${a}-${b}`).join(" ");
  console.log(`${label}: ${tree.total} m, ${names}`);
}

// 0 gate, 1 reed, 2 heron, 3 otter, 4 dune, 5 tern
const walks: Edge[] = [
  [0, 1, 70], [0, 2, 90], [1, 2, 40], [1, 3, 110], [2, 3, 60],
  [2, 4, 130], [3, 4, 50], [3, 5, 120], [4, 5, 80],
];
show("kruskal", kruskal(6, walks));
show("prim", prim(6, walks));
show("with an island hide", kruskal(7, walks));
```

All four print:

```text
kruskal: 300 m, 1-2 3-4 2-3 0-1 4-5
prim: 300 m, 0-1 1-2 2-3 3-4 4-5
with an island hide: not connected
```

Both find the same five boardwalks in a different order. The total needs 64 bits in Java and C++, since even two large 32-bit weights can overflow an `int`. Python's integers have no fixed size.

## Complexity

V is the number of nodes and E the number of edges.

| Method | Time | Extra space |
|---|---|---|
| Kruskal | O(V + E log E) | O(V + E) for the union-find and the sorted edges |
| Prim with a binary heap, stale edges kept | O(V + E log E) | O(V + E) for the adjacency lists and the heap |
| Prim with an array | O(V² + E) | O(V + E) with adjacency lists |

- **Kruskal:** sorting costs O(E log E). Union by size with path halving makes the E pairs of finds nearly constant each, amortized, so the sort dominates.
- **Prim with a heap:** each edge enters the heap at most once, from whichever end joins the tree first. So there are at most E pushes and E pops.
- **Prim with an array:** V steps, each with an O(V) scan, plus one look at both directions of each edge.

Without parallel edges, E is below V², so O(log E) is the same as O(log V), and you'll usually hear O(E log V). On a complete graph, the array version's O(V²) beats both others.

## Common mistakes

- **Linking the two nodes instead of their roots** in union-find. On the edges 0-1, 0-2 and 1-2 with weights 1, 2 and 3, overwriting `parent[0]` loses the first merge, all three edges are taken, and the program reports no tree.
- **Skipping the count of accepted edges.** For the island input, you'd report 300 metres for a layout that misses a hide.
- **Forgetting the stale test in Prim.** An edge into a node that is already in the tree gets counted again, and the reserve comes out as not connected.
- **Keying Prim's heap on the distance from the start.** That is Dijkstra's algorithm, and it builds the 390 metre layout.
- **Applying it to a directed graph.** The cheapest way to reach every node from a root along one-way edges is a different problem, solved by the Chu-Liu/Edmonds algorithm.

## When to use it

Use a minimum spanning tree when you pay once for each link and only need everything connected. Stopping Kruskal when k groups remain also gives k clusters whose closest two are as far apart as possible.

Don't use it for routes, where you need [shortest paths](/learn/shortest-paths). And if only some chosen nodes must be connected, with others available as stopovers, that is the Steiner tree problem, which is NP-hard.
