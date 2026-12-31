---
id: lesson-021
slug: union-find
title: Union-find
section: data-structures
order: 14
summary: Track which items belong to the same group while groups merge, in almost constant amortized time.
minutes: 8
has_code: true
related_lessons: [graphs, trees, arrays, amortized-analysis]
related_problems: []
rapid_fire_topics: [graphs]
self_check:
  - question: How does union-find detect a cycle while you add the edges of an undirected graph?
    answer: If the two ends of a new edge already have the same root, they are connected by some path, so the edge closes a cycle.
  - question: With union by size and no path compression, why is a find O(log n)?
    answer: A node gets one level deeper only when its tree is attached under a tree at least as large, so the size of its tree at least doubles. That can happen at most log2 n times.
  - question: With path compression but arbitrary linking, can one find take linear time?
    answer: Yes. Unions can build a chain before any find compresses it. The bound over a whole sequence is O(log n) amortized per operation.
  - question: What can union-find not do efficiently in its basic form?
    answer: Split a group or delete an edge. It keeps only the group of each item, not how the group was formed.
---

**Union-find**, or **disjoint set union** (DSU), maintains a collection of separate groups. `find(x)` returns a representative of the group that contains x, and `union(a, b)` merges two groups. Two items are in the same group exactly when `find` returns the same representative.

Interviewers use it for counting connected components, detecting cycles, merging accounts, and Kruskal's algorithm for a **minimum spanning tree**, the cheapest set of edges that connects all vertices. Expect to explain both optimizations and the running time.

## Intuition

You sort a jigsaw puzzle into clumps of joined pieces. Each clump has one marker piece, and every other piece carries a note that names a piece of its clump that is closer to the marker. To ask whether two pieces are in the same clump, follow the notes from each and compare the markers you reach. To join two clumps, you write one note: on one marker, naming the other.

## How it works

Each group is a tree stored in a `parent` array. A root is its own parent and represents the group. At the start, every item is a root.

```text
union(0,1)   union(2,3)   union(1,3)

   0            2              0
   |            |             / \
   1            3            1   2
                                 |
                                 3
```

`union(1, 3)` finds the roots, 0 and 2, and attaches one root under the other. Linking the nodes 1 and 3 themselves would be wrong.

Without care, the trees become long chains and `find` slows to O(n). Two techniques fix that.

**Union by size.** Store the size of each tree and attach the smaller root under the larger. **Union by rank** is the close relative that compares an upper bound on height.

**Path compression.** After `find` reaches the root, point every node on the path directly at it. The next `find` from any of them takes one step.

```text
before find(3)          after find(3)

   0                        0
  / \                     / | \
 1   2                   1  2  3
     |
     3
```

A shorter variant, **path halving**, makes every other node on the path point to its grandparent, in a single pass.

### Merging accounts and building spanning trees

Suppose accounts that share an email address belong to one person. Keep a hash map from each email to the first account that has it. When an email shows up again, union the two accounts. Then group the accounts by root. With A accounts and E email entries, this takes O((A + E) α(A)) time on average and O(A + E) space.

Kruskal's algorithm builds a minimum spanning tree of a connected, weighted, undirected graph. Sort the edges by weight, and take each edge whose ends have different roots, then union them. The sort dominates at O(E log E).

### Counting components

Start a counter at n and subtract 1 on each union that joins two different roots. For an undirected graph, the counter is then the number of connected components. A union that finds equal roots means that the edge closes a cycle. Both answers cost O((V + E) α(V)) time for V vertices and E edges.

## Code

The program merges six items, tries to merge two that are already together and one item with itself, and then asks about connections.

