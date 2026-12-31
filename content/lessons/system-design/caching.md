---
id: lesson-073
slug: caching
title: Caching
section: system-design
order: 4
summary: Keep copies of costly results close to the reader, and control how old, how large and how risky they are.
minutes: 10
has_code: true
related_lessons: [lru-cache, consistency-and-cap, replication, content-delivery-networks]
related_problems: []
rapid_fire_topics: [caching]
self_check:
  - question: A writer updates the database and then deletes the cache entry. How can the cache still end up with the old value?
    answer: A reader that missed earlier can read the old value from the database before the update and store it after the delete. It stays until it expires or is invalidated again.
  - question: A page gets 98% cache hits, takes 2 ms on a hit and 80 ms more on a miss, and is requested 1,000 times per second. What reaches the database?
    answer: 20 misses per second, which is 20 x 80 ms = 1.6 seconds of database work per second. With an empty cache it would be 80 seconds of work per second.
  - question: What is a cache stampede, and how do you limit it?
    answer: Many requests miss the same key at once and all recompute it. Let one request refill while the others wait or get the old value, and spread expiry times.
  - question: When should you not add a cache?
    answer: When the database already meets the load and response time, when data must be current on every read, or when keys are rarely read twice.
---

A **cache** keeps a copy of data where reading it is cheaper than getting it again from the source. A **hit** finds the copy; a **miss** doesn't, and goes to the source.

Interviewers ask because a cache is the usual answer to heavy reads, and because it adds a second copy that can be wrong.

## Intuition

A company runs a phone guide for museums. A visitor scans an exhibit's number and gets its page: text, translation, audio links and lender credits. Building one page takes several database queries, assumed to total 40 ms. Curators change a page a few times a month.

At 500 page views per second, rebuilding every time needs 20 seconds of database work per second. If 99 of 100 views find a stored page, the database gets 5 per second, or 0.2 seconds of work.

```text
phone -> [ app server ] -> [ cache ]        hit: done
                  |
                  +------> [ database ]     miss: build the page, then store it
```

## How it works

### Where caches live

The browser, a [content delivery network](/learn/content-delivery-networks) near the user, the application's own memory, a shared cache server such as Redis, and the database's own buffers are all caches. A local in-process cache is fastest, but each server has its own copy. A shared cache costs a network round trip and gives one copy to invalidate.

### Reading and writing

- **Cache-aside**: the application looks in the cache, reads the database on a miss, and stores the result. It is the usual default.
- **Write-through**: each write updates the cache as part of the same operation. Reads after a write are warm, but the two stores can still differ if one step fails.
- **Write-behind**: write the cache now and the database later. It is fast, but acknowledged writes are lost if the cache dies first.

With cache-aside, after committing an update, **delete** the entry instead of writing the new value. Two writers can otherwise reach the cache in the opposite order from the database.

### Expiry and eviction

A **time to live** (TTL) removes an entry after a fixed time. **Eviction** removes entries early when memory is full, often the [least recently used](/learn/lru-cache) one.

Check your cache's defaults. In Redis 8.0, the shipped configuration sets no memory limit on 64-bit systems, and the default policy, `noeviction`, rejects writes that need memory once a limit is reached.

## Code

This simulation replays one unlucky order of events around an update. Visitor A reads version 1, the curator writes version 2 and invalidates, and only then does A store what it read.

The fix stores a version with each entry. Instead of deleting, the writer leaves a **marker** with the new version, and the cache refuses anything older.

One version for a whole page is safe only if every change to any part of the page raises that version in the same transaction, and the reader takes the version and all the parts from one snapshot. Otherwise old text can be stored under the new number. Reading the version first, then the parts, from the primary, also works: the label can then be too old, never too new.

```python
class Cache:
    """Entries are (version, text, expires). Text None marks a removed entry."""

    def __init__(self):
        self.entries = {}

    def get(self, key, now):
        entry = self.entries.get(key)
        return entry if entry and entry[2] > now else None

    def put(self, key, version, text, now, ttl):
        held = self.get(key, now)
        if held is None or held[0] <= version:  # never replace newer with older
            self.entries[key] = (version, text, now + ttl)

    def delete(self, key):
        self.entries.pop(key, None)


def read(cache, database, now):
    held = cache.get("label", now)
    if held and held[1] is not None:
        return held[1]
    version, text = database
    cache.put("label", version, text, now, 60)
    return text


def run(marker_ttl):
    """marker_ttl 0 means plain delete. It must not be negative."""
    cache, database = Cache(), (1, "v1")
    old_version, old_text = database       # 0 s: visitor A misses and reads
    database = (2, "v2")                   # 1 s: the curator commits
    if marker_ttl == 0:                    # 2 s: the curator's server invalidates
        cache.delete("label")
    else:
        cache.put("label", 2, None, 2, marker_ttl)
    cache.put("label", old_version, old_text, 3, 60)  # 3 s: A stores, late
    return f"4s {read(cache, database, 4)}, 63s {read(cache, database, 63)}"


print("delete only:", run(0))
print("marker kept 60s:", run(60))
print("marker kept 1s:", run(1))
```

