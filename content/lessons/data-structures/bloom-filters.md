---
id: lesson-025
slug: bloom-filters
title: Bloom filters
section: data-structures
order: 18
summary: Test set membership in a few bits per item, accepting some false positives in exchange for the space.
minutes: 8
has_code: true
related_lessons: [hash-tables, complexity-analysis, concurrency]
related_problems: []
rapid_fire_topics: [hash-tables, caching]
self_check:
  - question: What do the two possible answers of a Bloom filter mean?
    answer: '"No" means that the item was never added. "Maybe" means that it was added, or that other items happened to set all of its bits.'
  - question: Why can't you delete an item by clearing its bits?
    answer: Another item may use some of the same bits. Clearing them would make the filter answer "no" for an item that is present.
  - question: What happens to the false positive rate if you add many more items than the filter was sized for?
    answer: More bits become 1, so the rate rises toward 1. The filter never produces a false negative, but it stops being useful.
  - question: Roughly how many bits per item does a 1 percent false positive rate need?
    answer: About 9.6 bits, with about 7 hash functions, whatever the size of the items.
---

A **Bloom filter** is a compact summary of a set. It answers "is this item in the set?" with either **no** or **maybe**. A "no" is always right. A "maybe" can be wrong, which is called a **false positive**. In exchange, the filter uses a few bits per item and never stores the items.

Interviewers bring it up in system design: how to skip a disk read or a network call for a key that doesn't exist. Expect to explain the errors, deletion and sizing.

## Intuition

Write the alphabet on a card. For each food in your pantry, circle its first and last letters. Later, someone asks whether you have basil. If `b` or `l` has no circle, you certainly don't. If both do, you might, or the circles might come from beans and oil.

## How it works

The filter is an array of m bits, all 0, plus k hash functions that each map an item to a position.

- **Add:** set the k bits of the item to 1.
- **Query:** if any of its k bits is 0, answer "no". Otherwise answer "maybe".

```text
add ant -> bits 2, 5, 9          add bee -> bits 5, 11, 14

index:  0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15
bits:   0 0 1 0 0 1 0 0 0 1 0  1  0  0  1  0
```

### Why there are no false negatives

Adding an item sets its bits, and nothing sets a bit back to 0. A later query computes the same positions and finds them all set. That argument assumes that:

- the hash functions give the same result for the same item, at insert and at query time, including the same text encoding
- m and k don't change
- bits are never cleared or lost, whether by a delete, corruption, or two threads overwriting each other's writes

### The false positive rate

Assume that the hash functions place items independently and uniformly. After n items, the chance that a given bit is still 0 is about e^(-kn/m). A false positive needs all k bits set, so its probability is approximately:

```text
p ≈ (1 - e^(-kn/m))^k
```

For a given m and n, the best k is near (m/n) ln 2. Choosing that k and solving for m gives the size formula:

```text
m = -n ln p / (ln 2)^2
k = (m/n) ln 2
```

**Worked example:** n = 10,000 items and p = 0.01. Then m = 95,851 bits, about 12 kB, and k = 6.64, which you round to 7. Putting k = 7 back into the first formula gives p ≈ 0.01004. The keys can be long URLs or short numbers: their size doesn't matter. A set that stored 10,000 URLs of 50 bytes would need at least 500 kB.

You rarely compute k hashes separately. **Double hashing** takes two hashes, h1 and h2, and uses (h1 + i × h2) mod m for i from 0 to k - 1. Kirsch and Mitzenmacher showed that, with suitable hash functions, this keeps the same false positive rate in the limit.

### Variants

A **counting Bloom filter** replaces each bit with a small counter, so you can remove an item by decrementing. Only remove items that you know were added, or counters that others need reach zero and cause false negatives. A counter that overflows must not wrap around. Adding, removing and querying still take O(k), and 4-bit counters need four times the space of single bits. A **cuckoo filter** is another structure that supports deletion.

## Code

The programs define the hash themselves, so that all four languages agree: **FNV-1a** over the UTF-8 bytes with 32-bit arithmetic, run with two starting values. The first is the standard FNV offset basis. The second, 84696351, is the FNV-1a hash of one zero byte, so it gives the hash of the key with a zero byte in front. The second hash becomes a step from 1 to m - 1, which is never 0 modulo m. With a prime m, the k positions of a key are then all different, for k up to m. The filter has 61 bits, a prime, and 3 positions per item, far smaller than any real one, to make a false positive easy to see.

