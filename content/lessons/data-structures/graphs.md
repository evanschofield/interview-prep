---
id: lesson-020
slug: graphs
title: Graphs
section: data-structures
order: 13
summary: Model things and their connections, and choose between an adjacency list, a matrix and an edge list.
minutes: 8
has_code: true
related_lessons: [trees, hash-tables, arrays, complexity-analysis]
related_problems: []
rapid_fire_topics: [graphs]
self_check:
  - question: When is an adjacency matrix a better choice than an adjacency list?
    answer: When the graph is dense or small, or when you often ask whether a particular edge exists. The matrix answers that in O(1) but uses O(V^2) space.
  - question: In an undirected graph without self-loops, what do the degrees of all vertices add up to?
    answer: Twice the number of edges, because each edge counts once at both of its ends.
  - question: Why do you build the adjacency list from the vertex count and not only from the edges?
    answer: A vertex with no edges appears in no edge, so it would be missing.
  - question: How do you store a weighted graph in a matrix when a weight can be zero?
    answer: Use a separate value, such as null, for a missing edge, or keep a second matrix of booleans.
---

A **graph** is a set of **vertices** (also called nodes) and a set of **edges** that connect pairs of them. Road maps, course prerequisites, social networks and web links are graphs.

Interviewers ask about graphs because the first step is often to notice that a problem is one. Then they ask which representation you choose and what it costs.

## Intuition

Think of an airline route map. Airports are vertices and flights are edges. If flights go one way, direction matters. If each flight has a price, the edges carry weights. "Can I get there?" and "What is the cheapest way?" are questions about the graph.

## How it works

```text
directed, weighted              the same pairs, undirected

      5       4                       0 --- 1 --- 3
  0 ----> 1 ----> 3                    \   /
   \      ^                             \ /
  2 \    / 1                             2
     v  /
      2
```

| Term | Meaning |
|---|---|
| Directed | An edge goes from one vertex to another, not back |
| Undirected | An edge connects both ways |
| Weighted | Each edge has a number, such as a distance or cost |
| Degree | The number of edge ends at a vertex. Directed graphs have in-degree and out-degree |
| Path | A sequence of vertices joined by edges |
| Cycle | A path of at least one edge that returns to its start without reusing an edge |
| Connected | Every vertex can reach every other (undirected) |
| DAG | A directed acyclic graph: directed, with no cycles |

A **tree** is a connected undirected graph with no cycles.

### Sparse and dense

Let V be the number of vertices and E the number of edges. A **simple graph** has no self-loops and no repeated edges. It has at most V(V - 1)/2 edges when undirected and V(V - 1) when directed. A **dense** graph has a number of edges proportional to V². A **sparse** graph has far fewer, often close to a constant times V. Road networks and social networks are sparse.

### Representations

**Adjacency list:** for each vertex, a list of its neighbors, with weights if needed. An undirected edge appears in two lists.

```text
0: 1(5) 2(2)
1: 3(4)
2: 1(1)
3:
```

**Adjacency matrix:** a V by V table. The cell in row u and column v says whether the edge u to v exists, or holds its weight. An undirected graph gives a symmetric matrix.

```text
     0  1  2  3
0    .  5  2  .
1    .  .  .  4
2    .  1  .  .
3    .  .  .  .
```

**Edge list:** a list of (from, to, weight) entries. It is how input often arrives, and some algorithms sort it directly. An example is Kruskal's algorithm for a **minimum spanning tree**, the cheapest set of edges that connects all vertices.

A **set of neighbors** per vertex in place of a list gives average O(1) edge tests, at the cost of more memory and no repeated edges.

**Implicit graphs** are never built. In a grid, the neighbors of a cell are the cells around it, which you compute when needed. A puzzle's states and moves form a graph in the same way.

### Traversals

Two algorithms visit the vertices reachable from a start: **breadth-first search** (BFS), level by level, and **depth-first search** (DFS), along one branch before backing up. Both must remember visited vertices, or a cycle keeps them going forever. They have their own lessons.

## Code

The program builds the graph above from an edge list, prints its adjacency list and degrees, tests two edges in a matrix, and then treats the edges as undirected.

```python
def adjacency_list(n, edges, directed):
    graph = [[] for _ in range(n)]
    for u, v, weight in edges:
        graph[u].append((v, weight))
        if not directed and u != v:
            graph[v].append((u, weight))
    return graph


def adjacency_matrix(n, edges, directed):
    matrix = [[None] * n for _ in range(n)]  # None means "no edge", so 0 can be a weight
    for u, v, weight in edges:
        matrix[u][v] = weight
        if not directed:
            matrix[v][u] = weight
    return matrix


def in_degrees(graph):
    degrees = [0] * len(graph)
    for neighbors in graph:
        for v, _ in neighbors:
            degrees[v] += 1
    return degrees


edges = [(0, 1, 5), (0, 2, 2), (2, 1, 1), (1, 3, 4)]
graph = adjacency_list(4, edges, directed=True)
for u, neighbors in enumerate(graph):
    print(f"{u}:" + "".join(f" {v}({weight})" for v, weight in neighbors))
print("in", *in_degrees(graph))
print("out", *(len(neighbors) for neighbors in graph))

matrix = adjacency_matrix(4, edges, directed=True)
for u, v in ((0, 2), (2, 0)):
    print(f"{u}->{v}", "no" if matrix[u][v] is None else "yes")

both_ways = adjacency_list(4, edges, directed=False)
print("degree", *(len(neighbors) for neighbors in both_ways))
```