```java
import java.util.HashMap;
import java.util.Map;

public class Main {
    /** Text null marks a removed entry. */
    record Entry(int version, String text, int expires) {}

    record Row(int version, String text) {}

    static final class Cache {
        private final Map<String, Entry> entries = new HashMap<>();

        Entry get(String key, int now) {
            Entry entry = entries.get(key);
            return entry != null && entry.expires() > now ? entry : null;
        }

        void put(String key, int version, String text, int now, int ttl) {
            Entry held = get(key, now);
            if (held == null || held.version() <= version) {  // never replace newer with older
                entries.put(key, new Entry(version, text, now + ttl));
            }
        }

        void delete(String key) {
            entries.remove(key);
        }
    }

    static String read(Cache cache, Row database, int now) {
        Entry held = cache.get("label", now);
        if (held != null && held.text() != null) return held.text();
        cache.put("label", database.version(), database.text(), now, 60);
        return database.text();
    }

    /** markerTtl 0 means plain delete. It must not be negative. */
    static String run(int markerTtl) {
        Cache cache = new Cache();
        Row database = new Row(1, "v1");
        Row old = database;                    // 0 s: visitor A misses and reads
        database = new Row(2, "v2");           // 1 s: the curator commits
        if (markerTtl == 0) {                  // 2 s: the curator's server invalidates
            cache.delete("label");
        } else {
            cache.put("label", 2, null, 2, markerTtl);
        }
        cache.put("label", old.version(), old.text(), 3, 60);  // 3 s: A stores, late
        String first = read(cache, database, 4);
        return "4s " + first + ", 63s " + read(cache, database, 63);
    }

    public static void main(String[] args) {
        System.out.println("delete only: " + run(0));
        System.out.println("marker kept 60s: " + run(60));
        System.out.println("marker kept 1s: " + run(1));
    }
}
```

```cpp
#include <iostream>
#include <map>
#include <optional>
#include <string>

struct Entry {
    int version;
    std::optional<std::string> text;  // empty marks a removed entry
    int expires;
};

struct Row {
    int version;
    std::string text;
};

class Cache {
public:
    std::optional<Entry> get(const std::string& key, int now) const {
        const auto found = entries.find(key);
        if (found == entries.end() || found->second.expires <= now) return std::nullopt;
        return found->second;
    }

    void put(const std::string& key, int version, std::optional<std::string> text,
             int now, int ttl) {
        const auto held = get(key, now);
        if (!held || held->version <= version) {  // never replace newer with older
            entries[key] = {version, text, now + ttl};
        }
    }

    void erase(const std::string& key) { entries.erase(key); }

private:
    std::map<std::string, Entry> entries;
};

std::string read(Cache& cache, const Row& database, int now) {
    const auto held = cache.get("label", now);
    if (held && held->text) return *held->text;
    cache.put("label", database.version, database.text, now, 60);
    return database.text;
}

// markerTtl 0 means plain delete. It must not be negative.
std::string run(int markerTtl) {
    Cache cache;
    Row database{1, "v1"};
    const Row old = database;              // 0 s: visitor A misses and reads
    database = {2, "v2"};                  // 1 s: the curator commits
    if (markerTtl == 0) {                  // 2 s: the curator's server invalidates
        cache.erase("label");
    } else {
        cache.put("label", 2, std::nullopt, 2, markerTtl);
    }
    cache.put("label", old.version, old.text, 3, 60);  // 3 s: A stores, late
    const std::string first = read(cache, database, 4);
    return "4s " + first + ", 63s " + read(cache, database, 63);
}

int main() {
    std::cout << "delete only: " << run(0) << '\n';
    std::cout << "marker kept 60s: " << run(60) << '\n';
    std::cout << "marker kept 1s: " << run(1) << '\n';
}
```

