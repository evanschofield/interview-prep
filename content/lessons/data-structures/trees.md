---
id: lesson-015
slug: trees
title: Trees
section: data-structures
order: 8
summary: Store hierarchies as nodes with children, and pick the traversal order that hands you the information you need.
minutes: 9
has_code: true
visualization: tree-traversals
related_lessons: [recursion, stacks, queues, binary-search-trees]
related_problems: [larger-than-parent]
rapid_fire_topics: [trees]
self_check:
  - question: What are the depth and the height of the root in a tree of one node, counting edges?
    answer: Both are 0. Depth counts edges from the root down to the node, and height counts edges from the node down to its farthest leaf.
  - question: How much extra space does a recursive traversal of a tree with n nodes use?
    answer: O(h) for height h. That is O(log n) for a balanced tree and O(n) for a degenerate one, because each node on the current path holds a stack frame.
  - question: A level-order traversal of a degenerate tree uses how much queue space, and of a perfect tree?
    answer: O(1) for a degenerate tree, where each level has one node. O(n) for a perfect tree, because the last level holds about half of all nodes.
  - question: Why can preorder and inorder rebuild a binary tree with distinct values?
    answer: The first preorder value is the root. Its position in the inorder sequence splits the other values into the left and right subtrees, and the same rule applies to each part.
---

A **tree** is a set of nodes joined by parent-to-child links. One node, the **root**, has no parent, every other node has exactly one, and every node can be reached from the root. A tree with n nodes therefore has n - 1 links, called **edges**. In a **binary tree**, each node has at most two children, named left and right.

Interviewers ask about trees because a short function shows whether you can think recursively. Common questions are the traversals, the height, a level-by-level view, the lowest common ancestor, and how much memory your solution needs.

## Intuition

Think of a knockout tournament drawn as a tree. To know who wins the final, you first need the winner of each half of the draw, and each half is a smaller tournament of the same kind. Most tree solutions follow that pattern: ask each child the question, then combine the answers.

## How it works

```text
          A            depth 0
        /   \
       B     C         depth 1
      / \     \
     D   E     F       depth 2
        /
       G               depth 3
```

| Term | Meaning | In the diagram |
|---|---|---|
| Leaf | A node with no children | D, G, F |
| Subtree | A node with everything below it | B, D, E, G |
| Depth of a node | Edges from the root to the node | E has depth 2 |
| Height of a node | Edges on the longest path down to a leaf | B has height 2 |
| Height of the tree | Height of the root | 3 |

Depth looks up and height looks down. Some sources count nodes instead of edges, which makes every number one larger. Ask which one the question means. When you count edges, an empty tree has height -1 by convention, which makes the recursive formula work.

Shape decides the cost of most operations:

- **Balanced:** at every node, the two subtree heights differ by at most 1. The height is O(log n). This is one common definition of balance.
- **Degenerate:** every node has at most one child, so the tree is a linked list with height n - 1.
- **Perfect:** every level is full. A perfect tree of height h has 2^(h+1) - 1 nodes, of which 2^h are leaves.
- **Complete:** every level is full except perhaps the last, which fills from the left.

### Traversals

A **traversal** visits every node once. The three **depth-first** orders finish one subtree before they start the other. Their names say when you visit the node itself.

| Order | Sequence | Typical use |
|---|---|---|
| Preorder | Node, left, right | Copy a tree, or serialize it with a marker for each missing child |
| Inorder | Left, node, right | Read a binary search tree in sorted order |
| Postorder | Left, right, node | Compute a value from the children, such as height, or free nodes |
| Level order | Top to bottom, left to right | Find the nearest match or work level by level |

Level order is a **breadth-first** traversal. It takes a node from the front of a queue and adds its children to the back. To keep levels apart, record the queue length before each level and remove exactly that many nodes.

You can replace recursion with your own stack. For inorder, push nodes while you walk left, then pop one, visit it, and repeat from its right child. This doesn't reduce the space bound, but it moves the stack from the call stack to the heap, where it can grow much larger.

### Two common patterns

**Lowest common ancestor:** to find the deepest node that has both p and q below it (a node counts as below itself), recurse into both sides. If the current node is p or q, return it. If both sides return something, the current node is the answer. Otherwise pass up whichever side found something. This takes O(n) time and O(h) stack space for height h, and assumes that both nodes are in the tree.

**Rebuild from two orders:** preorder plus inorder determines a binary tree when all values differ. Preorder alone doesn't, because it doesn't say where the left subtree ends. With a map from each value to its inorder position, rebuilding takes O(n) time on average and O(n) space. Searching the inorder list at every step instead costs O(n²) on some shapes.

## Code

The program builds the tree in the diagram, prints preorder, inorder and postorder, then the levels and the height.