```python
class UnionFind:
    def __init__(self, n):
        self.parent = list(range(n))
        self.size = [1] * n
        self.groups = n

    def find(self, x):
        root = x
        while self.parent[root] != root:
            root = self.parent[root]
        while self.parent[x] != root:  # path compression
            self.parent[x], x = root, self.parent[x]
        return root

    def union(self, a, b):
        a, b = self.find(a), self.find(b)
        if a == b:
            return False
        if self.size[a] < self.size[b]:
            a, b = b, a
        self.parent[b] = a  # the smaller tree goes under the larger
        self.size[a] += self.size[b]
        self.groups -= 1
        return True


sets = UnionFind(6)
for a, b in ((0, 1), (2, 3), (1, 3), (0, 2), (4, 4)):
    print(f"union {a} {b}:", "merged" if sets.union(a, b) else "already together")
for a, b in ((0, 3), (0, 4)):
    print(f"connected {a} {b}:", "yes" if sets.find(a) == sets.find(b) else "no")
print("size of the group with 3:", sets.size[sets.find(3)])
print("groups:", sets.groups)
```

```java
public class Main {
    static class UnionFind {
        private final int[] parent;
        private final int[] size;
        int groups;

        UnionFind(int n) {
            parent = new int[n];
            size = new int[n];
            for (int i = 0; i < n; i++) {
                parent[i] = i;
                size[i] = 1;
            }
            groups = n;
        }

        int find(int x) {
            int root = x;
            while (parent[root] != root) root = parent[root];
            while (parent[x] != root) { // path compression
                int next = parent[x];
                parent[x] = root;
                x = next;
            }
            return root;
        }

        boolean union(int a, int b) {
            a = find(a);
            b = find(b);
            if (a == b) return false;
            if (size[a] < size[b]) {
                int swap = a;
                a = b;
                b = swap;
            }
            parent[b] = a; // the smaller tree goes under the larger
            size[a] += size[b];
            groups--;
            return true;
        }

        int sizeOf(int x) {
            return size[find(x)];
        }
    }

    public static void main(String[] args) {
        var sets = new UnionFind(6);
        for (int[] p : new int[][] {{0, 1}, {2, 3}, {1, 3}, {0, 2}, {4, 4}}) {
            String result = sets.union(p[0], p[1]) ? "merged" : "already together";
            System.out.println("union " + p[0] + " " + p[1] + ": " + result);
        }
        for (int[] p : new int[][] {{0, 3}, {0, 4}}) {
            String result = sets.find(p[0]) == sets.find(p[1]) ? "yes" : "no";
            System.out.println("connected " + p[0] + " " + p[1] + ": " + result);
        }
        System.out.println("size of the group with 3: " + sets.sizeOf(3));
        System.out.println("groups: " + sets.groups);
    }
}
```

```cpp
#include <iostream>
#include <numeric>
#include <utility>
#include <vector>

class UnionFind {
public:
    int groups;

    explicit UnionFind(int n) : groups(n), parent(n), size(n, 1) {
        std::iota(parent.begin(), parent.end(), 0);
    }

    int find(int x) {
        int root = x;
        while (parent[root] != root) root = parent[root];
        while (parent[x] != root) x = std::exchange(parent[x], root);  // path compression
        return root;
    }

    bool unite(int a, int b) {
        a = find(a);
        b = find(b);
        if (a == b) return false;
        if (size[a] < size[b]) std::swap(a, b);
        parent[b] = a;  // the smaller tree goes under the larger
        size[a] += size[b];
        --groups;
        return true;
    }

    int size_of(int x) { return size[find(x)]; }

private:
    std::vector<int> parent;
    std::vector<int> size;
};

int main() {
    UnionFind sets(6);
    for (auto [a, b] : {std::pair{0, 1}, std::pair{2, 3}, std::pair{1, 3}, std::pair{0, 2}, std::pair{4, 4}}) {
        const char* result = sets.unite(a, b) ? "merged" : "already together";
        std::cout << "union " << a << " " << b << ": " << result << "\n";
    }
    for (auto [a, b] : {std::pair{0, 3}, std::pair{0, 4}}) {
        const char* result = sets.find(a) == sets.find(b) ? "yes" : "no";
        std::cout << "connected " << a << " " << b << ": " << result << "\n";
    }
    std::cout << "size of the group with 3: " << sets.size_of(3) << "\n";
    std::cout << "groups: " << sets.groups << "\n";
}
```

