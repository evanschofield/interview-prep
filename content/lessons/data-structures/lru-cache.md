---
id: lesson-024
slug: lru-cache
title: LRU cache
section: data-structures
order: 17
summary: Combine a hash table and a linked list to evict the least recently used entry in constant time on average.
minutes: 8
has_code: true
related_lessons: [hash-tables, linked-lists, queues]
related_problems: []
rapid_fire_topics: [caching, hash-tables]
self_check:
  - question: Why does an LRU cache need both a hash table and a linked list?
    answer: The table finds an entry by key, and the list keeps the order of use. Either one alone makes the other job cost O(n).
  - question: Why must the list be doubly linked?
    answer: To move or remove a node that the table gives you, you need its predecessor. A singly linked list would have to search for it.
  - question: Why does a list node store the key as well as the value?
    answer: On eviction you start from the oldest node and must remove its entry from the hash table, which needs the key.
  - question: In a LinkedHashMap, what does the accessOrder constructor argument change?
    answer: With true, iteration order runs from least to most recently accessed, and get moves an entry. With false, the order is insertion order.
---

A **cache** keeps a limited number of results close at hand. When it is full, it needs an **eviction policy**: which entry to drop. **Least recently used** (LRU) drops the entry that nobody has read or written for the longest time.

It is a favorite interview question because the required bounds, `get` and `put` in constant time on average, force you to combine two structures and to keep them consistent.

## Intuition

Your desk has room for five folders. Each time you use one, you put it on top of the pile. When a new folder arrives and the desk is full, the one at the bottom goes back to the cabinet. The pile order records recency without any timestamps.

## How it works

- A **hash table** maps each key to its node.
- A **doubly linked list** keeps the nodes from newest to oldest.

```text
table:  key 3 --+       key 1 --+
                v               v
head <-> [3: c] <-> ... <-> [1: a] <-> tail
          newest              oldest
```

- **get(key):** look up the node. If it is missing, report a miss. Otherwise unlink it, put it at the front and return its value.
- **put(key, value):** if the key exists, change the value and move the node to the front. Otherwise, if the cache is full, remove the node before the tail and delete its key from the table. Then add the new node at the front.

`head` and `tail` here are **sentinel** nodes that hold no data. They give every real node a neighbor on both sides, so there are no special cases for an empty list or for the ends.

Why not other structures? An array ordered by recency costs O(n) to move an item to the front. Timestamps in a hash table make you scan for the oldest. A heap of timestamps works, but costs O(log n) per use.

### What the libraries offer

- **Python** `collections.OrderedDict` remembers order and has `move_to_end(key)` and `popitem(last=False)`, which together make an LRU cache in a few lines. A plain `dict` keeps insertion order too, and the `collections` documentation shows how to imitate both methods, but it says that `OrderedDict` handles frequent reordering better. To cache the results of a function, use the decorator `functools.lru_cache`.
- **Java** `LinkedHashMap` keeps a doubly linked list through its entries. With the constructor argument `accessOrder` set to `true`, `get` moves an entry to the end. Override `removeEldestEntry` to evict automatically.
- **C++** has no such container. Pair `std::list` with `std::unordered_map`, storing list iterators in the map. `splice` moves a node without copying it, and the iterator stays valid.
- **JavaScript** `Map` iterates in insertion order. Setting an existing key keeps its place, so delete the key and set it again to mark it as used. The first key of the map is then the oldest.

## Code

All four programs use a cache of capacity 2 and the same operations. Python writes the list by hand, which is what an interviewer usually wants to see. The others show the library tools. A miss returns -1.

```python
class Node:
    def __init__(self, key=None, value=None):
        self.key = key
        self.value = value
        self.prev = self.next = None


class LRUCache:
    def __init__(self, capacity):
        self.capacity = capacity
        self.nodes = {}
        # Two sentinels: the newest entry follows head, and the oldest precedes tail.
        self.head, self.tail = Node(), Node()
        self.head.next, self.tail.prev = self.tail, self.head

    def _unlink(self, node):
        node.prev.next, node.next.prev = node.next, node.prev

    def _push_front(self, node):
        node.prev, node.next = self.head, self.head.next
        node.next.prev = node
        self.head.next = node

    def get(self, key):
        node = self.nodes.get(key)
        if node is None:
            return -1
        self._unlink(node)
        self._push_front(node)
        return node.value

    def put(self, key, value):
        if self.capacity <= 0:
            return
        node = self.nodes.get(key)
        if node:
            node.value = value
            self._unlink(node)
        else:
            if len(self.nodes) == self.capacity:
                oldest = self.tail.prev
                self._unlink(oldest)
                del self.nodes[oldest.key]
            node = self.nodes[key] = Node(key, value)
        self._push_front(node)


cache = LRUCache(2)
cache.put(1, 1)
cache.put(2, 2)
print(cache.get(1))
cache.put(3, 3)  # evicts key 2
print(cache.get(2))
print(cache.get(3))
cache.put(1, 10)
cache.put(4, 4)  # evicts key 3
print(cache.get(1))
print(cache.get(3))
print(cache.get(4))
```

