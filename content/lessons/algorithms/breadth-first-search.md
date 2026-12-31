---
id: lesson-047
slug: breadth-first-search
title: Breadth-first search
section: algorithms
order: 8
summary: Visit a graph in rings of equal distance to find shortest paths by steps, from one source or many, on graphs and grids.
minutes: 8
has_code: true
visualization: breadth-first-search
related_lessons: [queues, depth-first-search, shortest-paths, deques]
related_problems: [camp-in-the-cave, larger-than-parent, chalk-and-clay, marble-run-guarantee]
rapid_fire_topics: [graphs, stacks-and-queues]
self_check:
  - question: Why should you mark a node as visited when you add it to the queue, not when you remove it?
    answer: Otherwise several neighbors can add the same node before it is removed. The queue can then hold up to one entry per edge, and the copies must be detected and skipped later.
  - question: Why does breadth-first search find shortest paths when every edge has the same positive cost, but not when costs differ?
    answer: It reaches nodes in order of the number of edges. With different costs, a path with more edges can be cheaper than one with fewer.
  - question: How do you find, for every cell, the distance to the nearest of many sources in one pass?
    answer: Put all sources in the queue at distance 0 before the search starts. The cost stays that of a single search.
  - question: What are the time and space costs on a grid with R rows and C columns?
    answer: O(RC) time and space. There are RC cells, each has at most four neighbors, and each cell enters the queue at most once.
---

**Breadth-first search** (BFS) explores a graph in rings: first the start, then everything one edge away, then everything two edges away.

Interviewers ask about it because it finds shortest paths when every step has the same positive cost, and because many puzzles about grids and states are graphs in disguise.

## Intuition

Someone in a hedge maze wants the nearest drinking fountain. Imagine water starting to flow from every fountain at once, one square per second, along the paths. The second at which the water reaches a square is its distance to the nearest fountain.

## How it works

Keep a **queue**, which returns items in the order they arrived, and a record of the nodes already seen.

1. Put the start in the queue with distance 0.
2. Remove the front node.
3. For each neighbor not yet seen, mark it, give it a distance one larger and add it at the back.
4. Repeat until the queue is empty.

```text
A - B - D      queue     distances set
|              [A]       A 0
C - E          [B C]     B 1, C 1
               [C D]     D 2
               [D E]     E 2
```

At any moment the queue holds nodes of at most two distances, d followed by d + 1. So nodes leave in order of distance, and the first time you reach a node is along a shortest path. To recover the path, remember for each node the neighbor that discovered it, and walk those links back.

### Mark when you add

Mark a node as seen at the moment you add it. If you wait until you remove it, every earlier neighbor that looks at it adds another copy. With a check on removal the distances stay right, but the queue can grow to the number of edges. With no check at all, the search repeats work and never ends on a graph with a cycle.

### Grids

A grid is a graph whose nodes are cells and whose edges join neighbors. You don't build an adjacency list: compute the up to four neighbors when you need them, and skip those off the board or in a wall. Eight-way movement only changes the list of offsets.

The same trick works for puzzles. A **state**, such as a lock's dial positions, is a node, and a legal move is an edge.

### Several sources

Put every source in the queue at distance 0 before the loop starts. This is the same as searching from one imaginary node joined to every source. It costs one search, not one per source.

### Levels and cycles

To process a whole level at once, read the queue's length, then remove exactly that many nodes. Tree level order is BFS from the root.

In an undirected graph, meeting an already seen neighbor over an edge other than the one you came by means there is a cycle. A directed graph needs a different test: two routes to one node are not a cycle. [Topological sort](/learn/topological-sort) with in-degrees detects directed cycles with a queue.

## Code

The program reads a maze in which `#` is hedge and `F` is a fountain. It prints every square's distance to the nearest fountain, then searches an open 5 by 8 lawn from one corner to compare how many entries each marking rule puts in the queue.

