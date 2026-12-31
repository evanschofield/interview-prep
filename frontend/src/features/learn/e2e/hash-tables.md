---
id: lesson-010
slug: hash-tables
title: Hash tables
section: data-structures
order: 3
summary: Store and find values by key in constant time on average, and know what that average depends on.
minutes: 15
has_code: true
related_lessons: []
related_problems: [shortest-return, seat-holds]
rapid_fire_topics: [hash-tables]
self_check:
  - question: Why must a table with chaining still compare keys after it finds the bucket?
    answer: Different keys can land in the same bucket, so a matching bucket doesn't prove a matching key.
  - question: A table doubles its bucket array when it is full. Why is insertion still constant time on average?
    answer: Doubling after n insertions costs about n steps, and the previous doublings cost n/2, n/4 and so on. The total is under 2n, which is a constant amount per insertion.
  - question: When would you choose a balanced tree over a hash table?
    answer: When you need keys in order, range queries or the nearest key, or when you need a guaranteed logarithmic bound instead of an average.
---

A **hash table** stores pairs of keys and values and finds a value from its key without searching through the others. Python's `dict`, Java's `HashMap`, C++'s `std::unordered_map` and JavaScript's `Map` all provide this.

Interviewers ask about hash tables because they turn many quadratic solutions into linear ones, and because "constant time" hides assumptions that a strong candidate can explain.

## Intuition

Imagine a cloakroom with 8 numbered hooks. Instead of using the next free hook, the attendant works out a hook number from your name. When you return, they do the same calculation and walk straight to your coat.

Two names can give the same number. The attendant then hangs both coats on that hook and checks the name tags. This works well while each hook has one or two coats. With 800 coats on 8 hooks, it is a slow search again.

## How it works

A table has an array of **buckets**. To find a key:

1. A **hash function** turns the key into an integer. Equal keys must always give equal integers.
2. The table reduces that integer to a bucket index, for example with `hash % bucketCount`.
3. The table compares the key with those stored in the bucket.

A **collision** happens when different keys share a bucket. Collisions are unavoidable, because there are more possible keys than buckets. There are two common ways to handle them:

- **Chaining** keeps a small list in each bucket. Java's `HashMap` does this and converts long chains to balanced trees.
- **Open addressing** stores entries in the array itself and tries other positions until it finds a free one. Python's `dict` does this.

Here is a table with 4 buckets and chaining, using `key % 4` for integer keys, after inserting 5, 8, 9 and 14:

```text
bucket 0:  8
bucket 1:  5 -> 9      5 % 4 = 1 and 9 % 4 = 1
bucket 2:  14
bucket 3:  (empty)
```

Looking up 9 goes to bucket 1, compares with 5, and then finds 9. Looking up 13 also goes to bucket 1, finds neither entry equal, and reports that the key is missing.

The **load factor** is the number of entries divided by the number of buckets. When it passes a limit, the table allocates a larger array and moves every entry to its new bucket. This is called **rehashing**.

## Code

Counting is the most common use. This program counts words and prints the first word that appears exactly once.

```python
from collections import Counter

words = ["tea", "milk", "tea", "sugar", "milk"]
counts = Counter(words)
print(next(word for word in words if counts[word] == 1))
```

```java
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Main {
    public static void main(String[] args) {
        List<String> words = List.of("tea", "milk", "tea", "sugar", "milk");
        Map<String, Integer> counts = new HashMap<>();
        for (String word : words) counts.merge(word, 1, Integer::sum);
        for (String word : words) {
            if (counts.get(word) == 1) {
                System.out.println(word);
                break;
            }
        }
    }
}
```

```cpp
#include <iostream>
#include <string>
#include <unordered_map>
#include <vector>

int main() {
    std::vector<std::string> words{"tea", "milk", "tea", "sugar", "milk"};
    std::unordered_map<std::string, int> counts;
    for (const auto& word : words) counts[word]++;
    for (const auto& word : words) {
        if (counts[word] == 1) {
            std::cout << word << "\n";
            break;
        }
    }
}
```

```typescript
const words = ["tea", "milk", "tea", "sugar", "milk"];
const counts = new Map<string, number>();
for (const word of words) counts.set(word, (counts.get(word) ?? 0) + 1);
console.log(words.find((word) => counts.get(word) === 1));
```

All four print:

```text
sugar
```

The second loop goes over the words rather than the table, because not every language keeps a hash table in insertion order.

## Complexity

| Operation            | Average  | Worst case |
| -------------------- | -------- | ---------- |
| Find, insert, delete | O(1)     | O(n)       |
| Visit every entry    | O(n + b) | O(n + b)   |

Here n is the number of entries and b the number of buckets.

**Average case.** If the hash function spreads keys evenly, a bucket holds n / b entries on average. That is the load factor, and rehashing keeps it below a constant. Each operation therefore does a constant expected number of comparisons.

**Rehashing.** One insertion can cost O(n) when the table grows. If the size doubles each time, all the moves over n insertions add up to less than 2n, so insertion is O(1) amortized.

**Worst case.** If every key lands in one bucket, a lookup compares against all n keys. Java's trees reduce this to O(log n) when the keys can be compared with each other.

**Key length.** Hashing a string reads all its characters. For keys of length k, a lookup costs O(k), which matters when keys are long.

Space is O(n).

## Common mistakes

- **Changing a key after inserting it.** Its hash changes, so the table looks in the wrong bucket. Use immutable keys.
- **Overriding equality but not the hash.** In Java, a class that overrides `equals` must also override `hashCode`, or equal objects can land in different buckets.
- **Reading a missing key by accident.** In C++, `counts[word]` inserts a zero if the word is missing. Use `find` or `contains` when you only want to check.
- **Relying on order.** Python's `dict` and JavaScript's `Map` keep insertion order. Java's `HashMap` and C++'s `unordered_map` promise no order.
- **Using a plain JavaScript object as a table.** Its keys become strings, so `1` and `"1"` are the same key. A `Map` keeps them apart.

Test your solution with an empty input, a single entry, all keys equal and a key that is missing.

## When to use it

Use a hash table to count things, detect duplicates, remember where you last saw a value, group items by a property, or cache results.

Choose something else in these cases:

- You need sorted keys, ranges or the nearest key. Use a balanced tree or a sorted array.
- Keys are small integers in a known range. A plain array is simpler and faster.
- You need many prefix lookups on strings. Consider a trie.
- One slow operation is unacceptable, as in some real-time systems. Rehashing causes occasional pauses.
