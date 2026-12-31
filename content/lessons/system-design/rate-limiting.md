---
id: lesson-079
slug: rate-limiting
title: Rate limiting
section: system-design
order: 10
summary: Limit how much each caller can do, choose how bursts are treated, and count correctly across several servers.
minutes: 9
has_code: true
related_lessons: [reliability, api-design, caching]
related_problems: []
rapid_fire_topics: [api-design, reliability]
self_check:
  - question: A limit is 100 requests per minute, counted in fixed minutes. How many can a caller get through in two seconds?
    answer: Up to 200, with 100 at the end of one minute and 100 at the start of the next.
  - question: A token bucket holds 20 tokens and refills 5 per second. What are its burst and its sustained rate?
    answer: A full bucket allows 20 requests at once. Over a long time it allows 5 per second, so at most 20 + 5 x t requests in any period of t seconds.
  - question: A limit of 60 per minute is enforced separately on 4 servers. What does a caller get?
    answer: Up to 240 per minute if requests spread over all four. Count in a shared store, or give each server a share and accept that uneven traffic is then rejected early.
  - question: Why is "read the counter, compare, then add one" wrong on a shared store?
    answer: Two servers can read the same value and both accept. Use one atomic step. For a fixed window, increment and decide from the returned value. For other methods, check and add in one script.
---

**Rate limiting** caps how many requests, or how much work, a caller may use in a period. Requests over the limit are rejected or delayed.

Interviewers ask because it is small enough to design in detail: an algorithm, a store, concurrency and the behavior under failure.

## Intuition

A herbarium (a collection of pressed plants) offers an API to its specimen records. Researchers use it gently. Then one script asks for all records as fast as it can, and the website slows for everyone.

A limit of 10 requests per minute per API key protects the others. The questions are what "per minute" means and who counts.

## How it works

### What to limit, and by whom

Identify callers by API key or account where you can. An IP address can be shared by a whole university, or changed by an attacker. Limit what is scarce: requests, rows returned, bytes, or searches running at once. One export can cost more than a thousand lookups.

A limit protects against overuse and shares capacity fairly. It isn't a full defense against a flood of traffic, which also needs protection earlier in the network.

### The algorithms

| Method | State per caller | Behavior |
|---|---|---|
| Fixed window | One counter | Simple; allows double at window edges |
| Sliding log | One time per accepted request | Exact; memory grows with the limit |
| Sliding counter | Two counters | Approximates a sliding window |
| Token bucket | Tokens and a time | Allows a set burst, then a steady rate |
| Leaky bucket (queue) | A queue or a time | Smooths output to a steady rate |

A **token bucket** holds up to `b` tokens and gains `r` per second. Each request takes one. So a period of t seconds admits at most `b + r x t` requests. A leaky bucket instead holds back excess requests and releases them at a fixed pace. nginx's `limit_req` module uses a leaky bucket, allows no burst unless you set one and rejects with status 503 by default.

The **sliding counter** adds the current window's count to a share of the previous one, as if its requests had been spread evenly. Requests are rarely that even, so it can accept too many or too few.

Only the sliding log guarantees at most 10 requests in any 60 seconds. In our search over request patterns with a limit of 10, the fixed window and the sliding counter each let a caller through 20 times within 60 seconds, and the token bucket of this lesson 19 times.

## Code

Each limiter below is set to 10 requests per 60 seconds. Ten requests arrive at second 59, ten at second 60 and ten at second 90.

```python
# Each limiter allows 10 requests per 60 seconds. Times are whole seconds,
# zero or more, and never go backwards.
class FixedWindow:
    def __init__(self):
        self.window, self.count = 0, 0

    def allow(self, now):
        if now // 60 != self.window:
            self.window, self.count = now // 60, 0
        if self.count >= 10:
            return False
        self.count += 1
        return True


class SlidingCounter:
    def __init__(self):
        self.window, self.count, self.previous = 0, 0, 0

    def allow(self, now):
        window = now // 60
        if window != self.window:
            self.previous = self.count if window == self.window + 1 else 0
            self.window, self.count = window, 0
        # the previous window counts for the part that is still within 60 s
        weighted = self.previous * (60 - now % 60) + self.count * 60
        if weighted >= 10 * 60:
            return False
        self.count += 1
        return True


class TokenBucket:
    def __init__(self):
        self.credit, self.last = 60, 0  # a token is 6 units, one unit per second

    def allow(self, now):
        self.credit = min(60, self.credit + now - self.last)
        self.last = now
        if self.credit < 6:
            return False
        self.credit -= 6
        return True


for name, limiter in (("fixed window", FixedWindow()),
                      ("sliding counter", SlidingCounter()),
                      ("token bucket", TokenBucket())):
    # 10 requests arrive at each of these seconds
    accepted = [sum(limiter.allow(now) for _ in range(10)) for now in (59, 60, 90)]
    print(f"{name}: at 59 s {accepted[0]}, at 60 s {accepted[1]}, at 90 s {accepted[2]}")
```

