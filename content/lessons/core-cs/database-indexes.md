---
id: lesson-097
slug: database-indexes
title: Database indexes
section: core-cs
order: 8
summary: See how a B-tree index finds rows, choose column order, read a query plan, and count what each index costs.
minutes: 9
has_code: false
related_lessons: [sql, transactions, binary-search, balanced-trees]
related_problems: []
rapid_fire_topics: [databases, sql-and-transactions]
self_check:
  - question: An index is on (site, status, arrived). Which conditions can narrow the part of it that is read without any special trick?
    answer: Equality on site, then equality on status, then a range or equality on arrived. After the first column with a range or no condition, later columns are checked but don't narrow the scan, unless the database skips through the values of a missing column.
  - question: Why can an index on status be used to find waiting parcels but ignored for collected ones?
    answer: Waiting rows are a small share, so a few index entries lead to a few table rows. Collected rows are almost all of the table, and reading the table once is cheaper than visiting it row by row through the index.
  - question: What makes a query covered by an index, and what else does PostgreSQL need to avoid the table?
    answer: Every column that the query reads is in the index. PostgreSQL also checks the visibility map, and visits the table for pages not marked as visible to all transactions.
  - question: Why does an index on a column that changes often cost more than the insert work suggests?
    answer: Updates to that column must add index entries. In PostgreSQL, changing any indexed column also rules out a heap-only update, so the other indexes get new entries too, not only the one on that column.
---

An **index** is a second structure, kept beside a table, that lets the database find rows without reading all of them.

Interviewers ask because "add an index" is the usual first answer to a slow query. The follow-ups test whether you know which index, why it might be ignored and what it costs.

## Intuition

A company runs parcel lockers at 50 sites. The table has a row for every parcel ever delivered.

```sql
CREATE TABLE parcel (
    id      integer PRIMARY KEY,
    site    integer NOT NULL,
    status  text    NOT NULL,   -- 'waiting' or 'collected'
    arrived date    NOT NULL,
    phone   text    NOT NULL,
    size    text    NOT NULL
);
```

The locker screen asks what is waiting at site 7, oldest first. Without an index, the database reads every parcel to find a few dozen. With entries sorted by site, then status, then date, it jumps to the first match and reads until the matches end.

The plans below come from a test table of 200,000 generated parcels, about 2% of them waiting, in SQLite 3.49.1 and PostgreSQL 18.6. Plans depend on data, statistics and settings, so yours can differ.

## How it works

### The B-tree

Most indexes are **B-trees**, or the B+ tree variant: a [balanced tree](/learn/balanced-trees) whose nodes are disk pages with many keys each.

```text
                  [ root: ranges of keys ]
                 /            |           \
        [ internal ]    [ internal ]   [ internal ]
         /    |    \
   [leaf] -> [leaf] -> [leaf] -> ...   sorted entries, each pointing to a row
```

A search goes down from the root, doing a [binary search](/learn/binary-search) or similar in each node, and then walks along the leaves. Because each node has many children, the tree is shallow: PostgreSQL built 3 levels for 200,000 phone numbers.

In PostgreSQL, table rows live apart in an unordered **heap**, and index entries point into it. A SQLite table with rowids, and a MySQL InnoDB table, are themselves B-trees. In InnoDB, a secondary index entry holds the primary key, which is then looked up in the table's tree.

### Column order

```sql
CREATE INDEX parcel_site_status_arrived ON parcel (site, status, arrived);
```

Read the columns as a sort order, like last name before first name. SQLite's plan for the screen query changes from this:

```text
SCAN parcel
USE TEMP B-TREE FOR ORDER BY
```

to this, with no separate sort:

```text
SEARCH parcel USING INDEX parcel_site_status_arrived (site=? AND status=?)
```

PostgreSQL 18.6 used the index too but still sorted: it chose a bitmap scan, explained below, which returns rows in table order.

Put columns that you compare with `=` first and the range or sort column after them. As a test, PostgreSQL counted one month of site 7, with the primary key and only one of these two indexes present:

| Index | `Index Searches` | Pages read |
|---|---|---|
| `(site, arrived)` | 1 | 4 |
| `(arrived, site)` | 4 | 34 |

The second index is sorted by date first, so every site's March entries lie between the ones you want. The 4 searches show that PostgreSQL jumped ahead a few times, but that saved little: counting all of March on the same index, with no condition on the site, read only 23 pages.