```java
import java.util.LinkedHashMap;
import java.util.Map;

public class Main {
    static class LruCache {
        private final LinkedHashMap<Integer, Integer> entries;

        LruCache(int capacity) {
            // The third argument, true, orders entries by access instead of by insertion.
            entries = new LinkedHashMap<>(16, 0.75f, true) {
                @Override
                protected boolean removeEldestEntry(Map.Entry<Integer, Integer> eldest) {
                    return size() > capacity;
                }
            };
        }

        int get(int key) {
            return entries.getOrDefault(key, -1);
        }

        void put(int key, int value) {
            entries.put(key, value);
        }
    }

    public static void main(String[] args) {
        var cache = new LruCache(2);
        cache.put(1, 1);
        cache.put(2, 2);
        System.out.println(cache.get(1));
        cache.put(3, 3); // evicts key 2
        System.out.println(cache.get(2));
        System.out.println(cache.get(3));
        cache.put(1, 10);
        cache.put(4, 4); // evicts key 3
        System.out.println(cache.get(1));
        System.out.println(cache.get(3));
        System.out.println(cache.get(4));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <list>
#include <unordered_map>
#include <utility>

class LruCache {
public:
    explicit LruCache(std::size_t capacity) : capacity(capacity) {}

    int get(int key) {
        auto found = index.find(key);
        if (found == index.end()) return -1;
        // splice moves the list node to the front. The iterator in the index stays valid.
        entries.splice(entries.begin(), entries, found->second);
        return found->second->second;
    }

    void put(int key, int value) {
        if (capacity == 0) return;
        if (auto found = index.find(key); found != index.end()) {
            found->second->second = value;
            entries.splice(entries.begin(), entries, found->second);
            return;
        }
        if (entries.size() == capacity) {
            index.erase(entries.back().first);
            entries.pop_back();
        }
        entries.emplace_front(key, value);
        index[key] = entries.begin();
    }

private:
    std::size_t capacity;
    std::list<std::pair<int, int>> entries;  // newest first
    std::unordered_map<int, std::list<std::pair<int, int>>::iterator> index;
};

int main() {
    LruCache cache(2);
    cache.put(1, 1);
    cache.put(2, 2);
    std::cout << cache.get(1) << "\n";
    cache.put(3, 3);  // evicts key 2
    std::cout << cache.get(2) << "\n";
    std::cout << cache.get(3) << "\n";
    cache.put(1, 10);
    cache.put(4, 4);  // evicts key 3
    std::cout << cache.get(1) << "\n";
    std::cout << cache.get(3) << "\n";
    std::cout << cache.get(4) << "\n";
}
```

```typescript
// A Map iterates in insertion order, so its first key is the least recently used
// as long as you delete and insert again on every use.
class LruCache {
  private entries = new Map<number, number>();
  private capacity: number;

  constructor(capacity: number) {
    this.capacity = capacity;
  }

  get(key: number): number {
    const value = this.entries.get(key);
    if (value === undefined) return -1;
    this.entries.delete(key);
    this.entries.set(key, value);
    return value;
  }

  put(key: number, value: number): void {
    if (this.capacity <= 0) return;
    this.entries.delete(key);
    if (this.entries.size === this.capacity) {
      this.entries.delete(this.entries.keys().next().value!);
    }
    this.entries.set(key, value);
  }
}

const cache = new LruCache(2);
cache.put(1, 1);
cache.put(2, 2);
console.log(cache.get(1));
cache.put(3, 3); // evicts key 2
console.log(cache.get(2));
console.log(cache.get(3));
cache.put(1, 10);
cache.put(4, 4); // evicts key 3
console.log(cache.get(1));
console.log(cache.get(3));
console.log(cache.get(4));
```

All four print:

```text
1
-1
3
10
-1
4
```

All four versions store nothing when the capacity is 0. Ask the interviewer what yours should do.

## Complexity

| Operation | Time |
|---|---|
| `get`, hit or miss | O(1) average |
| `put`, new or existing key | O(1) average |
| Eviction | O(1) average |
| Space | O(capacity) |

The list operations change a fixed number of links, so they are O(1) in the worst case. The "average" comes from the hash table, where collisions or a resize can make a single operation slower.

The `Map` version has a weaker promise. The language specification only requires access that is sublinear on average, and says nothing about the cost of reading the first key. If you need a firm bound, write the linked list.

## Common mistakes

- **Forgetting that `get` counts as use.** It must move the entry.
- **Updating an existing key as if it were new,** which duplicates the node or evicts an entry for no reason.
- **Removing from the list but not the table,** so the table points to a dead node.
- **Checking fullness before checking existence.** An update never needs to evict.
- **Assuming that reads are safe to share between threads.** In an LRU cache, a read reorders the list. Java's documentation states that `get` on an access-ordered `LinkedHashMap` is a structural modification, so concurrent readers need synchronization.

Test capacity 1, updating an existing key when full, and a `get` that changes which entry goes next.

## When to use it

LRU fits when recently used items are likely to be used again, such as pages in a buffer or responses to popular requests.

It does badly when you scan once through more items than fit: the scan pushes out the useful entries and leaves ones that you won't need. A cycle over capacity + 1 keys misses every time. **Least frequently used** (LFU) keeps popular items instead, but remembers old popularity. **FIFO** evicts the oldest insertion and doesn't update on reads, which makes it cheaper. Real systems often approximate LRU to avoid reordering on every read.
