---
id: lesson-094
slug: http
title: HTTP
section: core-cs
order: 5
summary: What methods and status codes promise, how caches revalidate, and how a conditional request stops one update from erasing another.
minutes: 9
has_code: true
related_lessons: [networking, tls, security-basics, api-design, concurrency, consistency-and-cap]
related_problems: []
rapid_fire_topics: [networking, api-design]
self_check:
  - question: A client sends a POST to create an order and the connection drops before any response. Is it safe to send it again?
    answer: Not by itself. POST isn't idempotent, so a repeat can create a second order. The client needs a way to make the repeat harmless, such as a unique ID for the request that the server stores together with the order and recognizes on a repeat.
  - question: What is the difference between Cache-Control no-cache and no-store?
    answer: With no-cache, a cache may keep the response but must revalidate it with the server before using it. With no-store, it must not keep it.
  - question: Two editors fetch a page with entity tag "7" and both save with If-Match "7". What happens?
    answer: The first save succeeds and gives the page a new tag. The second no longer matches and gets 412 Precondition Failed, so that editor fetches the new version and applies the change again.
  - question: A user is logged in but asks for something they may not see. Which status code fits, 401 or 403?
    answer: 403, because the server knows who asks and refuses. 401 means that the request lacks valid credentials. A server may answer 404 instead, to avoid revealing that the thing exists.
---

**HTTP** (Hypertext Transfer Protocol) is a protocol of requests and responses. A client names a **resource** and says what to do with it. The server answers with a status code, headers and often content. Each request is complete in itself: the protocol is **stateless**.

Interviewers ask because web services speak it, and because its rules decide what is safe to retry and to cache.

## Intuition

A choir keeps its rehearsal time on a small web server. A singer's phone already has a copy, stamped with a version label. Instead of asking "send me the schedule", the phone asks "send it only if the label is no longer `"1"`". Usually the answer is a short "not modified".

The same label protects changes. The director and the pianist both read version `"1"`. The director saves a new time. The pianist then saves a change that says "apply this only to version `"1"`". The server refuses, because that version is gone.

```text
director   GET          -> "1"
pianist    GET          -> "1"
director   PUT If-Match "1"  -> saved, now "2"
pianist    PUT If-Match "1"  -> 412, nothing changed
```

The label is an **entity tag**, sent in the `ETag` header.

## How it works

### Methods

A method is **safe** if the client asks for no change. It is **idempotent** if sending the same request several times has the same intended effect on the server as sending it once.

| Method | Use | Safe | Idempotent |
|---|---|---|---|
| `GET` | Read | Yes | Yes |
| `HEAD` | Read the headers only | Yes | Yes |
| `POST` | Process the content, often to create | No | No |
| `PUT` | Create or replace at this address | No | Yes |
| `PATCH` | Change part of a resource | No | Not guaranteed |
| `DELETE` | Remove | No | Yes |

These are promises that your server has to keep. A `GET` that deletes something breaks them, and prefetching tools will trigger it. Idempotent doesn't mean that the responses match: a second `DELETE` may answer 404.

### Status codes

| Range | Meaning | Common examples |
|---|---|---|
| 2xx | Success | 200 OK, 201 Created, 204 No Content |
| 3xx | Look elsewhere, or use your copy | 301 and 308 permanent redirect, 302 and 307 temporary, 304 Not Modified |
| 4xx | The request is the problem | 400, 401 Unauthorized (no valid credentials), 403 Forbidden, 404 Not Found, 409 Conflict, 412 Precondition Failed, 429 Too Many Requests |
| 5xx | The server failed | 500, 502 Bad Gateway, 503 Service Unavailable, 504 Gateway Timeout |

With 307 and 308, the client must keep the method. After 301 or 302, clients have often turned a `POST` into a `GET`.

### Caching

The server controls caching mainly with `Cache-Control`:

- `max-age=60`: the response is **fresh** for 60 seconds, so a cache can answer without asking.
- `no-cache`: store it, but check with the server before each use.
- `no-store`: don't store it.
- `private`: only the user's own cache may store it, not a shared one such as a content delivery network.

Leaving the header out doesn't turn caching off: a cache may guess a freshness lifetime, for example from `Last-Modified`. Send an explicit header with every personal response.

A stale response is revalidated with `If-None-Match` and the stored tag. A match produces 304 with no content.

### Conditional updates

`If-Match` turns a write into "change it only if it is still what I read". This is **optimistic concurrency control**: no lock, and a conflict is detected at save time. `If-Match` compares tags strictly, so a weak tag such as `W/"1"` never matches. The check and the write must happen as one [atomic step](/learn/concurrency), or two requests can both pass the check.

One surprise: if a successful `PUT` loses its response, the retry carries the old tag and can get 412. Read the resource again before you report a conflict.

For `POST`, a common convention is an `Idempotency-Key` header with a unique ID. The server records the key in the same transaction as the effect. A repeat gets the stored result, and one that arrives while the first is still running waits or gets a conflict. [API design](/learn/api-design) covers the details.

### State and cookies

To remember a user, the server sends `Set-Cookie`, and the browser returns the cookie on later requests. It usually holds a random session ID. Mark it `Secure` (sent over [HTTPS](/learn/tls) only), `HttpOnly` (hidden from scripts) and `SameSite` (limits sending on cross-site requests).

### Versions

| Version | Transport | Several requests at once |
|---|---|---|
| HTTP/1.1 | TCP, reused between requests | One response at a time per connection, so clients open several |
| HTTP/2 | One TCP connection | Many streams; a lost packet still stalls them all |
| HTTP/3 | QUIC over UDP | Many streams; a loss stalls only the affected ones |

HTTP/3 streams still share one congestion window, and header compression can make one stream wait for data sent on another.

