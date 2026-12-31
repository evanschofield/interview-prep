---
id: lesson-081
slug: api-design
title: API design
section: system-design
order: 12
summary: Design requests and responses that stay correct when they are repeated, paged, changed and used by old clients.
minutes: 9
has_code: true
related_lessons: [reliability, choosing-a-database, rate-limiting, message-queues]
related_problems: []
rapid_fire_topics: [api-design]
self_check:
  - question: A client sends POST to create a booking and gets no reply. How can it try again without booking twice?
    answer: It sends the same idempotency key with the retry. The server records the key under a unique constraint together with the booking, and returns the first result instead of making a second booking.
  - question: A list is sorted by creation time, and you page through it with a cursor that holds only the last time. What goes wrong?
    answer: Rows that share that time and didn't fit on the page are skipped. Sort by time and then by a unique column, and put both in the cursor.
  - question: Two people edit the same record, and the second save overwrites the first. What can the API do?
    answer: Give each version an entity tag or number, require the client to send it with the update, and reject the update if it is no longer current, for example with 412 for If-Match.
  - question: Is adding a field to a JSON response always safe for old clients?
    answer: No. A client that rejects unknown fields, or that copies the whole object back without the new one, can break. State in the contract that clients must ignore unknown fields.
---

An **API** (application programming interface) is the contract between a program and its callers: which requests exist, what they mean and what comes back.

Interviewers ask for the main endpoints early, because they show what the system does. Then they probe retries, long lists and change.

## Intuition

A shared pottery studio lets members ask for their pieces to be fired in the kiln. A phone app sends the requests, and staff work through them.

```text
POST   /firings            ask for a firing
GET    /firings?limit=20   list requests
GET    /firings/81         read one
DELETE /firings/81         withdraw it
```

Studio Wi-Fi is poor. A member taps "Send", sees a spinner and taps again. Is that one firing or two? The API decides.

## How it works

### Resources and methods

In the common **REST** style, URLs name things and HTTP methods say what to do. HTTP (RFC 9110) defines two properties:

- A **safe** method only reads: `GET` and `HEAD`, among others.
- An **idempotent** method has the same intended effect whether sent once or several times: `PUT`, `DELETE` and the safe methods. `POST` isn't.

These are promises that your code must keep.

Choose status codes that tell the caller what to do:

| Code | Meaning | Caller should |
|---|---|---|
| 201 | Created | Use the new resource |
| 202 | Accepted, not finished | Check its progress later |
| 400, 422 | The request is wrong | Fix it; don't resend |
| 401, 403 | Not authenticated, not allowed | Sign in, or stop |
| 409, 412 | Conflicts with the current state | Read again, then decide |
| 429 | Too many requests | Wait |
| 500, 503 | The server failed or is unavailable | Retry later, if safe |

Return errors in one format with a stable code that programs can test. RFC 9457 defines such a format, **problem details**.

### Idempotency keys

The client makes a random key for each intended action and sends it, often in an `Idempotency-Key` header, with the request and every retry. An IETF draft describes this header; it isn't a finished standard.

In one database transaction, the server inserts the key (unique per member) and the firing, with the response to return. A repeat hits the unique constraint and gets the stored response. A second request that arrives while the first is still working must wait or get a "conflict" answer, and the same key with a different body is an error. Say how long keys are kept, because a retry after that creates a duplicate.

If the action also calls another service, such as a card charge, one transaction can't cover it. Record "started" first, pass your own key to that service, and on a retry finish from the recorded step.

### Pagination

Never return an unbounded list. **Offset** pagination (`limit=20&offset=40`) is simple and can jump to page 3, but the database still reads the skipped rows, and changes move rows between pages.

**Cursor** (keyset) pagination asks for rows after the last one seen. With an index on the sort columns, each page costs about the same at any depth. The sort order must be unique, so add an ID as a tie-breaker:

```sql
SELECT * FROM firing
WHERE (submitted, id) < ($1, $2)
ORDER BY submitted DESC, id DESC
LIMIT 20;
```

## Code

The list shows the newest request first. After page 1, a new request arrives, or the first one is withdrawn.

