---
id: lesson-017
slug: balanced-trees
title: Balanced trees
section: data-structures
order: 10
summary: How AVL trees, red-black trees and B-trees keep the height logarithmic, and which standard libraries use them.
minutes: 9
has_code: true
related_lessons: [binary-search-trees, trees, hash-tables]
related_problems: []
rapid_fire_topics: [trees]
self_check:
  - question: What does a rotation change and what does it keep?
    answer: It changes which of two nodes is the parent and moves one subtree between them. It keeps the inorder sequence, so the tree stays a binary search tree.
  - question: Which is shorter in the worst case, an AVL tree or a red-black tree, and what does that cost?
    answer: The AVL tree, at about 1.44 log2 n against 2 log2 n. Its stricter rule can require rotations at many levels after a deletion, while a red-black deletion needs at most three.
  - question: Why does a B-tree suit data on disk?
    answer: A node holds many keys and fills a page, so one read narrows the search by a large factor and the tree is only a few levels deep.
  - question: Does the C++ standard require std::map to be a red-black tree?
    answer: No. It specifies sorted keys and logarithmic operations. The common implementations choose red-black trees.
---

A **self-balancing search tree** restructures itself during insertion and deletion so that its height stays O(log n). A plain binary search tree degrades into a chain on sorted input. A balanced one can't.

Interviewers rarely ask you to implement one. They ask why balance matters, what a rotation does, how AVL and red-black trees differ, why databases use B-trees, and what your language's sorted map provides.

## Intuition

A shelf stays easy to search only if someone tidies it as books arrive. A balanced tree tidies a little after every change, so no search ever pays for years of neglect.

## How it works

### Rotations

A **rotation** swaps the roles of a node and one child while it keeps the sorted order:

```text
        y                     x
       / \    rotate right   / \
      x   C   ----------->  A   y
     / \      <-----------     / \
    A   B     rotate left     B   C
```

Both sides read A, x, B, y, C in order. Only three links change, counting the link from above, so a rotation takes O(1) time.

### AVL trees

An **AVL tree**, named after Adelson-Velsky and Landis, requires that the two subtree heights of every node differ by at most 1. Its height stays below about 1.44 log2 n. Each node stores its height or the difference.

After an insertion, at most one single or double rotation restores the rule. A **double rotation** first rotates the child, then the node, for the zigzag shape where the tall part is on the inner side. After a deletion, you may need to rebalance at every level up to the root, which is O(log n) rotations.

### Red-black trees

A **red-black tree** colors each node and keeps these rules:

- The root is black.
- A red node has no red child.
- Every path from a given node down to an empty child link passes the same number of black nodes.

The longest path can alternate red and black, and the shortest can be all black, so no path is more than twice as long as another. The height is at most 2 log2(n + 1). Insertion needs at most two rotations and deletion at most three. Both may also recolor O(log n) nodes.

Compared with AVL, a red-black tree may be taller, so a lookup can take more steps, but it tends to restructure less.

### B-trees

A **B-tree** node holds many sorted keys, and an internal node has one more child than it has keys. All leaves are at the same depth. A full node splits, and its middle key moves up. The tree grows taller only when the root splits.

Disks and solid-state drives transfer data in blocks, and each block read costs far more than comparing keys in memory. A database reads and writes its file in fixed-size blocks called **pages**, and makes each B-tree node fill a page. With 200 children per node, four full levels hold 200^4 - 1, about 1.6 billion keys. A binary tree needs at least 31 levels for that many, and each level can be a separate read. Real nodes are often partly empty, and databases cache the top levels.

A **B+ tree** keeps the records only in the leaves, with internal keys as signposts. That variant is common in databases. SQLite stores ordinary tables this way (those without `WITHOUT ROWID`), and PostgreSQL's B-tree indexes link the pages of each level, which helps range scans.

### What libraries use

"Specified" means that the documentation or language standard promises it. "Implemented" describes current source code, which may change.

