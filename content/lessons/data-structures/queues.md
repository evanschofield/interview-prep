---
id: lesson-013
slug: queues
title: Queues
section: data-structures
order: 6
summary: Serve items in the order they arrive, using a ring buffer, a linked list or two stacks.
minutes: 8
has_code: true
related_lessons: [stacks, deques, linked-lists, amortized-analysis, concurrency]
related_problems: [seat-holds]
rapid_fire_topics: [stacks-and-queues]
self_check:
  - question: Why is pop(0) on a Python list a poor way to remove from a queue?
    answer: Removing the first element shifts all the others, so it costs O(n). collections.deque removes from the front in O(1).
  - question: A ring buffer stores a head index and a size. Where does the next item go?
    answer: At (head + size) modulo the capacity, provided the size is less than the capacity.
  - question: A queue built from two stacks sometimes moves every item at once. Why is removal still O(1) amortized?
    answer: Each item is pushed to the first stack once, moved to the second once and popped once. That is a constant amount of work per item over any sequence.
  - question: In breadth-first search, why do you mark a node as seen when you add it to the queue and not when you remove it?
    answer: Otherwise several neighbors can add the same node before it comes out, which repeats work and can make the queue much larger than the number of nodes.
---

A **queue** is a collection where you add at the **back** and remove from the **front**. The first item in is the first out, called **FIFO**. Adding is **enqueue** and removing is **dequeue**.

Interviewers ask about queues in breadth-first search, scheduling and producer-consumer design, and they like to ask you to build one from a fixed array or from two stacks.

## Intuition

A print queue prints documents in the order you sent them. Nobody's document waits forever behind newer ones. That fairness is the point: a stack would keep serving the newest and could leave the first one waiting.

## How it works

```text
          front                back
dequeue <-  [ A ][ B ][ C ]  <- enqueue
```

### Why a plain array is not enough

If you remove from the start of an array, the rest shift down, which costs O(n). Two structures avoid that.

A **linked list** with head and tail references removes at the head and appends at the tail in O(1).

A **ring buffer** (circular array) keeps the items in place and moves the indexes instead. Positions wrap around with the remainder operator.

```text
capacity 4
              0   1   2   3      head  size
enqueue 1,2  [1] [2] [ ] [ ]      0     2
dequeue      [ ] [2] [ ] [ ]      1     1
enqueue 3,4  [ ] [2] [3] [4]      1     3
enqueue 5    [5] [2] [3] [4]      1     4   wrapped, full
```

The next free slot is `(head + size) % capacity`. Keeping `size` tells full from empty. With only head and tail indexes, both states look alike unless you add something, such as a full flag or one slot that always stays unused.

A fixed buffer must decide what to do when full: reject the item, block the sender, drop the oldest, or grow. Growing means copying the items in queue order to a larger array.

### A queue from two stacks

Push new items onto an **inbox** stack. To remove, pop from an **outbox** stack. Only when the outbox is empty, move everything from the inbox, which reverses the order.

```text
push 1, 2, 3   inbox [1 2 3]   outbox []
pop            inbox []        outbox [3 2]   -> 1
push 4         inbox [4]       outbox [3 2]
pop            inbox [4]       outbox [3]     -> 2
```

Never move items while the outbox still has some: the newer ones would jump the line.

### Related structures

- A **deque** adds and removes at both ends. It can serve as a queue.
- A **priority queue** removes the most urgent item, not the oldest. It is usually a heap, a tree that keeps the most urgent item on top.
- A **blocking queue** makes a consumer wait while it is empty, and a producer wait while it is full.
- A **monotonic deque** answers sliding window maximum questions. See the deques lesson.

| Language | Queue |
|---|---|
| Python | `collections.deque` with `append` and `popleft`. `queue.Queue` adds blocking for threads |
| Java | `ArrayDeque` with `offer`, `poll` and `peek`. `ArrayBlockingQueue` for threads |
| C++ | `std::queue` with `push`, `front` and `pop` |
| TypeScript | No queue class. Keep an array and a head index, or write a ring buffer |

In Java, `offer`, `poll` and `peek` report failure with `false` or `null`, while `add`, `remove` and `element` throw. `deque`, `std::queue` and `ArrayDeque` never make a thread wait for an item. `std::queue` and `ArrayDeque` also aren't safe to share between threads without synchronization.

