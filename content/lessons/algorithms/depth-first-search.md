---
id: lesson-048
slug: depth-first-search
title: Depth-first search
section: algorithms
order: 9
summary: Follow one path as far as it goes, then back up, and use entry times, exit times and node states to answer structural questions.
minutes: 8
has_code: true
visualization: depth-first-search
related_lessons: [breadth-first-search, recursion, stacks, topological-sort]
related_problems: [ridge-walk, chalk-and-clay]
rapid_fire_topics: [graphs, trees]
self_check:
  - question: In a directed graph, why isn't meeting a visited node enough to report a cycle?
    answer: The node may be finished, reached earlier by another route. Only an edge to a node that is still on the current path closes a cycle.
  - question: How do entry and exit times tell you whether u is an ancestor of v in the search tree?
    answer: u is an ancestor of v exactly when u was entered no later than v and left no earlier. The test takes constant time after one traversal.
  - question: In an undirected graph with possible parallel edges, why remember the edge you came by rather than the parent node?
    answer: Two parallel edges between the same nodes form a cycle. Skipping every edge to the parent would hide the second one.
  - question: Why might a recursive depth-first search fail on a long chain of nodes?
    answer: Each node on the path adds a stack frame. About a thousand nodes already exceed CPython's default recursion limit, and Java's limit depends on the thread's stack size, so use an explicit stack.
---

**Depth-first search** (DFS) follows edges from the start as far as it can, then backs up to the last node that still has an untried edge.

Interviewers ask about it because it is the base of many graph and tree answers: components, cycles, ordering and backtracking.

## Intuition

A surveyor maps a river system by canoe, starting at the mouth. At each fork she takes a branch she hasn't tried and keeps paddling until the water gives out. Then she drifts back to the last fork that still has an untried branch. Her list of the forks between the mouth and the canoe grows as she goes up and shrinks as she comes back.

## How it works

The recursive form is three lines: mark the node, then call the search on each neighbor that isn't marked. The call stack plays the part of her list of forks.

### Three states

It helps to give each node a state:

- **New:** not seen yet.
- **Active:** entered, and still on the current path.
- **Done:** all its edges are handled.

### Entry and exit times

Keep a clock. Note the time when you enter a node and when you leave it. The intervals of two nodes are either nested or separate, never partly overlapping. So in the search tree, u is an ancestor of v (or v itself) exactly when `enter[u] <= enter[v]` and `exit[v] <= exit[u]`.

For a river system, search upstream from the mouth. "Does water from spring X pass junction Y?" asks whether Y is an ancestor of X, and takes constant time after one traversal. The entry order is a **preorder** and the exit order a **postorder**.

### Cycles

In a **directed** graph, there is a cycle exactly when the search finds an edge to an *active* node. That edge closes the current path into a loop. An edge to a done node is harmless.

In an **undirected** graph, every edge can be walked back, so ignore the edge you arrived by. Any other edge to a seen node means a cycle. Ignore the edge itself, identified by its number, not every edge to the parent: two pipes between the same two tanks form a loop.

Both checks must start a new search from every node that is still new, or they miss separate parts.

### Marking and the explicit stack

Recursion is limited. CPython's default limit is 1,000 nested calls, and Java throws `StackOverflowError` when a thread's stack runs out. For long paths, keep your own stack.

Where you mark matters. A common shortcut marks a neighbor when you push it. It visits every reachable node, but not in depth-first order. Take the edges A-B, A-C, A-D and B-D. The shortcut pushes B, C and D from A, then visits D, C and B. A depth-first search that goes from A to D must visit B next, so its only order with that start is A, D, B, C. With the shortcut, ancestor tests give wrong answers, and so can the check for directed cycles.

The faithful version keeps, for each node on the stack, the position of its next untried edge. A node is entered when first pushed, and left when its edges run out.

### Grids

On a grid, DFS from each unvisited land or water cell labels one connected region, often called a **flood fill**. Mark a cell before exploring from it, or two neighbors call each other forever. Starting from several sources at once gives reachability from any of them. It doesn't give nearest distances: use [breadth-first search](/learn/breadth-first-search) for those.

## Code

The program searches a river system for entry and exit times, then checks two networks for cycles: one-way canals and two-way pipes. All three use an explicit stack.

