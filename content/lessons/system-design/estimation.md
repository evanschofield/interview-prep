---
id: lesson-070
slug: estimation
title: Estimation
section: system-design
order: 1
summary: Turn stated assumptions into rates, sizes and bandwidth, and use the result to make a design decision.
minutes: 5
has_code: false
related_lessons: [scaling, caching]
related_problems: []
rapid_fire_topics: [scaling]
self_check:
  - question: A service receives 86,400 writes in a day. Why is "1 write per second" not enough to size it?
    answer: It is the average. Traffic has daily peaks and sudden events, so you need the rate in the busiest minute or second, with the assumption that produced it.
  - question: Devices send 600 readings per second in total, and a gateway commits them in one transaction every 2 seconds. How many commits and rows does the database see each second?
    answer: 0.5 commits per second and 600 rows per second on average. The rows arrive 1,200 at a time, and a reading waits up to 2 seconds before it is stored, plus the commit time.
  - question: A server receives 400 requests per second, and each takes 50 milliseconds on average. How many are in progress at once?
    answer: About 20, by Little's law, which multiplies the arrival rate by the time each request spends in the system. This is a long-run average, so allow room above it.
  - question: Your storage estimate is 3 GB per year and your colleague says 6 GB. Does it matter?
    answer: Usually not, because both fit easily on one server. A factor of two matters when the result is close to a limit that changes the design.
---

An **estimate** (often called a back-of-the-envelope calculation) turns a few stated assumptions into request rates, storage, bandwidth and memory. Its purpose is to decide something: whether one server is enough, what to cache, or which part needs care.

Interviewers ask for it to see whether your design follows from numbers or from habit.

## Intuition

A road race wants a results page. Each runner wears a timing chip. Mats on the course record every crossing, and friends follow along on their phones.

The word "live" suggests a large system. Five minutes of arithmetic shows that it is a small one with one busy part: phones asking for results.

## How it works

### State the assumptions

Say each number aloud and ask whether it is reasonable.

| Assumption | Value |
|---|---|
| Runners | 12,000 |
| Timing mats, including start and finish | 10 |
| Length of the event | 6 hours |
| Busiest minute at any time, over all mats | 2,000 crossings |
| Spectators who have the page open | 3 per runner |
| Page refresh | every 30 seconds |
| Compressed response | 4 kB |

This lesson uses decimal units: 1 kB is 1,000 bytes and 1 MB is 1,000,000 bytes.

### Writes

```text
rows per race   = 12,000 runners x 10 mats          = 120,000 rows
average         = 120,000 rows / 21,600 s           = 5.6 rows/s
peak            = 2,000 rows / 60 s                 = 33 rows/s
```

The peak is six times the average. Sports events, ticket sales and lunch hours are all like this, so size for the peak.

Say what you count. If each mat sends one batch per second, the database sees at most 10 **commits** (durable transactions) per second, while the row rate stays the same. A commit usually waits for the disk, so batching changes the cost a lot. It also delays a result by up to a second, and a resent batch must not insert rows twice.

### Reads

```text
open pages      = 12,000 x 3                        = 36,000
requests        = 36,000 / 30 s                     = 1,200 requests/s
bandwidth       = 1,200 x 4 kB                      = 4.8 MB/s = 38.4 Mbit/s
```

This assumes that refreshes are spread evenly. If every phone refreshes at the same second, for example after an announcement, the burst is far higher.

Reads outnumber peak row writes by 36 to 1. The refresh interval is a product decision that you control: at 10 seconds, the load triples to 3,600 requests per second. If each request is one query that returns 10 rows, the database reads about 12,000 rows per second at the 30-second setting.

### Requests in progress

**Little's law** says that the average number of items inside a system equals the average arrival rate multiplied by the average time each spends there. It is a long-run average for a system that keeps up with its arrivals, so leave room for bursts.

```text
in progress     = 1,200 requests/s x 0.02 s         = 24 requests
```

The 20 milliseconds is an assumption. If a slow database stretches it to 2 seconds and requests keep arriving, 2,400 are in progress, and something runs out: threads, memory or database connections.

### Storage and memory

Add up the fields, then the overhead. A row with a runner, mat, time and sequence number has a few tens of bytes of data. With the row header and indexes, assume 150 bytes.

```text
one race        = 120,000 rows x 150 bytes          = 18 MB
40 races a year = 18 MB x 40                        = 0.72 GB
three copies    = 0.72 GB x 3                       = 2.2 GB
latest results  = 12,000 runners x 1 kB             = 12 MB
```

### Decide

| Finding | Decision |
|---|---|
| Under 1 GB a year | One database holds years of data; don't split it |
| At most 33 rows/s | Writes are easy; keep them durable and safe to resend |
| 1,200 reads/s, about 12,000 rows/s | Within the assumed capacity of one database below; test it, and add an in-memory copy only if the test shows the need |
| Load exists only on race days | Test before the race, when you can still change things |

## Numbers to keep in mind

These are order-of-magnitude assumptions, not promises. Measure your own system.

| Operation | Typical range |
|---|---|
| Read main memory | about 100 nanoseconds |
| Random read from a solid-state drive | 20 to 200 microseconds |
| Round trip within one data center | 0.2 to 1 millisecond |
| Round trip between continents | 70 to 250 milliseconds |

For capacity, assume these cautious figures for one ordinary server until you have measured your own:

| Work | Assumed capacity |
|---|---|
| Small indexed queries on a relational database | 10,000 per second |
| Rows read through an index | 100,000 per second |
| Durable commits, one after another | about 1,000 per second |
| Durable commits from many concurrent clients | 10,000 per second or more |
| Small responses served from memory by a web server | 20,000 per second |

Concurrent commits can share one wait for the disk, which is called **group commit**. Query shape, row size and hardware change all these figures many times over.

A day has 86,400 seconds, so a million events per day average about 12 per second.

## Cost of estimating

An estimate takes a few minutes of a design round. Round hard: 86,400 can be 100,000 if you say so. Keep one or two significant figures, and keep the units, because most large errors are a bit written as a byte, or a day written as a second.

Precision matters only near a limit. If a result is 30 times below what one server handles, stop. If it is within a factor of about 5, check the assumption that drives it, or measure.

## Questions that follow

- **"What if there are ten times as many runners?"** Multiply, and say what breaks first. Here, 12,000 requests per second of 4 kB are 384 Mbit/s. One server may handle that from memory, so measure it, and add a second one to survive a failure. 1.2 million rows per race stay small.
- **"Where does your peak come from?"** Name the event, such as a start wave, not a fixed multiplier.
- **"How many servers?"** Divide the peak by a measured or assumed rate per server, then add spare capacity so that losing one is safe.

## Common mistakes

- **Sizing for the daily average** when the whole load arrives in one hour.
- **Mixing units**, such as megabytes of data with megabits of network capacity.
- **Counting requests where the limit is something else**: commits, rows, bytes or open connections.
- **Forgetting copies and indexes** in storage.
- **Calculating everything** and deciding nothing.

## When to use it

Estimate when a choice depends on size: one database or several, cache or none, batch or single writes.

Skip it, or keep it to one sentence, when the interviewer says that scale doesn't matter, or when the problem is about correctness. No amount of arithmetic shows that two people can't both buy the last item.
