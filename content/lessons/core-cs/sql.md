---
id: lesson-096
slug: sql
title: SQL
section: core-cs
order: 7
summary: Join, group and rank rows, handle NULL, and know the order in which a query is evaluated.
minutes: 9
has_code: false
related_lessons: [database-indexes, transactions]
related_problems: []
rapid_fire_topics: [sql-and-transactions]
self_check:
  - question: You LEFT JOIN fixers to jobs and want every fixer, with a count of fixed jobs. Where does the condition outcome = 'fixed' belong, and why?
    answer: In the ON clause. In WHERE it runs after the join, where a fixer without a fixed job has no row that satisfies it, so that fixer disappears.
  - question: A subquery returns 1 and NULL. What does fixer_id NOT IN (subquery) give for fixer 2?
    answer: Unknown, not true. 2 <> 1 is true but 2 <> NULL is unknown, so WHERE drops the row. NOT EXISTS with a correlated condition avoids this.
  - question: Why can't WHERE filter on a window function, and what do you write instead?
    answer: Window functions are computed after WHERE, grouping and HAVING. Compute the value in a subquery or WITH clause and filter in the outer query.
  - question: A report sums job minutes after joining jobs to their parts, and the total is too high. What happened?
    answer: A job with two parts appears twice in the joined rows, so its minutes are added twice. Aggregate each table to one row per job before joining, or don't join the parts at all.
---

**SQL** is the language for asking a relational database questions. You describe the rows that you want, and the database decides how to get them.

Interviewers ask about it because most backend work touches it, and because short queries expose whether you understand missing values, duplicates and grouping.

## Intuition

A repair café meets once a month. Visitors bring broken things, and volunteer fixers try to repair them. Two tables hold the records.

```text
fixer                  job
fixer_id | name        job_id | item    | fixer_id | minutes | outcome
---------+------       -------+---------+----------+---------+----------
       1 | Ines           101 | lamp    |        1 |      25 | fixed
       2 | Marek          102 | toaster |        1 |      40 | not fixed
       3 | Tunde          103 | jacket  |        2 |      15 | fixed
       4 | Sol            104 | radio   |        1 |      55 | fixed
                          105 | kettle  |        3 |      20 | NULL
                          106 | chair   |     NULL |    NULL | NULL
                          107 | jeans   |        2 |      30 | fixed
```

`NULL` means that no value is recorded: the kettle is still on the bench, nobody has taken the chair, and Sol has no job.

Every result below was produced with these rows in SQLite 3.49.1 and PostgreSQL 18.6. The two agree unless the text says otherwise.

## How it works

### Joins and grouping

A **join** pairs rows from two tables. An **inner join** keeps only the pairs that match the `ON` condition. A **left join** also keeps each left row without a match, filled out with `NULL`. A right join does the same for the other side, and a full join for both.

`GROUP BY` turns each group of rows into one row, and **aggregates** such as `count` and `sum` summarize it.

```sql
SELECT f.name, count(*) AS row_count, count(j.job_id) AS jobs
FROM fixer AS f
LEFT JOIN job AS j ON j.fixer_id = f.fixer_id
GROUP BY f.fixer_id, f.name
ORDER BY f.fixer_id;
```

```text
name  | row_count | jobs
------+-----------+-----
Ines  |         3 |    3
Marek |         2 |    2
Tunde |         1 |    1
Sol   |         1 |    0
```

Sol has one row, made of `NULL`s. `count(*)` counts rows, while `count(column)` counts values that aren't `NULL`.

Now count fixed jobs only:

```sql
SELECT f.name, count(j.job_id) AS fixed
FROM fixer AS f
LEFT JOIN job AS j ON j.fixer_id = f.fixer_id AND j.outcome = 'fixed'
GROUP BY f.fixer_id, f.name
ORDER BY f.fixer_id;
```

This gives Ines 2, Marek 2, Tunde 0 and Sol 0. Move `j.outcome = 'fixed'` into a `WHERE` clause, and Tunde and Sol vanish: the filter runs after the join and removes their rows.