```python
def times(children, root):
    """children describes a tree, and 0 <= root < len(children)."""
    enter, leave, clock = [0] * len(children), [0] * len(children), 0
    stack = [(root, False)]
    while stack:
        node, leaving = stack.pop()
        if leaving:
            leave[node] = clock
        else:
            enter[node] = clock
            stack.append((node, True))
            stack.extend((child, False) for child in reversed(children[node]))
        clock += 1
    return enter, leave


def directed_cycle(n, edges):
    """n >= 0, and every edge joins two of the nodes 0 to n - 1."""
    graph = [[] for _ in range(n)]
    for a, b in edges:
        graph[a].append(b)
    state = [0] * n  # 0 new, 1 active, 2 done
    for start in range(n):
        if state[start]:
            continue
        state[start] = 1
        stack = [(start, iter(graph[start]))]
        while stack:
            node, rest = stack[-1]
            other = next(rest, None)
            if other is None:
                state[node] = 2
                stack.pop()
            elif state[other] == 1:
                return True
            elif state[other] == 0:
                state[other] = 1
                stack.append((other, iter(graph[other])))
    return False


def undirected_cycle(n, edges):
    """n >= 0, and every edge joins two of the nodes 0 to n - 1."""
    graph = [[] for _ in range(n)]
    for number, (a, b) in enumerate(edges):
        graph[a].append((b, number))
        graph[b].append((a, number))
    seen = [False] * n
    for start in range(n):
        if seen[start]:
            continue
        seen[start] = True
        stack = [(start, -1, iter(graph[start]))]
        while stack:
            node, came_by, rest = stack[-1]
            step = next(rest, None)
            if step is None:
                stack.pop()
                continue
            other, number = step
            if number == came_by:
                continue
            if seen[other]:
                return True
            seen[other] = True
            stack.append((other, number, iter(graph[other])))
    return False


# 0 is the river mouth. Each list holds the places directly upstream.
river = [[1, 2], [3, 4], [5], [], [6], [], []]
enter, leave = times(river, 0)
print("enter:", *enter)
print("exit: ", *leave)
for spring, junction in ((6, 1), (5, 1)):
    passes = enter[junction] <= enter[spring] and leave[spring] <= leave[junction]
    print(f"water from {spring} passes {junction}: {'yes' if passes else 'no'}")
canals = [(0, 1), (0, 2), (1, 3), (2, 3)]
print("canals:", "cycle" if directed_cycle(4, canals) else "no cycle")
print("with a return canal:", "cycle" if directed_cycle(4, canals + [(3, 0)]) else "no cycle")
pipes = [(0, 1), (1, 2), (1, 3)]
print("pipes:", "cycle" if undirected_cycle(4, pipes) else "no cycle")
print("with a second pipe 1-3:", "cycle" if undirected_cycle(4, pipes + [(3, 1)]) else "no cycle")
```

