---
id: lesson-011
slug: linked-lists
title: Linked lists
section: data-structures
order: 4
summary: Chain nodes with references to insert and remove without shifting, at the price of losing fast access by index.
minutes: 10
has_code: true
visualization: linked-list-reversal
related_lessons: [complexity-analysis, hash-tables]
related_problems: []
rapid_fire_topics: [linked-lists]
self_check:
  - question: Inserting into a linked list is often called constant time. When is that claim false?
    answer: It holds only when you already have a reference to the node next to the position. If you must first find the position by index or value, the search costs O(n).
  - question: Why does in-place reversal save the next node before it changes the current node's link?
    answer: The link is the only way to reach the rest of the list. Overwriting it first would lose every node after the current one.
  - question: What problem does a dummy node before the head solve when you remove nodes?
    answer: The head has no predecessor. With a dummy node every real node has one, so removing the first node needs no special case.
  - question: Two pointers start at the head, one moving one step and one moving two. Why must they meet if the list has a cycle?
    answer: Once both are in the cycle, the distance from the fast pointer forward to the slow one shrinks by exactly one per move, so it reaches zero within one trip around the cycle.
---

A **linked list** stores a sequence as separate **nodes**. Each node holds a value and a reference to the next node. The list itself keeps a reference to the first node, called the **head**.

Interviewers ask about linked lists because a short task exposes how carefully you handle references. One assignment in the wrong order loses half the list, and the empty and one-node cases break careless code.

## Intuition

Think of a treasure hunt. Each clue card carries a message and says where the next card is. To read the fifth card you follow the first four. To add a card between the second and third, you write the third card's location on the new card, then change the second card to point to the new one. No other card moves.

An array is different: its elements sit side by side, so it can jump to the fifth one directly, but inserting in the middle shifts everything after it.

## How it works

```text
head
 |
 v
[1 | *]--->[2 | *]--->[3 | null]
```

In a **singly linked list**, each node has only a `next` reference. The last node's `next` is empty (`null`, `None` or `nullptr`). A **doubly linked list** adds a `prev` reference, so you can walk both ways and remove a node when you hold only that node. It costs one more reference per node and more links to keep correct. A **tail** reference to the last node makes appending O(1).

### Insert and remove

To insert `node` after `before`, set the new link first:

```text
node.next = before.next
before.next = node
```

To remove the node after `before`, skip it: `before.next = before.next.next`, after checking that there is a node to remove. A **dummy node** (also called a sentinel) placed before the head gives every real node a predecessor, so you don't need a special case for the head.

You may get only the node to delete, with no head. Copy the next node's value into it, then unlink the next node:

```text
node.value = node.next.value
node.next = node.next.next
```

This takes O(1) time, with limits. It fails on the last node, which has no next node. It also removes a different node object from the one you hold, so other references to that next node, including a tail reference, now point outside the list.

### Reverse in place

Walk the list and turn each link around. Keep three references: the reversed part (`previous`), the node you are changing (`current`) and the rest (`following`).

```text
start:   null    1 -> 2 -> 3
step 1:  null <- 1    2 -> 3
step 2:  null <- 1 <- 2    3
step 3:  null <- 1 <- 2 <- 3
```

At the end, `previous` is the new head.

### Slow and fast pointers

Move one pointer by one node and another by two. When the fast one reaches the end, the slow one is near the middle. If the list loops back on itself, the fast pointer never reaches an end. Instead it catches the slow one inside the loop. This method, often credited to Floyd, detects a cycle in O(n) time and O(1) space.

To find where the cycle starts, move one pointer back to the head, then move both one node at a time. They meet at the first node of the cycle. In this list, node 5 links back to node 3:

```text
1 -> 2 -> 3 -> 4 -> 5
          ^---------'

move:       0  1  2  3
slow:       1  2  3  4
fast:       1  3  5  4    they meet at 4

from head:  1  2  3
from 4:     4  5  3       they meet at 3, the start
```

