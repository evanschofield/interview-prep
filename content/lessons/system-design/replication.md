---
id: lesson-075
slug: replication
title: Replication
section: system-design
order: 6
summary: Keep copies of a database on several machines, and know what each commit and each failover can lose.
minutes: 6
has_code: false
related_lessons: [consistency-and-cap, scaling, choosing-a-database, sharding]
related_problems: []
rapid_fire_topics: [distributed-systems, databases]
self_check:
  - question: A primary replicates asynchronously and dies just after confirming a purchase. What can happen to it after failover?
    answer: If the record hadn't reached the promoted replica, the new primary doesn't have it, although the buyer was told that it succeeded. Recovering it from the old machine's disk later needs care, because the two histories have diverged.
  - question: With one synchronous standby, what happens to writes when that standby is down?
    answer: Commits wait. Writes are stuck until the standby returns or an operator or failover tool changes the setting. Two candidate standbys, with one confirmation required, avoid depending on either one.
  - question: Why do read replicas not raise the number of writes a single-leader system can take?
    answer: Every replica must apply every write. Replicas add capacity for reads and copies for failover, while all writes still pass through one primary.
  - question: A failover promotes a replica while the old primary is only stalled. What must happen before clients use the new one?
    answer: Something other than the old primary's own judgment must stop it from accepting writes, for example by cutting its power or network access or by storage that rejects its older term. Otherwise two nodes accept writes.
---

**Replication** keeps copies of the same data on several machines. It serves three goals: surviving the loss of a machine, serving more reads and placing data near users.

Interviewers ask because "add a replica" sounds free. It raises questions about lost writes, stale reads and two machines that both think they are in charge.

## Intuition

A chain of climbing gyms sells passes of ten visits. Each check-in at a front desk subtracts one. The data sits on one database server, and if its disk dies, nobody knows who has visits left.

So a second server receives every change. Now you must decide whether the desk waits for that second server before it says "done".

## How it works

### One leader

In **single-leader** replication, one node, the **primary**, takes all writes. It sends a log of changes to **replicas**, which apply them in the same order and can answer reads.

```text
writes ---> [ primary ] --- log ---> [ replica 1 ] ---> reads
                  |
                  +------- log ---> [ replica 2 ] ---> reads
```

### When is a commit done?

- **Asynchronous:** the primary confirms after it has saved the change itself. It is fast, but the newest commits can be missing from every replica.
- **Synchronous:** the primary also waits for a replica. A confirmed commit then exists on two machines, and each write pays at least a network round trip.

PostgreSQL streaming replication is asynchronous by default, because `synchronous_standby_names` is empty. When you name standbys there, the default `synchronous_commit = on` waits until the required ones have written the commit to durable storage. That doesn't mean that they have applied it: a query on a standby can still miss it. `remote_apply` also waits for that.

If the only synchronous standby is down, commits wait. A setting such as `ANY 1 (a, b)` accepts a confirmation from either of two standbys.

Synchronous doesn't mean that an unconfirmed write never happened. In PostgreSQL, if you cancel a commit that is waiting, the server warns that the transaction "has already committed locally, but might not have been replicated", and other sessions then see it. A client that loses its connection while waiting can't tell what happened, so give each operation a unique ID and make a retry harmless.

### Lag and stale reads

The delay before a replica shows a change is **replication lag**. It is often small and can grow to minutes under heavy writes, long queries or a slow network.

1. A member buys a pass, and the primary commits it.
2. The desk scans the card a second later, and the read goes to a lagging replica.
3. The desk says that there is no pass.

Ways to fix it, with their costs:

- Read from the primary for data that must be current, such as the check-in itself. This uses the primary's capacity.
- After a write, send that member's reads to the primary for a while. Pick a period, but lag can exceed it.
- Remember the log position of the write and read a replica only if it has applied at least that far. This is exact only for a reader that has the position, so it must travel with the request or be stored where every desk looks. After a failover, a position alone isn't enough. The new primary starts a new **timeline**, PostgreSQL's number for a branch of history, at some position. A write from the old timeline survived only if its position isn't after that branch point.

Keeping a user on one replica stops values from going back and forth, but doesn't make them current. Never subtract a visit based on a replica's number. Let the primary do it in one statement that checks that visits remain.

## How it fails

### Failover

**Failover** makes a replica the new primary: detect the failure, choose a replica, promote it, redirect clients and keep the old primary out. Automatic failover is quick but can act on a false alarm. A short timeout fails over during a pause; a long one leaves you down longer.

### Lost writes

1. The primary confirms visit purchases 101 to 105.
2. The replica has received up to 102.
3. The primary dies, and the replica is promoted.
4. Purchases 103 to 105 are gone, although desks reported success.

Choose the replica that is furthest ahead. With `ANY 1 (a, b)`, the latest confirmed commit may be on only one of them, so look at both before you choose. If you can't reach one, you don't know what you are losing.

### Two primaries

1. The primary stalls for 40 seconds, for example on a failing disk.
2. The failover tool sees silence and promotes a replica.
3. The stalled primary wakes up. It doesn't know about the promotion.
4. Desks that still point to it subtract visits there, while others use the new primary.

This is **split brain**, and the two histories don't merge by themselves. Before promoting, **fence** the old node: cut its power or network, or give each promotion a higher **term** number that whatever accepts the writes checks. A **lease** (a time-limited right to lead) that the old node only checks itself isn't enough, because it can stall between the check and the write.

Synchronous replication helps only if no standby that could confirm still follows the old primary; its commits then wait. With `ANY 1 (a, b)`, promoting `a` isn't enough while `b` still follows. The old node can also serve old reads.

### Replication isn't a backup

A wrong `DELETE` soon reaches every replica. Keep backups and a log archive that let you restore to a point in time, and practice restoring.

## Other shapes

**Multi-leader** replication lets several nodes, often one per region, take writes. Local writes are fast, but two regions can change the same row, and you need a rule for conflicts. **Leaderless** replication writes to several replicas and reads several. [Consistency and the CAP theorem](/learn/consistency-and-cap) covers its quorums and their limits.

## Cost

Each replica stores all the data and repeats all the writes, so N copies cost about N times the storage. Synchronous commit adds at least one round trip: often under a millisecond within a data center, and tens of milliseconds or more between distant regions, as rough assumptions.

## Questions that follow

- **"How long is the outage, and how much data can you lose?"** These are the recovery time objective (**RTO**) and recovery point objective (**RPO**). State both.
- **"Who decides that the primary is dead?"** Usually a majority of an odd number of observers, so that a cut-off minority can't promote on its own.
- **"Can replicas take the reporting load?"** Yes, if reports may lag. A long query can also delay replay on that replica or be canceled by it.

## Common mistakes

- **Calling replicas a scaling answer for writes.**
- **Saying "no data loss" without naming the commit mode and the failover rule.**
- **Never testing failover.**

## When to use it

Add a standby when losing the machine or waiting for a restore costs too much. Add read replicas when reads exceed one server and can tolerate lag or be routed with care.

One database with tested backups is enough when an hour of downtime and some lost changes are acceptable.