```java
import java.util.ArrayList;
import java.util.List;

public class Main {
    /** children describes a tree, and 0 <= root < children.length. */
    static int[][] times(int[][] children, int root) {
        int[] enter = new int[children.length], leave = new int[children.length];
        int[] next = new int[children.length], stack = new int[children.length];
        int size = 0, clock = 0;
        stack[size++] = root;
        enter[root] = clock++;
        while (size > 0) {
            int node = stack[size - 1];
            if (next[node] < children[node].length) {
                int child = children[node][next[node]++];
                enter[child] = clock++;
                stack[size++] = child;
            } else {
                leave[node] = clock++;
                size--;
            }
        }
        return new int[][] {enter, leave};
    }

    /** n >= 0, and every edge joins two of the nodes 0 to n - 1. */
    static boolean directedCycle(int n, int[][] edges) {
        List<List<Integer>> graph = new ArrayList<>();
        for (int i = 0; i < n; i++) graph.add(new ArrayList<>());
        for (int[] e : edges) graph.get(e[0]).add(e[1]);
        int[] state = new int[n], next = new int[n], stack = new int[n]; // state: 0 new, 1 active, 2 done
        for (int start = 0; start < n; start++) {
            if (state[start] != 0) continue;
            int size = 0;
            state[start] = 1;
            stack[size++] = start;
            while (size > 0) {
                int node = stack[size - 1];
                if (next[node] == graph.get(node).size()) {
                    state[node] = 2;
                    size--;
                    continue;
                }
                int other = graph.get(node).get(next[node]++);
                if (state[other] == 1) return true;
                if (state[other] == 0) {
                    state[other] = 1;
                    stack[size++] = other;
                }
            }
        }
        return false;
    }

    /** n >= 0, and every edge joins two of the nodes 0 to n - 1. */
    static boolean undirectedCycle(int n, int[][] edges) {
        List<List<int[]>> graph = new ArrayList<>();
        for (int i = 0; i < n; i++) graph.add(new ArrayList<>());
        for (int i = 0; i < edges.length; i++) {
            graph.get(edges[i][0]).add(new int[] {edges[i][1], i});
            graph.get(edges[i][1]).add(new int[] {edges[i][0], i});
        }
        boolean[] seen = new boolean[n];
        int[] next = new int[n], stack = new int[n], cameBy = new int[n];
        for (int start = 0; start < n; start++) {
            if (seen[start]) continue;
            int size = 0;
            seen[start] = true;
            cameBy[start] = -1;
            stack[size++] = start;
            while (size > 0) {
                int node = stack[size - 1];
                if (next[node] == graph.get(node).size()) {
                    size--;
                    continue;
                }
                int[] step = graph.get(node).get(next[node]++);
                if (step[1] == cameBy[node]) continue;
                if (seen[step[0]]) return true;
                seen[step[0]] = true;
                cameBy[step[0]] = step[1];
                stack[size++] = step[0];
            }
        }
        return false;
    }

    static String join(String label, int[] values) {
        var line = new StringBuilder(label);
        for (int value : values) line.append(' ').append(value);
        return line.toString();
    }

    static String word(boolean cycle) {
        return cycle ? "cycle" : "no cycle";
    }

    public static void main(String[] args) {
        // 0 is the river mouth. Each row holds the places directly upstream.
        int[][] river = {{1, 2}, {3, 4}, {5}, {}, {6}, {}, {}};
        int[][] t = times(river, 0);
        System.out.println(join("enter:", t[0]));
        System.out.println(join("exit: ", t[1]));
        for (int[] query : new int[][] {{6, 1}, {5, 1}}) {
            int spring = query[0], junction = query[1];
            boolean passes = t[0][junction] <= t[0][spring] && t[1][spring] <= t[1][junction];
            System.out.println("water from " + spring + " passes " + junction + ": " + (passes ? "yes" : "no"));
        }
        int[][] canals = {{0, 1}, {0, 2}, {1, 3}, {2, 3}};
        System.out.println("canals: " + word(directedCycle(4, canals)));
        int[][] returning = {{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 0}};
        System.out.println("with a return canal: " + word(directedCycle(4, returning)));
        int[][] pipes = {{0, 1}, {1, 2}, {1, 3}};
        System.out.println("pipes: " + word(undirectedCycle(4, pipes)));
        int[][] doubled = {{0, 1}, {1, 2}, {1, 3}, {3, 1}};
        System.out.println("with a second pipe 1-3: " + word(undirectedCycle(4, doubled)));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

using Edges = std::vector<std::pair<int, int>>;

// children describes a tree, and 0 <= root < children.size().
std::pair<std::vector<int>, std::vector<int>> times(const std::vector<std::vector<int>>& children, int root) {
    std::vector<int> enter(children.size()), leave(children.size()), stack{root};
    std::vector<std::size_t> next(children.size());
    int clock = 0;
    enter[root] = clock++;
    while (!stack.empty()) {
        int node = stack.back();
        if (next[node] < children[node].size()) {
            int child = children[node][next[node]++];
            enter[child] = clock++;
            stack.push_back(child);
        } else {
            leave[node] = clock++;
            stack.pop_back();
        }
    }
    return {enter, leave};
}

// n >= 0, and every edge joins two of the nodes 0 to n - 1.
bool directed_cycle(int n, const Edges& edges) {
    std::vector<std::vector<int>> graph(n);
    for (auto [a, b] : edges) graph[a].push_back(b);
    std::vector<int> state(n), stack;  // state: 0 new, 1 active, 2 done
    std::vector<std::size_t> next(n);
    for (int start = 0; start < n; ++start) {
        if (state[start]) continue;
        state[start] = 1;
        stack.push_back(start);
        while (!stack.empty()) {
            int node = stack.back();
            if (next[node] == graph[node].size()) {
                state[node] = 2;
                stack.pop_back();
                continue;
            }
            int other = graph[node][next[node]++];
            if (state[other] == 1) return true;
            if (state[other] == 0) {
                state[other] = 1;
                stack.push_back(other);
            }
        }
    }
    return false;
}

// n >= 0, and every edge joins two of the nodes 0 to n - 1.
bool undirected_cycle(int n, const Edges& edges) {
    std::vector<Edges> graph(n);  // pairs of neighbor and edge number
    for (int i = 0; i < std::ssize(edges); ++i) {
        auto [a, b] = edges[i];
        graph[a].push_back({b, i});
        graph[b].push_back({a, i});
    }
    std::vector<bool> seen(n);
    std::vector<std::size_t> next(n);
    std::vector<int> came_by(n, -1), stack;
    for (int start = 0; start < n; ++start) {
        if (seen[start]) continue;
        seen[start] = true;
        stack.push_back(start);
        while (!stack.empty()) {
            int node = stack.back();
            if (next[node] == graph[node].size()) {
                stack.pop_back();
                continue;
            }
            auto [other, number] = graph[node][next[node]++];
            if (number == came_by[node]) continue;
            if (seen[other]) return true;
            seen[other] = true;
            came_by[other] = number;
            stack.push_back(other);
        }
    }
    return false;
}

void show(const std::string& label, const std::vector<int>& values) {
    std::cout << label;
    for (int value : values) std::cout << ' ' << value;
    std::cout << "\n";
}

int main() {
    // 0 is the river mouth. Each list holds the places directly upstream.
    std::vector<std::vector<int>> river{{1, 2}, {3, 4}, {5}, {}, {6}, {}, {}};
    auto [enter, leave] = times(river, 0);
    show("enter:", enter);
    show("exit: ", leave);
    for (auto [spring, junction] : Edges{{6, 1}, {5, 1}}) {
        bool passes = enter[junction] <= enter[spring] && leave[spring] <= leave[junction];
        std::cout << "water from " << spring << " passes " << junction << ": " << (passes ? "yes" : "no") << "\n";
    }
    auto word = [](bool cycle) { return cycle ? "cycle" : "no cycle"; };
    Edges canals{{0, 1}, {0, 2}, {1, 3}, {2, 3}};
    std::cout << "canals: " << word(directed_cycle(4, canals)) << "\n";
    canals.push_back({3, 0});
    std::cout << "with a return canal: " << word(directed_cycle(4, canals)) << "\n";
    Edges pipes{{0, 1}, {1, 2}, {1, 3}};
    std::cout << "pipes: " << word(undirected_cycle(4, pipes)) << "\n";
    pipes.push_back({3, 1});
    std::cout << "with a second pipe 1-3: " << word(undirected_cycle(4, pipes)) << "\n";
}
```