Methods and status codes mean the same in all three.

### Sending updates to the client

Ordinary HTTP starts with the client. To get news, it can **poll** on a timer, or **long poll**, where the server holds the request until something happens. **Server-sent events** keep one response open for a stream of messages to the client. A **WebSocket** starts as an HTTP request and becomes a two-way channel.

## Code

This in-memory resource follows the two conditions. It handles one tag at a time and has no network, and a real server would have to protect `put` against concurrent requests.

```python
class Schedule:
    def __init__(self, text):
        self.text = text
        self.version = 1

    def tag(self):
        return f'"{self.version}"'

    def get(self, if_none_match=None):
        if if_none_match == self.tag():
            return "304"
        return f"200 {self.tag()} {self.text}"

    def put(self, text, if_match):
        if if_match != self.tag():
            return "412"
        self.text = text
        self.version += 1
        return f"204 {self.tag()}"


schedule = Schedule("Tuesday 19:00")
print("first visit:", schedule.get())
copy = schedule.tag()
print("check again:", schedule.get(copy))
print("director saves:", schedule.put("Wednesday 19:00", copy))
print("pianist saves over the old copy:", schedule.put("Tuesday 18:00", copy))
print("check again:", schedule.get(copy))
```

```java
public class Main {
    static class Schedule {
        private String text;
        private int version = 1;

        Schedule(String text) { this.text = text; }

        String tag() { return "\"" + version + "\""; }

        String get(String ifNoneMatch) {
            if (tag().equals(ifNoneMatch)) return "304";
            return "200 " + tag() + " " + text;
        }

        String put(String newText, String ifMatch) {
            if (!tag().equals(ifMatch)) return "412";
            text = newText;
            version++;
            return "204 " + tag();
        }
    }

    public static void main(String[] args) {
        Schedule schedule = new Schedule("Tuesday 19:00");
        System.out.println("first visit: " + schedule.get(null));
        String copy = schedule.tag();
        System.out.println("check again: " + schedule.get(copy));
        System.out.println("director saves: " + schedule.put("Wednesday 19:00", copy));
        System.out.println("pianist saves over the old copy: " + schedule.put("Tuesday 18:00", copy));
        System.out.println("check again: " + schedule.get(copy));
    }
}
```

```cpp
#include <iostream>
#include <optional>
#include <string>
#include <utility>

class Schedule {
public:
    explicit Schedule(std::string text) : text_(std::move(text)) {}

    std::string tag() const { return "\"" + std::to_string(version_) + "\""; }

    std::string get(const std::optional<std::string>& if_none_match = std::nullopt) const {
        if (if_none_match == tag()) return "304";
        return "200 " + tag() + " " + text_;
    }

    std::string put(const std::string& text, const std::string& if_match) {
        if (if_match != tag()) return "412";
        text_ = text;
        ++version_;
        return "204 " + tag();
    }

private:
    std::string text_;
    int version_ = 1;
};

int main() {
    Schedule schedule("Tuesday 19:00");
    std::cout << "first visit: " << schedule.get() << "\n";
    const std::string copy = schedule.tag();
    std::cout << "check again: " << schedule.get(copy) << "\n";
    std::cout << "director saves: " << schedule.put("Wednesday 19:00", copy) << "\n";
    std::cout << "pianist saves over the old copy: " << schedule.put("Tuesday 18:00", copy) << "\n";
    std::cout << "check again: " << schedule.get(copy) << "\n";
}
```

```typescript
class Schedule {
  private version = 1;
  private text: string;

  constructor(text: string) {
    this.text = text;
  }

  tag(): string {
    return `"${this.version}"`;
  }

  get(ifNoneMatch?: string): string {
    if (ifNoneMatch === this.tag()) return "304";
    return `200 ${this.tag()} ${this.text}`;
  }

  put(text: string, ifMatch: string): string {
    if (ifMatch !== this.tag()) return "412";
    this.text = text;
    this.version++;
    return `204 ${this.tag()}`;
  }
}

const schedule = new Schedule("Tuesday 19:00");
console.log(`first visit: ${schedule.get()}`);
const copy = schedule.tag();
console.log(`check again: ${schedule.get(copy)}`);
console.log(`director saves: ${schedule.put("Wednesday 19:00", copy)}`);
console.log(`pianist saves over the old copy: ${schedule.put("Tuesday 18:00", copy)}`);
console.log(`check again: ${schedule.get(copy)}`);
```

All four print:

```text
first visit: 200 "1" Tuesday 19:00
check again: 304
director saves: 204 "2"
pianist saves over the old copy: 412
check again: 200 "2" Wednesday 19:00
```

## Cost

A fresh cached response costs no request. A revalidation that returns 304 still costs a round trip and server work, but doesn't send the content again. A long `max-age` saves the most and delays changes the most, so sites often give files whose names change with their content a long lifetime, and pages a short one.

## Common mistakes

- **Returning 200 with an error inside.** Caches, monitoring and clients then treat a failure as success.
- **Changing data in a `GET`.**
- **Retrying every failed request.** Most 4xx answers will be the same next time. Retry idempotent requests after a timeout, a 429 or a temporary 5xx such as 503, with a limit and growing delays, and respect `Retry-After`.
- **Letting a shared cache store one user's page.** Silence doesn't prevent it, so send `private` or `no-store`.
- **Using an entity tag that doesn't change with every change**, such as a timestamp too coarse to separate two saves.

## When to use it

HTTP fits APIs and pages where the client asks and the server answers, and it brings caches, proxies and tools with it. Choose a WebSocket when both sides send messages often. For calls between your own services, a binary protocol on top of HTTP/2 can cut overhead, at the price of tools that are harder to use by hand.