### Breadth-first search

A queue visits a graph level by level: take a node, add its unseen neighbors to the back. All nodes at distance 1 leave the queue before any at distance 2, so the first time you reach a node is by a path with the fewest edges.

Mark a node as seen when you add it, not when you remove it. Otherwise several neighbors can add the same node before it comes out, and the queue can grow far beyond the number of nodes.

## Code

The program fills and drains a fixed ring buffer, then runs a queue made of two stacks.

```python
class Ring:
    def __init__(self, capacity):
        self.slots = [None] * capacity
        self.head = 0
        self.size = 0

    def offer(self, value):
        if self.size == len(self.slots):
            return False
        self.slots[(self.head + self.size) % len(self.slots)] = value
        self.size += 1
        return True

    def poll(self):
        if self.size == 0:
            return None
        value = self.slots[self.head]
        self.slots[self.head] = None
        self.head = (self.head + 1) % len(self.slots)
        self.size -= 1
        return value


class TwoStacks:
    def __init__(self):
        self.inbox = []
        self.outbox = []

    def push(self, value):
        self.inbox.append(value)

    def pop(self):
        """Removes the oldest item. The queue must not be empty."""
        if not self.outbox:
            while self.inbox:
                self.outbox.append(self.inbox.pop())
        return self.outbox.pop()


ring = Ring(3)
print(*("yes" if ring.offer(v) else "no" for v in (1, 2, 3, 4)))
first = ring.poll()
ring.offer(5)
print(first, ring.poll(), ring.poll(), ring.poll())
print("empty" if ring.poll() is None else "not empty")

queue = TwoStacks()
for value in (1, 2, 3):
    queue.push(value)
taken = [queue.pop()]
queue.push(4)
taken += [queue.pop(), queue.pop(), queue.pop()]
print(*taken)
```

```java
import java.util.ArrayDeque;
import java.util.StringJoiner;

public class Main {
    static class Ring {
        private final Integer[] slots;
        private int head;
        private int size;

        Ring(int capacity) {
            slots = new Integer[capacity];
        }

        boolean offer(int value) {
            if (size == slots.length) return false;
            slots[(head + size) % slots.length] = value;
            size++;
            return true;
        }

        Integer poll() {
            if (size == 0) return null;
            Integer value = slots[head];
            slots[head] = null;
            head = (head + 1) % slots.length;
            size--;
            return value;
        }
    }

    static class TwoStacks {
        private final ArrayDeque<Integer> inbox = new ArrayDeque<>();
        private final ArrayDeque<Integer> outbox = new ArrayDeque<>();

        void push(int value) {
            inbox.push(value);
        }

        /** Removes the oldest item. The queue must not be empty. */
        int pop() {
            if (outbox.isEmpty()) {
                while (!inbox.isEmpty()) outbox.push(inbox.pop());
            }
            return outbox.pop();
        }
    }

    public static void main(String[] args) {
        var ring = new Ring(3);
        var accepted = new StringJoiner(" ");
        for (int v = 1; v <= 4; v++) accepted.add(ring.offer(v) ? "yes" : "no");
        System.out.println(accepted);
        Integer first = ring.poll();
        ring.offer(5);
        System.out.println(first + " " + ring.poll() + " " + ring.poll() + " " + ring.poll());
        System.out.println(ring.poll() == null ? "empty" : "not empty");

        var queue = new TwoStacks();
        for (int value = 1; value <= 3; value++) queue.push(value);
        var taken = new StringJoiner(" ");
        taken.add(String.valueOf(queue.pop()));
        queue.push(4);
        for (int i = 0; i < 3; i++) taken.add(String.valueOf(queue.pop()));
        System.out.println(taken);
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <optional>
#include <stack>
#include <vector>

class Ring {
public:
    explicit Ring(std::size_t capacity) : slots(capacity) {}

    bool offer(int value) {
        if (size == slots.size()) return false;
        slots[(head + size) % slots.size()] = value;
        ++size;
        return true;
    }

    std::optional<int> poll() {
        if (size == 0) return std::nullopt;
        int value = slots[head];
        head = (head + 1) % slots.size();
        --size;
        return value;
    }

private:
    std::vector<int> slots;
    std::size_t head = 0;
    std::size_t size = 0;
};

class TwoStacks {
public:
    void push(int value) { inbox.push(value); }

    // Removes the oldest item. The queue must not be empty.
    int pop() {
        if (outbox.empty()) {
            while (!inbox.empty()) {
                outbox.push(inbox.top());
                inbox.pop();
            }
        }
        int value = outbox.top();
        outbox.pop();
        return value;
    }

private:
    std::stack<int> inbox;
    std::stack<int> outbox;
};

int main() {
    Ring ring(3);
    for (int v = 1; v <= 4; ++v) std::cout << (v > 1 ? " " : "") << (ring.offer(v) ? "yes" : "no");
    std::cout << "\n";
    int first = *ring.poll();
    ring.offer(5);
    std::cout << first;
    for (int i = 0; i < 3; ++i) std::cout << " " << *ring.poll();
    std::cout << "\n" << (ring.poll() ? "not empty" : "empty") << "\n";

    TwoStacks queue;
    for (int value : {1, 2, 3}) queue.push(value);
    std::cout << queue.pop();
    queue.push(4);
    for (int i = 0; i < 3; ++i) std::cout << " " << queue.pop();
    std::cout << "\n";
}
```