```python
MASK = 0xFFFFFFFF  # Python integers don't wrap, so keep 32 bits by hand


def fnv1a(data, seed):
    value = seed
    for byte in data:
        value = ((value ^ byte) * 16777619) & MASK
    return value


class BloomFilter:
    def __init__(self, bit_count, hash_count):
        self.bits = [False] * bit_count
        self.hash_count = hash_count

    def _positions(self, key):
        data = key.encode("utf-8")
        first = fnv1a(data, 2166136261)
        # 1 to size - 1, so never 0 modulo the size. The size must be at least 2.
        step = 1 + fnv1a(data, 84696351) % (len(self.bits) - 1)
        for i in range(self.hash_count):
            yield (first + i * step) % len(self.bits)

    def add(self, key):
        for position in self._positions(key):
            self.bits[position] = True

    def might_contain(self, key):
        return all(self.bits[position] for position in self._positions(key))


bloom = BloomFilter(61, 3)
for word in ("ant", "bee", "cat", "dog", "eel", "fox", "gnu", "hen"):
    bloom.add(word)
print("bits set:", sum(bloom.bits))
for word in ("ant", "hen", "yak", "owl", "pig"):
    print(word, "maybe" if bloom.might_contain(word) else "no")
```

```java
import java.nio.charset.StandardCharsets;
import java.util.BitSet;

public class Main {
    // int arithmetic wraps at 32 bits, which is what FNV-1a needs.
    static int fnv1a(byte[] data, int seed) {
        int value = seed;
        for (byte b : data) value = (value ^ (b & 0xFF)) * 16777619;
        return value;
    }

    static class BloomFilter {
        final BitSet bits;
        private final int bitCount;
        private final int hashCount;

        BloomFilter(int bitCount, int hashCount) {
            this.bits = new BitSet(bitCount);
            this.bitCount = bitCount;
            this.hashCount = hashCount;
        }

        private int[] positions(String key) {
            byte[] data = key.getBytes(StandardCharsets.UTF_8);
            long first = Integer.toUnsignedLong(fnv1a(data, (int) 2166136261L));
            // 1 to bitCount - 1, so never 0 modulo bitCount. bitCount must be at least 2.
            long step = 1 + Integer.toUnsignedLong(fnv1a(data, 84696351)) % (bitCount - 1);
            var result = new int[hashCount];
            for (int i = 0; i < hashCount; i++) result[i] = (int) ((first + i * step) % bitCount);
            return result;
        }

        void add(String key) {
            for (int position : positions(key)) bits.set(position);
        }

        boolean mightContain(String key) {
            for (int position : positions(key)) {
                if (!bits.get(position)) return false;
            }
            return true;
        }
    }

    public static void main(String[] args) {
        var bloom = new BloomFilter(61, 3);
        for (String word : new String[] {"ant", "bee", "cat", "dog", "eel", "fox", "gnu", "hen"}) bloom.add(word);
        System.out.println("bits set: " + bloom.bits.cardinality());
        for (String word : new String[] {"ant", "hen", "yak", "owl", "pig"}) {
            System.out.println(word + " " + (bloom.mightContain(word) ? "maybe" : "no"));
        }
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

// Unsigned 32-bit arithmetic wraps, which is what FNV-1a needs.
std::uint32_t fnv1a(const std::string& data, std::uint32_t seed) {
    std::uint32_t value = seed;
    for (unsigned char byte : data) value = (value ^ byte) * std::uint32_t{16777619};
    return value;
}

class BloomFilter {
public:
    BloomFilter(std::size_t bit_count, int hash_count) : bits(bit_count), hash_count(hash_count) {}

    void add(const std::string& key) {
        for (std::size_t position : positions(key)) bits[position] = true;
    }

    bool might_contain(const std::string& key) const {
        for (std::size_t position : positions(key)) {
            if (!bits[position]) return false;
        }
        return true;
    }

    auto bits_set() const { return std::ranges::count(bits, true); }

private:
    std::vector<bool> bits;
    int hash_count;

    std::vector<std::size_t> positions(const std::string& key) const {
        std::uint64_t first = fnv1a(key, 2166136261u);
        // 1 to size - 1, so never 0 modulo the size. The size must be at least 2.
        std::uint64_t step = 1 + fnv1a(key, 84696351u) % (bits.size() - 1);
        std::vector<std::size_t> result;
        for (int i = 0; i < hash_count; ++i) result.push_back((first + i * step) % bits.size());
        return result;
    }
};

int main() {
    BloomFilter bloom(61, 3);
    for (const char* word : {"ant", "bee", "cat", "dog", "eel", "fox", "gnu", "hen"}) bloom.add(word);
    std::cout << "bits set: " << bloom.bits_set() << "\n";
    for (const char* word : {"ant", "hen", "yak", "owl", "pig"}) {
        std::cout << word << " " << (bloom.might_contain(word) ? "maybe" : "no") << "\n";
    }
}
```

