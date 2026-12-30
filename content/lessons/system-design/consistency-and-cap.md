---
id: lesson-077
slug: consistency-and-cap
title: Consistency and the CAP theorem
section: system-design
order: 8
summary: What replicas can promise when the network fails, what the CAP theorem proves, and what it leaves open.
minutes: 18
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
    answer: Every read quorum shares at least one replica with every write quorum, so a read sees a copy of the latest completed write if the replicas compare versions. It doesn't by itself give linearizability, for example while a write is still in progress.
  - question: The network is healthy. Does CAP say anything about choosing between consistency and latency?
    answer: No. CAP concerns executions in which messages can be lost, and its availability has no time limit. The tradeoff between latency and consistency in normal operation is a separate one, which the PACELC formulation names.
---

A system that keeps copies of data on several machines must decide what a reader sees while the copies differ. A **consistency model** is that promise. The **CAP theorem** proves a limit on one strong promise when the network fails.

Interviewers ask about it because every design with replicas faces the choice, and because the popular summary, "pick two of three", is wrong in ways that a good candidate can explain.

## Intuition

A theater sells seats from two box offices that each keep a copy of the seating plan. They agree on each sale by telephone. Now the line goes dead, and a customer at one office asks for seat 12.

The clerk has two choices:

- **Refuse to sell** until the line returns. The two plans never disagree, but the customer gets no useful answer.
- **Sell the seat.** The customer is served, but the other office may sell seat 12 too.

No amount of cleverness gives a third choice, because the clerk can't know what the other office has done.

```text
              write x = 1                          read x
client A ---> [ replica 1 ]  ---- X ----  [ replica 2 ] <--- client B
                  x = 1       messages          x = 0
                              are lost
```

## How it works

### The three words

The theorem, conjectured by Eric Brewer and proved by Seth Gilbert and Nancy Lynch in 2002, gives each letter a precise meaning.

- **Consistency** means **linearizability**. Every operation appears to happen at one instant between its start and its end, and all operations form one order that respects real time. So once a write completes, every later read returns that value or a newer one. The system behaves like a single copy.
- **Availability** means that every request received by a node that hasn't failed eventually gets a response. The definition sets no time limit, and an error or a refusal doesn't count as answering the operation.
- **Partition tolerance** means that these guarantees must hold even if the network loses any number of messages between nodes. A **partition** is the case where one group of nodes can't reach another.

### What it proves

No algorithm can implement a read/write value that is both linearizable and available when the network can lose messages.

The proof for the box offices goes like this. Split the replicas into two groups and lose every message between them. A client writes to the first group, and availability forces the write to complete. Then a client reads from the second group, and availability forces an answer. The second group has heard nothing, so it can't return the new value. The answer isn't linearizable.

Gilbert and Lynch prove this in an **asynchronous** network, where messages have no time limit and nodes have no clocks, and again in a partially synchronous one with clocks and timeouts.

### What it doesn't say

- **It isn't "choose any two".** Partitions are a property of the network, not an option. The real choice is what to give up *during* a partition: consistency or availability.
- **It doesn't force a choice while the network works.** A system can be linearizable and answer every request when messages arrive.
- **It says nothing about speed.** An answer after an hour counts as available.
- **Its C is not the C in ACID.** ACID consistency means that a transaction preserves the rules of your data. CAP consistency is about copies looking like one.
- **Its A is not uptime.** A service can have excellent measured availability and still not meet CAP's definition, and the reverse.
- **It doesn't say that everything else is lost.** A system that gives up linearizability can still promise something weaker. A system that gives up availability can still serve clients on one side.
- **It doesn't label a whole product.** One database can make different choices for different operations or settings.

### Weaker consistency models

Many useful systems promise less than linearizability.

| Model | Promise |
|---|---|
| Linearizable | The system behaves like one copy, in real-time order |
| Causal | Writes that depend on each other appear in that order to everyone. Unrelated writes can appear in different orders |
| Read your writes | A client sees its own earlier writes |
| Monotonic reads | A client that has seen a value never sees an older one later |
| Eventual | If writes stop, all replicas converge to the same value |

Read your writes and monotonic reads are **session guarantees**: they describe what one client sees. Eventual consistency sets no limit on how stale a read is in the meantime. Some weaker models can stay available during a partition. For several of them, such as read your writes, each client must keep reaching the same replica.

After a partition heals, replicas that accepted writes on both sides must reconcile. "Last writer wins" is simple but silently drops updates, and clocks on different machines disagree. Alternatives keep both versions for the application to merge, or use data types that merge automatically, such as sets that only grow.

### Quorums

A **quorum** system has N replicas. A write waits for W of them to confirm, and a read asks R. If `R + W > N`, every read set shares at least one replica with every write set. With N = 3, W = 2 and R = 2, a reader always reaches a replica that confirmed the latest completed write, and version numbers tell it which copy is newest.

```text
replicas:      [1]    [2]    [3]
write (W=2):    x      x
read  (R=2):           x      x
                       ^ overlap
```

The overlap alone doesn't make the system linearizable. While a write is in progress, one read can see the new value and a later read can miss it. Algorithms such as the one by Attiya, Bar-Noy and Dolev fix this by having the reader store the value on a quorum before returning it. Some systems also use a **sloppy quorum**, which lets stand-in nodes accept writes when the usual replicas are unreachable. The overlap is then no longer guaranteed.

With majority quorums, only a side that holds a majority can make progress during a partition. That lets the protocol keep consistency, at the price of CAP availability. If no side has a majority, no write succeeds anywhere.

## Cost

Consistency costs messages and waiting.

- **Messages.** Each write reaches up to N replicas, so it takes O(N) messages, and storage is N times the data.
- **Latency.** A write that needs W confirmations waits for the W-th fastest replica. If that set includes distant replicas, every such write pays a network round trip to them, partition or not.
- **Local reads.** Reading one nearby replica is fast but can return stale data unless the system does extra work, such as giving one leader a time-limited lease.

Daniel Abadi's **PACELC** summarizes this: if there is a **P**artition, choose **A** or **C**; **E**lse, choose **L**atency or **C**.

## Common mistakes

- Saying "our database is CA". A distributed system can't rule out partitions.
- Treating "eventually consistent" as a time guarantee. It gives none.
- Claiming that `R + W > N` is strong consistency without saying how you handle concurrent writes and unfinished ones.
- Assuming that a leader makes reads consistent. A leader that was cut off may not know that another has replaced it.
- Forgetting that a timeout is ambiguous. The request can have succeeded and the reply been lost, so make retries safe to repeat (**idempotent**).
- Choosing one model for the whole system when different data needs different promises.

## When to use it

Ask what goes wrong if a reader sees old data, or if two writes conflict.

**Prefer consistency** when a conflict breaks a rule that you can't repair later: selling one seat twice, taking a unique username, spending a balance, or holding a lock. During a partition, some requests then fail, and your design must say what the user sees.

**Prefer availability** when stale or conflicting data is tolerable and can be merged: view counts, likes, a product catalog, adding items to a shopping cart.

In a design interview, name the operation, the failure and the behavior: "If the regions lose contact, posting comments keeps working and they merge later. Booking a seat is refused in the region without a majority." That is more convincing than labeling the system CP or AP.