```typescript
/** Text null marks a removed entry. */
type Entry = { version: number; text: string | null; expires: number };
type Row = { version: number; text: string };

class Cache {
  private entries = new Map<string, Entry>();

  get(key: string, now: number): Entry | undefined {
    const entry = this.entries.get(key);
    return entry && entry.expires > now ? entry : undefined;
  }

  put(key: string, version: number, text: string | null, now: number, ttl: number): void {
    const held = this.get(key, now);
    if (!held || held.version <= version) { // never replace newer with older
      this.entries.set(key, { version, text, expires: now + ttl });
    }
  }

  delete(key: string): void {
    this.entries.delete(key);
  }
}

function read(cache: Cache, database: Row, now: number): string {
  const held = cache.get("label", now);
  if (held && held.text !== null) return held.text;
  cache.put("label", database.version, database.text, now, 60);
  return database.text;
}

/** markerTtl 0 means plain delete. It must not be negative. */
function run(markerTtl: number): string {
  const cache = new Cache();
  let database: Row = { version: 1, text: "v1" };
  const old = database;                       // 0 s: visitor A misses and reads
  database = { version: 2, text: "v2" };      // 1 s: the curator commits
  if (markerTtl === 0) {                      // 2 s: the curator's server invalidates
    cache.delete("label");
  } else {
    cache.put("label", 2, null, 2, markerTtl);
  }
  cache.put("label", old.version, old.text, 3, 60); // 3 s: A stores, late
  const first = read(cache, database, 4);
  return `4s ${first}, 63s ${read(cache, database, 63)}`;
}

console.log("delete only:", run(0));
console.log("marker kept 60s:", run(60));
console.log("marker kept 1s:", run(1));
```

All four print:

```text
delete only: 4s v1, 63s v2
marker kept 60s: 4s v2, 63s v2
marker kept 1s: 4s v1, 63s v2
```

The marker works only while it exists. If it expires, or is evicted, before the slow reader stores, the old value returns. A shared cache must also compare and store as one atomic step, for example with a server-side script, and versions must never restart, even when a row is deleted and created again. Facebook's memcache deployment solved the same race with **leases**: a miss hands out a token, and a delete cancels it.

Each cache operation here takes O(1) time on average (C++'s `std::map` takes O(log n)), and the cache holds one entry or marker per key.

## How it fails

### Staleness that a TTL doesn't bound as you expect

In the program, the TTL starts when the value is stored, not when it was read. A reader that stalls for 30 seconds and then stores with a 60-second TTL can serve data 90 seconds old. Instead, note the time before you read the database, and let the entry expire 60 seconds after that moment. A store that arrives later is already expired, so skip it. This uses an absolute expiry time, and assumes that the clocks of the app servers and the cache agree closely. A read from a lagging replica starts out old, so it adds the lag to the bound, and can store an old value just after the delete.

Also: the writer can crash between the commit and the delete. Record the pending invalidation in the same transaction and retry it until it succeeds, if staleness matters. Otherwise the expiry, counted from the start of the read, limits how long the old value lives.

### Stampede

1. A popular exhibit's entry expires as a school group arrives.
2. Every request misses and starts building the same page.
3. The database slows, so each build takes longer, so more requests miss meanwhile.

Let one request refill the key while others wait briefly or get the old page. Within one process this is a shared in-flight result; across servers, a short lock with an expiry. Add random variation to TTLs so that keys loaded together don't expire together.

### Cold or lost cache

After a restart, every read is a miss: here 100 times the normal database load. If the database can't take that, the cache is no longer optional. Warm it before sending traffic, limit concurrent rebuilds, and reject some requests rather than all of them failing.

### Hot key

One famous exhibit can receive a large share of all reads, and in a partitioned cache one node serves them all. A few seconds of in-process caching on each app server takes most of that load, at the price of that much extra staleness.

## Cost

With hit ratio h, hit time H and extra miss time M:

```text
average time = H + (1 - h) x M = 2 ms + 0.01 x 40 ms = 2.4 ms
```

The 2 ms hit is an assumption. The average hides that one view in a hundred still takes 42 ms. You also pay for memory, another service to run, and code for invalidation.

## Questions that follow

- **"How do you invalidate?"** Name who deletes which keys after which commit, and the TTL as a backstop. List every page that shows the data.
- **"What if the cache is down?"** Say how much load the database survives.
- **"What is your hit ratio?"** It depends on how often a key is read again before it expires or changes. Don't invent a number without saying so.

## Common mistakes

- **Caching data that differs per user under a shared key**, so one person sees another's.
- **Not caching "not found"**, so requests for missing keys always reach the database. Give these a short TTL.
- **Using the cache as the only copy** without meaning to.
- **Checking permissions from a cached value** that may outlive a revocation.

## When to use it

Cache what is read far more often than it changes, is costly to produce, and may be a little old.

Don't cache when the database already meets your load, when every read must be current (a last seat or an account balance), or when keys rarely repeat. Try an index or a better query first.