### The order of evaluation

You write `SELECT` first, but it is nearly last in the logical order:

```text
1. FROM and JOIN ... ON    build the rows
2. WHERE                   filter rows
3. GROUP BY                form groups
4. HAVING                  filter groups
5. window functions        look across the remaining rows
6. SELECT, then DISTINCT   produce columns, drop duplicates
7. ORDER BY                sort
8. LIMIT                   cut
```

This is the meaning of a query, not the execution plan. The database may work in another order if the result is the same.

It explains two rules. `WHERE` can't use `sum(minutes)`, because no groups exist yet, so you use `HAVING`:

```sql
SELECT fixer_id, count(*) AS jobs, sum(minutes) AS total
FROM job
WHERE fixer_id IS NOT NULL
GROUP BY fixer_id
HAVING sum(minutes) >= 45
ORDER BY total DESC;
```

It returns fixer 1 with 3 jobs and 120 minutes, and fixer 2 with 2 jobs and 45.

And `WHERE` can't see a column alias from `SELECT`. PostgreSQL 18 rejects `SELECT minutes * 2 AS doubled FROM job WHERE doubled > 60`. SQLite 3.49 accepts it, as an extension. SQLite also accepts a selected column that is neither grouped nor aggregated and takes it from some row of the group, where PostgreSQL reports an error.

### NULL and three-valued logic

A comparison with `NULL` is neither true nor false but **unknown**, even `NULL = NULL`. `unknown OR true` is true, `unknown AND false` is false, and `NOT unknown` stays unknown. `WHERE`, `ON` and `HAVING` keep only true. Test with `IS NULL`.

- `WHERE outcome <> 'fixed'` returns only the toaster. Add `OR outcome IS NULL` to get the kettle and chair too.
- Over all seven jobs, `count(*)` is 7, `count(outcome)` is 5, and `avg(minutes)` is 185 / 6, about 30.83. Aggregates skip `NULL`s, and `sum` over no rows is `NULL`, not 0.
- Sorting `minutes` in ascending order puts the chair first in SQLite and last in PostgreSQL. Write `NULLS FIRST` or `NULLS LAST` when it matters.

`GROUP BY` puts all `NULL`s into one group. A `UNIQUE` constraint does the opposite by default in PostgreSQL and SQLite, where two `NULL`s don't collide, and a `CHECK` constraint passes when its condition is unknown.

### Subqueries

A **subquery** is a query inside a query. Which fixers have no job?

```sql
SELECT name FROM fixer
WHERE fixer_id NOT IN (SELECT fixer_id FROM job);
```

This returns **no rows**. The chair puts a `NULL` in the list, so for Sol the test includes `4 <> NULL`, which is unknown. Use `NOT EXISTS`, which only asks whether a matching row exists, and returns Sol:

```sql
SELECT name FROM fixer AS f
WHERE NOT EXISTS (SELECT 1 FROM job AS j WHERE j.fixer_id = f.fixer_id);
```

A **correlated** subquery refers to the outer row. This one finds jobs that took longer than that fixer's average, and returns the radio and the jeans:

```sql
SELECT item, fixer_id, minutes
FROM job AS j
WHERE minutes > (SELECT avg(minutes) FROM job AS other
                 WHERE other.fixer_id = j.fixer_id)
ORDER BY job_id;
```

### Window functions

A **window function** computes over related rows but keeps every row. `PARTITION BY` says which rows belong together, and `ORDER BY` inside `OVER` orders them.

```sql
SELECT fixer_id, item, minutes,
       rank() OVER (PARTITION BY fixer_id ORDER BY minutes DESC) AS place,
       sum(minutes) OVER (PARTITION BY fixer_id ORDER BY job_id) AS so_far
FROM job
WHERE fixer_id IS NOT NULL
ORDER BY fixer_id, job_id;
```

