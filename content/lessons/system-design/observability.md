---
id: lesson-082
slug: observability
title: Observability
section: system-design
order: 13
summary: Measure what users experience, find where time goes, and alert only when somebody has to act.
minutes: 8
has_code: true
related_lessons: [reliability, message-queues, estimation]
related_problems: []
rapid_fire_topics: [reliability]
self_check:
  - question: The average response time is 160 ms and users complain that pages take seconds. How can both be true?
    answer: An average hides a small slow group. If 2% of requests take 3 seconds and the rest 100 ms, the average is 158 ms. Look at percentiles and at which requests are slow.
  - question: Can you average the p99 values of ten servers to get the p99 of the service?
    answer: No. Percentiles don't combine that way, and servers can have different request counts. Collect histogram buckets or the raw times, add them together and then compute the percentile.
  - question: A 99.9% success target covers 30 days. Errors run at 1.44% of requests. How fast is the budget being used?
    answer: The budget is 0.1%, so the burn rate is 14.4. In one hour that uses 14.4 of 720 hours of budget, which is 2%, and at this rate all of it lasts about 2 days.
  - question: What makes an alert worth waking somebody for?
    answer: Users are affected or soon will be, a person can do something now, and the message says where to start. A high CPU value alone usually meets none of these.
---

**Observability** is how well you can tell what a running system is doing from what it records, including for problems that you didn't predict.

Interviewers ask "how do you know that it works?" A good answer names a few measures that matter to users, and how you get from an alert to a cause.

## Intuition

A bakery takes orders online for pickup the next morning. One evening a customer says that paying "takes forever". The servers are up and the CPU is low. Is it one customer, one server, or everyone with a large order? Without records, you guess.

## How it works

### Three kinds of records

| Signal | What it is | Answers |
|---|---|---|
| **Metrics** | Numbers over time, such as a count or a duration histogram | How much, how often, is it getting worse? |
| **Logs** | Records of single events, best as fields, not free text | What happened in this case? |
| **Traces** | The timed steps of one request across services | Where did the time go? |

Give each request an ID and pass it on, also inside queue messages. The W3C Trace Context standard defines a `traceparent` header for this. Then one slow payment leads from the metric to its log lines, and to its trace if that was kept.

Google's SRE book suggests four **golden signals** for a user-facing service: **latency** (time taken), **traffic** (demand), **errors** and **saturation** (how full the scarcest resource is). For a queue, add the age of the oldest message. Measure latency of failures apart, since a fast error can make the numbers look good.

Also measure the business action, such as orders paid per minute. A broken button produces no server errors at all.

### Percentiles

The **p99** latency is the value that 99% of requests don't exceed. With the nearest-rank method, sort n times and take the one at position 99% of n, rounded up.

## Code

Server A has 2% slow requests. Server B is steady and handles less traffic.

```python
# Request times in milliseconds from two servers
A = [100] * 980 + [3000] * 20
B = [200] * 100


def percentile(times, p):
    """Nearest rank. times must not be empty, and p must be from 1 to 100."""
    rank = (p * len(times) + 99) // 100  # p% of the count, rounded up
    return sorted(times)[rank - 1]


def mean(times):
    return sum(times) // len(times)


for name, times in (("A", A), ("B", B)):
    print(f"server {name}: mean {mean(times)}, p50 {percentile(times, 50)}, "
          f"p99 {percentile(times, 99)}")
print("mean of the two p99s:", (percentile(A, 99) + percentile(B, 99)) // 2)
print("p99 of all requests:", percentile(A + B, 99))
```

```java
import java.util.Arrays;

public class Main {
    /** Nearest rank. times must not be empty, and p must be from 1 to 100. */
    static int percentile(int[] times, int p) {
        int[] sorted = times.clone();
        Arrays.sort(sorted);
        int rank = (int) ((p * (long) sorted.length + 99) / 100);  // rounded up
        return sorted[rank - 1];
    }

    static long mean(int[] times) {
        return Arrays.stream(times).asLongStream().sum() / times.length;
    }

    static void report(String name, int[] times) {
        System.out.println("server " + name + ": mean " + mean(times)
                + ", p50 " + percentile(times, 50) + ", p99 " + percentile(times, 99));
    }

    public static void main(String[] args) {
        // Request times in milliseconds from two servers
        int[] a = new int[1000];
        Arrays.fill(a, 0, 980, 100);
        Arrays.fill(a, 980, 1000, 3000);
        int[] b = new int[100];
        Arrays.fill(b, 200);
        int[] all = Arrays.copyOf(a, a.length + b.length);
        System.arraycopy(b, 0, all, a.length, b.length);

        report("A", a);
        report("B", b);
        System.out.println("mean of the two p99s: " + (percentile(a, 99) + percentile(b, 99)) / 2);
        System.out.println("p99 of all requests: " + percentile(all, 99));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <numeric>
#include <string>
#include <vector>

// Nearest rank. times must not be empty, and p must be from 1 to 100.
// The argument is a copy, so sorting it leaves the caller's data alone.
int percentile(std::vector<int> times, std::size_t p) {
    std::sort(times.begin(), times.end());
    const std::size_t rank = (p * times.size() + 99) / 100;  // rounded up
    return times[rank - 1];
}

long long mean(const std::vector<int>& times) {
    return std::accumulate(times.begin(), times.end(), 0LL)
           / static_cast<long long>(times.size());
}

void report(const std::string& name, const std::vector<int>& times) {
    std::cout << "server " << name << ": mean " << mean(times)
              << ", p50 " << percentile(times, 50) << ", p99 " << percentile(times, 99) << '\n';
}

int main() {
    // Request times in milliseconds from two servers
    std::vector<int> a(980, 100);
    a.insert(a.end(), 20, 3000);
    const std::vector<int> b(100, 200);
    std::vector<int> all = a;
    all.insert(all.end(), b.begin(), b.end());

    report("A", a);
    report("B", b);
    std::cout << "mean of the two p99s: " << (percentile(a, 99) + percentile(b, 99)) / 2 << '\n';
    std::cout << "p99 of all requests: " << percentile(all, 99) << '\n';
}
```