| Library | Specified | Implemented |
|---|---|---|
| Java `TreeMap`, `TreeSet` | Red-black tree based, guaranteed log(n) | The same |
| C++ `std::map`, `std::set` | Sorted keys, logarithmic operations | Red-black trees in libstdc++, libc++ and Microsoft's STL |
| Rust `BTreeMap` | B-tree | The same |
| Python | No sorted map in the standard library | `bisect` searches a sorted list, but inserting is O(n) |
| JavaScript | No sorted map | `Map` keeps insertion order, not key order |

Java's `HashMap` also uses red-black trees internally: OpenJDK converts a long chain in one bucket into a tree. The Linux kernel uses red-black trees in several places.

## Code

This program builds a tree that leans left, then fixes it with one right rotation at the root. It shows the rotation only, not the bookkeeping that decides when to rotate. Heights count edges.

```python
class Node:
    def __init__(self, value, left=None, right=None):
        self.value = value
        self.left = left
        self.right = right


def rotate_right(node):
    pivot = node.left
    node.left = pivot.right
    pivot.right = node
    return pivot


def height(node):
    if not node:
        return -1
    return 1 + max(height(node.left), height(node.right))


def preorder(node):
    if not node:
        return []
    return [node.value] + preorder(node.left) + preorder(node.right)


def inorder(node):
    if not node:
        return []
    return inorder(node.left) + [node.value] + inorder(node.right)


def show(root):
    print("height", height(root))
    print("preorder", *preorder(root))
    print("inorder", *inorder(root))


root = Node(62, Node(47, Node(33, Node(21)), Node(54)), Node(80))
show(root)
root = rotate_right(root)
show(root)
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.stream.Collectors;

public class Main {
    static class Node {
        final int value;
        Node left, right;

        Node(int value, Node left, Node right) {
            this.value = value;
            this.left = left;
            this.right = right;
        }
    }

    static Node rotateRight(Node node) {
        Node pivot = node.left;
        node.left = pivot.right;
        pivot.right = node;
        return pivot;
    }

    static int height(Node node) {
        if (node == null) return -1;
        return 1 + Math.max(height(node.left), height(node.right));
    }

    static void preorder(Node node, List<Integer> out) {
        if (node == null) return;
        out.add(node.value);
        preorder(node.left, out);
        preorder(node.right, out);
    }

    static void inorder(Node node, List<Integer> out) {
        if (node == null) return;
        inorder(node.left, out);
        out.add(node.value);
        inorder(node.right, out);
    }

    static String join(List<Integer> values) {
        return values.stream().map(String::valueOf).collect(Collectors.joining(" "));
    }

    static void show(Node root) {
        var pre = new ArrayList<Integer>();
        var in = new ArrayList<Integer>();
        preorder(root, pre);
        inorder(root, in);
        System.out.println("height " + height(root));
        System.out.println("preorder " + join(pre));
        System.out.println("inorder " + join(in));
    }

    public static void main(String[] args) {
        Node low = new Node(33, new Node(21, null, null), null);
        Node left = new Node(47, low, new Node(54, null, null));
        Node root = new Node(62, left, new Node(80, null, null));
        show(root);
        root = rotateRight(root);
        show(root);
    }
}
```

```cpp
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Node {
    int value;
    Node* left = nullptr;
    Node* right = nullptr;
};

Node* rotate_right(Node* node) {
    Node* pivot = node->left;
    node->left = pivot->right;
    pivot->right = node;
    return pivot;
}

int height(const Node* node) {
    if (!node) return -1;
    return 1 + std::max(height(node->left), height(node->right));
}

void preorder(const Node* node, std::vector<int>& out) {
    if (!node) return;
    out.push_back(node->value);
    preorder(node->left, out);
    preorder(node->right, out);
}

void inorder(const Node* node, std::vector<int>& out) {
    if (!node) return;
    inorder(node->left, out);
    out.push_back(node->value);
    inorder(node->right, out);
}

void show_line(const std::string& label, const std::vector<int>& values) {
    std::cout << label;
    for (int value : values) std::cout << " " << value;
    std::cout << "\n";
}

void show(const Node* root) {
    std::vector<int> pre, in;
    preorder(root, pre);
    inorder(root, in);
    std::cout << "height " << height(root) << "\n";
    show_line("preorder", pre);
    show_line("inorder", in);
}

int main() {
    // Local variables own the nodes, so there is nothing to delete.
    Node n21{21}, n54{54}, n80{80};
    Node n33{33, &n21};
    Node n47{47, &n33, &n54};
    Node n62{62, &n47, &n80};

    Node* root = &n62;
    show(root);
    root = rotate_right(root);
    show(root);
}
```