It works because the fast pointer has gone twice as far as the slow one, so the slow pointer's distance from the head, d, is a whole number of laps. A pointer that starts d steps ahead of the head pointer is therefore at the same place in the loop, and the two meet as soon as the head pointer enters it.

### In the standard libraries

| Language | What you get |
|---|---|
| Python | No linked list type. `collections.deque` gives fast appends and pops at both ends |
| Java | `LinkedList`, a doubly linked list |
| C++ | `std::list` (doubly linked) and `std::forward_list` (singly linked) |
| JavaScript | No linked list type |

## Code

The program builds a list, reverses it in place, then removes every 4 with a dummy node. One of them is the last node.

```python
class Node:
    def __init__(self, value, next=None):
        self.value = value
        self.next = next


def reverse(head):
    previous = None
    current = head
    while current:
        following = current.next
        current.next = previous
        previous, current = current, following
    return previous


def remove(head, value):
    dummy = Node(0, head)
    before = dummy
    while before.next:
        if before.next.value == value:
            before.next = before.next.next
        else:
            before = before.next
    return dummy.next


def show(head):
    parts = []
    while head:
        parts.append(str(head.value))
        head = head.next
    print(" -> ".join(parts))


head = None
for value in (9, 12, 4, 7, 4):  # Adding at the front turns the order around.
    head = Node(value, head)
show(head)
head = reverse(head)
show(head)
show(remove(head, 4))
```

```java
import java.util.StringJoiner;

public class Main {
    static class Node {
        int value;
        Node next;

        Node(int value, Node next) {
            this.value = value;
            this.next = next;
        }
    }

    static Node reverse(Node head) {
        Node previous = null;
        Node current = head;
        while (current != null) {
            Node following = current.next;
            current.next = previous;
            previous = current;
            current = following;
        }
        return previous;
    }

    static Node remove(Node head, int value) {
        Node dummy = new Node(0, head);
        Node before = dummy;
        while (before.next != null) {
            if (before.next.value == value) before.next = before.next.next;
            else before = before.next;
        }
        return dummy.next;
    }

    static void show(Node head) {
        StringJoiner parts = new StringJoiner(" -> ");
        for (Node node = head; node != null; node = node.next) parts.add(String.valueOf(node.value));
        System.out.println(parts);
    }

    public static void main(String[] args) {
        Node head = null;
        // Adding at the front turns the order around.
        for (int value : new int[] {9, 12, 4, 7, 4}) head = new Node(value, head);
        show(head);
        head = reverse(head);
        show(head);
        show(remove(head, 4));
    }
}
```

```cpp
#include <iostream>
#include <vector>

struct Node {
    int value;
    Node* next;
};

Node* reverse(Node* head) {
    Node* previous = nullptr;
    Node* current = head;
    while (current) {
        Node* following = current->next;
        current->next = previous;
        previous = current;
        current = following;
    }
    return previous;
}

Node* remove(Node* head, int value) {
    Node dummy{0, head};
    Node* before = &dummy;
    while (before->next) {
        if (before->next->value == value) before->next = before->next->next;
        else before = before->next;
    }
    return dummy.next;
}

void show(const Node* head) {
    for (const Node* node = head; node; node = node->next) {
        std::cout << node->value << (node->next ? " -> " : "");
    }
    std::cout << "\n";
}

int main() {
    // The vector owns the nodes and frees them. It never grows, so pointers to its elements stay valid.
    const std::vector<int> values = {4, 7, 4, 12, 9};
    std::vector<Node> nodes(values.size());
    for (std::size_t i = 0; i < values.size(); ++i) {
        nodes[i] = {values[i], i + 1 < values.size() ? &nodes[i + 1] : nullptr};
    }
    Node* head = &nodes[0];
    show(head);
    head = reverse(head);
    show(head);
    show(remove(head, 4));
}
```

