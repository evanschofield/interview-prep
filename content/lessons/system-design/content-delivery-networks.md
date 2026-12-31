---
id: lesson-080
slug: content-delivery-networks
title: Content delivery networks
section: system-design
order: 11
summary: Serve files from caches near users, control what they keep with HTTP headers, and never share private responses.
minutes: 7
has_code: false
related_lessons: [caching, load-balancing, reliability]
related_problems: []
rapid_fire_topics: [caching, networking]
self_check:
  - question: A response has Cache-Control max-age=60, s-maxage=3600. How long is it fresh in a browser and in a CDN?
    answer: 60 seconds in the browser, a private cache, and 3,600 seconds in the CDN, a shared cache, which uses s-maxage instead of max-age. Time spent in the CDN counts toward the browser's 60 seconds, so a copy that the CDN has held longer arrives already stale, and the browser checks again.
  - question: What is the difference between no-cache and no-store?
    answer: no-cache allows a copy to be kept but requires the cache to check with the origin before each reuse. no-store says not to keep it.
  - question: You purge a changed file from the CDN, and some users still see the old one. Why?
    answer: Their browsers hold their own copy, which a CDN purge doesn't reach, or the purge hasn't arrived everywhere yet. Put a version or content hash in the file name so that a change is a new URL.
  - question: When does a CDN not help?
    answer: When responses differ per user or change on every request, when users are close to the one server already, or when almost every URL is requested only once. You then pay for an extra hop.
---

A **content delivery network** (CDN) is a set of caching servers in many places. A user's request goes to a nearby one, the **edge**, which answers from its copy or asks your server, the **origin**.

Interviewers ask about CDNs whenever a design serves files or has users far away. The hard part is deciding what may be shared and how a change gets out.

## Intuition

A youth orchestra puts its material online: a public concert program, rehearsal recordings, and a sheet-music part for each player with that player's own fingering notes.

```text
player in Perth ---> [ edge in Perth ] --- only on a miss ---> [ origin in Dublin ]
```

A recording that 80 players download travels from Dublin about once per edge that serves them, not 80 times. The network delay is shorter, and the origin sends less.

A player's annotated part is different. Only that player may see it.

## How it works

### Keys, hits and misses

The edge looks up a **cache key**, built from the host and path, and often the query string. Defaults differ: Amazon CloudFront's default cache key leaves the query string out. On a miss it fetches from the origin, stores the response if allowed, and returns it. The **hit ratio** is the share of requests answered from the edge. It is high for few, popular files and low for many rarely requested ones.

The `Vary` response header names request headers that also distinguish copies, such as `Accept-Encoding` for compression. Varying on a header with thousands of values destroys the hit ratio. A CDN may also ignore `Vary`: Cloudflare by default doesn't consider it, apart from `Accept-Encoding`, so check yours before you rely on it.

### Cache headers

`Cache-Control` tells caches what to do (RFC 9111). A browser is a **private** cache; a CDN is a **shared** one.

| Directive on a response | Effect |
|---|---|
| `max-age=N` | Fresh for N seconds |
| `s-maxage=N` | Overrides `max-age` in shared caches |
| `no-cache` | May be stored, but must be checked with the origin before reuse |
| `no-store` | Must not be stored |
| `private` | A shared cache must not store it |
| `stale-while-revalidate=N` | May be served stale for N seconds while being refreshed |
| `stale-if-error=N` | May be served stale for N seconds when the origin fails |

The last two are extensions from RFC 5861, so check that your CDN supports them. When a stored copy is stale, a cache can ask "has it changed?" by sending the copy's `ETag`. An unchanged file gets a small `304` answer without the body.

Under RFC 9111, `s-maxage` also forbids a shared cache to serve a stale copy without checking, so don't combine it with the two stale directives. Cloudflare, for one, then ignores `stale-while-revalidate`.

### Versioned names

Name a static file after its content, for example `program.3f9c1a.pdf`, and let it be cached for a year. A change produces a new name, so nothing needs to be purged. Keep the old file while some cached page may still link to it. The page that links to it gets a short lifetime.

### Private files

For the annotated parts, either send them from the origin with `Cache-Control: private, no-store`, or let the edge check a **signed URL** or token on every request before serving the stored file. A signed URL carries an expiry and a signature. Anyone who has it can use it until then, and the signature must not be part of what makes two copies different, or nothing hits.

## How it fails

### A private file in a shared cache

1. The app serves `/parts/mine.pdf`, choosing the file from the player's session cookie.
2. The response has no `Cache-Control` header and sets no cookie.
3. The CDN caches files that end in `.pdf`. Cloudflare's default behavior, for example, goes by file extension, and keeps a `200` response without cache headers for two hours.
4. The next player asks for the same URL and receives the first player's part.

The URL didn't say whose file it was. First mark every personal response `private, no-store`. Then make the CDN respect that header, without a rule that overrides it by file extension. Give private files distinct URLs, and test with two accounts. HTTP's own rule that shared caches don't reuse answers to requests with an `Authorization` header, unless the response allows it, doesn't cover cookies.

A related attack requests `/account/x.css` in the hope that the origin returns the account page and the edge stores it as a stylesheet. The same two steps stop it. Returning "not found" for unknown paths is an extra protection.

### A purge that arrives late or not at all

A **purge** tells the CDN to drop or distrust a copy.

1. The office fixes a wrong concert time and purges the page.
2. Parents' browsers still hold it, fresh for an hour.
3. They arrive at the old time.

A purge takes a while to reach all edges, can fail, and never reaches browsers or other caches on the way. So choose `max-age` by how long wrong content is tolerable. Retry the purge until it is confirmed. Purge only after the origin serves the new version, or an edge can fetch the old one again right after the purge. A slow fetch that began earlier can still store the old file afterward, so purge again a little later. With an origin shield, purge it before the edges.

### The miss storm

A purge of everything, or a new recording that 80 players open at once, sends many misses to the origin. Some CDNs combine concurrent misses for one URL, and an **origin shield**, one more cache layer in front of the origin, reduces repeats between edges. Size the origin for misses, not for the average.

### Errors that stick

A CDN can cache a "not found" or an error for a while. If you publish the link before the file, edges may remember that it is missing. Upload first, then link.

## Cost

You pay per byte and per request, plus purge and configuration effort. A CDN can be cheaper than sending everything from the origin, but check the prices for your traffic. Debugging gets harder: two users can see different versions. Response headers usually say whether an answer was a hit and how old it is, so log them.

## Questions that follow

- **"What do you put on the CDN?"** Name the content, its lifetime and how you replace it.
- **"How is paid or private content protected?"** Signed URLs or a check at the edge, not an unguessable name alone.
- **"Does it help writes or API calls?"** Writes aren't cached. A public `GET` response can be, even for a few seconds, which absorbs bursts. For the rest, an edge can still end TLS close to the user and reuse a connection to the origin.

## Common mistakes

- **Caching by path while the response depends on a cookie.**
- **Year-long lifetimes on names that don't change with content.**
- **Using purge as the normal way to publish.**
- **Leaving the origin open**, so that clients bypass the edge and its access checks.

## When to use it

Use one for static files, large downloads and video, especially with users far from your server or with sudden peaks. It can also absorb some attack traffic.

Skip it for a small internal tool, for a local audience with little traffic, or for data that is different for every request. Browser caching with good headers is free and already a large gain. For caches inside your own system, see [caching](/learn/caching).