```python
# (submitted, id); the list is newest first, and two pieces share a time
PIECES = [(50, 6), (40, 5), (30, 4), (30, 3), (20, 2), (10, 1)]
SIZE = 3


def offset_page(pieces, offset):
    """offset must be 0 or more."""
    return pieces[offset:offset + SIZE]


def cursor_page(pieces, last):
    return [piece for piece in pieces if piece < last][:SIZE]


def time_only_page(pieces, last):
    return [piece for piece in pieces if piece[0] < last[0]][:SIZE]


def show(label, page):
    print(f"{label}: {' '.join(str(piece_id) for _, piece_id in page)}")


first = offset_page(PIECES, 0)
last = first[-1]
show("page 1", first)

inserted = [(60, 7)] + PIECES
show("after an insert, offset", offset_page(inserted, SIZE))
show("after an insert, cursor", cursor_page(inserted, last))

deleted = PIECES[1:]
show("after a delete, offset", offset_page(deleted, SIZE))
show("after a delete, cursor", cursor_page(deleted, last))
show("after a delete, time-only cursor", time_only_page(deleted, last))
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.function.Predicate;

public class Main {
    record Piece(int submitted, int id) {
        boolean olderThan(Piece other) {
            return submitted != other.submitted ? submitted < other.submitted : id < other.id;
        }
    }

    static final int SIZE = 3;

    /** offset must be 0 or more. */
    static List<Piece> offsetPage(List<Piece> pieces, int offset) {
        return pieces.stream().skip(offset).limit(SIZE).toList();
    }

    static List<Piece> filteredPage(List<Piece> pieces, Predicate<Piece> after) {
        return pieces.stream().filter(after).limit(SIZE).toList();
    }

    static void show(String label, List<Piece> page) {
        StringBuilder line = new StringBuilder(label).append(':');
        for (Piece piece : page) line.append(' ').append(piece.id());
        System.out.println(line);
    }

    public static void main(String[] args) {
        // (submitted, id); the list is newest first, and two pieces share a time
        List<Piece> pieces = List.of(new Piece(50, 6), new Piece(40, 5), new Piece(30, 4),
                new Piece(30, 3), new Piece(20, 2), new Piece(10, 1));
        List<Piece> first = offsetPage(pieces, 0);
        Piece last = first.get(first.size() - 1);
        show("page 1", first);

        List<Piece> inserted = new ArrayList<>(pieces);
        inserted.add(0, new Piece(60, 7));
        show("after an insert, offset", offsetPage(inserted, SIZE));
        show("after an insert, cursor", filteredPage(inserted, p -> p.olderThan(last)));

        List<Piece> deleted = pieces.subList(1, pieces.size());
        show("after a delete, offset", offsetPage(deleted, SIZE));
        show("after a delete, cursor", filteredPage(deleted, p -> p.olderThan(last)));
        show("after a delete, time-only cursor",
                filteredPage(deleted, p -> p.submitted() < last.submitted()));
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <functional>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

using Piece = std::pair<int, int>;  // submitted, id; pairs compare in that order
using Pieces = std::vector<Piece>;

constexpr std::size_t size = 3;

Pieces filteredPage(const Pieces& pieces, const std::function<bool(const Piece&)>& after) {
    Pieces page;
    for (const Piece& piece : pieces) {
        if (page.size() < size && after(piece)) page.push_back(piece);
    }
    return page;
}

// offset is unsigned, so it can't be negative.
Pieces offsetPage(const Pieces& pieces, std::size_t offset) {
    Pieces page;
    for (std::size_t i = offset; i < pieces.size() && page.size() < size; ++i) {
        page.push_back(pieces[i]);
    }
    return page;
}

void show(const std::string& label, const Pieces& page) {
    std::cout << label << ':';
    for (const Piece& piece : page) std::cout << ' ' << piece.second;
    std::cout << '\n';
}

int main() {
    // newest first, and two pieces share a time
    const Pieces pieces = {{50, 6}, {40, 5}, {30, 4}, {30, 3}, {20, 2}, {10, 1}};
    const Pieces first = offsetPage(pieces, 0);
    const Piece last = first.back();
    const auto older = [last](const Piece& p) { return p < last; };
    show("page 1", first);

    Pieces inserted = pieces;
    inserted.insert(inserted.begin(), {60, 7});
    show("after an insert, offset", offsetPage(inserted, size));
    show("after an insert, cursor", filteredPage(inserted, older));

    const Pieces deleted(pieces.begin() + 1, pieces.end());
    show("after a delete, offset", offsetPage(deleted, size));
    show("after a delete, cursor", filteredPage(deleted, older));
    show("after a delete, time-only cursor",
         filteredPage(deleted, [last](const Piece& p) { return p.first < last.first; }));
}
```

