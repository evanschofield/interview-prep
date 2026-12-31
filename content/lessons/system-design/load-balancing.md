---
id: lesson-072
slug: load-balancing
title: Load balancing
section: system-design
order: 3
summary: Spread requests over several servers, detect the broken ones, and avoid turning one failure into many.
minutes: 10
has_code: true
related_lessons: [scaling, sharding, reliability]
related_problems: []
rapid_fire_topics: [scaling, reliability]
self_check:
  - question: Why can round robin give one server far more work than the others, although each gets the same number of requests?
    answer: Requests differ in cost. If the expensive ones happen to reach the same server, its queue grows while the others are idle.
  - question: Every server's health check queries the database, and the database stops for 20 seconds. What can happen?
    answer: All servers can be marked unhealthy at once, even pages that don't need the database then fail, unless the balancer fails open. A check that decides routing should test what is specific to that server.
  - question: A request to create an order timed out. Why is it unsafe for the balancer to send it to another server?
    answer: The first server may have created the order and only the reply was late or lost, so a second attempt can create it twice. Retry it only if the operation is safe to repeat, for example with a unique request key.
  - question: Sessions live in each server's memory and the balancer keeps each user on one server. What remains broken?
    answer: When that server dies, restarts or is removed, its users lose their sessions, and load can become uneven. Store sessions in a shared place instead.
---

A **load balancer** receives requests and passes each one to one of several servers, which are often called **backends** or **upstreams**. It lets you add capacity and lose a server without clients noticing much.

Interviewers ask because it is in nearly every design, and because the interesting part is what happens when a server is slow rather than dead.

## Intuition

A service prepares uploaded models for 3D printers, a job called **slicing**. A small part takes about a second. A large one takes 20 seconds. Three workers share the jobs, and each does one at a time.

```text
              upload          +--> [ slicer 1 ]  busy with a large part
client -----> [ balancer ] ---+--> [ slicer 2 ]  idle
                              +--> [ slicer 3 ]  idle
```

Taking turns treats these jobs as equal. The balancer needs to know something about how busy each worker is.

## How it works

### Where it sits

- A **layer 4** balancer works with network connections. It sees addresses and ports, not the content. It is cheap, and it suits any protocol over TCP or UDP.
- A **layer 7** balancer understands the application protocol, usually HTTP. It can route by path or header, end TLS (the encryption of HTTPS), and retry a request, at the price of more work per request.

With long-lived connections, a layer 4 balancer chooses once per connection, so servers added later get nothing from existing connections.

### Choosing a server

| Method | Idea | Weakness |
|---|---|---|
| Round robin | Take turns, optionally with weights | Ignores how long requests take |
| Least connections | Pick the server with the fewest open requests or connections | A count isn't the amount of work |
| Hash of a key | The same key goes to the same server | Uneven keys give uneven load |
| Two random choices | Pick two at random, use the less busy | Needs a load figure per server |

Two random choices avoids a trap. If many balancers all send to the "least busy" server using slightly old numbers, they all pick the same one. Choosing between two random servers spreads them, and still avoids the busiest.

Least connections has a trap of its own. A server that fails instantly has few open requests, so it attracts more, and can receive most of the traffic. Pair it with passive checks that count those failures. A new or recovered server also starts at zero and gets a flood; a **slow start** raises its share gradually.

nginx uses weighted round robin unless you configure another method, such as `least_conn`.

### Health checks

An **active** check asks each server a question at intervals. A **passive** check watches real requests and counts failures. By default, nginx counts passively: one failed attempt (`max_fails=1`) makes a server unavailable for 10 seconds (`fail_timeout`), as its upstream module documentation says. By default, errors and timeouts count, but a quick `500` response doesn't, unless you list it in `proxy_next_upstream`.

A check needs a threshold. Removing a server after one slow reply causes flapping, and waiting for ten failures sends users to a dead server for a long time.

## Code

This program sends nine slicing jobs, one per second, to three workers. Every third job is large, so taking turns gives all the large jobs to one worker.