```typescript
class TreeNode {
  value: number;
  left: TreeNode | null;
  right: TreeNode | null;

  constructor(value: number, left: TreeNode | null = null, right: TreeNode | null = null) {
    this.value = value;
    this.left = left;
    this.right = right;
  }
}

function rotateRight(node: TreeNode): TreeNode {
  const pivot = node.left!;
  node.left = pivot.right;
  pivot.right = node;
  return pivot;
}

function height(node: TreeNode | null): number {
  if (!node) return -1;
  return 1 + Math.max(height(node.left), height(node.right));
}

function preorder(node: TreeNode | null): number[] {
  if (!node) return [];
  return [node.value, ...preorder(node.left), ...preorder(node.right)];
}

function inorder(node: TreeNode | null): number[] {
  if (!node) return [];
  return [...inorder(node.left), node.value, ...inorder(node.right)];
}

function show(root: TreeNode): void {
  console.log(`height ${height(root)}`);
  console.log(`preorder ${preorder(root).join(" ")}`);
  console.log(`inorder ${inorder(root).join(" ")}`);
}

const low = new TreeNode(33, new TreeNode(21));
const left = new TreeNode(47, low, new TreeNode(54));
let root = new TreeNode(62, left, new TreeNode(80));
show(root);
root = rotateRight(root);
show(root);
```

All four print:

```text
height 3
preorder 62 47 33 21 54 80
inorder 21 33 47 54 62 80
height 2
preorder 47 33 21 62 54 80
inorder 21 33 47 54 62 80
```

The program's tree before the rotation (left) and after it (right):

```text
        62                  47
       /  \               /    \
     47    80           33      62
    /  \               /       /  \
  33    54           21      54    80
 /
21
```

The node 54 changes parents, from 47 to 62, and the inorder sequence stays the same. Call the function as `root = rotate_right(root)`, because the old root is no longer on top. The program computes height by walking the whole tree. A real AVL tree stores it in the node and updates the two rotated nodes, lower one first.

## Complexity

| Operation | AVL | Red-black | B-tree |
|---|---|---|---|
| Search | O(log n) | O(log n) | O(log n) comparisons, O(log_t n) node reads |
| Insert, delete | O(log n) | O(log n) | O(t log_t n) work, O(log_t n) node reads and writes |
| Rotations on insert | at most one single or double | at most 2 | none, nodes split |
| Rotations on delete | O(log n) | at most 3 | none, nodes merge or share |

Here t is the minimum number of children of an internal node other than the root. Each node on the way has O(t) keys, so a binary search takes O(log t) comparisons there, and shifting, splitting or merging takes O(t).

**Why O(log n).** Both binary rules force the number of nodes to grow exponentially with the height. For AVL, the smallest tree of height h has one root plus smallest trees of heights h - 1 and h - 2, a Fibonacci-like sequence.

**Space** is O(n). Recursive code adds O(log n) call stack.

## Common mistakes

- **Saying that balance means perfect.** Both rules allow uneven shapes that are still logarithmic.
- **Using a single rotation for a zigzag.** When the tall grandchild is on the inner side, one rotation only mirrors the problem. Rotate the child first.
- **Updating heights in the wrong order.** After a rotation, update the node that moved down before the one above it.
- **Calling every B-tree a binary tree.** The B doesn't stand for binary.

## When to use it

Use a sorted map or set from the library when you need order along with updates: the next larger key, a range of keys, or a moving minimum and maximum. Use a B-tree, usually through a database, when data lives on storage.

Use a hash table when you never need order. Use a sorted array when data changes rarely: it is compact and binary search is fast. In a Python or JavaScript interview without a sorted map, say so, and consider a heap or a sorted list with its O(n) insertion.
