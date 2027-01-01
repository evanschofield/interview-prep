---
id: lesson-103
slug: security-basics
title: Security basics
section: core-cs
order: 14
summary: Check every request, keep data from being run as code, and protect passwords, secrets and dependencies.
minutes: 10
has_code: true
related_lessons: [http, tls, memory, load-balancing]
related_problems: []
rapid_fire_topics: [security]
self_check:
  - question: A user changes /bookings/7 to /bookings/8 in the address bar and sees a stranger's booking, although the site requires login. What is missing?
    answer: An authorization check for that object. Login shows who the user is. The server must also decide, on each request, whether this user may read this booking. Harder-to-guess IDs don't replace the check.
  - question: Why does a parameterized query stop SQL injection when building the text yourself might not?
    answer: The values are bound as data. The driver sends them apart from the statement or quotes them correctly, so a value is never parsed as SQL. When you concatenate, the value becomes part of the text that gets parsed. Table and column names can't be parameters, so choose them from a fixed list.
  - question: Why is a fast hash such as SHA-256, even with a salt, a poor way to store passwords?
    answer: An attacker who has the table can try guesses very quickly. A salt stops one computation from serving every account, but each guess stays cheap. A password hashing function such as Argon2id is deliberately expensive in time and memory.
  - question: A site uses a session cookie. Why can another site make your browser send a state-changing request to it, and what stops that?
    answer: The browser attaches cookies according to where the request goes, not which page started it. SameSite cookies, an anti-forgery token that the other site can't read, and checking the Sec-Fetch-Site or Origin header each help to reject it.
---

**Security** means that a program does what its owners intend, even when some of the people using it try to make it do something else. The starting rule: treat everything that arrives from outside as untrusted, including headers, cookies, files and data from other services.

Interviewers ask because habits prevent the common failures.

## Intuition

A dance school has a booking site. Dana books a studio and adds a note. Two questions decide whether the page that shows the booking is safe:

- **Who may see it?** Eli is logged in too. If changing the number in the address shows him Dana's booking, login alone didn't protect it.
- **Is the note text or code?** The browser reads the page as HTML. If the note is pasted in unchanged, any tags in it become part of the page.

```text
request -> who are you? -> load the object -> may you do this to it? -> encode -> response
           authentication                      authorization
```

## How it works

### Access control

**Authentication** establishes who someone is. **Authorization** decides what they may do. Check it on the server, on every request, for the particular object, and deny unless a rule allows. Hiding a button protects nothing, because anyone can send a request without your page. Copying every request field lets users set hidden ones (**mass assignment**), so copy only a fixed list.

A missing object check is an **insecure direct object reference** (IDOR). Broken access control tops the OWASP (Open Worldwide Application Security Project) Top 10:2025 list of web risks.

### Injection and cross-site scripting

Both happen when data is put into text that something else parses as instructions.

- **SQL injection:** use parameterized queries, such as `db.execute("SELECT room FROM booking WHERE id = ?", (booking_id,))` with Python's `sqlite3`, or `PreparedStatement` in Java. The database parses the statement with its placeholders, and the values are bound as data, so quotes inside a value can't end a string or add a condition. Some drivers send values separately; others quote them into the text for you. Table and column names can't be parameters, so pick them from a fixed list.
- **Operating system commands:** use a library instead of a command where you can. Otherwise pass an argument list and no shell. A value that starts with `-` can still be read as an option, so validate it, and put `--` before it if the program supports that.
- **Cross-site scripting** (XSS): a script supplied as data runs in another user's browser with that user's access to the site. Encode output for where it lands. HTML text, attributes, URLs and scripts have different rules.

Django templates and React escape text by default, until you use an opt-out such as `dangerouslySetInnerHTML`. Escaping doesn't make a URL safe: a `javascript:` link survives it, so allow only the schemes you expect, such as `https`. If users may write HTML, use a maintained sanitizer. A **Content Security Policy** header limits which scripts run, as a second line of defense.

Related: don't deserialize untrusted data with formats that can create arbitrary objects, such as Python's `pickle` or Java serialization.

