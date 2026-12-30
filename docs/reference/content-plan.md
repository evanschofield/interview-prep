# Content plan

IDs, slugs and topics are assigned here so that authors who work in parallel don't overlap. Authors use only what their brief assigns.

Only link to lessons and problems that already exist or that are in the same batch. The lead adds the remaining links when all lessons are merged.

## Core problems

The target is 160 problems: 46 easy, 84 medium and 30 hard. The first topic of a problem decides its row. `shortest-return`, `larger-than-parent` and `seat-holds` count toward their topics.

| Topic | IDs | Easy | Medium | Hard | Techniques to spread over |
|---|---|---|---|---|---|
| `arrays-hashing` | `core-0020` to `core-0039` | 5 | 5 | 1 | frequency counts, prefix sums, grouping by key, in-place marking, matrix rows and columns |
| `two-pointers` | `core-0040` to `core-0059` | 3 | 5 | 1 | opposite ends, fast and slow, partitioning, merging sorted input |
| `sliding-window` | `core-0060` to `core-0079` | 2 | 5 | 2 | fixed size, variable size, window with counts, monotonic deque |
| `stacks` | `core-0080` to `core-0099` | 3 | 5 | 1 | matching, monotonic stack, expression evaluation, undo |
| `binary-search` | `core-0100` to `core-0119` | 3 | 5 | 2 | exact, boundary, on the answer, rotated input, two sorted lists |
| `linked-lists` | `core-0120` to `core-0139` | 4 | 4 | 1 | reversal, cycle, merge, reorder, removal |
| `trees` | `core-0140` to `core-0159` | 4 | 6 | 2 | traversals, depth, paths, search trees, lowest common ancestor, rebuild |
| `tries` | `core-0160` to `core-0179` | 1 | 3 | 1 | prefix lookup, wildcard, word segmentation, grid search |
| `heaps` | `core-0180` to `core-0199` | 1 | 5 | 2 | top k, k-way merge, two heaps, scheduling |
| `intervals` | `core-0200` to `core-0219` | 1 | 4 | 1 | merge, insert, sweep line, rooms, queries |
| `greedy` | `core-0220` to `core-0239` | 2 | 5 | 1 | exchange argument, sorting by key, reach, partitioning |
| `backtracking` | `core-0240` to `core-0259` | 1 | 5 | 2 | subsets, permutations, combinations, constraint search, partitions |
| `graphs` | `core-0260` to `core-0279` | 2 | 6 | 2 | flood fill, components, multi-source breadth-first search, topological order, bipartite, cycle |
| `advanced-graphs` | `core-0280` to `core-0299` | 0 | 3 | 4 | Dijkstra, minimum spanning tree, union-find, Bellman-Ford with a limit, strongly connected components, Euler path |
| `dp-1d` | `core-0300` to `core-0319` | 3 | 5 | 2 | counting ways, choose or skip, longest subsequence, decoding, knapsack |
| `dp-2d` | `core-0320` to `core-0339` | 1 | 4 | 4 | grids, two strings, intervals, states with a budget |
| `bit-manipulation` | `core-0340` to `core-0359` | 4 | 2 | 0 | counting bits, exclusive or, masks, subsets as bits |
| `math-geometry` | `core-0360` to `core-0379` | 4 | 3 | 0 | digits, greatest common divisor, matrices, points, fast powers |
| `class-design` | `core-0380` to `core-0399` | 2 | 4 | 1 | caches, iterators, logs over time, inventories, versioned data |

## Lessons