```python
from collections import deque


def neighbors(maze, r, c):
    """The open squares next to (r, c), which lies inside the maze."""
    for nr, nc in ((r - 1, c), (r + 1, c), (r, c - 1), (r, c + 1)):
        if 0 <= nr < len(maze) and 0 <= nc < len(maze[0]) and maze[nr][nc] != "#":
            yield nr, nc


def distances(maze, sources):
    """maze has at least one row, all equally long. Sources are open squares inside it."""
    dist = [[-1] * len(maze[0]) for _ in maze]
    for r, c in sources:
        dist[r][c] = 0
    queue = deque(sources)
    while queue:
        r, c = queue.popleft()
        for nr, nc in neighbors(maze, r, c):
            if dist[nr][nc] == -1:  # mark when adding
                dist[nr][nc] = dist[r][c] + 1
                queue.append((nr, nc))
    return dist


def pushes_when_marking_late(maze, start):
    """start is an open square inside the maze."""
    seen, queue, pushes = set(), deque([start]), 1
    while queue:
        cell = queue.popleft()
        if cell in seen:
            continue
        seen.add(cell)  # mark when removing
        for other in neighbors(maze, *cell):
            if other not in seen:
                queue.append(other)
                pushes += 1
    return pushes


maze = ["F..#...", ".#...#.", ".#.###.", "#..#..F", ".#.#.#."]
fountains = [(r, c) for r, row in enumerate(maze) for c, ch in enumerate(row) if ch == "F"]
for row, line in zip(maze, distances(maze, fountains)):
    print(" ".join("#" if ch == "#" else "?" if d == -1 else str(d) for ch, d in zip(row, line)))
lawn = ["." * 8] * 5
reached = sum(d >= 0 for line in distances(lawn, [(0, 0)]) for d in line)
print("entries when marking on add:", reached)
print("entries when marking on removal:", pushes_when_marking_late(lawn, (0, 0)))
```

