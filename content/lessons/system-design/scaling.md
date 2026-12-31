---
id: lesson-071
slug: scaling
title: Scaling
section: system-design
order: 2
summary: Grow a system one bottleneck at a time, from a single server to several, and know what each step costs.
minutes: 6
has_code: false
related_lessons: [estimation, load-balancing, caching, replication, sharding, message-queues]
related_problems: []
rapid_fire_topics: [scaling]
self_check:
  - question: A server has 8 cores, and each report it builds uses 4 seconds of one core. What is the most reports per second it can finish?
    answer: At most 2 per second, since 8 cores divided by 4 core-seconds is 2. In practice plan for less, because other work shares the cores and waiting grows sharply near full load.
  - question: Why must application servers be stateless before you add a second one behind a load balancer?
    answer: The next request from the same user can reach the other server. Sessions, uploads and pending work that exist only in one server's memory or disk are then missing, and are lost if that server dies.
  - question: The database is slow, so an autoscaler adds application servers. Why can this make things worse?
    answer: The database is the bottleneck, and each new server opens more connections and sends it more concurrent work. Connections run out or contention rises, so fewer requests finish.
  - question: When is a bigger machine a better answer than more machines?
    answer: When one larger machine covers the expected load with room to spare and a short outage is acceptable or handled by a standby. It adds no coordination, and needs no change if the program already uses all cores, but resizing usually needs a restart.
---

**Scaling** means keeping a system fast and correct while its load grows. **Vertical scaling** gives one machine more resources. **Horizontal scaling** adds machines that share the work.

Interviewers ask because candidates often add ten components before they know what is slow. A strong answer starts with one server and changes it for a stated reason.

## Intuition

A small shop sells made-to-measure sewing patterns. A customer enters their measurements, and the server draws a pattern to fit them and saves it as a PDF file.

At first, one server with 4 cores runs the website and the database. Suppose that drawing one pattern uses 2 seconds of one core, and showing a catalog page uses 5 milliseconds.

```text
capacity        = 4 cores / 2 core-seconds     = 2 patterns/s
```

Then a popular newsletter mentions the shop, and 3,000 orders arrive in 10 minutes.

```text
arrivals        = 3,000 orders / 600 s         = 5 orders/s
backlog growth  = 5 - 2                        = 3 orders/s
backlog         = 3 orders/s x 600 s           = 1,800 orders
time to drain   = 1,800 orders / 2 per s       = 900 s
```

The last customer waits about 15 minutes. Catalog pages stall too, because rendering holds every core. The database is almost idle, so adding database servers would change nothing.

## How it works

### Find the bottleneck

A **bottleneck** is the resource that runs out first and limits the whole system. Measure before you change anything:

| Resource | Sign that it is the limit |
|---|---|
| CPU | Cores busy, requests waiting to run |
| Memory | Swapping, or processes killed |
| Disk | High wait for reads or for commits to reach storage |
| Network | The link is full |
| A limit you set | Connections or threads used up while the CPU is idle |

Waiting grows long before a resource is fully used. In a simple model with one server that takes jobs in turn, random (Poisson) arrivals and exponentially distributed service times, the average time in the system is the average service time divided by the unused share. At 50% busy, a 2-second job takes 4 seconds on average. At 90%, it takes 20.

### Take the cheapest step that works

1. **Remove waste.** Profile the slow part. Add a missing database index, or stop drawing the same logo from scratch.
2. **Buy a bigger machine.** With 16 cores, capacity is at most 8 patterns per second, so 5 arrivals per second keep it 62.5% busy. This works only if the program can use the new cores: a single-threaded process or a fixed pool of 4 workers is no faster until you run more of them. Resizing also usually needs a restart, so plan the pause.
3. **Separate the parts.** Give the database its own machine, so that rendering can't starve it.
4. **Move slow work out of the request.** Store the order, answer at once, and let worker machines render from a queue. See [message queues](/learn/message-queues).
5. **Run several application servers** behind a [load balancer](/learn/load-balancing).

Only when one of these points to data as the limit do you reach for [caching](/learn/caching), [replication](/learn/replication) or, last, [sharding](/learn/sharding). A cache wouldn't help the rendering here, because measurements rarely repeat.

```text
start:    [ web + render + database ]

later:    users -> [ balancer ] -> [ web 1 ] [ web 2 ] -> [ database ]
                                        |       |              ^
                                        v       v              |
                                   [ queue and file storage ]  |
                                        |                      |
                                   [ render workers ] ---------+
```

### Make the servers stateless

A **stateless** server keeps nothing between requests that another server would need. Move these out before you add a second one:

- **Sessions** go to the database, a shared store, or a signed token that the browser sends back. A token is hard to revoke before it expires.
- **Uploaded and generated files** go to shared object storage, not the local disk.
- **Scheduled jobs** must not run once on every server. Claim each run in the database, with an expiry so that another server takes over a dead server's claim. The job must then be safe to run twice.
- **In-memory counters and caches** are now per server. Decide whether that is acceptable.

The state doesn't disappear. It moves to the database and stores, which are harder to scale.

## How it fails

### Scaling the wrong tier

Suppose application servers each keep a pool of 10 database connections. PostgreSQL's `max_connections` is typically 100 by default, and a few are reserved for administrators.

1. The database slows down under a heavy report.
2. Requests wait, and response times rise.
3. An autoscaler sees the delay and starts more application servers.
4. Each new server tries to open 10 connections. At about the tenth server, the database refuses.
5. New servers fail their requests, and the waiting work on the database grows.

Set a maximum number of servers from what the database can accept, or put a connection pooler in front of it. When the system can't keep up, reject some work early with a clear message.

### Capacity that arrives late

A new machine needs time to start and to load code and data, often minutes. A spike that lasts less than that is over before the help arrives. For a known event, add machines in advance.

## Cost

| | Bigger machine | More machines |
|---|---|---|
| Change to the program | None, if it already uses all cores | Stateless servers, shared storage |
| Limit | The largest machine you can rent | Moves to the shared parts |
| Price | Can rise steeply at the top end | Roughly per machine, plus the balancer |
| Failure | Everything stops | The others can continue, if they have spare capacity |
| Operation | Simple | Deployment, monitoring and debugging across machines |

With N equal servers, losing one leaves (N - 1) / N of the capacity. To survive that at peak, two servers must each run below 50%, while ten can run below 90% but will be slow near that edge.

## Questions that follow

- **"Traffic grows 10 times. What breaks first?"** Name one resource with its number.
- **"What is still a single point of failure?"** Here, the database and the file storage. A standby database is the next step.
- **"How do you deploy without stopping?"** Replace servers a few at a time, so old and new code must work with the same data.
- **"Would you use microservices?"** Splitting a program into services helps teams deploy separately. It doesn't by itself add capacity, and it adds network failures.

## Common mistakes

- **Adding machines before measuring.**
- **Assuming that twice the machines give twice the throughput.** Shared locks and data don't double.
- **Forgetting background work**, such as backups, that competes with users.
- **Leaving no queue limit**, so that the server works on requests whose senders gave up.

## When to use it

Stay with one application server and one database while they meet your response time with room to spare. Many products never need more. Add a standby because an outage is too costly, even if the load is small.

Scale out when the load exceeds what one machine handles, when it swings so much that paying for the peak all day is wasteful, or when you must survive the loss of a machine.
