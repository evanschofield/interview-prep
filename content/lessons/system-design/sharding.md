---
id: lesson-076
slug: sharding
title: Sharding
section: system-design
order: 7
summary: Split data over several databases, choose the key that decides where each row lives, and move data safely.
minutes: 10
has_code: true
related_lessons: [replication, choosing-a-database, hash-tables, binary-search]
related_problems: []
rapid_fire_topics: [scaling, databases]
self_check:
  - question: Why is "hash of the key, modulo the number of shards" a problem when you add a shard?
    answer: Most keys get a different result. Going from 4 to 5 shards, a uniformly hashed key stays only if both remainders agree, which happens for about 1 key in 5, so about 4 in 5 move.
  - question: One customer produces half of all writes, and you shard by customer. Does consistent hashing help?
    answer: No. All of that customer's rows have one key and so one shard. You must give it its own shard or split its data by a second part of the key, which makes some of its queries touch several shards.
  - question: A table is sharded by club. How can you keep email addresses unique over all clubs?
    answer: No single shard sees every row. Keep a separate table keyed and sharded by email with a unique constraint, claim the address there first, and handle claims left behind when the second step fails.
  - question: During a move, why is it not enough to update the router's table of shard locations?
    answer: A router or a request can still hold the old table and write to the old shard after the copy ended. The old shard must reject requests for data that it no longer owns. A write checks this in its own transaction with a lock, and a read in the same snapshot as its data.
---

**Sharding** splits one dataset over several databases, called **shards**, each holding part of the rows. [Replication](/learn/replication) copies all data; sharding divides it, so that writes and storage can grow past one server.

Interviewers want to hear how you choose the key, what stops working and whether you need it at all.

## Intuition

A company sells software that sports clubs use to record members, fixtures and attendance. One database serves every club, and it is doing well.

Suppose that writes later exceed what one server can commit even with a bigger machine and batching. Almost every request concerns one club, so you can put different clubs on different servers.

```text
                                       shard 1: clubs 2, 8 ...
request for club 7  --> [ router ] --> shard 2: clubs 7, 9, 31 ...
```

The **shard key**, here the club ID, decides where each row lives.

## How it works

### Choose the key

A good key appears in most queries, has many values, spreads load evenly and keeps data together that changes in one transaction. The club ID meets most of that. A fixture's date fails: today's writes all go to one shard.

### Map keys to shards

| Scheme | Good at | Weakness |
|---|---|---|
| Ranges of the key | Range queries stay together | New, increasing keys all hit the last range |
| Hash of the key | Even spread of many keys | A range query must ask every shard |
| Directory (a lookup table) | Move any club anywhere | The table must be available and correct |

A common practical form hashes keys into many more fixed **logical shards** than servers, say 1,024, and keeps a small table from logical shard to server. Adding a server then moves some logical shards, and no key changes its logical shard.

**Consistent hashing** is another answer. Keys and shards are placed on a circle of hash values, and a key belongs to the next shard point clockwise. A new shard takes over only the arcs before its points. Giving each shard many points (**virtual nodes**) evens out the shares.

## Code

The program places 10,000 clubs on 4 shards and then adds a fifth. It compares modulo with a ring of 1 and of 200 points per shard. Lookup on the ring is a [binary search](/learn/binary-search).

```python
from bisect import bisect_left


def hash32(text):
    """FNV-1a, then the MurmurHash3 finalizer to spread similar strings."""
    h = 2166136261
    for byte in text.encode("ascii"):
        h = ((h ^ byte) * 16777619) & 0xFFFFFFFF
    h = ((h ^ (h >> 16)) * 0x85EBCA6B) & 0xFFFFFFFF
    h = ((h ^ (h >> 13)) * 0xC2B2AE35) & 0xFFFFFFFF
    return h ^ (h >> 16)


def build_ring(shards, points):
    """shards and points must be at least 1."""
    return sorted((hash32(f"shard-{s}/{p}"), s) for s in range(shards) for p in range(points))


def owner(ring, key):
    i = bisect_left(ring, (hash32(key), 0))
    return ring[i % len(ring)][1]  # past the last point, wrap to the first


KEYS = [f"club-{n}" for n in range(10000)]


def report(name, before, after):
    moved = sum(a != b for a, b in zip(before, after))
    largest = max(before.count(s) for s in set(before))
    print(f"{name}: largest of 4 holds {largest}, adding a 5th moves {moved}")


report("modulo", [hash32(k) % 4 for k in KEYS], [hash32(k) % 5 for k in KEYS])
for points in (1, 200):
    old, new = build_ring(4, points), build_ring(5, points)
    report(f"ring, points={points}", [owner(old, k) for k in KEYS], [owner(new, k) for k in KEYS])
```