```typescript
class UnionFind {
  private parent: number[];
  private size: number[];
  groups: number;

  constructor(n: number) {
    this.parent = Array.from({ length: n }, (_, i) => i);
    this.size = new Array<number>(n).fill(1);
    this.groups = n;
  }

  find(x: number): number {
    let root = x;
    while (this.parent[root] !== root) root = this.parent[root];
    while (this.parent[x] !== root) { // path compression
      const next = this.parent[x];
      this.parent[x] = root;
      x = next;
    }
    return root;
  }

  union(a: number, b: number): boolean {
    a = this.find(a);
    b = this.find(b);
    if (a === b) return false;
    if (this.size[a] < this.size[b]) [a, b] = [b, a];
    this.parent[b] = a; // the smaller tree goes under the larger
    this.size[a] += this.size[b];
    this.groups--;
    return true;
  }

  sizeOf(x: number): number {
    return this.size[this.find(x)];
  }
}

const sets = new UnionFind(6);
for (const [a, b] of [[0, 1], [2, 3], [1, 3], [0, 2], [4, 4]]) {
  console.log(`union ${a} ${b}: ${sets.union(a, b) ? "merged" : "already together"}`);
}
for (const [a, b] of [[0, 3], [0, 4]]) {
  console.log(`connected ${a} ${b}: ${sets.find(a) === sets.find(b) ? "yes" : "no"}`);
}
console.log(`size of the group with 3: ${sets.sizeOf(3)}`);
console.log(`groups: ${sets.groups}`);
```

All four print:

```text
union 0 1: merged
union 2 3: merged
union 1 3: merged
union 0 2: already together
union 4 4: already together
connected 0 3: yes
connected 0 4: no
size of the group with 3: 4
groups: 3
```

The size is only meaningful at a root, so read `size[find(x)]`, not `size[x]`. The loops avoid recursion, which matters if you skip union by size and let chains grow.

## Complexity

| Optimizations | Cost of one operation |
|---|---|
| Neither | O(n) worst case |
| Union by size only | O(log n) worst case |
| Path compression only | O(log n) amortized, O(n) worst case |
| Both | O(α(n)) amortized, O(log n) worst case |

**Amortized** means that the bound holds for the average over any sequence of operations, although a single one can be slower. It involves no randomness.

**Union by size only.** A node's depth grows by one only when its tree goes under a tree at least as large. Its tree then at least doubles, so this happens at most log2 n times. The trees never get deeper than that.

**Path compression only.** A chain of n - 1 links can form, so one `find` can cost O(n). Tarjan and van Leeuwen showed that m finds mixed with up to n - 1 unions still take O(m log n) when m ≥ n.

**Both.** Tarjan showed that m finds, with m ≥ n, and up to n - 1 unions take O(m α) time, where α is an **inverse Ackermann function**. The Ackermann function grows faster than any tower of exponents of fixed height, so its inverse grows extremely slowly. In the usual definitions, α(n) is at most 4 for any n that could fit in a computer. It still isn't a constant, so don't call the operations O(1) without saying "in practice".

Creating the structure takes O(n) time, and it uses O(n) space. Union by size still matters for the worst case of a single operation when you also compress.

## Common mistakes

- **Linking the arguments instead of their roots.** `parent[b] = a` without `find` can cut b off from its old group.
- **Comparing parents instead of roots.** Two items in one group can have different parents. Compare `find(a) == find(b)`.
- **Updating the size of the wrong root,** or updating it when the roots are equal.
- **Decrementing the group count on every union,** including those that change nothing.
- **Items that aren't small integers.** Map names to indexes first, or use a hash map for `parent`.

Test with one item, a union of an item with itself, and a repeated union.

## When to use it

Use union-find when connections only arrive and you ask about groups between arrivals: connected components of a growing graph, merging equivalent records, finding cycles in an undirected graph.

Use BFS or DFS when the whole graph is known and you ask once, or when you need the actual path, since union-find trees don't follow the graph's edges. Union-find doesn't handle removed edges or directed reachability in this form. If all the removals are known in advance, you can sometimes process them backward as additions.