```text
fixer_id | item    | minutes | place | so_far
---------+---------+---------+-------+-------
       1 | lamp    |      25 |     3 |     25
       1 | toaster |      40 |     2 |     65
       1 | radio   |      55 |     1 |    120
       2 | jacket  |      15 |     2 |     15
       2 | jeans   |      30 |     1 |     45
       3 | kettle  |      20 |     1 |     20
```

With ties, say which function you mean. For 9, 7, 7, 5 in descending order, `row_number` gives 1, 2, 3, 4, `rank` gives 1, 2, 2, 4, and `dense_rank` gives 1, 2, 2, 3.

A running sum has a trap. With `ORDER BY` and no frame, the window runs up to the last row that ties with the current one:

```sql
SELECT job_id, sum(job_id) OVER (ORDER BY fixer_id) AS total
FROM job
WHERE fixer_id IS NOT NULL
ORDER BY fixer_id, job_id;
```

All three of fixer 1's rows get the same 307. Add `ROWS UNBOUNDED PRECEDING` inside `OVER` to add one row at a time, and order by a unique key, here `fixer_id, job_id`, to make the result repeatable. The `WHERE` matters: without it, the chair's `NULL` sorts first in SQLite and its 106 joins every total, but sorts last in PostgreSQL.

The top row per group is a frequent question. Rank in a `WITH` clause, then filter outside:

```sql
WITH ranked AS (
    SELECT fixer_id, item, minutes,
           row_number() OVER (PARTITION BY fixer_id
                              ORDER BY minutes DESC, job_id) AS place
    FROM job
    WHERE fixer_id IS NOT NULL
)
SELECT fixer_id, item, minutes FROM ranked WHERE place = 1 ORDER BY fixer_id;
```

It returns the radio, the jeans and the kettle.

For the **nth highest value**, say what ties mean. `dense_rank` counts distinct values:

```sql
WITH ranked AS (
    SELECT item, minutes, dense_rank() OVER (ORDER BY minutes DESC) AS place
    FROM job
    WHERE minutes IS NOT NULL
)
SELECT item, minutes FROM ranked WHERE place = 2;
```

It returns the toaster with 40 minutes. With `n` as a parameter, filter on `place = n`.

### UNION and UNION ALL

`UNION` stacks two results with matching columns and removes duplicate rows. `UNION ALL` keeps every row and skips that work, so prefer it when duplicates are impossible or wanted.

```sql
SELECT fixer_id FROM job WHERE minutes >= 30
UNION
SELECT fixer_id FROM job WHERE outcome = 'fixed';
```

It returns fixers 1 and 2, one row each. With `UNION ALL` it returns seven rows.

## Cost

You don't choose the algorithm, but you should be able to name the choices for joining tables of n and m rows.

| Join method | Time, besides writing the output | Suits |
|---|---|---|
| Nested loop | O(nm), or n index lookups | A small outer side |
| Hash join | O(n + m) on average, if the hash table fits in memory | Equality on large inputs |
| Merge join | O(n + m) on sorted inputs, plus sorting if needed | Inputs already in order |

A long run of equal keys on both sides makes the output itself grow toward nm.

For the correlated query above, PostgreSQL 18.6 showed a `SubPlan` that scans `job` again for each outer row, which is quadratic in the number of jobs without a suitable index. A window `avg` computed once per partition avoids that. Read the plan with `EXPLAIN` instead of guessing.

## Common mistakes

- **Summing after a one-to-many join.** Suppose a `part` table lists two parts for the lamp and one for the radio. Left join Ines's jobs to it, and `sum(j.minutes)` gives 145 instead of 120, because the lamp appears twice. Aggregate before you join.
- **Using `DISTINCT` to hide duplicates** that a wrong join produced.
- **Expecting an order without `ORDER BY`.** No order is promised.
- **Building SQL by concatenating user input.** Pass values as parameters, so that input is never read as SQL.

## When to use it

Let the database filter, join and aggregate: it sits next to the data and can use indexes. Move logic to application code when it is hard to express or test in SQL, such as a long procedure with calls to other services.