```java
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.List;
import java.util.function.ToIntFunction;

public class Main {
    record Point(long position, int shard) {}

    // FNV-1a, then the MurmurHash3 finalizer. int arithmetic wraps at 32 bits.
    static long hash32(String text) {
        int h = (int) 2166136261L;
        for (char c : text.toCharArray()) h = (h ^ c) * 16777619;  // ASCII only
        h = (h ^ (h >>> 16)) * (int) 0x85EBCA6BL;
        h = (h ^ (h >>> 13)) * (int) 0xC2B2AE35L;
        return Integer.toUnsignedLong(h ^ (h >>> 16));
    }

    /** shards and points must be at least 1. */
    static List<Point> buildRing(int shards, int points) {
        List<Point> ring = new ArrayList<>();
        for (int s = 0; s < shards; s++) {
            for (int p = 0; p < points; p++) {
                ring.add(new Point(hash32("shard-" + s + "/" + p), s));
            }
        }
        ring.sort(Comparator.comparingLong(Point::position).thenComparingInt(Point::shard));
        return ring;
    }

    static int owner(List<Point> ring, String key) {
        long h = hash32(key);
        int low = 0, high = ring.size();
        while (low < high) {
            int mid = (low + high) >>> 1;
            if (ring.get(mid).position() < h) low = mid + 1;
            else high = mid;
        }
        return ring.get(low % ring.size()).shard();  // past the last point, wrap
    }

    static void report(String name, ToIntFunction<String> before, ToIntFunction<String> after) {
        int[] held = new int[4];
        int moved = 0;
        for (int n = 0; n < 10000; n++) {
            String key = "club-" + n;
            int shard = before.applyAsInt(key);
            held[shard]++;
            if (after.applyAsInt(key) != shard) moved++;
        }
        System.out.println(name + ": largest of 4 holds " + Arrays.stream(held).max().getAsInt()
                + ", adding a 5th moves " + moved);
    }

    public static void main(String[] args) {
        report("modulo", k -> (int) (hash32(k) % 4), k -> (int) (hash32(k) % 5));
        for (int points : new int[] {1, 200}) {
            List<Point> before = buildRing(4, points);
            List<Point> after = buildRing(5, points);
            report("ring, points=" + points, k -> owner(before, k), k -> owner(after, k));
        }
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <cstdint>
#include <functional>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

// FNV-1a, then the MurmurHash3 finalizer. uint32_t arithmetic wraps at 32 bits.
std::uint32_t hash32(const std::string& text) {
    std::uint32_t h = 2166136261u;
    for (unsigned char c : text) h = (h ^ c) * 16777619u;
    h = (h ^ (h >> 16)) * 0x85EBCA6Bu;
    h = (h ^ (h >> 13)) * 0xC2B2AE35u;
    return h ^ (h >> 16);
}

using Ring = std::vector<std::pair<std::uint32_t, int>>;  // position, shard

// shards and points must be at least 1.
Ring buildRing(int shards, int points) {
    Ring ring;
    for (int s = 0; s < shards; ++s) {
        for (int p = 0; p < points; ++p) {
            ring.emplace_back(hash32("shard-" + std::to_string(s) + "/" + std::to_string(p)), s);
        }
    }
    std::sort(ring.begin(), ring.end());
    return ring;
}

int owner(const Ring& ring, const std::string& key) {
    const auto next = std::lower_bound(ring.begin(), ring.end(), std::make_pair(hash32(key), 0));
    return next == ring.end() ? ring.front().second : next->second;  // wrap to the first
}

using Placement = std::function<int(const std::string&)>;

void report(const std::string& name, const Placement& before, const Placement& after) {
    std::vector<int> held(4);
    int moved = 0;
    for (int n = 0; n < 10000; ++n) {
        const std::string key = "club-" + std::to_string(n);
        const int shard = before(key);
        ++held[static_cast<std::size_t>(shard)];
        if (after(key) != shard) ++moved;
    }
    std::cout << name << ": largest of 4 holds " << *std::max_element(held.begin(), held.end())
              << ", adding a 5th moves " << moved << '\n';
}

int main() {
    report("modulo",
           [](const std::string& k) { return static_cast<int>(hash32(k) % 4); },
           [](const std::string& k) { return static_cast<int>(hash32(k) % 5); });
    for (int points : {1, 200}) {
        const Ring before = buildRing(4, points);
        const Ring after = buildRing(5, points);
        report("ring, points=" + std::to_string(points),
               [&](const std::string& k) { return owner(before, k); },
               [&](const std::string& k) { return owner(after, k); });
    }
}
```