```typescript
type Edge = [a: number, b: number];

/** children describes a tree, and 0 <= root < children.length. */
function times(children: number[][], root: number): [enter: number[], leave: number[]] {
  const enter = children.map(() => 0);
  const leave = children.map(() => 0);
  const next = children.map(() => 0);
  const stack = [root];
  let clock = 0;
  enter[root] = clock++;
  while (stack.length > 0) {
    const node = stack[stack.length - 1]!;
    if (next[node]! < children[node]!.length) {
      const child = children[node]![next[node]!++]!;
      enter[child] = clock++;
      stack.push(child);
    } else {
      leave[node] = clock++;
      stack.pop();
    }
  }
  return [enter, leave];
}

/** n >= 0, and every edge joins two of the nodes 0 to n - 1. */
function directedCycle(n: number, edges: Edge[]): boolean {
  const graph = Array.from({ length: n }, (): number[] => []);
  for (const [a, b] of edges) graph[a]!.push(b);
  const state = Array<number>(n).fill(0); // 0 new, 1 active, 2 done
  const next = Array<number>(n).fill(0);
  for (let start = 0; start < n; start++) {
    if (state[start]) continue;
    state[start] = 1;
    const stack = [start];
    while (stack.length > 0) {
      const node = stack[stack.length - 1]!;
      if (next[node] === graph[node]!.length) {
        state[node] = 2;
        stack.pop();
        continue;
      }
      const other = graph[node]![next[node]!++]!;
      if (state[other] === 1) return true;
      if (state[other] === 0) {
        state[other] = 1;
        stack.push(other);
      }
    }
  }
  return false;
}

/** n >= 0, and every edge joins two of the nodes 0 to n - 1. */
function undirectedCycle(n: number, edges: Edge[]): boolean {
  const graph = Array.from({ length: n }, (): [number, number][] => []);
  edges.forEach(([a, b], number) => {
    graph[a]!.push([b, number]);
    graph[b]!.push([a, number]);
  });
  const seen = Array<boolean>(n).fill(false);
  const next = Array<number>(n).fill(0);
  const cameBy = Array<number>(n).fill(-1);
  for (let start = 0; start < n; start++) {
    if (seen[start]) continue;
    seen[start] = true;
    const stack = [start];
    while (stack.length > 0) {
      const node = stack[stack.length - 1]!;
      if (next[node] === graph[node]!.length) {
        stack.pop();
        continue;
      }
      const [other, number] = graph[node]![next[node]!++]!;
      if (number === cameBy[node]) continue;
      if (seen[other]) return true;
      seen[other] = true;
      cameBy[other] = number;
      stack.push(other);
    }
  }
  return false;
}

// 0 is the river mouth. Each list holds the places directly upstream.
const river = [[1, 2], [3, 4], [5], [], [6], [], []];
const [enter, leave] = times(river, 0);
console.log(`enter: ${enter.join(" ")}`);
console.log(`exit:  ${leave.join(" ")}`);
for (const [spring, junction] of [[6, 1], [5, 1]] as const) {
  const passes = enter[junction]! <= enter[spring]! && leave[spring]! <= leave[junction]!;
  console.log(`water from ${spring} passes ${junction}: ${passes ? "yes" : "no"}`);
}
const word = (cycle: boolean) => (cycle ? "cycle" : "no cycle");
const canals: Edge[] = [[0, 1], [0, 2], [1, 3], [2, 3]];
console.log(`canals: ${word(directedCycle(4, canals))}`);
console.log(`with a return canal: ${word(directedCycle(4, [...canals, [3, 0]]))}`);
const pipes: Edge[] = [[0, 1], [1, 2], [1, 3]];
console.log(`pipes: ${word(undirectedCycle(4, pipes))}`);
console.log(`with a second pipe 1-3: ${word(undirectedCycle(4, [...pipes, [3, 1]]))}`);
```

