---
id: lesson-016
slug: binary-search-trees
title: Binary search trees
section: data-structures
order: 9
summary: Keep keys in order inside a binary tree so that search, insert and delete follow one path from the root.
minutes: 9
has_code: true
related_lessons: [trees, balanced-trees, hash-tables, recursion]
related_problems: []
rapid_fire_topics: [trees]
self_check:
  - question: Why is it not enough to check that each node's left child is smaller and right child is larger?
    answer: The rule covers whole subtrees. A node deep in the right subtree can be smaller than an ancestor while it sits correctly under its parent, so each node needs a lower and an upper bound.
  - question: How do you delete a node with two children?
    answer: Copy the key of its inorder successor, the smallest key in the right subtree, into the node. Then delete the successor, which has no left child.
  - question: What order do you get from an inorder traversal of a binary search tree?
    answer: The keys in ascending order, because every key in the left subtree comes before the node and every key in the right subtree comes after it.
  - question: What happens if you insert already sorted keys into a plain binary search tree?
    answer: Each key becomes the right child of the previous one. The height is n - 1, so operations cost O(n) and building the tree costs O(n^2).
---

A **binary search tree** (BST) is a binary tree with an ordering rule: for every node, all keys in its left subtree are smaller and all keys in its right subtree are larger. That rule lets a search discard one side at each step.

Interviewers ask you to validate a BST, delete a node, find the k-th smallest key or the next larger key, and explain the worst case.

## Intuition

You guess a number between 1 and 100, and the answer to each guess is "higher" or "lower". A BST stores those questions as a tree. Each node is a guess, and you walk left or right until you hit the number or run out of tree.

## How it works

```text
            44
          /    \
        21      73
       /  \    /  \
     12   35  60   88
                \
                 66
```

To search for 66, compare with 44 and go right, compare with 73 and go left, compare with 60 and go right, and find 66. **Insertion** follows the same path and attaches the new key where the search falls off the tree.

An **inorder traversal** (left, node, right) visits the keys in ascending order. So the k-th smallest key is the k-th node that the traversal visits. You can also find the smallest key larger than x: walk down from the root, and each time the current key is larger than x, remember it and go left, otherwise go right.

### Deletion

There are three cases:

1. **No children:** remove the node.
2. **One child:** put the child in the node's place.
3. **Two children:** find the **inorder successor**, the smallest key in the right subtree. Copy it into the node, then delete the successor from the right subtree. The successor has no left child, so that second step is case 1 or 2.

Deleting 44 copies its successor, 60, into the root. The old 60 node had one child, 66, which takes its place:

```text
            60
          /    \
        21      73
       /  \    /  \
     12   35  66   88
```

The inorder predecessor, the largest key on the left, works equally well. If other code holds a reference to a node, move the successor node into place instead of copying its key, or that reference silently changes meaning.

### Validation

Checking each node against its two children isn't enough:

```text
         30
        /  \
      14    52
     /  \
    8    37
```

Every child is on the correct side of its parent. But 37 is in the left subtree of 30 and is larger than 30, so a search for 37 goes right at the root and never finds it.

Pass **bounds** down instead. The root may hold anything. Going left, the node's key becomes the upper bound. Going right, it becomes the lower bound. Every key must lie strictly between its bounds. Another correct method runs an inorder traversal and checks that each key is larger than the previous one.

### Duplicates

The definition above stores each key once, so inserting an existing key does nothing. If you need repeats, you have choices:

- **Store a count in the node.** The shape and the rules stay unchanged.
- **Send equal keys to one side,** for example right. Then the rule becomes "left is smaller, right is greater or equal", and every operation must respect it.

The second choice has a trap. Insert 25, 16, 31 and 16 with equal keys going right. The second 16 becomes the right child of the first. Now delete 25, which has two children, by promoting its predecessor, the largest key on the left. That is the second 16, so the first 16 stays on the left of an equal key and breaks "left is smaller". The successor, which this lesson's deletion uses, is safe under this rule, because every key left in the right subtree is greater than or equal to it. With equal keys going left, the risk is reversed. Balancing rotations can also move an equal key to the other side. A count avoids both problems.

## Code

The program builds the first tree, deletes its root, and validates the result and the broken tree above.