### Forged requests

**Cross-site request forgery** (CSRF): a page on another site makes your browser send a request to a site where you are logged in, and the cookie goes along. Keep `GET` free of changes. Set `SameSite=Lax` or `Strict` on session cookies; `None` gives no protection. A subdomain can count as the same site, and `Lax` still sends the cookie when a link is followed. So also require a token that the other site can't read, or check the `Sec-Fetch-Site` and `Origin` headers. If both headers are missing and there is no valid token, reject the change. An XSS hole on your own site defeats these defenses.

**CORS** (cross-origin resource sharing) is a different thing. It lets a server say which other origins may *read* its responses in a browser. It isn't access control, and some requests are sent even when the response stays hidden.

**Server-side request forgery** (SSRF): your server fetches an address that a user supplied, and is made to reach internal services. Allow only known destinations, resolve the name and reject loopback, private and link-local addresses (which include cloud metadata services such as 169.254.169.254), connect to the address that you checked (against **DNS rebinding**), and don't follow redirects blindly.

### Passwords and sessions

Don't store passwords as plain text, and don't encrypt them for later reading. Store a slow, **salted** hash, made by a maintained library. A salt is a random value, different for each password. A fast hash such as SHA-256 isn't enough, because it lets an attacker try guesses quickly.

As read in December 2026, the OWASP Password Storage Cheat Sheet recommends **Argon2id** with at least 19 MiB of memory, 2 iterations and parallelism 1. Where it isn't available, it gives scrypt, and PBKDF2-HMAC-SHA-256 with at least 600,000 iterations when a FIPS-140 validated method is required. These minimums change, so check the current page.

Also limit login attempts and offer multi-factor authentication. Make session IDs with a cryptographically secure random generator, give them a lifetime, and replace the ID at login to stop **session fixation**.

A **session ID** points to state on the server, so deleting that state logs the user out at once. A **signed token**, such as a JSON Web Token, can be checked without a lookup, but stays valid until it expires unless you keep a revocation list. Keep its lifetime short, and verify the signature with an algorithm that you fix in the code, never `none` (unsigned).

### Secrets and dependencies

- Keep keys and database passwords out of source code, images and logs. Load them at run time from a secret store, and give each only the permissions it needs.
- If a secret reaches a repository, **rotate** it: replace it and revoke the old one. Deleting the line leaves it in the history.
- A dependency runs with your program's rights. Add few, pin versions with a lockfile, scan for known vulnerabilities and apply updates.

### Differences between the languages

In Python, Java and JavaScript, a bad index can't reach other memory, but the results differ. Java throws. Python raises past either end, yet `a[-1]` counts from the back. In JavaScript, reading gives `undefined`, and writing past the end of an array extends it. C++ `operator[]` doesn't have to check, and an out-of-bounds write is undefined behavior that an attacker may turn into running their own code. Use `at()` or standard algorithms, and test with sanitizers. For HTML escaping, Python has `html.escape`; the other three need a framework or library.

## Code

The page function checks permission first and encodes the note. A missing booking and a forbidden one get the same answer, so the reply doesn't reveal which numbers exist. The hand-written escaping covers HTML text only. In a real application, use your framework's.

```python
import html

bookings = {7: ("dana", "bring <b>tap</b> shoes")}
staff = {"rosa"}


def page(user, number):
    booking = bookings.get(number)
    if booking is None or (user != booking[0] and user not in staff):
        return "not found"
    return f"<p>Note: {html.escape(booking[1])}</p>"


for user, number in [("dana", 7), ("eli", 7), ("rosa", 7), ("eli", 8)]:
    print(f"{user} opens booking {number}: {page(user, number)}")
```