```python
DURATIONS = [20, 1, 1, 20, 1, 1, 20, 1, 1]  # seconds; job i arrives at second i


def simulate(least_connections, workers=3):
    """Return each job's wait. workers must be at least 1."""
    finishes = [[] for _ in range(workers)]  # finish times per worker
    waits = []
    for now, duration in enumerate(DURATIONS):
        def unfinished(w):
            return sum(1 for end in finishes[w] if end > now)

        if least_connections:
            worker = min(range(workers), key=unfinished)  # ties: lowest number
        else:
            worker = now % workers
        free_at = finishes[worker][-1] if finishes[worker] else 0
        start = max(now, free_at)
        finishes[worker].append(start + duration)
        waits.append(start - now)
    return waits


for name, least in (("round robin", False), ("least connections", True)):
    waits = simulate(least)
    print(f"{name}: waits {' '.join(map(str, waits))}, total {sum(waits)}")
```

```java
import java.util.ArrayList;
import java.util.List;

public class Main {
    // Job i arrives at second i and takes DURATIONS[i] seconds.
    static final int[] DURATIONS = {20, 1, 1, 20, 1, 1, 20, 1, 1};

    static int unfinished(List<Integer> ends, int now) {
        int count = 0;
        for (int end : ends) {
            if (end > now) count++;
        }
        return count;
    }

    /** Returns each job's wait. workers must be at least 1. */
    static List<Integer> simulate(boolean leastConnections, int workers) {
        List<List<Integer>> finishes = new ArrayList<>();
        for (int w = 0; w < workers; w++) finishes.add(new ArrayList<>());
        List<Integer> waits = new ArrayList<>();
        for (int now = 0; now < DURATIONS.length; now++) {
            int worker = now % workers;
            if (leastConnections) {
                worker = 0;  // ties keep the lowest number
                for (int w = 1; w < workers; w++) {
                    if (unfinished(finishes.get(w), now) < unfinished(finishes.get(worker), now)) {
                        worker = w;
                    }
                }
            }
            List<Integer> ends = finishes.get(worker);
            int freeAt = ends.isEmpty() ? 0 : ends.get(ends.size() - 1);
            int start = Math.max(now, freeAt);
            ends.add(start + DURATIONS[now]);
            waits.add(start - now);
        }
        return waits;
    }

    public static void main(String[] args) {
        for (boolean least : new boolean[] {false, true}) {
            StringBuilder line = new StringBuilder(least ? "least connections" : "round robin");
            line.append(": waits");
            int total = 0;
            for (int wait : simulate(least, 3)) {
                line.append(' ').append(wait);
                total += wait;
            }
            System.out.println(line.append(", total ").append(total));
        }
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <vector>

// Job i arrives at second i and takes durations[i] seconds.
const std::vector<int> durations = {20, 1, 1, 20, 1, 1, 20, 1, 1};

// Returns each job's wait. workers must be at least 1.
std::vector<int> simulate(bool leastConnections, std::size_t workers) {
    std::vector<std::vector<int>> finishes(workers);
    std::vector<int> waits;
    for (std::size_t i = 0; i < durations.size(); ++i) {
        const int now = static_cast<int>(i);
        const auto unfinished = [now](const std::vector<int>& ends) {
            return std::count_if(ends.begin(), ends.end(),
                                 [now](int end) { return end > now; });
        };
        std::size_t worker = i % workers;
        if (leastConnections) {
            worker = 0;  // ties keep the lowest number
            for (std::size_t w = 1; w < workers; ++w) {
                if (unfinished(finishes[w]) < unfinished(finishes[worker])) worker = w;
            }
        }
        auto& ends = finishes[worker];
        const int freeAt = ends.empty() ? 0 : ends.back();
        const int start = std::max(now, freeAt);
        ends.push_back(start + durations[i]);
        waits.push_back(start - now);
    }
    return waits;
}

int main() {
    for (bool least : {false, true}) {
        std::cout << (least ? "least connections" : "round robin") << ": waits";
        int total = 0;
        for (int wait : simulate(least, 3)) {
            std::cout << ' ' << wait;
            total += wait;
        }
        std::cout << ", total " << total << '\n';
    }
}
```