```typescript
/** FNV-1a, then the MurmurHash3 finalizer. Math.imul keeps 32 bits. */
function hash32(text: string): number {
  let h = 2166136261;
  for (let i = 0; i < text.length; i++) h = Math.imul(h ^ text.charCodeAt(i), 16777619); // ASCII only
  h = Math.imul(h ^ (h >>> 16), 0x85ebca6b);
  h = Math.imul(h ^ (h >>> 13), 0xc2b2ae35);
  return (h ^ (h >>> 16)) >>> 0; // unsigned
}

type Point = [position: number, shard: number];

/** shards and points must be at least 1. */
function buildRing(shards: number, points: number): Point[] {
  const ring: Point[] = [];
  for (let s = 0; s < shards; s++) {
    for (let p = 0; p < points; p++) ring.push([hash32(`shard-${s}/${p}`), s]);
  }
  return ring.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
}

function owner(ring: Point[], key: string): number {
  const h = hash32(key);
  let low = 0;
  let high = ring.length;
  while (low < high) {
    const mid = (low + high) >>> 1;
    if (ring[mid][0] < h) low = mid + 1;
    else high = mid;
  }
  return ring[low % ring.length][1]; // past the last point, wrap to the first
}

type Placement = (key: string) => number;

function report(name: string, before: Placement, after: Placement): void {
  const held = [0, 0, 0, 0];
  let moved = 0;
  for (let n = 0; n < 10000; n++) {
    const key = `club-${n}`;
    const shard = before(key);
    held[shard]++;
    if (after(key) !== shard) moved++;
  }
  console.log(`${name}: largest of 4 holds ${Math.max(...held)}, adding a 5th moves ${moved}`);
}

report("modulo", (k) => hash32(k) % 4, (k) => hash32(k) % 5);
for (const points of [1, 200]) {
  const before = buildRing(4, points);
  const after = buildRing(5, points);
  report(`ring, points=${points}`, (k) => owner(before, k), (k) => owner(after, k));
}
```

All four print:

```text
modulo: largest of 4 holds 2535, adding a 5th moves 7949
ring, points=1: largest of 4 holds 3526, adding a 5th moves 1891
ring, points=200: largest of 4 holds 2618, adding a 5th moves 1967
```

Modulo spreads well but moves about 80% of clubs. The ring moves about 20%, the share that the new shard should own. With one point per shard, one shard holds 3,526 clubs where 2,500 is fair, and that is one draw. Over 200 other sets of names in our test, the largest share had a median of about 5,000, and the fifth shard took from almost none to nearly four fifths of the clubs. With 200 points it took about 1,500 to 2,400.

With s shards and p points each, building the ring costs O(sp log(sp)) time and O(sp) space, and a lookup costs O(log(sp)). Modulo takes O(1). All of them also hash the key, in time proportional to its length.

