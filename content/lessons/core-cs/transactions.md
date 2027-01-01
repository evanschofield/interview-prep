---
id: lesson-098
slug: transactions
title: Transactions
section: core-cs
order: 9
summary: Make several database steps succeed or fail together, and stop concurrent transactions from breaking a rule.
minutes: 9
has_code: false
related_lessons: [sql, database-indexes, concurrency]
related_problems: []
rapid_fire_topics: [sql-and-transactions, databases]
self_check:
  - question: Two transactions each read the total weight, see room for one more planter and insert one. Why doesn't PostgreSQL's Repeatable Read stop this?
    answer: Each inserts a different row, so there is no update conflict, and each reads its own snapshot. This is write skew. Use Serializable, or make both transactions update or lock a shared row first.
  - question: A program reads a count, subtracts in application code and writes the result. What can go wrong at Read Committed, and give one fix.
    answer: Two transactions read the same count and the second write overwrites the first, a lost update. Let one UPDATE statement do the arithmetic, lock the row with SELECT FOR UPDATE, or add a version check.
  - question: Why does a retry have to run the whole transaction again?
    answer: The decisions in it were based on data that was out of date. Repeating only the failed statement would apply a decision that the new data might not support.
  - question: How do two transactions deadlock on rows, and how do you make it less likely?
    answer: Each locks one row and then waits for the row that the other holds. Lock rows in one agreed order, keep transactions short, and still retry the one that the database aborts.
---

A **transaction** is a group of database statements that takes effect as a whole or not at all.

Interviewers ask because every system with money, stock or bookings depends on it, and the wrong answer, "I wrap it in a transaction", leaves real bugs in place.

## Intuition

Residents share a rooftop garden. The roof can carry 500 kg of planters. Two already stand there: Noor's at 250 kg and Femi's at 150. Before adding one, the app sums the weights.

Noor and Femi each add 80 kg at the same moment. Both see 400, and both are told that 480 is fine. The roof now carries 560 kg. Each did the right thing alone, inside a transaction.

## How it works

### ACID

- **Atomicity:** all changes happen or none do.
- **Consistency:** a transaction takes the database from one state that satisfies its rules to another. The database enforces declared constraints; the other rules are your job.
- **Isolation:** how much concurrent transactions can see of each other.
- **Durability:** committed changes survive a crash, within what the settings and hardware promise.

`BEGIN` starts a transaction, `COMMIT` keeps it and `ROLLBACK` discards it. In PostgreSQL, a statement that fails aborts the whole transaction: later statements are rejected and `COMMIT` rolls back, unless you first roll back to a savepoint.

### Anomalies

The behavior below was run in PostgreSQL 18.6. A runs on the left, B on the right.

A **non-repeatable read** gets a different value the second time. A **phantom** is a row that appears in a repeated query.

```text
A: reads Femi's weight: 150
                               B: changes it to 180, commits
                               B: inserts a planter, commits
A: reads it again: 180         non-repeatable read
A: counts planters: 3, not 2   phantom
```

A **lost update** overwrites another transaction's change. A compost bin holds 10 bags:

```text
A: reads 10                    B: reads 10
A: writes 10 - 1 = 9
                               B: writes 10 - 3 = 7, waits for A
A: commits
                               B: its write goes through, commits
bin: 7, but 6 is correct
```

**Write skew** is the roof: two transactions read the same data and then write different rows, breaking a rule together.

A **dirty read** sees another transaction's uncommitted change. PostgreSQL never allows it.

### Isolation levels

The SQL standard names four levels, and databases implement them differently. This table is for PostgreSQL 18 only.

| Level | What a transaction sees | Lost update as above | Write skew |
|---|---|---|---|
| Read Committed (default) | A fresh snapshot for each statement | Possible | Possible |
| Repeatable Read | One snapshot, taken at its first statement | The second writer gets an error | Possible |
| Serializable | As above, and results must match some one-at-a-time order | An error | One gets an error |