```typescript
type Piece = [submitted: number, id: number];

// newest first, and two pieces share a time
const PIECES: Piece[] = [[50, 6], [40, 5], [30, 4], [30, 3], [20, 2], [10, 1]];
const SIZE = 3;

/** offset must be 0 or more: slice counts a negative start from the end. */
const offsetPage = (pieces: Piece[], offset: number) => pieces.slice(offset, offset + SIZE);

const olderThan = (a: Piece, b: Piece) => a[0] < b[0] || (a[0] === b[0] && a[1] < b[1]);

const filteredPage = (pieces: Piece[], after: (p: Piece) => boolean) =>
  pieces.filter(after).slice(0, SIZE);

function show(label: string, page: Piece[]): void {
  console.log(`${label}: ${page.map(([, id]) => id).join(" ")}`);
}

const first = offsetPage(PIECES, 0);
const last = first[first.length - 1];
show("page 1", first);

const inserted: Piece[] = [[60, 7], ...PIECES];
show("after an insert, offset", offsetPage(inserted, SIZE));
show("after an insert, cursor", filteredPage(inserted, (p) => olderThan(p, last)));

const deleted = PIECES.slice(1);
show("after a delete, offset", offsetPage(deleted, SIZE));
show("after a delete, cursor", filteredPage(deleted, (p) => olderThan(p, last)));
show("after a delete, time-only cursor", filteredPage(deleted, (p) => p[0] < last[0]));
```

All four print:

```text
page 1: 6 5 4
after an insert, offset: 4 3 2
after an insert, cursor: 3 2 1
after a delete, offset: 2 1
after a delete, cursor: 3 2 1
after a delete, time-only cursor: 2 1
```

With offsets, the insert repeats request 4 and the delete hides request 3. The full cursor does neither. The last line shows the tie bug. A cursor isn't a snapshot: a row whose sort value changes can still be seen twice or missed.

Each function here scans a list, so a page costs O(n) for n requests. A database with a suitable index finds the cursor position in O(log n) and then reads one page.

## How it fails

### The change that breaks old apps

Members don't all update the app. The server renames `glaze` to `glaze_name`.

1. The new server and the new app are released.
2. An old app reads `glaze`, finds nothing and saves the request with an empty glaze.
3. Kilns are loaded from that data.

Add, don't rename: store one value, send it under both names, and accept either name as input. Treat a request with neither as "unchanged", or an old app that saves a whole record clears a field that it doesn't know. Move clients over, measure who still uses the old name, and remove it last. Removing or renaming a field, changing its meaning or type, adding a required input and adding a value to a list that clients treat as complete can all break callers. When a break is unavoidable, publish a new version, for example `/v2/`, and give a date for the old one.

### The lost update

1. Two staff members open firing 81.
2. One changes the temperature and saves.
3. The other changes a note and saves the whole record, restoring the old temperature.

Send a version, such as an `ETag`, with each read, and require it in `If-Match` when saving. A stale save fails, typically with 412. The server must compare and write atomically.

## Cost

Keys need storage and a cleanup job. Cursors can't jump to page 50 and tie the client to one sort order. Every old version that you keep needs tests and fixes.

A **synchronous** response is simplest. For work that takes long, such as a printed kiln report, answer `202` with a URL for the job's status. The client must then poll or receive a callback, and callbacks need retries and signatures.

## Questions that follow

- **"How do you authenticate, and who may see what?"** Check on every request that this caller may act on this object, not only that they are signed in.
- **"Why not GraphQL or gRPC?"** GraphQL lets clients pick fields, at the price of harder caching and cost limits. gRPC suits calls between your own services, with a schema and streaming; browsers need a proxy or a variant.
- **"How do you protect it from overuse?"** Limit page sizes and body sizes, and [rate limit](/learn/rate-limiting) callers.

## Common mistakes

- **Changing data with `GET`**, which crawlers and prefetching may call.
- **Returning 200 with an error inside.**
- **A new idempotency key on each retry**, which defeats it.
- **Exposing table columns as the contract**, so every schema change is an API change.

## When to use it

For an internal tool with one client that you deploy together with the server, keep it small: no version scheme, perhaps no pagination for a list that stays short. Add keys as soon as a repeated action costs something, and compatibility rules as soon as you can't update every client.