| ID | Slug | Section | Order | Visualization |
|---|---|---|---|---|
| `lesson-001` | `complexity-analysis` | `foundations` | 1 |  |
| `lesson-002` | `recursion` | `foundations` | 2 |  |
| `lesson-003` | `amortized-analysis` | `foundations` | 3 |  |
| `lesson-004` | `problem-solving-method` | `foundations` | 4 |  |
| `lesson-008` | `arrays` | `data-structures` | 1 |  |
| `lesson-009` | `strings` | `data-structures` | 2 |  |
| `lesson-010` | `hash-tables` | `data-structures` | 3 | `hash-collisions` |
| `lesson-011` | `linked-lists` | `data-structures` | 4 | `linked-list-reversal` |
| `lesson-012` | `stacks` | `data-structures` | 5 |  |
| `lesson-013` | `queues` | `data-structures` | 6 |  |
| `lesson-014` | `deques` | `data-structures` | 7 |  |
| `lesson-015` | `trees` | `data-structures` | 8 | `tree-traversals` |
| `lesson-016` | `binary-search-trees` | `data-structures` | 9 |  |
| `lesson-017` | `balanced-trees` | `data-structures` | 10 |  |
| `lesson-018` | `heaps` | `data-structures` | 11 | `heap-operations` |
| `lesson-019` | `tries` | `data-structures` | 12 |  |
| `lesson-020` | `graphs` | `data-structures` | 13 |  |
| `lesson-021` | `union-find` | `data-structures` | 14 |  |
| `lesson-022` | `segment-trees` | `data-structures` | 15 |  |
| `lesson-023` | `fenwick-trees` | `data-structures` | 16 |  |
| `lesson-024` | `lru-cache` | `data-structures` | 17 |  |
| `lesson-025` | `bloom-filters` | `data-structures` | 18 |  |
| `lesson-040` | `simple-sorts` | `algorithms` | 1 | `insertion-sort` |
| `lesson-041` | `merge-sort` | `algorithms` | 2 | `merge-sort` |
| `lesson-042` | `quicksort` | `algorithms` | 3 | `quicksort-partition` |
| `lesson-043` | `binary-search` | `algorithms` | 4 | `binary-search` |
| `lesson-044` | `two-pointers` | `algorithms` | 5 | `two-pointers` |
| `lesson-045` | `sliding-window` | `algorithms` | 6 | `sliding-window` |
| `lesson-046` | `prefix-sums` | `algorithms` | 7 |  |
| `lesson-047` | `breadth-first-search` | `algorithms` | 8 | `breadth-first-search` |
| `lesson-048` | `depth-first-search` | `algorithms` | 9 | `depth-first-search` |
| `lesson-049` | `topological-sort` | `algorithms` | 10 | `topological-sort` |
| `lesson-050` | `shortest-paths` | `algorithms` | 11 | `dijkstra` |
| `lesson-051` | `minimum-spanning-trees` | `algorithms` | 12 |  |
| `lesson-052` | `intervals` | `algorithms` | 13 |  |
| `lesson-053` | `greedy` | `algorithms` | 14 |  |
| `lesson-054` | `backtracking` | `algorithms` | 15 |  |
| `lesson-055` | `divide-and-conquer` | `algorithms` | 16 |  |
| `lesson-056` | `dynamic-programming` | `algorithms` | 17 |  |
| `lesson-057` | `dynamic-programming-in-two-dimensions` | `algorithms` | 18 | `dp-table` |
| `lesson-058` | `bit-manipulation` | `algorithms` | 19 |  |
| `lesson-059` | `string-matching` | `algorithms` | 20 |  |
| `lesson-070` | `estimation` | `system-design` | 1 |  |
| `lesson-071` | `scaling` | `system-design` | 2 |  |
| `lesson-072` | `load-balancing` | `system-design` | 3 |  |
| `lesson-073` | `caching` | `system-design` | 4 |  |
| `lesson-074` | `choosing-a-database` | `system-design` | 5 |  |
| `lesson-075` | `replication` | `system-design` | 6 |  |
| `lesson-076` | `sharding` | `system-design` | 7 |  |
| `lesson-077` | `consistency-and-cap` | `system-design` | 8 |  |
| `lesson-078` | `message-queues` | `system-design` | 9 |  |
| `lesson-079` | `rate-limiting` | `system-design` | 10 |  |
| `lesson-080` | `content-delivery-networks` | `system-design` | 11 |  |
| `lesson-081` | `api-design` | `system-design` | 12 |  |
| `lesson-082` | `observability` | `system-design` | 13 |  |
| `lesson-083` | `reliability` | `system-design` | 14 |  |
| `lesson-090` | `processes-and-threads` | `core-cs` | 1 |  |
| `lesson-091` | `concurrency` | `core-cs` | 2 |  |
| `lesson-092` | `memory` | `core-cs` | 3 |  |
| `lesson-093` | `networking` | `core-cs` | 4 |  |
| `lesson-094` | `http` | `core-cs` | 5 |  |
| `lesson-095` | `tls` | `core-cs` | 6 |  |
| `lesson-096` | `sql` | `core-cs` | 7 |  |
| `lesson-097` | `database-indexes` | `core-cs` | 8 |  |
| `lesson-098` | `transactions` | `core-cs` | 9 |  |
| `lesson-099` | `object-oriented-design` | `core-cs` | 10 |  |
| `lesson-100` | `design-patterns` | `core-cs` | 11 |  |
| `lesson-101` | `testing` | `core-cs` | 12 |  |
| `lesson-102` | `git` | `core-cs` | 13 |  |
| `lesson-103` | `security-basics` | `core-cs` | 14 |  |
| `lesson-110` | `how-interview-rounds-work` | `interview` | 1 |  |
| `lesson-111` | `communicating-while-coding` | `interview` | 2 |  |
| `lesson-112` | `behavioral-questions` | `interview` | 3 |  |
| `lesson-113` | `questions-to-ask` | `interview` | 4 |  |
| `lesson-114` | `study-plan-1-week` | `interview` | 5 |  |
| `lesson-115` | `study-plan-4-weeks` | `interview` | 6 |  |
| `lesson-116` | `study-plan-12-weeks` | `interview` | 7 |  |