```typescript
// Request times in milliseconds from two servers
const A: number[] = [...Array<number>(980).fill(100), ...Array<number>(20).fill(3000)];
const B: number[] = Array<number>(100).fill(200);

/** Nearest rank. times must not be empty, and p must be from 1 to 100. */
function percentile(times: number[], p: number): number {
  const sorted = [...times].sort((x, y) => x - y); // the default sort compares text
  const rank = Math.ceil((p * sorted.length) / 100);
  return sorted[rank - 1];
}

const mean = (times: number[]) => Math.floor(times.reduce((s, t) => s + t, 0) / times.length);

for (const [name, times] of [["A", A], ["B", B]] as const) {
  console.log(`server ${name}: mean ${mean(times)}, p50 ${percentile(times, 50)}, ` +
    `p99 ${percentile(times, 99)}`);
}
console.log("mean of the two p99s:", Math.floor((percentile(A, 99) + percentile(B, 99)) / 2));
console.log("p99 of all requests:", percentile([...A, ...B], 99));
```

All four print:

```text
server A: mean 158, p50 100, p99 3000
server B: mean 200, p50 200, p99 200
mean of the two p99s: 1600
p99 of all requests: 3000
```

A's mean looks healthy while its p99 is 3 seconds. The average of the two p99 values, 1,600 ms, describes nobody. The true value for all requests is 3,000 ms. To combine servers, add up **histogram** buckets (counts of requests per time range) and estimate the percentile from the sum. The estimate's precision depends on the bucket limits.

Sorting costs O(n log n) time and O(n) space. A histogram with b buckets takes O(b) space however many requests arrive, and O(log b) to record one with a binary search.

A p99 over very few requests is mostly noise, and one page that makes 20 calls is slower than its calls suggest: if each call is slow 1% of the time, independently, about 18% of pages hit at least one.

### Targets and budgets

- An **SLI** (service level indicator) is a measure, such as the share of checkouts that succeed within 2 seconds.
- An **SLO** (objective) is the target, such as 99.9% over 30 days.
- The **error budget** is what remains: 0.1% of checkouts may fail.

The budget turns "is it reliable enough?" into arithmetic. Unused budget allows risky changes; a spent one argues for slowing down. An **SLA** is a contract with consequences, usually looser than your own target.

## Alerts

Alert on **symptoms** that users feel, not on every possible cause. The **burn rate** says how fast the budget goes: 1 means exactly on budget. Google's SRE workbook gives a starting point for a 30-day target: page somebody when 2% of the budget goes in one hour (a burn rate of 14.4) or 5% in six hours, and open a ticket for 10% in three days. It checks a shorter window too, so that the alert stops soon after the problem does.

Every page should say what is affected, link a dashboard and give a first step. If nobody can act, it isn't a page.

## How it fails

### The alert that everyone ignores

1. An alert fires when any server's CPU passes 80%.
2. It fires nightly during the backup, with no effect on customers.
3. Staff mute it.
4. A real overload arrives, and nobody looks.

### The silence that looks like health

A job that sends the morning's pickup list stops. It logs no errors, because it doesn't run. Alert when the expected success is **missing**. Check the site from outside as well, and make sure that something notices when monitoring itself stops.

### Low traffic

At 200 checkouts an hour, 3 failures are 1.5%, a burn rate of 15 against a 99.9% target. Require a minimum count, use a longer window, or send test requests.

## Cost

Records cost storage, network and money, and can exceed the cost of the service. A metric label with many values, such as a customer ID, multiplies the number of stored series. Put such values in logs or traces, keep a **sample** of traces, and set retention periods. Sampling at random when a request starts drops most slow ones. **Tail sampling** decides after the request ends, so it can keep every slow or failed trace, but it must hold each request's steps until then and bring them all to the same place. Never log passwords or card numbers, and limit who can read logs.

## Questions that follow

- **"What is on your dashboard?"** The SLI first, then the golden signals per component.
- **"Latency doubled. What do you do?"** Check what changed, see which requests and hosts are slow, open a trace, and roll back if a release matches.

## Common mistakes

- **Averages only.**
- **Logging everything** with no ID to join it.
- **Alerts on causes** that don't affect anyone.

## When to use it

Even a small service needs error logs, a check from outside, and a count of its main action. Add traces when a request crosses several services, and error budgets when teams must weigh speed against reliability. A weekend project doesn't need a paging rota.
