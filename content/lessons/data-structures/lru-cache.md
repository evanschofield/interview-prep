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
  - question: Why is the list usually doubly linked?
    answer: To unlink a node that the table gives you, you need its predecessor, which a doubly linked node holds. With a singly linked list, the table can store each predecessor instead.
  - question: Why does a list node store the key as well as the value?
    answer: On eviction you start from the oldest node and must remove its entry from the hash table, which needs the key.
  - question: In a LinkedHashMap, what does the accessOrder constructor argument change?
    answer: With true, iteration order runs from least to most recently accessed, and get moves an entry. With false, the order is insertion order.
---

A **cache** keeps a limited number of results close at hand. When it is full, it needs an **eviction policy**: which entry to drop. **Least recently used** (LRU) drops the entry that nobody has read or written for the longest time.

It is a favorite interview question because the required bounds, `get` and `put` in constant time on average, force you to combine two structures and to keep them consistent.

## Intuition

A shelf beside your stove holds four spice jars. Each jar goes back at the left end after you use it. When you fetch a jar from the pantry and the shelf is full, the jar at the right end goes back to the pantry. The order on the shelf records recency without any timestamps.

## How it works

- A **hash table** maps each key to its node.
- A **doubly linked list** keeps the nodes from newest to oldest.

```text
table:  "lima" --+                 "quito" --+
                 v                             v
head <-> [lima: 21] <-> ... <-> [quito: 14] <-> tail
          newest                       oldest
```

- **get(key):** look up the node. If it is missing, report a miss. Otherwise unlink it, put it at the front and return its value.
- **put(key, value):** if the key exists, change the value and move the node to the front. Otherwise, if the cache is full, remove the node before the tail and delete its key from the table. Then add the new node at the front.

`head` and `tail` here are **sentinel** nodes that hold no data. They give every real node a neighbor on both sides, so there are no special cases for an empty list or for the ends.

Why not other structures? An array ordered by recency costs O(n) to move an item to the front. Timestamps in a hash table make you scan for the oldest. A heap of timestamps works, but costs O(log n) per use.

A doubly linked list is the usual choice because unlinking a node needs its predecessor. A singly linked list also works if the table stores each key's predecessor node instead of its own node, at the price of updating more table entries on each move.

### What the libraries offer

- **Python** `collections.OrderedDict` remembers order and has `move_to_end(key)` and `popitem(last=False)`, which together make an LRU cache in a few lines. A plain `dict` keeps insertion order too, and the `collections` documentation shows how to imitate both methods, but it says that `OrderedDict` handles frequent reordering better. To cache the results of a function, use the decorator `functools.lru_cache`.
- **Java** `LinkedHashMap` keeps a doubly linked list through its entries. With the constructor argument `accessOrder` set to `true`, `get` moves an entry to the end. Override `removeEldestEntry` to evict automatically.
- **C++** has no such container. Pair `std::list` with `std::unordered_map`, storing list iterators in the map. `splice` moves a node without copying it, and the iterator stays valid.
- **JavaScript** `Map` iterates in insertion order. Setting an existing key keeps its place, so delete the key and set it again to mark it as used. The first key of the map is then the oldest.

## Code

All four programs run the same operations on a cache of capacity 3 that holds temperatures by city. Python writes the list by hand, which is what an interviewer usually wants to see. The others show the library tools. `get` returns an empty value for a missing key, and the program prints `miss`.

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
            return None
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


def show(cache, city):
    degrees = cache.get(city)
    print(city, "miss" if degrees is None else degrees)


cache = LRUCache(3)
cache.put("oslo", 4)
cache.put("lima", 19)
cache.put("cairo", 27)
show(cache, "lima")
show(cache, "oslo")
cache.put("quito", 14)  # evicts cairo
show(cache, "cairo")
cache.put("lima", 21)  # an update, so nothing is evicted
cache.put("perth", 31)  # evicts oslo
for city in ("quito", "oslo", "perth", "lima"):
    show(cache, city)
```

```java
import java.util.LinkedHashMap;
import java.util.Map;

public class Main {
    static class LruCache {
        private final LinkedHashMap<String, Integer> entries;

        LruCache(int capacity) {
            // The third argument, true, orders entries by access instead of by insertion.
            entries = new LinkedHashMap<>(16, 0.75f, true) {
                @Override
                protected boolean removeEldestEntry(Map.Entry<String, Integer> eldest) {
                    return size() > capacity;
                }
            };
        }

