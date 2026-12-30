---
id: lesson-077
slug: consistency-and-cap
title: Consistency and the CAP theorem
section: system-design
order: 8
summary: What replicas can promise when the network fails, what the CAP theorem proves, and what it leaves open.
minutes: 7
has_code: false
related_lessons: [concurrency]
related_problems: []
rapid_fire_topics: [distributed-systems]
self_check:
  - question: A database has three replicas. During a partition, the two that can reach each other keep serving, and the third rejects requests. Is it available in the sense of the CAP theorem?
    answer: No. CAP availability requires every request that reaches a non-failing node to get a response, and the third node is running but refuses. The system can still be useful to most clients.
  - question: Why can't a designer simply give up partition tolerance for a service that spans two data centers?
    answer: Partition tolerance isn't a feature you include or omit. Messages between the sites can be lost whatever you decide, and you choose what the system does then. Giving it up means assuming it never happens and having no defined behavior when it does.
  - question: With five replicas, writes wait for three and reads ask three. What does this guarantee, and what does it not guarantee by itself?
    answer: Every read quorum shares at least one replica with every write quorum, so a read reaches a copy of the latest completed write, which the reader picks out by comparing versions. It doesn't by itself give linearizability, for example while a write is still in progress.
  - question: The network loses no messages. Does CAP still say anything about a system that must answer every request?
    answer: It depends on the model. In an asynchronous network, an algorithm that always answers can't be linearizable even in runs that lose nothing, because it can't tell a lost message from a late one. With bounded delays and clocks, it can be. CAP sets no time limit on answers, so the tradeoff between latency and consistency is a separate one.
---

A system that keeps copies of data on several machines must decide what a reader sees while the copies differ. A **consistency model** is that promise. The **CAP theorem** proves a limit on one strong promise when the network fails.

Interviewers ask because every replicated design faces the choice, and because the popular summary, "pick two of three", misleads.

## Intuition

Two box offices of a theater each keep a copy of the guest note for seat 12. They agree on changes by telephone. Now the line goes dead, a customer changes the note at one office, and then someone asks for it at the other.

The second clerk can refuse until the line returns, or answer with the old note.

```text
              write x = 1                          read x
client A ---> [ replica 1 ]  ---- X ----  [ replica 2 ] <--- client B
                  x = 1       messages          x = 0
                              are lost
```

Selling seats allows something better. If the offices divide the seats in advance, each can keep selling its own during an outage without ever selling one twice. That uses what the data means, while the theorem is about a general value that any client can read and write. Raising this difference is a strong interview answer.

## How it works

### The three words

Eric Brewer conjectured the theorem, and Seth Gilbert and Nancy Lynch proved a precise version in 2002.

- **Consistency** means **linearizability**, often called **strong consistency**. Every operation appears to happen at one instant between its start and its end, in an order that respects real time. Once a write completes, every later read returns that value or a newer one, as with a single copy.
- **Availability** means that every request received by a node that hasn't failed eventually gets a response to the operation. The definition sets no time limit, and a refusal doesn't count.
- **Partition tolerance** means that the guarantees must hold even if the network loses any number of messages. A **partition** is the case where one group of nodes can't reach another.

Linearizability differs from **serializability**, which says that transactions, each possibly touching many objects, behave as if they ran one at a time in some order that need not follow real time.

### What it proves

No algorithm can implement a read/write value that is both linearizable and available when the network can lose messages. Split the replicas into two groups and lose every message between them. A write to the first group must complete, because the system is available. A later read from the second group must be answered too. That group can't tell that a write happened, so it answers as if none had.

Gilbert and Lynch prove this in an **asynchronous** network, where messages have no time limit and nodes have no clocks, and again in a partially synchronous one with clocks and bounds on delay.

The asynchronous model has a sharper result. A node can't tell a lost message from a late one, so an algorithm that always answers can't be linearizable even in the runs where nothing is lost. This doesn't carry over to the partially synchronous model. There, a timeout shows that a message is lost, and an algorithm can stay consistent whenever all messages arrive.