```java
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;

public class Main {
    static final int[][] STEPS = {{-1, 0}, {1, 0}, {0, -1}, {0, 1}};

    /** The open squares next to (r, c), which lies inside the maze. */
    static List<int[]> neighbors(String[] maze, int r, int c) {
        var result = new ArrayList<int[]>();
        for (int[] step : STEPS) {
            int nr = r + step[0], nc = c + step[1];
            if (nr >= 0 && nr < maze.length && nc >= 0 && nc < maze[0].length() && maze[nr].charAt(nc) != '#')
                result.add(new int[] {nr, nc});
        }
        return result;
    }

    /** maze has at least one row, all equally long. Sources are open squares inside it. */
    static int[][] distances(String[] maze, List<int[]> sources) {
        int[][] dist = new int[maze.length][maze[0].length()];
        for (int[] row : dist) java.util.Arrays.fill(row, -1);
        var queue = new ArrayDeque<int[]>();
        for (int[] s : sources) {
            dist[s[0]][s[1]] = 0;
            queue.add(s);
        }
        while (!queue.isEmpty()) {
            int[] cell = queue.remove();
            for (int[] next : neighbors(maze, cell[0], cell[1])) {
                if (dist[next[0]][next[1]] == -1) { // mark when adding
                    dist[next[0]][next[1]] = dist[cell[0]][cell[1]] + 1;
                    queue.add(next);
                }
            }
        }
        return dist;
    }

    /** start is an open square inside the maze. */
    static int pushesWhenMarkingLate(String[] maze, int[] start) {
        boolean[][] seen = new boolean[maze.length][maze[0].length()];
        var queue = new ArrayDeque<int[]>();
        queue.add(start);
        int pushes = 1;
        while (!queue.isEmpty()) {
            int[] cell = queue.remove();
            if (seen[cell[0]][cell[1]]) continue;
            seen[cell[0]][cell[1]] = true; // mark when removing
            for (int[] next : neighbors(maze, cell[0], cell[1])) {
                if (!seen[next[0]][next[1]]) {
                    queue.add(next);
                    pushes++;
                }
            }
        }
        return pushes;
    }

    public static void main(String[] args) {
        String[] maze = {"F..#...", ".#...#.", ".#.###.", "#..#..F", ".#.#.#."};
        var fountains = new ArrayList<int[]>();
        for (int r = 0; r < maze.length; r++)
            for (int c = 0; c < maze[r].length(); c++)
                if (maze[r].charAt(c) == 'F') fountains.add(new int[] {r, c});
        int[][] dist = distances(maze, fountains);
        for (int r = 0; r < maze.length; r++) {
            var line = new java.util.StringJoiner(" ");
            for (int c = 0; c < maze[r].length(); c++) {
                if (maze[r].charAt(c) == '#') line.add("#");
                else line.add(dist[r][c] == -1 ? "?" : String.valueOf(dist[r][c]));
            }
            System.out.println(line);
        }
        String[] lawn = new String[5];
        java.util.Arrays.fill(lawn, ".".repeat(8));
        int reached = 0;
        for (int[] row : distances(lawn, List.of(new int[] {0, 0})))
            for (int d : row)
                if (d >= 0) reached++;
        System.out.println("entries when marking on add: " + reached);
        System.out.println("entries when marking on removal: " + pushesWhenMarkingLate(lawn, new int[] {0, 0}));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <queue>
#include <set>
#include <string>
#include <utility>
#include <vector>

using Maze = std::vector<std::string>;
using Cell = std::pair<int, int>;

// The open squares next to cell, which lies inside the maze.
std::vector<Cell> neighbors(const Maze& maze, Cell cell) {
    std::vector<Cell> result;
    for (auto [dr, dc] : {Cell{-1, 0}, Cell{1, 0}, Cell{0, -1}, Cell{0, 1}}) {
        int r = cell.first + dr, c = cell.second + dc;
        if (r >= 0 && r < std::ssize(maze) && c >= 0 && c < std::ssize(maze[0]) && maze[r][c] != '#')
            result.push_back({r, c});
    }
    return result;
}

// maze has at least one row, all equally long. Sources are open squares inside it.
std::vector<std::vector<int>> distances(const Maze& maze, const std::vector<Cell>& sources) {
    std::vector<std::vector<int>> dist(maze.size(), std::vector<int>(maze[0].size(), -1));
    std::queue<Cell> queue;
    for (auto [r, c] : sources) {
        dist[r][c] = 0;
        queue.push({r, c});
    }
    while (!queue.empty()) {
        auto [r, c] = queue.front();
        queue.pop();
        for (auto [nr, nc] : neighbors(maze, {r, c})) {
            if (dist[nr][nc] == -1) {  // mark when adding
                dist[nr][nc] = dist[r][c] + 1;
                queue.push({nr, nc});
            }
        }
    }
    return dist;
}

// start is an open square inside the maze.
int pushes_when_marking_late(const Maze& maze, Cell start) {
    std::set<Cell> seen;
    std::queue<Cell> queue;
    queue.push(start);
    int pushes = 1;
    while (!queue.empty()) {
        Cell cell = queue.front();
        queue.pop();
        if (!seen.insert(cell).second) continue;  // mark when removing
        for (Cell next : neighbors(maze, cell)) {
            if (!seen.contains(next)) {
                queue.push(next);
                ++pushes;
            }
        }
    }
    return pushes;
}

int main() {
    Maze maze{"F..#...", ".#...#.", ".#.###.", "#..#..F", ".#.#.#."};
    std::vector<Cell> fountains;
    for (int r = 0; r < std::ssize(maze); ++r)
        for (int c = 0; c < std::ssize(maze[r]); ++c)
            if (maze[r][c] == 'F') fountains.push_back({r, c});
    auto dist = distances(maze, fountains);
    for (std::size_t r = 0; r < maze.size(); ++r) {
        for (std::size_t c = 0; c < maze[r].size(); ++c) {
            std::cout << (c ? " " : "");
            if (maze[r][c] == '#') std::cout << '#';
            else if (dist[r][c] == -1) std::cout << '?';
            else std::cout << dist[r][c];
        }
        std::cout << "\n";
    }
    Maze lawn(5, std::string(8, '.'));
    int reached = 0;
    for (const auto& row : distances(lawn, {{0, 0}}))
        for (int d : row)
            if (d >= 0) ++reached;
    std::cout << "entries when marking on add: " << reached << "\n";
    std::cout << "entries when marking on removal: " << pushes_when_marking_late(lawn, {0, 0}) << "\n";
}
```