Asking for Read Uncommitted gives Read Committed. A **snapshot** is the set of committed data that a query sees. PostgreSQL keeps old row versions for this, called multiversion concurrency control (MVCC), so plain reads don't block writes. An open snapshot also holds back cleanup: a row version that it might still see can't be removed, so a forgotten transaction makes tables grow.

Don't carry the table to another database. MySQL 8.4's InnoDB defaults to Repeatable Read, with its own rules. In SQLite, transactions are serializable because writes happen one at a time.

### Fixes, from cheapest

**Let one statement or constraint hold the rule.** At Read Committed, `UPDATE bin SET bags = bags - 3 WHERE id = 1` is safe against the lost update: B waits, then subtracts from A's new value, leaving 6. A unique or check constraint can hold rules about one row or one key. The roof's total is neither.

**Lock first.** `SELECT ... FOR UPDATE` locks the rows that it returns until the transaction ends. You can't lock planters that don't exist yet, so lock the roof's own row:

```sql
BEGIN;  -- Read Committed
SELECT limit_kg FROM roof WHERE id = 1 FOR UPDATE;
SELECT sum(kg) FROM planter;
INSERT INTO planter (gardener, kg) VALUES ('Noor', 80);
COMMIT;
```

B waits at the first `SELECT` until A commits, then sums 480 and refuses. Every code path that adds weight must take this lock.

The same code fails at Repeatable Read. In our run, B got the lock and still summed 400, because its snapshot dated from before it waited. There, `UPDATE` the roof row instead of only locking it: B then gets an error.

**Use Serializable.** Both transactions run their plain sums and inserts, and one fails with SQLSTATE `40001`. Here the error came at `COMMIT`, but it can come earlier: in the lost update above, Serializable raised `40001` at B's `UPDATE`. A retry must catch it at any statement and at the commit. Every transaction that can affect the rule must be serializable.

**Optimistic control** takes no lock while you think. Read a version number, and write only if it is unchanged:

```sql
UPDATE roof SET limit_kg = 450, version = version + 1
WHERE id = 1 AND version = 0;
```

Zero rows updated means that someone else got there first. It suits rare conflicts and edits that wait for a person. For the roof, read the version before you sum, insert, and raise the version in the same transaction. If the update matches no row, roll back.

### Deadlocks

```text
A: updates bin 1
                               B: updates bin 2
A: updates bin 2, waits
                               B: updates bin 1, waits
PostgreSQL detects the cycle and aborts one with 40P01
```

In our run A was aborted, but don't rely on which one.

### Retries

Errors `40001` and `40P01` mean "try again". Retry the **whole** transaction, including the reads and decisions:

```text
repeat at most 5 times:
    begin, read, decide, write, commit
    on 40001 or 40P01: roll back, wait a short random time
report failure
```

Send emails and charge cards after the commit, or record them in the same transaction for a worker to send. If the connection drops during `COMMIT`, you don't know the outcome, so give the operation a unique ID that a retry can check.

SQLite reports conflicts as `SQLITE_BUSY`. A transaction that reads first and writes later can fail at the write, in WAL (write-ahead log) mode with `SQLITE_BUSY_SNAPSHOT`, and must start over. `BEGIN IMMEDIATE` takes the write lock at the start.

## Cost

Locks make others wait, and the wait lasts as long as your transaction, so never hold one while a user types or a remote service answers. Serializable adds bookkeeping and aborted work that grows with contention. A lock on one roof row serializes all additions to that roof, which is fine here and too coarse for a busy inventory with thousands of items.

## Common mistakes

- **Checking in application code and writing later** at Read Committed.
- **Retrying only the statement that failed.** PostgreSQL rejects further commands in that transaction anyway.
- **Acting on data from a serializable transaction before it commits.** A later failure means that the reads can't be trusted.

## When to use it

Use a transaction whenever several changes must agree. Choose the protection from the rule: a constraint if one can express it, a single statement next, then locks or Serializable. A single statement is already a transaction of its own.

A transaction covers one database. For steps in several services, you need other tools, such as an outbox or compensating actions.