### What it doesn't say

A system is often called **CP** if it keeps consistency and gives up availability during a partition, and **AP** if it does the reverse.

- **It isn't "choose any two".** Partitions happen to a network whether you like it or not, and the choice is what to do during one. A "CA" label leaves that unsaid.
- **It says nothing about speed.** An answer after an hour counts.
- **Its C is not the C in ACID** (atomicity, consistency, isolation, durability), which means that a transaction preserves the rules of your data.
- **Its A is not measured uptime.**
- **It doesn't say that everything else is lost.** An AP system can still make weaker promises, and a CP system can serve clients on one side.
- **It doesn't label a whole product.** One database can choose differently per operation.

### Weaker consistency models

| Model | Promise |
|---|---|
| Causal | Writes that depend on each other appear in that order to everyone |
| Read your writes | A client sees its own earlier writes |
| Monotonic reads | A client that has seen a value never sees an older one later |
| Eventual | If writes stop, all replicas converge to the same value |

Read your writes and monotonic reads are **session guarantees**, about what one client sees. Eventual consistency puts no limit on staleness. Some of these models can stay available during a partition, several only if each client keeps reaching the same replica.

After a partition, replicas reconcile. "Last writer wins" is simple but silently drops updates, and clocks disagree. You can instead keep both versions for the application to merge, or use a **CRDT** (conflict-free replicated data type), such as a set that only grows, which merges automatically.

### Quorums

A **quorum** system has N replicas. A write waits for W of them to confirm, and a read asks R.

- `R + W > N` makes every read set share a replica with every write set.
- `W > N / 2` makes any two write sets share one. Without it, two writes can succeed on separate replicas.
- A writer first learns the current version from a quorum, then writes a higher one, using its own ID to break ties.

With N = 3, W = 2 and R = 2:

```text
replicas:      [1]    [2]    [3]
write (W=2):    x      x
read  (R=2):           x      x
                       ^ overlap
```

Even these rules don't give linearizability. While a write is in progress, one read can see the new value and a later read can miss it. The algorithm by Attiya, Bar-Noy and Dolev fixes this by having the reader store the value on a quorum before returning it. A **sloppy quorum**, which lets stand-in nodes accept writes when the usual replicas are unreachable, gives up the overlap.

With majority quorums, only a side that holds a majority makes progress during a partition. If no side does, no write succeeds.

## Cost

- **Messages and storage.** A write goes to up to N replicas, so O(N) messages, and storage is N times the data.
- **Latency.** A write waits for the W-th fastest confirmation. If that needs a distant replica, every write pays a network round trip, partition or not.
- **Reads.** One nearby replica is fast but can be stale. A leader with a time-limited **lease** can serve current reads alone, if clocks drift only within known limits.

Daniel Abadi's **PACELC** summarizes the choices: if there is a **P**artition, choose **A** or **C**; **E**lse, choose **L**atency or **C**.

## Common mistakes

- **Reading "eventually" as "soon".** It gives no time bound.
- **Trusting a leader blindly.** A cut-off leader may not know that another has replaced it.
- **Treating a timeout as failure.** The request can have succeeded and the reply been lost, so make retries safe to repeat (**idempotent**).
- **Choosing one model for everything** when different data needs different promises.

## When to use it

Ask what goes wrong if a reader sees old data, or if two writes conflict.

**Prefer consistency** when a conflict breaks a rule that you can't repair later: taking a unique username, spending a balance or holding a lock. During a partition, some requests then fail, and your design must say what the user sees.

**Prefer availability** when stale or conflicting data is tolerable and can be merged: view counts, likes or adding items to a shopping cart.

In a design interview, name the operation, the failure and the behavior: "If the regions lose contact, comments keep working and merge later, but the region without a majority refuses username changes."
