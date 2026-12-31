---
id: lesson-103
slug: security-basics
title: Security basics
section: core-cs
order: 14
summary: Check every request, keep data from being run as code, and protect passwords, secrets and dependencies.
minutes: 9
has_code: true
related_lessons: [http, tls, memory]
related_problems: []
rapid_fire_topics: [security]
self_check:
  - question: A user changes /bookings/7 to /bookings/8 in the address bar and sees a stranger's booking, although the site requires login. What is missing?
    answer: An authorization check for that object. Login shows who the user is. The server must also decide, on each request, whether this user may read this booking. Harder-to-guess IDs don't replace the check.
  - question: Why does a parameterized query stop SQL injection when building the text yourself might not?
    answer: The statement and the values travel separately, so the database never parses a value as part of the statement. When you concatenate, the value becomes part of the text that gets parsed. Table and column names can't be parameters, so choose them from a fixed list.
  - question: Why is a fast hash such as SHA-256, even with a salt, a poor way to store passwords?
    answer: An attacker who has the table can try guesses very quickly. A salt stops one computation from serving every account, but each guess stays cheap. A password hashing function such as Argon2id is deliberately expensive in time and memory.
  - question: A site uses a session cookie. Why can another site make your browser send a state-changing request to it, and what stops that?
    answer: The browser attaches cookies according to where the request goes, not which page started it. SameSite cookies, an anti-forgery token that the other site can't read, and checking the Sec-Fetch-Site or Origin header each help to reject it.
---

**Security** means that a program does what its owners intend, even when some of the people using it try to make it do something else. The starting rule: treat everything that arrives from outside as untrusted, including headers, cookies, files and data from other services.

Interviewers ask because common failures are preventable with habits, and they want to hear that yours are automatic.

## Intuition

A dance school has a booking site. Dana books a studio and adds a note. Two questions decide whether the page that shows the booking is safe:

- **Who may see it?** Eli is logged in too. If changing the number in the address shows him Dana's booking, login alone didn't protect it.
- **Is the note text or code?** The browser reads the page as HTML. If the note is pasted in unchanged, any tags in it become part of the page.

```text
request -> who are you? -> may you do this, to this object? -> load -> encode for the destination -> response
           authentication            authorization
```

## How it works

### Access control

**Authentication** establishes who someone is. **Authorization** decides what they may do. Check it on the server, on every request, for the particular object, and deny unless a rule allows. Hiding a button protects nothing, because anyone can send a request without your page.

Missing object checks are called **insecure direct object references** (IDOR). Broken access control is the first category of the OWASP Top 10:2025, a list of major web application risks from the Open Worldwide Application Security Project.

### Injection and cross-site scripting

Both happen when data is put into text that something else parses as instructions.

- **SQL injection:** use parameterized queries, such as `db.execute("SELECT room FROM booking WHERE id = ?", (booking_id,))` with Python's `sqlite3`, or `PreparedStatement` in Java. Table and column names can't be parameters, so pick them from a fixed list.
- **Operating system commands:** pass an argument list and no shell, or use a library instead of a command.
- **Cross-site scripting** (XSS): a script supplied as data runs in another user's browser with that user's access to the site. Encode output for where it lands. HTML text, attributes, URLs and scripts have different rules.

Many template engines, and React, escape text by default, until you use an opt-out such as `dangerouslySetInnerHTML`. If users may write HTML, use a maintained sanitizer. A **Content Security Policy** header limits which scripts run, as a second line of defense.

Related: don't deserialize untrusted data with formats that can create arbitrary objects, such as Python's `pickle` or Java serialization.

### Forged requests

**Cross-site request forgery** (CSRF): a page on another site makes your browser send a request to a site where you are logged in, and the cookie goes along. Keep `GET` free of changes, set `SameSite` on session cookies, and require a token that the other site can't read or check the `Sec-Fetch-Site` and `Origin` headers. An XSS hole on your own site defeats these defenses.

**Server-side request forgery** (SSRF): your server fetches an address that a user supplied, and is made to reach internal services. Allow only known destinations, check the address that the name resolves to, connect to that same address, and don't follow redirects blindly.

### Passwords and sessions

Don't store passwords as plain text, and don't encrypt them for later reading. Store a slow, **salted** hash, made by a maintained library. A salt is a random value, different for each password. A fast hash such as SHA-256 isn't enough, because it lets an attacker try guesses quickly.

The OWASP Password Storage Cheat Sheet recommends **Argon2id** with at least 19 MiB of memory, 2 iterations and parallelism 1. Where it isn't available, it gives scrypt, and PBKDF2-HMAC-SHA-256 with at least 600,000 iterations when a FIPS-140 validated method is required. These minimums change, so check the current page.

Also limit login attempts, offer multi-factor authentication, give session IDs a lifetime, and replace the ID at login.

### Secrets and dependencies

- Keep keys and database passwords out of source code, images and logs. Load them at run time from a secret store, and give each only the permissions it needs.
- If a secret reaches a repository, **rotate** it: replace it and revoke the old one. Deleting the line leaves it in the history.
- A dependency runs with your program's rights. Add few, pin versions with a lockfile, scan for known vulnerabilities and apply updates.

### Differences between the languages

In Python, Java and JavaScript, a bad array index can't reach other memory: you get an error or `undefined`, or a write does nothing to other data. C++ `operator[]` doesn't have to check, and an out-of-bounds write is undefined behavior that an attacker may turn into running their own code. Use `at()`, containers and standard algorithms, and test with sanitizers. For HTML escaping, Python has `html.escape`; the other three need a framework or library.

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

Not yet run in the sandbox.

## Cost

An access check is usually one lookup. Password hashing is expensive on purpose. As an assumed load, 100 logins hashing at once at 19 MiB each need about 1.9 GiB of memory, so size the servers for it and rate-limit the endpoint, or attackers can use logins to exhaust it.

## Common mistakes

- **Validating input and skipping encoding.** Validation checks the format. A valid name can still contain characters that matter to HTML or SQL.
- **Checking permission only in the browser.**
- **Trusting a user ID or role sent in the request** instead of taking it from the session.
- **Inventing your own cryptography** or session tokens.
- **Returning stack traces to users**, or logging passwords and tokens.
- **Failing open:** allowing the request when the permission service is unreachable.

## When to use it

Always, in proportion to what is at stake. In a design interview, say what you protect, from whom, and where input crosses a **trust boundary**, then name the control at each. Layer defenses so that one mistake isn't enough, and use [TLS](/learn/tls) for data in transit.