```typescript
type Cell = [r: number, c: number];

/** The open squares next to (r, c), which lies inside the maze. */
function neighbors(maze: string[], [r, c]: Cell): Cell[] {
  const around: Cell[] = [[r - 1, c], [r + 1, c], [r, c - 1], [r, c + 1]];
  return around.filter(
    ([nr, nc]) => nr >= 0 && nr < maze.length && nc >= 0 && nc < maze[0]!.length && maze[nr]![nc] !== "#",
  );
}

/** maze has at least one row, all equally long. Sources are open squares inside it. */
function distances(maze: string[], sources: Cell[]): number[][] {
  const dist = maze.map((row) => Array<number>(row.length).fill(-1));
  for (const [r, c] of sources) dist[r]![c] = 0;
  const queue = [...sources];
  for (let head = 0; head < queue.length; head++) {
    const [r, c] = queue[head]!;
    for (const [nr, nc] of neighbors(maze, [r, c])) {
      if (dist[nr]![nc] === -1) {
        // mark when adding
        dist[nr]![nc] = dist[r]![c]! + 1;
        queue.push([nr, nc]);
      }
    }
  }
  return dist;
}

/** start is an open square inside the maze. */
function pushesWhenMarkingLate(maze: string[], start: Cell): number {
  const seen = new Set<string>();
  const queue: Cell[] = [start];
  for (let head = 0; head < queue.length; head++) {
    const cell = queue[head]!;
    if (seen.has(cell.join())) continue;
    seen.add(cell.join()); // mark when removing
    for (const next of neighbors(maze, cell)) {
      if (!seen.has(next.join())) queue.push(next);
    }
  }
  return queue.length;
}

const maze = ["F..#...", ".#...#.", ".#.###.", "#..#..F", ".#.#.#."];
const fountains: Cell[] = [];
maze.forEach((row, r) => [...row].forEach((ch, c) => ch === "F" && fountains.push([r, c])));
distances(maze, fountains).forEach((line, r) => {
  console.log(line.map((d, c) => (maze[r]![c] === "#" ? "#" : d === -1 ? "?" : String(d))).join(" "));
});
const lawn = Array<string>(5).fill(".".repeat(8));
const reached = distances(lawn, [[0, 0]]).flat().filter((d) => d >= 0).length;
console.log(`entries when marking on add: ${reached}`);
console.log(`entries when marking on removal: ${pushesWhenMarkingLate(lawn, [0, 0])}`);
```

All four print:

```text
0 1 2 # 5 4 3
1 # 3 4 5 # 2
2 # 4 # # # 1
# 6 5 # 2 1 0
? # 6 # 3 # 1
entries when marking on add: 40
entries when marking on removal: 68
```

A `?` is a square from which no fountain can be reached. The lawn has 40 squares, so marking late stored many extra copies.

## Complexity

With V nodes and E edges in adjacency lists:

- **Time:** O(V + E). Each node is removed once, and its edge list is read once. An undirected edge is read from both ends.
- **Space:** O(V) for the queue and the record of seen nodes, apart from the graph itself.
- **Grid of R × C cells:** O(RC) for both.

With an adjacency matrix, finding the neighbors of one node costs O(V), so the search costs O(V²). The TypeScript queue is an array read with a head index, because `shift` can move every remaining element. That keeps removed entries until the function returns.

## Common mistakes

- **Marking late,** as measured above.
- **Forgetting to mark the sources,** so a neighbor adds a source again with a wrong distance.
- **Using a stack** by popping from the wrong end. The result is a [depth-first](/learn/depth-first-search) kind of order, and the distances are no longer shortest.
- **Running one search per source** when a single multi-source search answers the question.
- **Dropping the lower bounds check.** In Python a negative index silently wraps around to the other side of the grid.

## When to use it

Use BFS for the fewest steps, moves or transformations, for level-by-level processing and for "nearest of many". It visits only what is reachable from the sources, so restart it from unseen nodes to count components.

Choose Dijkstra's algorithm when edges have different non-negative costs, as in [shortest paths](/learn/shortest-paths). If costs are only 0 or 1, a [deque](/learn/deques) suffices. If you only need reachability, depth-first search does the job too. BFS holds a whole frontier, which in a wide graph can be most of the nodes.