All four print:

```text
enter: 0 1 9 2 4 10 5
exit:  13 8 12 3 7 11 6
water from 6 passes 1: yes
water from 5 passes 1: no
canals: no cycle
with a return canal: cycle
pipes: no cycle
with a second pipe 1-3: cycle
```

The canals fork at node 0 and join again at node 3. That is no cycle, because the second arrival at 3 finds it done.

## Complexity

With V nodes and E edges in adjacency lists:

- **Time:** O(V + E). Each node is entered and left once, and each edge is examined once from each list that holds it.
- **Space:** O(V) for states and the stack, apart from the graph. The stack holds at most one entry per node on the current path.
- **`times` in Python** pushes children in advance, so its stack can hold several siblings per level. It is still O(V) for a tree.
- **Grid of R × C cells:** O(RC) time and space. A winding region can put nearly all cells on the path.

The ancestor test is O(1) once the times exist, with O(V) memory.

## Common mistakes

- **Marking after the recursive calls.** A cycle then recurses forever.
- **Using two states for a directed graph,** which reports a cycle where two routes merely meet.
- **Unmarking on the way back** when you only need reachability. That explores every simple path, which can be exponential. Unmarking belongs to backtracking.
- **Starting once** in a graph with several components.
- **Expecting shortest paths.** The first route found can be long.

## When to use it

Use DFS for connectivity, components, cycle detection, tree questions that combine results from children, and [topological sort](/learn/topological-sort). It is also the engine of backtracking.

Choose breadth-first search for fewest steps or level order. For connectivity while edges keep arriving, a union-find structure is the better tool.