```typescript
// Math.imul multiplies in 32 bits. A plain * would lose the low bits of a large product.
function fnv1a(data: Uint8Array, seed: number): number {
  let value = seed;
  for (const byte of data) value = Math.imul(value ^ byte, 16777619) >>> 0;
  return value;
}

class BloomFilter {
  bits: boolean[];
  private hashCount: number;

  constructor(bitCount: number, hashCount: number) {
    this.bits = new Array<boolean>(bitCount).fill(false);
    this.hashCount = hashCount;
  }

  private positions(key: string): number[] {
    const data = new TextEncoder().encode(key);
    const first = fnv1a(data, 2166136261);
    // 1 to size - 1, so never 0 modulo the size. The size must be at least 2.
    const step = 1 + (fnv1a(data, 84696351) % (this.bits.length - 1));
    return Array.from({ length: this.hashCount }, (_, i) => (first + i * step) % this.bits.length);
  }

  add(key: string): void {
    for (const position of this.positions(key)) this.bits[position] = true;
  }

  mightContain(key: string): boolean {
    return this.positions(key).every((position) => this.bits[position]);
  }
}

const bloom = new BloomFilter(61, 3);
for (const word of ["ant", "bee", "cat", "dog", "eel", "fox", "gnu", "hen"]) bloom.add(word);
console.log(`bits set: ${bloom.bits.filter(Boolean).length}`);
for (const word of ["ant", "hen", "yak", "owl", "pig"]) {
  console.log(`${word} ${bloom.mightContain(word) ? "maybe" : "no"}`);
}
```

All four print:

```text
bits set: 20
ant maybe
hen maybe
yak maybe
owl no
pig no
```

The word `yak` was never added, yet its three bits are all set. FNV is simple, not strong: someone who chooses the keys can force collisions, so hostile input calls for a keyed hash.

## Complexity

| Operation | Time |
|---|---|
| Add | O(k) hash positions |
| Query | O(k), and it stops at the first 0 bit |
| Space | m bits, fixed in advance |

Hashing an item of length L also costs O(L). With double hashing you hash it twice and then do O(k) arithmetic. Neither operation depends on n. For a fixed error rate, m grows linearly with n: about 9.6 bits per item at 1%. Each tenfold cut in p costs about 4.8 more bits per item.

The Python list of booleans and the TypeScript array use far more than one bit per entry. They keep the code readable. Real filters pack bits into machine words, as Java's `BitSet` and C++'s `std::vector<bool>` do.

## Common mistakes

- **Treating "maybe" as "yes".** Always confirm with the real data when it matters.
- **Sizing for too few items.** The rate climbs as the filter fills. You can't resize it in place, so build a new one from the items. **Scalable Bloom filters** instead add further filters as items arrive, and a query checks each.
- **Clearing bits to delete.**
- **Using a language's randomized hash** for a filter that you save. Python's string hash differs between runs by default.
- **Sharing without care.** Java's `BitSet` isn't safe for concurrent use without synchronization. Two unsynchronized writes to one word can lose a bit, which creates a false negative.

## When to use it

Use it in front of an expensive lookup that often finds nothing. Apache Cassandra keeps, and RocksDB can keep, Bloom filters for data files, to skip files that don't hold a key.

Use a hash set when the items fit in memory or when a wrong "maybe" is unacceptable and no second check exists. A filter also can't list its items or count them exactly.