```python
from collections import deque


class Node:
    def __init__(self, value, left=None, right=None):
        self.value = value
        self.left = left
        self.right = right


def preorder(node, out):
    if node:
        out.append(node.value)
        preorder(node.left, out)
        preorder(node.right, out)


def inorder(node, out):
    if node:
        inorder(node.left, out)
        out.append(node.value)
        inorder(node.right, out)


def postorder(node, out):
    if node:
        postorder(node.left, out)
        postorder(node.right, out)
        out.append(node.value)


def level_order(root):
    levels = []
    queue = deque([root] if root else [])
    while queue:
        level = []
        for _ in range(len(queue)):
            node = queue.popleft()
            level.append(node.value)
            if node.left:
                queue.append(node.left)
            if node.right:
                queue.append(node.right)
        levels.append(level)
    return levels


def height(node):
    if not node:
        return -1
    return 1 + max(height(node.left), height(node.right))


root = Node("A",
            Node("B", Node("D"), Node("E", Node("G"))),
            Node("C", None, Node("F")))
for walk in (preorder, inorder, postorder):
    out = []
    walk(root, out)
    print(*out)
print(" | ".join(" ".join(level) for level in level_order(root)))
print(height(root))
```

```java
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;

public class Main {
    record Node(String value, Node left, Node right) {}

    static void preorder(Node node, List<String> out) {
        if (node == null) return;
        out.add(node.value());
        preorder(node.left(), out);
        preorder(node.right(), out);
    }

    static void inorder(Node node, List<String> out) {
        if (node == null) return;
        inorder(node.left(), out);
        out.add(node.value());
        inorder(node.right(), out);
    }

    static void postorder(Node node, List<String> out) {
        if (node == null) return;
        postorder(node.left(), out);
        postorder(node.right(), out);
        out.add(node.value());
    }

    static List<List<String>> levelOrder(Node root) {
        var levels = new ArrayList<List<String>>();
        var queue = new ArrayDeque<Node>();
        if (root != null) queue.add(root);
        while (!queue.isEmpty()) {
            var level = new ArrayList<String>();
            for (int i = queue.size(); i > 0; i--) {
                Node node = queue.remove();
                level.add(node.value());
                if (node.left() != null) queue.add(node.left());
                if (node.right() != null) queue.add(node.right());
            }
            levels.add(level);
        }
        return levels;
    }

    static int height(Node node) {
        if (node == null) return -1;
        return 1 + Math.max(height(node.left()), height(node.right()));
    }

    static Node leaf(String value) {
        return new Node(value, null, null);
    }

    public static void main(String[] args) {
        Node root = new Node("A",
                new Node("B", leaf("D"), new Node("E", leaf("G"), null)),
                new Node("C", null, leaf("F")));
        var pre = new ArrayList<String>();
        var in = new ArrayList<String>();
        var post = new ArrayList<String>();
        preorder(root, pre);
        inorder(root, in);
        postorder(root, post);
        for (var out : List.of(pre, in, post)) System.out.println(String.join(" ", out));
        System.out.println(String.join(" | ",
                levelOrder(root).stream().map(level -> String.join(" ", level)).toList()));
        System.out.println(height(root));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <queue>
#include <string>
#include <vector>

struct Node {
    char value;
    const Node* left = nullptr;
    const Node* right = nullptr;
};

void preorder(const Node* node, std::string& out) {
    if (!node) return;
    out += node->value;
    preorder(node->left, out);
    preorder(node->right, out);
}

void inorder(const Node* node, std::string& out) {
    if (!node) return;
    inorder(node->left, out);
    out += node->value;
    inorder(node->right, out);
}

void postorder(const Node* node, std::string& out) {
    if (!node) return;
    postorder(node->left, out);
    postorder(node->right, out);
    out += node->value;
}

std::vector<std::string> level_order(const Node* root) {
    std::vector<std::string> levels;
    std::queue<const Node*> queue;
    if (root) queue.push(root);
    while (!queue.empty()) {
        std::string level;
        for (std::size_t i = queue.size(); i > 0; --i) {
            const Node* node = queue.front();
            queue.pop();
            level += node->value;
            if (node->left) queue.push(node->left);
            if (node->right) queue.push(node->right);
        }
        levels.push_back(level);
    }
    return levels;
}

int height(const Node* node) {
    if (!node) return -1;
    return 1 + std::max(height(node->left), height(node->right));
}

void show(const std::string& letters) {
    for (std::size_t i = 0; i < letters.size(); ++i) std::cout << (i ? " " : "") << letters[i];
}

int main() {
    // Local variables own the nodes, so there is nothing to delete.
    Node g{'G'}, d{'D'}, f{'F'};
    Node e{'E', &g}, c{'C', nullptr, &f};
    Node b{'B', &d, &e};
    Node a{'A', &b, &c};

    for (auto walk : {preorder, inorder, postorder}) {
        std::string out;
        walk(&a, out);
        show(out);
        std::cout << "\n";
    }
    auto levels = level_order(&a);
    for (std::size_t i = 0; i < levels.size(); ++i) {
        std::cout << (i ? " | " : "");
        show(levels[i]);
    }
    std::cout << "\n" << height(&a) << "\n";
}
```