```java
import java.util.function.IntPredicate;

public class Main {
    // Each limiter allows 10 requests per 60 seconds. Times are whole seconds,
    // zero or more, and never go backwards.
    static final class FixedWindow {
        private int window, count;

        boolean allow(int now) {
            if (now / 60 != window) {
                window = now / 60;
                count = 0;
            }
            if (count >= 10) return false;
            count++;
            return true;
        }
    }

    static final class SlidingCounter {
        private int window, count, previous;

        boolean allow(int now) {
            int current = now / 60;
            if (current != window) {
                previous = current == window + 1 ? count : 0;
                window = current;
                count = 0;
            }
            // the previous window counts for the part that is still within 60 s
            int weighted = previous * (60 - now % 60) + count * 60;
            if (weighted >= 10 * 60) return false;
            count++;
            return true;
        }
    }

    static final class TokenBucket {
        private int credit = 60, last;  // a token is 6 units, one unit per second

        boolean allow(int now) {
            credit = (int) Math.min(60L, (long) credit + now - last);
            last = now;
            if (credit < 6) return false;
            credit -= 6;
            return true;
        }
    }

    static void report(String name, IntPredicate limiter) {
        int[] accepted = new int[3];
        int[] times = {59, 60, 90};  // 10 requests arrive at each of these seconds
        for (int i = 0; i < 3; i++) {
            for (int request = 0; request < 10; request++) {
                if (limiter.test(times[i])) accepted[i]++;
            }
        }
        System.out.println(name + ": at 59 s " + accepted[0] + ", at 60 s " + accepted[1]
                + ", at 90 s " + accepted[2]);
    }

    public static void main(String[] args) {
        report("fixed window", new FixedWindow()::allow);
        report("sliding counter", new SlidingCounter()::allow);
        report("token bucket", new TokenBucket()::allow);
    }
}
```

```cpp
#include <algorithm>
#include <functional>
#include <iostream>
#include <string>

// Each limiter allows 10 requests per 60 seconds. Times are whole seconds,
// zero or more, and never go backwards.
struct FixedWindow {
    int window = 0, count = 0;

    bool allow(int now) {
        if (now / 60 != window) {
            window = now / 60;
            count = 0;
        }
        if (count >= 10) return false;
        ++count;
        return true;
    }
};

struct SlidingCounter {
    int window = 0, count = 0, previous = 0;

    bool allow(int now) {
        const int current = now / 60;
        if (current != window) {
            previous = current == window + 1 ? count : 0;
            window = current;
            count = 0;
        }
        // the previous window counts for the part that is still within 60 s
        const int weighted = previous * (60 - now % 60) + count * 60;
        if (weighted >= 10 * 60) return false;
        ++count;
        return true;
    }
};

struct TokenBucket {
    int credit = 60, last = 0;  // a token is 6 units, one unit per second

    bool allow(int now) {
        credit = static_cast<int>(std::min(60LL, static_cast<long long>(credit) + now - last));
        last = now;
        if (credit < 6) return false;
        credit -= 6;
        return true;
    }
};

void report(const std::string& name, const std::function<bool(int)>& allow) {
    std::cout << name << ':';
    const char* separator = " ";
    for (int now : {59, 60, 90}) {  // 10 requests arrive at each of these seconds
        int accepted = 0;
        for (int request = 0; request < 10; ++request) accepted += allow(now) ? 1 : 0;
        std::cout << separator << "at " << now << " s " << accepted;
        separator = ", ";
    }
    std::cout << '\n';
}

int main() {
    FixedWindow fixed;
    SlidingCounter sliding;
    TokenBucket bucket;
    report("fixed window", [&](int now) { return fixed.allow(now); });
    report("sliding counter", [&](int now) { return sliding.allow(now); });
    report("token bucket", [&](int now) { return bucket.allow(now); });
}
```