Even key counts aren't even load, because clubs differ in size.

## How it fails

### A hot shard

A national federation joins, with more activity than a thousand small clubs together. Hashing can't split one key. Move the federation to its own shard through a directory, or extend its key with a region or season. The second choice spreads writes, but federation-wide reads must now ask several shards.

### Queries without the key

- **"Which clubs does this email address belong to?"** Asking every shard gets slower and more fragile as shards are added. Keep a second lookup table, sharded by email.
- **Reports over all clubs** go to a separate analytics copy.
- **Transactions across shards** need a protocol such as two-phase commit, which can leave rows locked while the coordinator is down, or a sequence of local steps with compensations. In two-phase commit, a participant that voted yes has promised to commit if told to, while the coordinator may already have decided either way, so it can't release its locks on its own. Choose the key so that they are rare.
- **Unique constraints** hold inside one shard only. Even on one server, PostgreSQL requires a unique constraint on a partitioned table to include the partition key.
- **IDs** from each shard's own counter collide. Use ranges, a shard prefix or random identifiers.

### Unique email addresses

To keep an address unique over all clubs, use a table sharded by email, with a unique constraint:

1. Claim the address there, as *pending*, with a claim ID.
2. Create the member on the club's shard and store the claim ID.
3. Mark the claim *confirmed*.

A crash can leave a pending claim. A cleanup process looks for old ones. If the member exists, it confirms the claim. If not, it first records the claim ID as canceled on the club's shard, under a unique constraint that step 2 also uses, and only then deletes the claim. A slow step 2 then fails instead of creating a second owner of the address.

### Losing writes while moving a club

1. You copy club 7 from shard A to shard B while users keep writing to A.
2. You copy the changes made since, and switch the directory to B.
3. One router still has the old directory and sends a write to A.
4. A accepts it, and nothing copies it to B.

A safe move has a number and records its progress durably:

1. Mark club 7 on A as moving. Copy it to B, where its row says *incoming*, and follow the changes.
2. On A, mark club 7 as no longer owned. Commit this so that it survives A's failover, for example synchronously to A's standby.
3. Apply the last changes to B, change B's row from *incoming* to *owner*, and update the directory.

Each write checks the ownership row in its own transaction with a lock, such as `FOR SHARE` in PostgreSQL. So step 2 waits for writes in progress, and later ones fail: a stale router reloads instead of writing to A. A read needs no lock, but must check ownership in the same statement or snapshot as its data.

A standby can lag and still show that A owns the club. So reads of a moving club go to A's primary: in step 1, wait until every standby that serves reads has applied the *moving* mark, and have it refuse such reads. A standby that you can't reach must be taken out of service.

If the mover dies, another process finishes or cancels. To cancel, it first durably changes B's row from *incoming* to *canceled*. Step 3 changes the same row only if it still says *incoming*, so just one of the two can happen. Only then does A get the club back. A mover that was only stalled and resumes finds *canceled* on B and stops. Each step on A also names the move's number, so a late step 2 changes nothing.

Writes for the club pause briefly. Keep the old copy until you have compared the two.

## Cost

You run N databases, each with its own replicas, backups, upgrades and alerts. A request that asks all shards waits for the slowest and fails if a needed shard is down. Changing the shard key later means moving nearly everything.

## Questions that follow

- **"What is your shard key, and which query does it hurt?"** Name both.
- **"What if one shard is down?"** Only its clubs should be affected. A query that needs all shards must fail or say that it is partial.

## Common mistakes

- **Sharding first.** Indexes, a bigger machine, [caching](/learn/caching), read replicas and archiving old rows are cheaper.
- **Using a language's built-in string hash**, which can differ between processes, as Python's does by default.
- **Confusing partitioning inside one server with sharding.** It helps manage large tables but adds no machine.

## When to use it

Shard when writes, storage or memory needs exceed the largest practical server, or when rules require some customers' data to live in a particular place. Say which limit you reach and when.

Otherwise don't. A design that keeps the club ID in every table and query is easier to shard later.