```java
import java.util.ArrayList;
import java.util.List;

public class Main {
    record Edge(int from, int to, int weight) {}

    record Arc(int to, int weight) {}

    static List<List<Arc>> adjacencyList(int n, List<Edge> edges, boolean directed) {
        var graph = new ArrayList<List<Arc>>();
        for (int u = 0; u < n; u++) graph.add(new ArrayList<>());
        for (Edge e : edges) {
            graph.get(e.from()).add(new Arc(e.to(), e.weight()));
            if (!directed && e.from() != e.to()) graph.get(e.to()).add(new Arc(e.from(), e.weight()));
        }
        return graph;
    }

    static Integer[][] adjacencyMatrix(int n, List<Edge> edges, boolean directed) {
        var matrix = new Integer[n][n]; // null means "no edge", so 0 can be a weight
        for (Edge e : edges) {
            matrix[e.from()][e.to()] = e.weight();
            if (!directed) matrix[e.to()][e.from()] = e.weight();
        }
        return matrix;
    }

    static int[] inDegrees(List<List<Arc>> graph) {
        var degrees = new int[graph.size()];
        for (var neighbors : graph) {
            for (Arc arc : neighbors) degrees[arc.to()]++;
        }
        return degrees;
    }

    public static void main(String[] args) {
        var edges = List.of(new Edge(0, 1, 5), new Edge(0, 2, 2), new Edge(2, 1, 1), new Edge(1, 3, 4));
        var graph = adjacencyList(4, edges, true);
        for (int u = 0; u < graph.size(); u++) {
            var line = new StringBuilder(u + ":");
            for (Arc arc : graph.get(u)) line.append(" " + arc.to() + "(" + arc.weight() + ")");
            System.out.println(line);
        }
        var in = new StringBuilder("in");
        for (int degree : inDegrees(graph)) in.append(" " + degree);
        System.out.println(in);
        var out = new StringBuilder("out");
        for (var neighbors : graph) out.append(" " + neighbors.size());
        System.out.println(out);

        var matrix = adjacencyMatrix(4, edges, true);
        for (int[] pair : new int[][] {{0, 2}, {2, 0}}) {
            System.out.println(pair[0] + "->" + pair[1] + " " + (matrix[pair[0]][pair[1]] == null ? "no" : "yes"));
        }

        var degrees = new StringBuilder("degree");
        for (var neighbors : adjacencyList(4, edges, false)) degrees.append(" " + neighbors.size());
        System.out.println(degrees);
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <optional>
#include <string>
#include <utility>
#include <vector>

struct Edge {
    int from;
    int to;
    int weight;
};

using AdjacencyList = std::vector<std::vector<std::pair<int, int>>>;  // (neighbor, weight)
using Matrix = std::vector<std::vector<std::optional<int>>>;          // empty means "no edge"

AdjacencyList adjacency_list(int n, const std::vector<Edge>& edges, bool directed) {
    AdjacencyList graph(n);
    for (auto [u, v, weight] : edges) {
        graph[u].emplace_back(v, weight);
        if (!directed && u != v) graph[v].emplace_back(u, weight);
    }
    return graph;
}

Matrix adjacency_matrix(int n, const std::vector<Edge>& edges, bool directed) {
    Matrix matrix(n, std::vector<std::optional<int>>(n));
    for (auto [u, v, weight] : edges) {
        matrix[u][v] = weight;
        if (!directed) matrix[v][u] = weight;
    }
    return matrix;
}

std::vector<int> in_degrees(const AdjacencyList& graph) {
    std::vector<int> degrees(graph.size());
    for (const auto& neighbors : graph) {
        for (auto [v, weight] : neighbors) ++degrees[v];
    }
    return degrees;
}

int main() {
    const std::vector<Edge> edges = {{0, 1, 5}, {0, 2, 2}, {2, 1, 1}, {1, 3, 4}};
    auto graph = adjacency_list(4, edges, true);
    for (std::size_t u = 0; u < graph.size(); ++u) {
        std::cout << u << ":";
        for (auto [v, weight] : graph[u]) std::cout << " " << v << "(" << weight << ")";
        std::cout << "\n";
    }
    std::cout << "in";
    for (int degree : in_degrees(graph)) std::cout << " " << degree;
    std::cout << "\nout";
    for (const auto& neighbors : graph) std::cout << " " << neighbors.size();
    std::cout << "\n";

    auto matrix = adjacency_matrix(4, edges, true);
    for (auto [u, v] : {std::pair{0, 2}, std::pair{2, 0}}) {
        std::cout << u << "->" << v << " " << (matrix[u][v] ? "yes" : "no") << "\n";
    }

    std::cout << "degree";
    for (const auto& neighbors : adjacency_list(4, edges, false)) std::cout << " " << neighbors.size();
    std::cout << "\n";
}
```