A query without the first column is a weaker fit, but "the index can't be used" is wrong. PostgreSQL 18 can **skip scan**: it searches once per value of the missing column. For waiting parcels before February, its plan showed `Index Searches: 51` on the index above. SQLite does the same only after `ANALYZE` has gathered statistics, and writes it as `ANY(site)`. This pays off when the missing column has few distinct values.

### Covering indexes

An index **covers** a query when it holds every column that the query reads, so the table isn't needed. This query for dates only got:

```sql
SELECT arrived FROM parcel WHERE site = 7 AND status = 'waiting';
```

```text
Index Only Scan using parcel_site_status_arrived on parcel
  Heap Fetches: 0
```

PostgreSQL index entries don't say which transactions may see a row. A **visibility map** marks pages where all may, and other pages must still be fetched. So a recently changed table can show many heap fetches. `INCLUDE (phone)` adds a column to the leaves without making it part of the sort key.

### Partial indexes

The screen never asks about collected parcels, so index only the waiting ones:

```sql
CREATE INDEX parcel_waiting ON parcel (site, arrived)
    WHERE status = 'waiting';
```

Here the index on `(site, status, arrived)` took 285 pages of 8 KB and the partial one 14. A parcel that arrives already collected adds no entry to it. More often, a waiting parcel is collected later: the update adds no entry here, but the old entry stays until vacuum removes it.

The query must imply the index's condition. With a forced generic plan for a prepared statement, `status = $1` led PostgreSQL to a sequential scan, because the parameter could be any status.

### When the planner doesn't use an index

The **planner** estimates the cost of several plans from statistics and picks the cheapest.

Each plan was made with no other index on the column in the condition.

| Query | PostgreSQL 18.6 plan here | Why |
|---|---|---|
| `status = 'collected'`, index on `status` | Sequential scan | Nearly every row matches |
| `status = 'waiting'`, same index | Index scan | Few rows match |
| `substr(phone, 5) = '00310'`, index on `phone` | Parallel sequential scan | The index sorts `phone`, not the expression |
| The same, with an index on `substr(phone, 5)` | Bitmap index scan | The expression itself is indexed |
| `phone LIKE '555-003%'` | Bitmap index scan | A fixed prefix is a range |

The last row holds because the test database uses the C collation. In a database with the `en_US.utf8` collation, the same query scanned the table until the index used `text_pattern_ops`. SQLite, whose `LIKE` ignores ASCII case by default, scanned instead. A pattern that starts with `%` has no starting point in a B-tree.

A **bitmap** scan collects the matching row locations first and then reads the table pages in order.

Also suspect old statistics, a comparison that converts the column's type, and a table so small that a scan is cheapest.

## Cost

With n entries and k matches, a B-tree search reads O(log n + k) entries, plus up to k table pages if the index doesn't cover the query. Each index takes O(n) space, and an insert does O(log n) work in each.

The write cost is easy to see in the write-ahead log (WAL), where PostgreSQL records changes before applying them to data files. Inserting 10,000 parcels produced:

| Indexes, counting the primary key | WAL records | WAL bytes |
|---|---|---|
| 1 | 20,028 | 1.6 MB |
| 4 | 50,534 | 4.0 MB |

That is about one record per row for the table and one for each index.

Updates have a shortcut. A **heap-only tuple** (HOT) update adds no index entries, if it changes no column that an index uses (BRIN summary indexes aside) and the new row version fits on the same page. In a test table with a primary key, one other index that includes `status`, and free space on each page, updating 1,000 values of `size` wrote 1,000 WAL records. Updating 1,000 values of `status` wrote 3,033.

## Common mistakes

- **One index per column** for a query that needs one composite index.
- **Keeping both `(site)` and `(site, arrived)`** without a reason. The longer one serves most queries of the shorter one.
- **Trusting a plan from a tiny development table.**
- **Building an index on a busy table with plain `CREATE INDEX`** in PostgreSQL, which blocks writes. `CONCURRENTLY` avoids that, takes longer and can't run inside a transaction block. If it fails, for example on a duplicate in a unique index, it leaves an invalid index that you must drop.

## When to use it

Index for the queries that you run often and that pick out a small share of a large table, and for constraints such as uniqueness. Skip it for small tables, columns that no query filters or sorts by, and write-heavy tables where the read it serves is rare. Then measure with `EXPLAIN ANALYZE`, which runs the query, so wrap a data-changing statement in a transaction that you roll back.