        /** The value, or null if the key is missing. */
        Integer get(String key) {
            return entries.get(key);
        }

        void put(String key, int value) {
            entries.put(key, value);
        }
    }

    static void show(LruCache cache, String city) {
        Integer degrees = cache.get(city);
        System.out.println(city + " " + (degrees == null ? "miss" : degrees.toString()));
    }

    public static void main(String[] args) {
        var cache = new LruCache(3);
        cache.put("oslo", 4);
        cache.put("lima", 19);
        cache.put("cairo", 27);
        show(cache, "lima");
        show(cache, "oslo");
        cache.put("quito", 14); // evicts cairo
        show(cache, "cairo");
        cache.put("lima", 21); // an update, so nothing is evicted
        cache.put("perth", 31); // evicts oslo
        for (String city : new String[] {"quito", "oslo", "perth", "lima"}) show(cache, city);
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <list>
#include <optional>
#include <string>
#include <unordered_map>
#include <utility>

class LruCache {
public:
    explicit LruCache(std::size_t capacity) : capacity(capacity) {}
    // A copied index would point into the original's list.
    LruCache(const LruCache&) = delete;
    LruCache& operator=(const LruCache&) = delete;

    std::optional<int> get(const std::string& key) {
        auto found = index.find(key);
        if (found == index.end()) return std::nullopt;
        // splice moves the list node to the front. The iterator in the index stays valid.
        entries.splice(entries.begin(), entries, found->second);
        return found->second->second;
    }

    void put(const std::string& key, int value) {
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
    using Entries = std::list<std::pair<std::string, int>>;
    Entries entries;  // newest first
    std::unordered_map<std::string, Entries::iterator> index;
};

void show(LruCache& cache, const std::string& city) {
    auto degrees = cache.get(city);
    std::cout << city << " " << (degrees ? std::to_string(*degrees) : "miss") << "\n";
}

int main() {
    LruCache cache(3);
    cache.put("oslo", 4);
    cache.put("lima", 19);
    cache.put("cairo", 27);
    show(cache, "lima");
    show(cache, "oslo");
    cache.put("quito", 14);  // evicts cairo
    show(cache, "cairo");
    cache.put("lima", 21);  // an update, so nothing is evicted
    cache.put("perth", 31);  // evicts oslo
    for (const char* city : {"quito", "oslo", "perth", "lima"}) show(cache, city);
}
```

```typescript
// A Map iterates in insertion order, so its first key is the least recently used
// as long as you delete and insert again on every use.
class LruCache {
  private entries = new Map<string, number>();
  private capacity: number;

  constructor(capacity: number) {
    this.capacity = capacity;
  }

  get(key: string): number | undefined {
    const value = this.entries.get(key);
    if (value === undefined) return undefined;
    this.entries.delete(key);
    this.entries.set(key, value);
    return value;
  }

  put(key: string, value: number): void {
    if (this.capacity <= 0) return;
    this.entries.delete(key);
    if (this.entries.size === this.capacity) {
      this.entries.delete(this.entries.keys().next().value!);
    }
    this.entries.set(key, value);
  }
}

function show(cache: LruCache, city: string): void {
  console.log(`${city} ${cache.get(city) ?? "miss"}`);
}

const cache = new LruCache(3);
cache.put("oslo", 4);
cache.put("lima", 19);
cache.put("cairo", 27);
show(cache, "lima");
show(cache, "oslo");
cache.put("quito", 14); // evicts cairo
show(cache, "cairo");
cache.put("lima", 21); // an update, so nothing is evicted
cache.put("perth", 31); // evicts oslo
for (const city of ["quito", "oslo", "perth", "lima"]) show(cache, city);
```

All four print:

```text
lima 19
oslo 4
cairo miss
quito 14
oslo miss
perth 31
lima 21
```

All four versions store nothing when the capacity is 0. The C++ class deletes its copy constructor and copy assignment: a copied map would still hold iterators into the original's list. Ask the interviewer what yours should do.

## Complexity

| Operation | Time |
|---|---|
| `get`, hit or miss | O(1) average |
| `put`, new or existing key | O(1) average |
| Eviction | O(1) average |
| Space | O(capacity) |

These count one hash of a key as constant. A string key of length L costs O(L) to hash and compare.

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