## System design prompts

`clinic-reminders` is `sd-001`.

| ID | Working slug |
|---|---|
| `sd-002` | `url-shortener` |
| `sd-003` | `news-feed` |
| `sd-004` | `group-chat` |
| `sd-005` | `file-storage` |
| `sd-006` | `video-streaming` |
| `sd-007` | `ride-matching` |
| `sd-008` | `search-autocomplete` |
| `sd-009` | `push-notifications` |
| `sd-010` | `payments` |
| `sd-011` | `rate-limiter-service` |
| `sd-012` | `metrics-pipeline` |
| `sd-013` | `collaborative-editor` |
| `sd-014` | `ticket-sales` |
| `sd-015` | `web-crawler` |
| `sd-016` | `photo-sharing` |
| `sd-017` | `key-value-store` |
| `sd-018` | `job-scheduler` |
| `sd-019` | `leaderboard` |
| `sd-020` | `food-delivery-tracking` |
| `sd-021` | `online-auction` |
| `sd-022` | `log-search` |
| `sd-023` | `feature-flags` |
| `sd-024` | `hotel-booking` |
| `sd-025` | `ad-click-counting` |
| `sd-026` | `code-judge` |

The slug names the category. The prompt itself needs its own scenario and may use a more specific slug.

The first item of `categories` is the working slug's category. Add others only from this list: `url-shortening`, `feeds`, `chat`, `storage`, `streaming`, `matching`, `search`, `notifications`, `payments`, `rate-limiting`, `metrics`, `collaboration`, `booking`, `crawling`, `scheduling`, `ranking`, `tracking`, `configuration`, `counting`, `code-execution`, `reliability`.

## Rapid fire

Prompts, options and explanations are Markdown. Put code in backticks, or in a fenced block if it has more than one line.

Each topic gets about 18 questions, so that the total is above 500. `hash-tables` keeps `rf-0001` to `rf-0005`.

| Topic | IDs |
|---|---|
| `complexity` | `rf-0040` to `rf-0079` |
| `arrays-and-strings` | `rf-0080` to `rf-0119` |
| `hash-tables` | `rf-0120` to `rf-0159` |
| `linked-lists` | `rf-0160` to `rf-0199` |
| `stacks-and-queues` | `rf-0200` to `rf-0239` |
| `trees` | `rf-0240` to `rf-0279` |
| `heaps` | `rf-0280` to `rf-0319` |
| `tries` | `rf-0320` to `rf-0359` |
| `graphs` | `rf-0360` to `rf-0399` |
| `sorting` | `rf-0400` to `rf-0439` |
| `binary-search` | `rf-0440` to `rf-0479` |
| `two-pointers-and-windows` | `rf-0480` to `rf-0519` |
| `greedy-and-intervals` | `rf-0520` to `rf-0559` |
| `backtracking` | `rf-0560` to `rf-0599` |
| `dynamic-programming` | `rf-0600` to `rf-0639` |
| `bit-manipulation` | `rf-0640` to `rf-0679` |
| `scaling` | `rf-0680` to `rf-0719` |
| `caching` | `rf-0720` to `rf-0759` |
| `databases` | `rf-0760` to `rf-0799` |
| `distributed-systems` | `rf-0800` to `rf-0839` |
| `api-design` | `rf-0840` to `rf-0879` |
| `reliability` | `rf-0880` to `rf-0919` |
| `operating-systems` | `rf-0920` to `rf-0959` |
| `concurrency` | `rf-0960` to `rf-0999` |
| `networking` | `rf-1000` to `rf-1039` |
| `sql-and-transactions` | `rf-1040` to `rf-1079` |
| `object-oriented-design` | `rf-1080` to `rf-1119` |
| `testing-and-git` | `rf-1120` to `rf-1159` |
| `security` | `rf-1160` to `rf-1199` |
| `interview-skills` | `rf-1200` to `rf-1239` |