```typescript
class TreeNode {
  value: string;
  left: TreeNode | null;
  right: TreeNode | null;

  constructor(value: string, left: TreeNode | null = null, right: TreeNode | null = null) {
    this.value = value;
    this.left = left;
    this.right = right;
  }
}

function preorder(node: TreeNode | null, out: string[]): void {
  if (!node) return;
  out.push(node.value);
  preorder(node.left, out);
  preorder(node.right, out);
}

function inorder(node: TreeNode | null, out: string[]): void {
  if (!node) return;
  inorder(node.left, out);
  out.push(node.value);
  inorder(node.right, out);
}

function postorder(node: TreeNode | null, out: string[]): void {
  if (!node) return;
  postorder(node.left, out);
  postorder(node.right, out);
  out.push(node.value);
}

function levelOrder(root: TreeNode | null): string[][] {
  const levels: string[][] = [];
  let current = root ? [root] : [];
  while (current.length > 0) {
    levels.push(current.map((node) => node.value));
    const next: TreeNode[] = [];
    for (const node of current) {
      if (node.left) next.push(node.left);
      if (node.right) next.push(node.right);
    }
    current = next;
  }
  return levels;
}

function height(node: TreeNode | null): number {
  if (!node) return -1;
  return 1 + Math.max(height(node.left), height(node.right));
}

const root = new TreeNode(
  "A",
  new TreeNode("B", new TreeNode("D"), new TreeNode("E", new TreeNode("G"))),
  new TreeNode("C", null, new TreeNode("F")),
);
for (const walk of [preorder, inorder, postorder]) {
  const out: string[] = [];
  walk(root, out);
  console.log(out.join(" "));
}
console.log(levelOrder(root).map((level) => level.join(" ")).join(" | "));
console.log(height(root));
```

All four print:

```text
A B D E G C F
D B G E A C F
D G E B F C A
A | B C | D E F | G
3
```

## Complexity

Let n be the number of nodes and h the height.

| Operation | Time | Extra space besides the output |
|---|---|---|
| Recursive traversal | O(n) | O(h) call stack |
| Level order | O(n) | O(w), where w is the size of the widest level |
| Height | O(n) | O(h) |
| Search in a plain binary tree | O(n) | O(h) |

**Time.** A traversal does a fixed amount of work per node and per child link. A plain binary tree has no ordering, so a search may have to look everywhere.

**Depth-first space.** The stack holds the path from the root to the current node, at most h + 1 nodes. That is O(log n) for a balanced tree and O(n) for a degenerate one.

**Level-order space.** The queue holds parts of at most two neighboring levels. In a perfect tree the last level has (n + 1) / 2 nodes, so the queue grows to O(n). In a degenerate tree it never holds more than one node, so it uses O(1). The two traversals have opposite worst cases.

The output itself takes O(n) space. The TypeScript level order keeps two arrays instead of a queue, with the same O(w) bound.

## Common mistakes

- **Deep recursion.** CPython's default recursion limit is 1000, so a degenerate tree of a few thousand nodes raises `RecursionError`. Java, C++ and TypeScript can overflow their stacks on deep enough trees too.
- **A wrong base case.** Handle the empty tree first. It also covers missing children.
- **Treating one missing child as a leaf.** For minimum depth, a node with one child isn't a leaf, so don't take the minimum with the empty side.
- **Recomputing height.** Calling `height` at every node to check balance costs O(n log n) on a balanced tree. On a chain it reaches O(n²) if the check goes on after a node fails. A check that tests each node before its children stops at the root of a long chain after O(n). Returning the height from the same recursive call that checks balance gives O(n) for every shape.
- **Reading the queue length while it changes.** Store it before you loop over a level.

Test with an empty tree, a single node, and a chain that leans to one side.

## When to use it

Use a tree when the data is a hierarchy: file systems, parsed expressions, page elements or organization charts. Specialized trees add rules for speed. A binary search tree keeps keys ordered, a heap keeps the smallest or largest key on top, and a trie shares prefixes.

If items have several parents or links form cycles, you have a graph, and a traversal must remember which nodes it visited. If you only look up values by key, a hash table is simpler.