```python
class Node:
    def __init__(self, value, left=None, right=None):
        self.value = value
        self.left = left
        self.right = right


def insert(node, value):
    if not node:
        return Node(value)
    if value < node.value:
        node.left = insert(node.left, value)
    elif value > node.value:
        node.right = insert(node.right, value)
    return node


def delete(node, value):
    if not node:
        return None
    if value < node.value:
        node.left = delete(node.left, value)
    elif value > node.value:
        node.right = delete(node.right, value)
    elif not node.left:
        return node.right
    elif not node.right:
        return node.left
    else:
        successor = node.right
        while successor.left:
            successor = successor.left
        node.value = successor.value
        node.right = delete(node.right, successor.value)
    return node


def is_valid(node, low=None, high=None):
    if not node:
        return True
    if low is not None and node.value <= low:
        return False
    if high is not None and node.value >= high:
        return False
    return is_valid(node.left, low, node.value) and is_valid(node.right, node.value, high)


def inorder(node):
    if not node:
        return []
    return inorder(node.left) + [node.value] + inorder(node.right)


root = None
for value in (44, 21, 73, 12, 35, 60, 88, 66):
    root = insert(root, value)
print(*inorder(root))
root = delete(root, 44)
print(root.value)
print(*inorder(root))
print("valid" if is_valid(root) else "invalid")

# Every child is on the correct side of its parent, but 37 is in the left subtree of 30.
bad = Node(30, Node(14, Node(8), Node(37)), Node(52))
print("valid" if is_valid(bad) else "invalid")
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.stream.Collectors;

public class Main {
    static class Node {
        int value;
        Node left, right;

        Node(int value) {
            this.value = value;
        }
    }

    static Node insert(Node node, int value) {
        if (node == null) return new Node(value);
        if (value < node.value) node.left = insert(node.left, value);
        else if (value > node.value) node.right = insert(node.right, value);
        return node;
    }

    static Node delete(Node node, int value) {
        if (node == null) return null;
        if (value < node.value) {
            node.left = delete(node.left, value);
        } else if (value > node.value) {
            node.right = delete(node.right, value);
        } else if (node.left == null) {
            return node.right;
        } else if (node.right == null) {
            return node.left;
        } else {
            Node successor = node.right;
            while (successor.left != null) successor = successor.left;
            node.value = successor.value;
            node.right = delete(node.right, successor.value);
        }
        return node;
    }

    // A null bound means "no bound", so the smallest and largest int stay legal values.
    static boolean isValid(Node node, Integer low, Integer high) {
        if (node == null) return true;
        if (low != null && node.value <= low) return false;
        if (high != null && node.value >= high) return false;
        return isValid(node.left, low, node.value) && isValid(node.right, node.value, high);
    }

    static void inorder(Node node, List<Integer> out) {
        if (node == null) return;
        inorder(node.left, out);
        out.add(node.value);
        inorder(node.right, out);
    }

    static void show(Node root) {
        var out = new ArrayList<Integer>();
        inorder(root, out);
        System.out.println(out.stream().map(String::valueOf).collect(Collectors.joining(" ")));
    }

    public static void main(String[] args) {
        Node root = null;
        for (int value : new int[] {44, 21, 73, 12, 35, 60, 88, 66}) root = insert(root, value);
        show(root);
        root = delete(root, 44);
        System.out.println(root.value);
        show(root);
        System.out.println(isValid(root, null, null) ? "valid" : "invalid");

        // Every child is on the correct side of its parent, but 37 is in the left subtree of 30.
        Node bad = new Node(30);
        bad.left = new Node(14);
        bad.right = new Node(52);
        bad.left.left = new Node(8);
        bad.left.right = new Node(37);
        System.out.println(isValid(bad, null, null) ? "valid" : "invalid");
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <memory>
#include <optional>
#include <utility>
#include <vector>

struct Node {
    int value;
    std::unique_ptr<Node> left;
    std::unique_ptr<Node> right;
};

using Tree = std::unique_ptr<Node>;

void insert(Tree& node, int value) {
    if (!node) node = std::make_unique<Node>(value);
    else if (value < node->value) insert(node->left, value);
    else if (value > node->value) insert(node->right, value);
}

void erase(Tree& node, int value) {
    if (!node) return;
    if (value < node->value) {
        erase(node->left, value);
    } else if (value > node->value) {
        erase(node->right, value);
    } else if (!node->left) {
        node = std::move(node->right);
    } else if (!node->right) {
        node = std::move(node->left);
    } else {
        const Node* successor = node->right.get();
        while (successor->left) successor = successor->left.get();
        node->value = successor->value;
        erase(node->right, node->value);
    }
}

bool is_valid(const Node* node, std::optional<int> low = {}, std::optional<int> high = {}) {
    if (!node) return true;
    if (low && node->value <= *low) return false;
    if (high && node->value >= *high) return false;
    return is_valid(node->left.get(), low, node->value) && is_valid(node->right.get(), node->value, high);
}

void inorder(const Node* node, std::vector<int>& out) {
    if (!node) return;
    inorder(node->left.get(), out);
    out.push_back(node->value);
    inorder(node->right.get(), out);
}

void show(const Tree& root) {
    std::vector<int> out;
    inorder(root.get(), out);
    for (std::size_t i = 0; i < out.size(); ++i) std::cout << (i ? " " : "") << out[i];
    std::cout << "\n";
}

int main() {
    Tree root;
    for (int value : {44, 21, 73, 12, 35, 60, 88, 66}) insert(root, value);
    show(root);
    erase(root, 44);
    std::cout << root->value << "\n";
    show(root);
    std::cout << (is_valid(root.get()) ? "valid" : "invalid") << "\n";

    // Every child is on the correct side of its parent, but 37 is in the left subtree of 30.
    Tree bad = std::make_unique<Node>(30);
    bad->left = std::make_unique<Node>(14);
    bad->right = std::make_unique<Node>(52);
    bad->left->left = std::make_unique<Node>(8);
    bad->left->right = std::make_unique<Node>(37);
    std::cout << (is_valid(bad.get()) ? "valid" : "invalid") << "\n";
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

function insert(node: TreeNode | null, value: number): TreeNode {
  if (!node) return new TreeNode(value);
  if (value < node.value) node.left = insert(node.left, value);
  else if (value > node.value) node.right = insert(node.right, value);
  return node;
}

function remove(node: TreeNode | null, value: number): TreeNode | null {
  if (!node) return null;
  if (value < node.value) {
    node.left = remove(node.left, value);
  } else if (value > node.value) {
    node.right = remove(node.right, value);
  } else if (!node.left) {
    return node.right;
  } else if (!node.right) {
    return node.left;
  } else {
    let successor = node.right;
    while (successor.left) successor = successor.left;
    node.value = successor.value;
    node.right = remove(node.right, successor.value);
  }
  return node;
}

function isValid(node: TreeNode | null, low = -Infinity, high = Infinity): boolean {
  if (!node) return true;
  if (node.value <= low || node.value >= high) return false;
  return isValid(node.left, low, node.value) && isValid(node.right, node.value, high);
}

function inorder(node: TreeNode | null): number[] {
  if (!node) return [];
  return [...inorder(node.left), node.value, ...inorder(node.right)];
}

let root: TreeNode | null = null;
for (const value of [44, 21, 73, 12, 35, 60, 88, 66]) root = insert(root, value);
console.log(inorder(root).join(" "));
root = remove(root, 44)!;
console.log(root.value);
console.log(inorder(root).join(" "));
console.log(isValid(root) ? "valid" : "invalid");

// Every child is on the correct side of its parent, but 37 is in the left subtree of 30.
const bad = new TreeNode(30, new TreeNode(14, new TreeNode(8), new TreeNode(37)), new TreeNode(52));
console.log(isValid(bad) ? "valid" : "invalid");
```