```typescript
// Job i arrives at second i and takes DURATIONS[i] seconds.
const DURATIONS = [20, 1, 1, 20, 1, 1, 20, 1, 1];

/** Returns each job's wait. workers must be at least 1. */
function simulate(leastConnections: boolean, workers = 3): number[] {
  const finishes: number[][] = Array.from({ length: workers }, () => []);
  return DURATIONS.map((duration, now) => {
    const unfinished = (w: number) => finishes[w].filter((end) => end > now).length;
    let worker = now % workers;
    if (leastConnections) {
      worker = 0; // ties keep the lowest number
      for (let w = 1; w < workers; w++) {
        if (unfinished(w) < unfinished(worker)) worker = w;
      }
    }
    const ends = finishes[worker];
    const start = Math.max(now, ends.length > 0 ? ends[ends.length - 1] : 0);
    ends.push(start + duration);
    return start - now;
  });
}

for (const least of [false, true]) {
  const waits = simulate(least);
  const name = least ? "least connections" : "round robin";
  const total = waits.reduce((sum, wait) => sum + wait, 0);
  console.log(`${name}: waits ${waits.join(" ")}, total ${total}`);
}
```

All four print:

```text
round robin: waits 0 0 0 17 0 0 34 0 0, total 51
least connections: waits 0 0 0 0 0 0 0 13 15, total 28
```

Round robin gives all three large jobs to the first worker, so the third one waits 34 seconds. Least connections spreads them, but then each worker holds a large job, and two small jobs wait 13 and 15 seconds. Here a better design is to let idle workers pull the next job from one shared queue, which brings the total wait to 26 seconds. No rule creates capacity. If small jobs must stay fast, give large ones their own workers.

This simulation rescans the workers' job histories for each arrival, so its time grows with the square of the number of jobs. A real balancer keeps a counter per server, and round robin then costs O(1) per request and a simple least-connections scan O(w).

## How it fails

### The retry that doubles an order

1. The balancer sends "create order" to server A.
2. A creates the order, but is slow to answer.
3. The balancer times out and sends the request to server B.
4. B creates a second order.

By default, nginx retries on another server after an error or a timeout, but not a `POST`, `PATCH` or `LOCK` request that it has already sent, unless you allow it. A method name doesn't make an operation safe, so give each operation a key. All servers must see the keys, so record it in shared storage, in the same transaction as the order.

### The retry that spreads an overload

1. One of four servers dies at peak, and the other three get a third more traffic each.
2. They slow down, and requests time out.
3. Clients and the balancer retry, which adds more traffic.
4. More servers fail their checks and are removed, which loads the rest further.

Keep spare capacity, limit retries to a small share of traffic, and reject excess work early; see [reliability](/learn/reliability).

### Everything looks unhealthy

If all targets fail their checks, some balancers ignore the results. An AWS Application Load Balancer then routes to all targets, which is called **failing open**. Envoy does something similar when the share of healthy hosts falls below its panic threshold, 50% by default. Know what yours does.

## The balancer itself

One balancer is a single point of failure. Common answers are a managed service that runs several nodes, a pair where the standby takes over a shared address, or several addresses in DNS. DNS answers are cached, so clients can keep trying a dead address for a while.

To remove a server for a deployment, **drain** it: send it no new requests, let current ones finish within a time limit, then stop it.

**Sticky sessions** keep a client on one server, usually with a cookie. They help a server's local cache, but uploads or sessions stored only there are lost with the server.

## Cost

A balancer adds a network hop, usually a small part of a request's time on a local network, plus its own price and configuration. Layer 7 also spends processor time on TLS and on reading requests.

## Questions that follow

- **"Which method would you choose?"** Say what the request costs look like. Similar short requests suit round robin; uneven ones suit least connections.
- **"How do you handle WebSockets?"** Connections last for hours, so balance when they open, and close them gradually on deployment so that clients spread out again.
- **"What about several regions?"** DNS or network routing picks a region; a balancer picks a server inside it.

## Common mistakes

- **Saying "the load balancer handles failure"** without saying how it detects it.
- **Retrying everything.**
- **Forgetting that connections outlast a server's removal** until you drain or close them.

## When to use it

Use one when you have two or more servers, or want to replace a single server without changing its public address. With one server and no availability requirement, you don't need it. Between internal services, a client library that picks a server can replace a separate box.