```typescript
class ListNode {
  value: number;
  next: ListNode | null;

  constructor(value: number, next: ListNode | null) {
    this.value = value;
    this.next = next;
  }
}

function reverse(head: ListNode | null): ListNode | null {
  let previous: ListNode | null = null;
  let current = head;
  while (current) {
    const following: ListNode | null = current.next;
    current.next = previous;
    previous = current;
    current = following;
  }
  return previous;
}

function remove(head: ListNode | null, value: number): ListNode | null {
  const dummy = new ListNode(0, head);
  let before = dummy;
  while (before.next) {
    if (before.next.value === value) before.next = before.next.next;
    else before = before.next;
  }
  return dummy.next;
}

function show(head: ListNode | null): void {
  const parts: number[] = [];
  for (let node = head; node; node = node.next) parts.push(node.value);
  console.log(parts.join(" -> "));
}

let head: ListNode | null = null;
// Adding at the front turns the order around.
for (const value of [9, 12, 4, 7, 4]) head = new ListNode(value, head);
show(head);
head = reverse(head);
show(head);
show(remove(head, 4));
```

All four print:

```text
4 -> 7 -> 4 -> 12 -> 9
9 -> 12 -> 4 -> 7 -> 4
9 -> 12 -> 7
```

The C++ version doesn't delete the removed node because the vector still owns it. If you allocate each node with `new`, you must `delete` it yourself, or give the list ownership through smart pointers.

## Complexity

| Operation | Linked list | Dynamic array |
|---|---|---|
| Read by index | O(n) | O(1) |
| Search by value | O(n) | O(n) |
| Insert or remove at the front | O(1) | O(n) |
| Append | O(1) with a tail reference | O(1) amortized |
| Insert after a node you hold | O(1) | O(n) |
| Remove a node you hold | O(1) doubly linked, O(n) singly linked (but see the copy trick) | O(n) |
| Remove the last node | O(1) doubly linked with a tail, O(n) singly linked even with a tail | O(1) amortized |
| Reverse in place | O(n) time, O(1) space | O(n) time, O(1) space |

**Why access is O(n).** The only way to reach node i is to follow i links. A doubly linked list can start from the nearer end, as Java's `LinkedList` does, which halves the walk but keeps it linear.

**Why insertion is O(1).** It changes a fixed number of links, however long the list is. Finding the place is a separate cost.

**Why removal differs.** To unlink a node you must change its predecessor's `next`. A doubly linked node knows its predecessor. In a singly linked list you search for it from the head. A tail reference doesn't help, because the new tail is the node before the old one.

**Reversal** visits each node once and keeps three references. A recursive reversal also takes O(n) time but uses O(n) stack space, and can overflow the stack on a long list.

A list of n nodes uses O(n) space, with one or two references of overhead per value plus the cost of allocating each node.

## Common mistakes

- **Losing the rest of the list.** Save `next` before you overwrite it.
- **Reading through an empty reference.** Check the node before you read `node.next.value`.
- **Forgetting the head or tail.** After a change, return the new head and update the tail if you keep one.
- **Advancing after a removal.** When you remove `before.next`, stay on `before`, or you skip the following node.
- **Leaving a cycle.** When you split or reorder a list, set the last node's `next` to empty.
- **Comparing values when you mean nodes.** Cycle detection asks whether two references point to the same node. Equal values don't prove that.

Test with an empty list, one node, two nodes, and a change at the head and at the tail.

## When to use it

Use a linked list when you hold references to nodes and insert, remove or move them often. An **LRU (least recently used) cache** pairs a hash table with a doubly linked list: the table finds an entry's node in constant time on average, and the list moves it to the front or evicts the last one in constant time. It is also a simple way to join whole sequences: `std::list::splice` can move an entire list into another without copying elements.

Choose an array or a dynamic array when you read by index or iterate often. Its elements are contiguous, which processor caches handle well, while list nodes can be scattered in memory. For a plain queue or stack, prefer `deque` in Python and `ArrayDeque` in Java. Java's documentation says that `ArrayDeque` is likely to be faster than `LinkedList` as a queue.