All four print:

```text
12 21 35 44 60 66 73 88
60
12 21 35 60 66 73 88
valid
invalid
```

The bounds are optional values in Python, Java and C++, so the smallest and largest integers remain legal keys. A Java version that starts with `Integer.MIN_VALUE` as the lower bound rejects a tree that contains it. TypeScript uses `-Infinity` and `Infinity`, which are fine for finite keys.

## Complexity

Let n be the number of keys and h the height.

| Operation | Time | Balanced | Degenerate |
|---|---|---|---|
| Search, insert, delete | O(h) | O(log n) | O(n) |
| Smallest or largest key, next larger key | O(h) | O(log n) | O(n) |
| k-th smallest, stopping at the k-th | O(h + k) | O(log n + k) | O(n) |
| Inorder traversal | O(n) | O(n) | O(n) |
| Validate | O(n) | O(n) | O(n) |

**Why O(h).** Search and insert move one level down per step. Deletion walks to the node, then continues down to the successor and removes it, which is still within a constant number of root-to-leaf walks.

If each node also stores the size of its subtree, you can find the k-th smallest key in O(h): compare k with the size of the left subtree to choose a side. Insert and delete must then keep the sizes current.

**What h is.** Keys inserted in random order, with no deletions, give an expected height of O(log n). Repeated deletions can skew a tree, so that expectation doesn't carry over to a tree that has had many updates. Sorted input gives a chain of height n - 1, and building it takes O(n²) time. Nearly sorted input can still give a height proportional to n. A balanced tree prevents this by restructuring itself. To build a balanced BST from a sorted array, make the middle element the root and recurse on each half, in O(n) time.

**Space.** The tree takes O(n). The recursive functions use O(h) call stack. Iterative search and insert need O(1) extra space. The Python and TypeScript `inorder` functions here join new lists at each level for brevity, which costs O(n²) time on a chain, so append to one list in real code.

## Common mistakes

- **Losing the new subtree root.** Recursive insert and delete return the root of the subtree. Assign it back to `node.left` or `node.right`.
- **Stopping the successor search early.** Go right once, then left as far as possible.
- **Accepting equal keys in validation** when the problem requires them to be distinct, or the reverse.
- **Searching both sides.** For a lowest common ancestor in a BST, walk down until the two keys fall on different sides, or one equals the current key. That takes O(h), not O(n).

Test with an empty tree, a single node, deletion of the root, and sorted input.

## When to use it

Use a balanced BST when you need keys in order together with updates: range queries, the nearest key, or the current minimum and maximum. In practice you use a library's sorted map instead of writing one.

Use a hash table for plain lookup, which is O(1) on average. Use a sorted array with binary search when the keys rarely change. Use a heap when you only need the smallest or largest key.