```typescript
class Ring {
  private slots: (number | undefined)[];
  private head = 0;
  private size = 0;

  constructor(capacity: number) {
    this.slots = new Array<number | undefined>(capacity);
  }

  offer(value: number): boolean {
    if (this.size === this.slots.length) return false;
    this.slots[(this.head + this.size) % this.slots.length] = value;
    this.size++;
    return true;
  }

  poll(): number | undefined {
    if (this.size === 0) return undefined;
    const value = this.slots[this.head];
    this.slots[this.head] = undefined;
    this.head = (this.head + 1) % this.slots.length;
    this.size--;
    return value;
  }
}

class TwoStacks {
  private inbox: number[] = [];
  private outbox: number[] = [];

  push(value: number): void {
    this.inbox.push(value);
  }

  /** Removes the oldest item. The queue must not be empty. */
  pop(): number {
    if (this.outbox.length === 0) {
      while (this.inbox.length > 0) this.outbox.push(this.inbox.pop()!);
    }
    return this.outbox.pop()!;
  }
}

const ring = new Ring(3);
console.log([1, 2, 3, 4].map((v) => (ring.offer(v) ? "yes" : "no")).join(" "));
const first = ring.poll();
ring.offer(5);
console.log([first, ring.poll(), ring.poll(), ring.poll()].join(" "));
console.log(ring.poll() === undefined ? "empty" : "not empty");

const queue = new TwoStacks();
for (const value of [1, 2, 3]) queue.push(value);
const taken = [queue.pop()];
queue.push(4);
taken.push(queue.pop(), queue.pop(), queue.pop());
console.log(taken.join(" "));
```

All four print:

```text
yes yes yes no
1 2 3 5
empty
1 2 3 4
```

## Complexity

| Implementation | Enqueue | Dequeue |
|---|---|---|
| Fixed ring buffer | O(1) | O(1) |
| Growing ring buffer | O(1) amortized | O(1) |
| Linked list with head and tail | O(1) | O(1) |
| Two stacks on dynamic arrays | O(1) amortized | O(1) amortized, O(n) worst |
| Array, removing from the front by shifting | O(1) amortized | O(n) |

A ring buffer uses O(capacity) space, even when nearly empty. The linked and two-stack queues use O(n). Breadth-first search takes O(V + E) time for V nodes and E edges with adjacency lists, and O(V) space for the queue and the seen set. The time bound assumes that each test of the seen set takes constant time.

## Common mistakes

- **Using `pop(0)` or `shift()` in a long loop.** `pop(0)` is O(n). The JavaScript specification defines `shift` as moving each later element, so don't rely on an engine to do better.
- **A head index that only grows.** It's fine for one search, but in a long-running queue the dead prefix keeps using memory.
- **Confusing full with empty** in a ring buffer.
- **An unbounded queue between a fast producer and a slow consumer.** It grows until memory runs out. A bound creates **backpressure**, which slows the producer.

## When to use it

Use a queue to keep arrival order: breadth-first search, task and message processing, buffering between parts that run at different speeds, and keeping events in a time window.

Don't use it when the newest item should go first (a stack), when priority matters (a heap), or when you must find items in the middle by key.
