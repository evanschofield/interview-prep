---
id: lesson-074
slug: choosing-a-database
title: Choosing a database
section: system-design
order: 5
summary: Pick a data store from the questions you ask and the rules you must keep, starting with one relational database.
minutes: 6
has_code: false
related_lessons: [estimation, caching, replication, sharding]
related_problems: []
rapid_fire_topics: [databases]
self_check:
  - question: Two members ask for the last drill at the same moment, and the program checks for an open loan and then inserts one. Why can both succeed, and what stops it?
    answer: Under PostgreSQL's default Read Committed level, both checks can run before either insert is committed. A unique index over open loans, or a conditional update of one row for the tool, lets only one succeed.
  - question: You copy tool descriptions into a search engine by writing to both stores from the application. Name two ways they can disagree.
    answer: The program can stop between the two writes, and two concurrent edits can reach the two stores in opposite orders. Record the change in the database transaction and let one worker copy it, with a version.
  - question: What must you know about your queries before you can design a key-value or wide-column table?
    answer: Which keys each query will use and how results must be ordered, because the table is laid out for those queries. A new question later can need a new table or index and a backfill.
  - question: Where should a 2 MB photo of each tool go?
    answer: Usually in object storage, with its address in the database row. This keeps the database and its backups small, at the price of two things to keep consistent and to delete together.
---

Choosing a database means choosing how data is stored, which questions are cheap to ask and which rules the store enforces for you.

Interviewers ask because the choice shapes the whole design. They want reasons tied to your data, not a product name.

## Intuition

A neighborhood tool library lends drills, ladders and saws. Suppose it has 1,200 tools, 3,000 members and about 150 loans a day.

The questions it asks are these:

1. Is tool 7 free, and if so, lend it to this member.
2. What does this member have, and what is overdue?
3. Which tools match the words "tile cutter"?
4. Which kinds of tool were borrowed most last year?

And one rule matters: **a tool has at most one open loan**.

This is small. 150 loans and about as many returns make 300 writes a day, under one per minute over an 8-hour day, and years of history fit on one server. So the choice depends on the shape of the questions and on the rule, not on scale.

## How it works

### Start relational

A **relational** database stores rows in tables, links them by keys and answers questions in SQL. A **transaction** makes several changes happen together or not at all. An **index** is an extra sorted structure that finds rows without reading the whole table.

It suits the tool library. Joins answer new questions that you didn't plan for, and the database can enforce the rule. In PostgreSQL:

```sql
CREATE UNIQUE INDEX one_open_loan
    ON loan (tool)
    WHERE returned_at IS NULL;
```

A second open loan for the same tool is now an error, even when two requests arrive together. Without it, this can happen at the default Read Committed isolation level:

1. Desk A asks for an open loan of tool 7 and finds none.
2. Desk B asks the same and finds none.
3. Both insert a loan, and both commit.

The check and the write were separate. Put the rule where the data is.

The same index can serve a second question. "What is overdue?" asks only about open loans, so a query with `WHERE returned_at IS NULL` can use it and skip the years of returned ones: at most 1,200 open loans, one per tool. Each extra index makes writes and storage cost more.

For words in descriptions, PostgreSQL has built-in full-text search, and for attributes that differ per tool it has a JSON type, `jsonb`. Photos go to **object storage**, a service that holds large files by name, and the row keeps the name.

### Other families

| Family | Good at | What you give up or must plan |
|---|---|---|
| Key-value | Read or write one item by its key, at large scale | Other questions need more indexes or copies |
| Document | Nested records that are read and written whole | Data shared between documents is copied or joined with more effort |
| Wide-column | Very high write rates, ordered ranges inside a partition | Tables are designed per query |
| Search engine | Words, ranking, filtering by many fields | It is usually a copy that lags behind the source |
| Columnar analytics | Totals over many rows and few columns | Poor at changing single rows |
| Graph | Many-step relationships, such as paths | Another system for a narrow set of questions |
| Distributed SQL, such as CockroachDB or Spanner | SQL and transactions over many machines | A write waits for most replicas over the network, transactions may need retries, and there is more to run or pay for |

These are tendencies, not laws. Products overlap: several document and key-value stores have transactions and secondary indexes, with limits of their own. Check the documentation of the product that you name.

The label **NoSQL** covers very different things, so it isn't an argument by itself. Say which property you need.

### A method

1. List the main reads and writes, with rates from your [estimate](/learn/estimation).
2. List the rules that must never break, and which rows each one involves.
3. Say which data must be current and which may lag.
4. Choose one primary store that handles the rules and most questions.
5. Add another store only for a question that the first can't answer well enough.

## How it fails

### Two stores that disagree

Suppose the library adds a search engine, and the program writes each edit to both.

1. Edit 1 renames a tool "tile saw". Edit 2 renames it "wet tile saw".
2. The database applies edit 1 and then edit 2.
3. The requests reach the search engine in the opposite order.
4. Search shows "tile saw" until someone edits the tool again.

A crash between the two writes leaves them different too. An **outbox** fixes this: in the same transaction as the edit, insert a row saying that this tool changed. A worker reads these rows, copies the current data with a version number, and removes each row after the search engine accepts it. If the tool was deleted, it sends a deletion with a version, and the engine keeps that marker so that a late older copy can't bring the tool back. The engine must reject older versions. Search still lags, but it catches up.

### A choice that stops fitting

In a key-value table keyed by member, "who has tool 7?" reads everything unless you keep a second index by tool. Keeping the two in step is now your problem or a product feature with its own limits. In Amazon DynamoDB, for example, reads from a global secondary index are eventually consistent.

## Cost

Count more than speed. Each extra store needs backups, upgrades, monitoring, access control and someone who understands it. A restore of two stores to the same moment is hard.

A relational database on one server has a ceiling for writes and storage. Reaching past it means [caching](/learn/caching) reads, adding [replicas](/learn/replication), and finally [splitting the data](/learn/sharding).

## Questions that follow

- **"Why not a document database?"** It can hold a tool and its attributes well. Here the rules span tools, members and loans, and reports cross all three.
- **"What if the library becomes a chain of 500?"** Rows grow about 500 times. Most questions concern one branch, which suggests how to split the data later.
- **"How do you change the schema without stopping?"** Add the new column first, write both, copy old rows, switch reads, stop writing the old column, and remove it last.

## Common mistakes

- **"We need NoSQL to scale"** with no write rate to show it.
- **Choosing a store by the data's look** ("it is JSON") and not by the queries.
- **Enforcing uniqueness in application code** only.
- **Treating a cache or search index as the source of truth.**

## When to use it

Use one relational database when you aren't sure. Choose a specialized store when you can name the query or load that the relational one handles badly, with a number, and you accept running a second system.

If your data is a few settings or a small offline app, a file or an embedded database such as SQLite can be enough.