```java
import java.util.Map;
import java.util.Set;

public class Main {
    record Booking(String owner, String note) {}

    static final Map<Integer, Booking> bookings = Map.of(7, new Booking("dana", "bring <b>tap</b> shoes"));
    static final Set<String> staff = Set.of("rosa");

    static String escape(String text) {
        return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
                .replace("\"", "&quot;").replace("'", "&#x27;");
    }

    static String page(String user, int number) {
        Booking booking = bookings.get(number);
        if (booking == null || (!user.equals(booking.owner()) && !staff.contains(user))) return "not found";
        return "<p>Note: " + escape(booking.note()) + "</p>";
    }

    public static void main(String[] args) {
        String[] users = {"dana", "eli", "rosa", "eli"};
        int[] numbers = {7, 7, 7, 8};
        for (int i = 0; i < users.length; i++) {
            System.out.println(users[i] + " opens booking " + numbers[i] + ": " + page(users[i], numbers[i]));
        }
    }
}
```

```cpp
#include <iostream>
#include <map>
#include <set>
#include <string>
#include <string_view>
#include <utility>

struct Booking {
    std::string owner;
    std::string note;
};

const std::map<int, Booking> bookings{{7, {"dana", "bring <b>tap</b> shoes"}}};
const std::set<std::string> staff{"rosa"};

std::string escape(std::string_view text) {
    std::string out;
    for (char c : text) {
        switch (c) {
            case '&': out += "&amp;"; break;
            case '<': out += "&lt;"; break;
            case '>': out += "&gt;"; break;
            case '"': out += "&quot;"; break;
            case '\'': out += "&#x27;"; break;
            default: out += c;
        }
    }
    return out;
}

std::string page(const std::string& user, int number) {
    auto found = bookings.find(number);
    if (found == bookings.end() || (user != found->second.owner && !staff.contains(user))) {
        return "not found";
    }
    return "<p>Note: " + escape(found->second.note) + "</p>";
}

int main() {
    const std::pair<std::string, int> requests[]{{"dana", 7}, {"eli", 7}, {"rosa", 7}, {"eli", 8}};
    for (const auto& [user, number] : requests) {
        std::cout << user << " opens booking " << number << ": " << page(user, number) << "\n";
    }
}
```

```typescript
interface Booking {
  owner: string;
  note: string;
}

const bookings = new Map<number, Booking>([[7, { owner: "dana", note: "bring <b>tap</b> shoes" }]]);
const staff = new Set(["rosa"]);
const entities: Record<string, string> = {
  "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#x27;",
};

const escapeHtml = (text: string): string => text.replace(/[&<>"']/g, (c) => entities[c]!);

function page(user: string, number: number): string {
  const booking = bookings.get(number);
  if (!booking || (user !== booking.owner && !staff.has(user))) return "not found";
  return `<p>Note: ${escapeHtml(booking.note)}</p>`;
}

const requests: [string, number][] = [["dana", 7], ["eli", 7], ["rosa", 7], ["eli", 8]];
for (const [user, number] of requests) {
  console.log(`${user} opens booking ${number}: ${page(user, number)}`);
}
```

All four print:

```text
dana opens booking 7: <p>Note: bring &lt;b&gt;tap&lt;/b&gt; shoes</p>
eli opens booking 7: not found
rosa opens booking 7: <p>Note: bring &lt;b&gt;tap&lt;/b&gt; shoes</p>
eli opens booking 8: not found
```

## Cost

An access check is usually one lookup. Password hashing is expensive on purpose. As an assumed load, 100 logins hashing at once at 19 MiB each need about 1.9 GiB of memory, so size the servers for it and rate-limit the endpoint, or attackers can use logins to exhaust it.

## Common mistakes

- **Validating input and skipping encoding.** Validation checks the format. A valid name can still contain characters that matter to HTML or SQL.
- **Checking permission only in the browser.**
- **Trusting a user ID or role sent in the request** instead of taking it from the session.
- **Inventing your own cryptography** or session tokens.
- **Returning stack traces to users**, or logging passwords and tokens.
- **Failing open:** allowing the request when the permission service is unreachable. A [load balancer](/learn/load-balancing) that uses all servers when every health check fails also fails open, but that is a choice about availability and grants no permission.

## When to use it

Always, in proportion to what is at stake. In a design interview, say what you protect, from whom, and where input crosses a **trust boundary**, then name the control at each. Layer defenses so that one mistake isn't enough, and use [TLS](/learn/tls) for data in transit.