```typescript
type Edge = [from: number, to: number, weight: number];
type AdjacencyList = [to: number, weight: number][][];

function adjacencyList(n: number, edges: Edge[], directed: boolean): AdjacencyList {
  const graph: AdjacencyList = Array.from({ length: n }, () => []);
  for (const [u, v, weight] of edges) {
    graph[u].push([v, weight]);
    if (!directed && u !== v) graph[v].push([u, weight]);
  }
  return graph;
}

function adjacencyMatrix(n: number, edges: Edge[], directed: boolean): (number | null)[][] {
  // null means "no edge", so 0 can be a weight.
  const matrix = Array.from({ length: n }, () => new Array<number | null>(n).fill(null));
  for (const [u, v, weight] of edges) {
    matrix[u][v] = weight;
    if (!directed) matrix[v][u] = weight;
  }
  return matrix;
}

function inDegrees(graph: AdjacencyList): number[] {
  const degrees = new Array<number>(graph.length).fill(0);
  for (const neighbors of graph) {
    for (const [v] of neighbors) degrees[v]++;
  }
  return degrees;
}

const edges: Edge[] = [[0, 1, 5], [0, 2, 2], [2, 1, 1], [1, 3, 4]];
const graph = adjacencyList(4, edges, true);
graph.forEach((neighbors, u) => {
  console.log(`${u}:` + neighbors.map(([v, weight]) => ` ${v}(${weight})`).join(""));
});
console.log(`in ${inDegrees(graph).join(" ")}`);
console.log(`out ${graph.map((neighbors) => neighbors.length).join(" ")}`);

const matrix = adjacencyMatrix(4, edges, true);
for (const [u, v] of [[0, 2], [2, 0]]) {
  console.log(`${u}->${v} ${matrix[u][v] === null ? "no" : "yes"}`);
}

console.log(`degree ${adjacencyList(4, edges, false).map((neighbors) => neighbors.length).join(" ")}`);
```

All four print:

```text
0: 1(5) 2(2)
1: 3(4)
2: 1(1)
3:
in 0 2 1 1
out 2 1 1 0
0->2 yes
2->0 no
degree 2 3 2 1
```

The builders expect vertex numbers from 0 to V - 1. If your vertices are names, map each name to a number, or use a hash map from name to neighbor list. The matrix holds one value per pair, so a repeated edge overwrites the earlier one, while the list keeps both. The builder lists an undirected self-loop once, although it adds 2 to the degree of its vertex.

## Complexity

| | Adjacency list | Adjacency matrix | Edge list |
|---|---|---|---|
| Space | O(V + E) | O(V²) | O(E), plus V as a number |
| Build from the edges | O(V + E) | O(V² + E) | O(E) |
| Add an edge | O(1) amortized | O(1) | O(1) amortized |
| Is there an edge u to v? | O(deg(u)) | O(1) | O(E) |
| Visit the neighbors of u | O(deg(u)) | O(V) | O(E) |
| Visit all edges | O(V + E) | O(V²) | O(E) |
| Remove an edge u to v (directed) | O(deg(u)) | O(1) | O(E) |

Here deg(u) is the number of entries in u's list.

**Why the list costs V + E.** There is one list per vertex, even an empty one, and one entry per directed edge or two per undirected edge.

**Why the matrix costs V².** It reserves a cell for every pair, whether or not the edge exists. With 100,000 vertices that is 10^10 cells, which is over a gigabyte even at one bit per cell. For a few hundred vertices, the matrix is small and convenient.

This difference reaches the algorithms. BFS takes O(V + E) on a list and O(V²) on a matrix, because finding each vertex's neighbors means scanning a whole row.

## Common mistakes

- **Adding only one direction** of an undirected edge.
- **Forgetting isolated vertices,** which appear in no edge.
- **Using 0 for "no edge"** when 0 can be a weight.
- **Mixing up vertex numbering.** Input often starts at 1 while arrays start at 0.
- **Assuming the graph is connected.** To visit everything, start a traversal from each vertex that is still unvisited.
- **Assuming no self-loops or repeated edges.** Ask. They change degree counts and cycle checks.

Test with one vertex and no edges, two separate parts, and a cycle.

## When to use it

Use an adjacency list by default. It fits sparse graphs and suits traversals. Use a matrix for dense or small graphs, or when you need constant-time edge tests. Floyd-Warshall, for shortest paths between all pairs, uses a V by V table in any case, because it keeps a distance for every pair. Use an edge list when you only process edges one by one or in sorted order.

If every item except one root has exactly one parent, and there are no cycles, a tree is enough. If you only ask whether two items are in the same group as edges arrive, union-find does it without storing the graph.
