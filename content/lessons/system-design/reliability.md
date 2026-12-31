---
id: lesson-083
slug: reliability
title: Reliability
section: system-design
order: 14
summary: Keep a service useful when parts of it fail, with timeouts, careful retries, load limits and tested backups.
minutes: 6
has_code: false
related_lessons: [load-balancing, replication, api-design, message-queues, rate-limiting, observability]
related_problems: []
rapid_fire_topics: [reliability]
self_check:
  - question: A call to a payment provider times out. What do you know about the payment?
    answer: Not whether it happened. The request or the reply may be lost or late. Ask the provider for the status with your own reference, but "not found" isn't proof, because the request can still arrive. Repeat with the same idempotency key, so that both can't charge.
  - question: A request passes through 4 layers, and each makes up to 3 attempts. How many calls can reach the database for one request?
    answer: Up to 3 to the power of 4, which is 81. Retry at one layer only, and limit retries to a small share of all traffic.
  - question: A request needs 3 services in turn, and each is available 99.9% of the time, failing independently. What is the best availability of the whole?
    answer: About 0.999 x 0.999 x 0.999, or 99.7%. Each required dependency lowers it, which is a reason to make some of them optional.
  - question: Why is a replica not enough to protect against data loss?
    answer: It soon copies mistakes such as a wrong delete. You need backups kept apart from the database, and you know that they work only after restoring one.
---

**Reliability** is how consistently a system does its job, including when parts of it are broken or overloaded. Machines, networks and people fail, so the design says what happens then.

Interviewers ask "what if this fails?" about every box you draw. They want a specific behavior, not "we add redundancy".

## Intuition

A self-service car wash lets drivers start a wash bay with their phone. One tap calls four things:

```text
app -> [ wash service ] -> account service    who is this?
                        -> payment provider   take the money
                        -> bay controller     start the water
                        -> loyalty service    add a stamp
```

If the loyalty service is slow, should the driver sit in a wet queue waiting? If the payment reply is lost, was the card charged? These two questions cover most of the topic.

## How it works

### Availability adds up badly in a chain

**Availability** here means the share of time or of requests in which the service works. 99.9% over 30 days allows about 43 minutes of failure.

If a request needs four dependencies, each at 99.9% and failing independently, the best result is `0.999^4`, about 99.6%: roughly 173 minutes in 30 days. Two copies of a part at 99% that fail independently give `1 - 0.01^2 = 99.99%`, provided that switching between them works.

Independence is the weak assumption. Copies share power, a network, a configuration change and a software bug. Name the **failure domain**, the set of things that fail together, and put copies in different ones.

### Timeouts

Without a **timeout**, a call to a stuck service holds a thread and a connection forever, and soon the caller is stuck too.

Base it on measured latency: somewhat above that of the slowest normal requests. Pass the remaining time down as a **deadline**, so that a service doesn't work for a caller who has given up.

A timeout means that you don't know the outcome. Store "started" with your own reference before the call, and send that reference as the idempotency key. Then ask for the status. "Not found" isn't proof, because the delayed request can still arrive, so repeat with the same key.

### Retries

Retry only failures that can pass, such as a timeout or "unavailable", and only operations that are safe to repeat, for example with an [idempotency key](/learn/api-design). An invalid card stays invalid.

- **Back off**: wait longer after each attempt, up to a cap.
- **Add jitter**: randomize the wait, for example a random time between zero and the backoff. Otherwise clients that failed together retry together.
- **Limit**: a few attempts per request, all within the caller's deadline, and a **retry budget** for the client, such as retries at most 10% of requests, which is the figure in Google's SRE book.
- **Retry in one layer.** Three attempts at each of five layers can mean `3^5 = 243` calls to the database for one request.

### Circuit breakers and limits

A **circuit breaker** stops calling a dependency that keeps failing. It is *closed* in normal use, *opens* after too many failures and then fails at once, and later goes *half-open* to let a few trial calls decide. It saves the caller's resources and gives the dependency room to recover. Its thresholds are hard to test.

A **bulkhead** gives each dependency its own limited pool of connections or threads, so one slow service can't use them all. **Load shedding** rejects work early when the system is full. A fast refusal is better than an answer after the driver has left. [Rate limiting](/learn/rate-limiting) caps what each caller can send.

### Degrade on purpose

Sort dependencies into required and optional. The wash needs payment and the bay controller. The stamp can be recorded and added later through a [queue](/learn/message-queues). When the account service is down, you might let known devices wash with a small spending limit. That is a business decision about risk, so say so.

## How it fails

### Paid, but no water

The card is charged and the bay doesn't start. Record both steps under one wash ID. Repeat the start command, which the controller must treat as harmless when seen twice. If it still fails, check the bay's state, then refund with its own idempotency key. A background job finds washes that are paid but neither started nor refunded. Give the start command an expiry that the controller checks, so that a delayed command can't start water after the refund.

### The retry storm

1. The payment provider slows down from 0.3 seconds to 5.
2. The timeout is 2 seconds, so calls fail, and the service retries each twice.
3. The provider now receives up to three times the calls while it is already struggling.
4. Drivers tap again, which adds more.
5. When the cause is gone, the backlog of retries keeps the provider overloaded.

Retries help against brief, rare errors. Against overload they add load. A retry budget and a circuit breaker stop the loop.

### The backup that doesn't restore

1. A nightly job copies the database, and reports success.
2. Months ago a change moved some data to a new place that the job doesn't include.
3. Someone deletes rows by mistake, and the team restores.
4. The restored system lacks data that nobody noticed was missing.

Restore on a schedule into a separate environment, check the contents and time it. That time is part of your recovery time. To lose less than a day, add log archiving, which in PostgreSQL gives point-in-time recovery. Keep copies where the same mistake or attacker can't delete them.

After a restore, the outside world is ahead of you. Cards were charged for washes that the database no longer shows. Plan how to compare with the provider.

## Cost

Redundancy at least doubles some hardware. A second region adds data replication, with its lag or latency, and rarely exercised failover. Each mechanism above is more code that can itself fail. Spend where an outage costs most, and state the target, for example "starting a wash works 99.9% of the time".

## Questions that follow

- **"What are the single points of failure?"** Walk through each box, including DNS, the configuration system and the person with the only password.
- **"What does the user see when this is down?"** Give the message and what still works.
- **"How do you deploy safely?"** Release to a small share first, watch, and keep a fast way back. Database changes must work with both the old and new code.
- **"How would you know?"** This is [observability](/learn/observability): measure what users experience.

## Common mistakes

- **Retrying everything, at every layer, at once.**
- **One timeout for every call.**
- **A fallback that is never exercised**, so it fails when needed.
- **Calling replication a backup.** See [replication](/learn/replication).

## When to use it

Always set timeouts and take backups that you have restored. Add circuit breakers, bulkheads, multiple regions and automatic failover as the cost of an outage justifies them. A small internal tool may be fine with one server and a clear way to rebuild it.