```typescript
// Each limiter allows 10 requests per 60 seconds. Times are whole seconds,
// zero or more, and never go backwards.
class FixedWindow {
  private window = 0;
  private count = 0;

  allow(now: number): boolean {
    const current = Math.floor(now / 60);
    if (current !== this.window) {
      this.window = current;
      this.count = 0;
    }
    if (this.count >= 10) return false;
    this.count++;
    return true;
  }
}

class SlidingCounter {
  private window = 0;
  private count = 0;
  private previous = 0;

  allow(now: number): boolean {
    const current = Math.floor(now / 60);
    if (current !== this.window) {
      this.previous = current === this.window + 1 ? this.count : 0;
      this.window = current;
      this.count = 0;
    }
    // the previous window counts for the part that is still within 60 s
    const weighted = this.previous * (60 - (now % 60)) + this.count * 60;
    if (weighted >= 10 * 60) return false;
    this.count++;
    return true;
  }
}

class TokenBucket {
  private credit = 60; // a token is 6 units, one unit per second
  private last = 0;

  allow(now: number): boolean {
    this.credit = Math.min(60, this.credit + now - this.last);
    this.last = now;
    if (this.credit < 6) return false;
    this.credit -= 6;
    return true;
  }
}

const limiters: [string, { allow(now: number): boolean }][] = [
  ["fixed window", new FixedWindow()],
  ["sliding counter", new SlidingCounter()],
  ["token bucket", new TokenBucket()],
];

for (const [name, limiter] of limiters) {
  // 10 requests arrive at each of these seconds
  const [a, b, c] = [59, 60, 90].map((now) => {
    let accepted = 0;
    for (let request = 0; request < 10; request++) {
      if (limiter.allow(now)) accepted++;
    }
    return accepted;
  });
  console.log(`${name}: at 59 s ${a}, at 60 s ${b}, at 90 s ${c}`);
}
```

All four print:

```text
fixed window: at 59 s 10, at 60 s 10, at 90 s 0
sliding counter: at 59 s 10, at 60 s 0, at 90 s 5
token bucket: at 59 s 10, at 60 s 0, at 90 s 5
```

The fixed window accepts 20 requests within one second, then nothing at second 90, because it has used up that window. The token bucket accepts its burst of 10, and at second 90 has regained 5. The sliding counter agrees on this input. At second 90 half of the previous window still counts.

Each decision takes O(1) time and O(1) space per caller. For all callers, memory grows with the number of active keys, so expire idle ones. A sliding log needs O(limit) per caller.

## Counting on several servers

With several API servers behind a [load balancer](/learn/load-balancing), each counting alone, a caller gets up to the limit on every server.

A shared store such as Redis fixes this. The count must change **atomically**:

1. Server A reads 9.
2. Server B reads 9.
3. Both accept and write 10. Eleven requests have passed.

For a fixed window, use an atomic increment and decide from the returned number. It also counts rejected requests, which is harmless there because the next window starts at zero. A sliding counter that did this would keep a busy caller blocked in later minutes. For it, and for a token bucket, check and add in one script. The Redis documentation warns about a related gap: if a client increments a key and dies before setting its expiry, the key stays. A script does both together.

Each check costs a round trip. For very high rates, servers can take small batches of tokens from the store, at the price of exactness.

## How it fails

- **The store is down.** **Fail open** (accept) and the protection is gone; **fail closed** (reject) and the limiter takes the API down. Choose per endpoint: open for reads, closed for login attempts, perhaps with a rough local limit as a fallback.
- **Clocks differ.** Servers with different times disagree about the window. Use the store's clock, and measure durations with a clock that never jumps.
- **A failover loses counts.** With asynchronous replication, a promoted replica can allow some requests again. Usually acceptable, not for a paid quota.
- **Everyone returns at once.** If all windows reset at the minute, waiting clients retry together. Start each caller's window at a different second, or have clients add jitter.

## What the caller sees

Answer `429 Too Many Requests` (RFC 6585). A `Retry-After` header may say how long to wait, in seconds or as a date. Document the limits, and ask clients to back off with jitter, as in [reliability](/learn/reliability). Don't count a rejected request against the limit unless you mean to punish, or a busy client may never get through.

## Cost

The limiter adds latency to every request, a store to run and support questions from users who hit limits. Exact global limits across regions need a cross-region round trip, so systems usually give each region a share.

## Questions that follow

- **"Which algorithm and why?"** Say whether bursts are welcome.
- **"Where does it run?"** At the gateway for general limits; inside the service when the cost depends on the request.
- **"How do you change limits?"** Store them as configuration, and try a new limit in a mode that only logs.

## Common mistakes

- **Saying "per minute" without saying which minute.**
- **A separate read and write** on a shared counter.
- **One limit for cheap and expensive requests.**
- **Forgetting internal callers**, whose bugs can loop as fast as any attacker.

## When to use it

Limit public APIs, login and code-sending endpoints, and anything that costs money per call. For logins, don't lock an account on its own count alone, or an attacker can lock out its owner: limit by account and source together, and prefer delays or an extra check. Between internal services, concurrency limits and load shedding often fit better, since they follow actual capacity. A tool used by a few trusted people may need no limiter.
