---
id: lesson-059
slug: string-matching
title: String matching
section: algorithms
order: 20
summary: Find a pattern in a text with the prefix table of KMP or a rolling hash, and know what each costs in the worst case.
minutes: 8
has_code: true
related_lessons: [strings, tries, sliding-window, hash-tables, binary-search]
related_problems: []
rapid_fire_topics: [arrays-and-strings, complexity]
self_check:
  - question: What does entry i of the KMP prefix table hold?
    answer: The length of the longest proper prefix of the pattern that is also a suffix of its first i + 1 characters.
  - question: After KMP finds a full match, what should the matched length become?
    answer: The last entry of the prefix table, so that an occurrence overlapping this one isn't missed.
  - question: Why must Rabin-Karp compare the characters when the hashes are equal?
    answer: Different strings can have the same hash. Without the comparison it can report matches that aren't there.
  - question: How do you test with a substring search whether one string is a rotation of another?
    answer: Check that the lengths are equal and that the second occurs in the first written twice.
---

**String matching** finds every place where a **pattern** of length m occurs in a **text** of length n.

Interviewers ask about it because the simple method is easy to write and its waste is easy to see. Removing that waste takes a precise idea: reuse what a partial match has already told you.

## Intuition

You write down a row of knitting as `k` for knit and `p` for purl, and you look for the motif `kkpkkkp`. You line the motif up at the first stitch and compare. After six matches, the seventh fails.

The simple method slides one stitch and starts over. But you already know the six stitches you just read: `kkpkkk`. They end in `kk`, which is also how the motif starts. So you can keep those two matched and continue from the third stitch of the motif, without rereading the first six.

## How it works

### The simple method

Try each of the n - m + 1 starting positions and compare until a mismatch. It needs no extra memory and is often quick on ordinary text, but it takes O(nm) when partial matches are long, as with `kkkkp` in a row of all `k`.

### The prefix table

A **proper prefix** is a prefix shorter than the whole string. Entry i of the **prefix table** is the length of the longest proper prefix of the pattern that is also a suffix of `pattern[0..i]`.

```text
pattern   k  k  p  k  k  k  p
table     0  1  0  1  2  2  3
```

**Knuth-Morris-Pratt** (**KMP**) reads the text once and keeps `matched`, the number of pattern characters that the latest text characters agree with. On a mismatch, it sets `matched` to `table[matched - 1]` and tries again, which may repeat. On a match, it adds 1. When `matched` reaches m, report the position and continue from `table[m - 1]`.

You build the table with the same loop, matching the pattern against itself.

### Rabin-Karp and rolling hashes

Treat a window of m characters as a number in some base, modulo a large prime. That is its **hash**. Sliding the window removes the leading character and appends one, in constant time:

```text
hash = ((hash - old * base^(m-1)) * base + new) mod prime
```

Compare hashes first and characters only when the hashes agree. Equal strings always have equal hashes; different ones collide rarely if the base is random. **Rabin-Karp** shines when you search for many patterns of one length, since each window's hash is looked up in a set, or when you compare many substrings with each other.

### Questions that follow

- **Smallest repeating unit.** Let p = m - table[m - 1]. If p divides m, the string is its first p characters repeated. Otherwise it isn't a shorter unit repeated.
- **Rotation.** b is a rotation of a if both have the same length and b occurs in a + a.
- **Longest repeated substring.** [Binary search](/learn/binary-search) on the length and look for a repeated hash: O(n log n) expected.
- **Many patterns at once.** Put them in a [trie](/learn/tries) and add fallback links: the **Aho-Corasick** algorithm, linear in the text, the patterns and the number of matches for a fixed alphabet, or in expectation with children kept in hash maps.

## Code

The program finds the motif, which overlaps itself in this row, counts character comparisons on a hard input, and finds the smallest repeat of a border.

```python
def naive(text, pattern):
    """Returns (positions, comparisons). ASCII strings with len(pattern) >= 1."""
    found, compared = [], 0
    for start in range(len(text) - len(pattern) + 1):
        for offset, wanted in enumerate(pattern):
            compared += 1
            if text[start + offset] != wanted:
                break
        else:
            found.append(start)
    return found, compared


def prefix_table(pattern):
    """len(pattern) >= 1."""
    table, matched = [0] * len(pattern), 0
    for i in range(1, len(pattern)):
        while matched and pattern[i] != pattern[matched]:
            matched = table[matched - 1]
        if pattern[i] == pattern[matched]:
            matched += 1
        table[i] = matched
    return table


def kmp(text, pattern):
    """The same contract as naive."""
    table = prefix_table(pattern)
    found, matched, compared = [], 0, 0
    for i, char in enumerate(text):
        while True:
            compared += 1
            if char == pattern[matched]:
                matched += 1
                break
            if not matched:
                break
            matched = table[matched - 1]
        if matched == len(pattern):
            found.append(i - matched + 1)
            matched = table[matched - 1]
    return found, compared


def rabin_karp(text, pattern, base=131, prime=1_000_000_007):
    """Positions only. ASCII, len(pattern) >= 1, 128 <= base < prime <= 1_000_000_007."""
    n, m = len(text), len(pattern)
    if m > n:
        return []
    lead = pow(base, m - 1, prime)
    wanted = window = 0
    for i in range(m):
        wanted = (wanted * base + ord(pattern[i])) % prime
        window = (window * base + ord(text[i])) % prime
    found = []
    for start in range(n - m + 1):
        if window == wanted and text[start:start + m] == pattern:
            found.append(start)
        if start + m < n:
            window = (window - ord(text[start]) * lead) % prime
            window = (window * base + ord(text[start + m])) % prime
    return found


def unit(row):
    """The shortest block that the non-empty row is a repetition of."""
    period = len(row) - prefix_table(row)[-1]
    return row[:period] if len(row) % period == 0 else row


row = "pkkpkkkpkkkppkkpkkkp"
motif = "kkpkkkp"
print("table:", *prefix_table(motif))
print("simple:", *naive(row, motif)[0])
print("kmp:", *kmp(row, motif)[0])
print("hashing:", *rabin_karp(row, motif))
plain, hard = "k" * 1000, "k" * 9 + "p"
print("comparisons:", naive(plain, hard)[1], "simple,", kmp(plain, hard)[1], "kmp")
print("repeat:", unit("kppkkppkkppk"))
```

```java
import java.util.ArrayList;
import java.util.List;

public class Main {
    record Result(List<Integer> found, long compared) {}

    /** ASCII strings with a pattern of at least one character. */
    static Result naive(String text, String pattern) {
        List<Integer> found = new ArrayList<>();
        long compared = 0;
        for (int start = 0; start <= text.length() - pattern.length(); start++) {
            int offset = 0;
            while (offset < pattern.length()) {
                compared++;
                if (text.charAt(start + offset) != pattern.charAt(offset)) break;
                offset++;
            }
            if (offset == pattern.length()) found.add(start);
        }
        return new Result(found, compared);
    }

    /** The pattern has at least one character. */
    static int[] prefixTable(String pattern) {
        int[] table = new int[pattern.length()];
        for (int i = 1, matched = 0; i < pattern.length(); i++) {
            while (matched > 0 && pattern.charAt(i) != pattern.charAt(matched)) matched = table[matched - 1];
            if (pattern.charAt(i) == pattern.charAt(matched)) matched++;
            table[i] = matched;
        }
        return table;
    }

    /** The same contract as naive. */
    static Result kmp(String text, String pattern) {
        int[] table = prefixTable(pattern);
        List<Integer> found = new ArrayList<>();
        long compared = 0;
        int matched = 0;
        for (int i = 0; i < text.length(); i++) {
            while (true) {
                compared++;
                if (text.charAt(i) == pattern.charAt(matched)) {
                    matched++;
                    break;
                }
                if (matched == 0) break;
                matched = table[matched - 1];
            }
            if (matched == pattern.length()) {
                found.add(i - matched + 1);
                matched = table[matched - 1];
            }
        }
        return new Result(found, compared);
    }

    /** ASCII, a non-empty pattern, 128 <= base < prime <= 1_000_000_007. */
    static List<Integer> rabinKarp(String text, String pattern, long base, long prime) {
        int n = text.length(), m = pattern.length();
        List<Integer> found = new ArrayList<>();
        if (m > n) return found;
        long lead = 1, wanted = 0, window = 0;
        for (int i = 1; i < m; i++) lead = lead * base % prime;
        for (int i = 0; i < m; i++) {
            wanted = (wanted * base + pattern.charAt(i)) % prime;
            window = (window * base + text.charAt(i)) % prime;
        }
        for (int start = 0; start <= n - m; start++) {
            if (window == wanted && text.regionMatches(start, pattern, 0, m)) found.add(start);
            if (start + m < n) {
                window = (window - text.charAt(start) * lead % prime + prime) % prime;
                window = (window * base + text.charAt(start + m)) % prime;
            }
        }
        return found;
    }

    /** The shortest block that the non-empty row is a repetition of. */
    static String unit(String row) {
        int period = row.length() - prefixTable(row)[row.length() - 1];
        return row.length() % period == 0 ? row.substring(0, period) : row;
    }

    static String join(List<Integer> values) {
        return String.join(" ", values.stream().map(String::valueOf).toList());
    }

    public static void main(String[] args) {
        String row = "pkkpkkkpkkkppkkpkkkp", motif = "kkpkkkp";
        var table = new StringBuilder("table:");
        for (int entry : prefixTable(motif)) table.append(' ').append(entry);
        System.out.println(table);
        System.out.println("simple: " + join(naive(row, motif).found()));
        System.out.println("kmp: " + join(kmp(row, motif).found()));
        System.out.println("hashing: " + join(rabinKarp(row, motif, 131, 1_000_000_007)));
        String plain = "k".repeat(1000), hard = "k".repeat(9) + "p";
        System.out.println("comparisons: " + naive(plain, hard).compared() + " simple, "
            + kmp(plain, hard).compared() + " kmp");
        System.out.println("repeat: " + unit("kppkkppkkppk"));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

using Positions = std::vector<std::size_t>;

// Returns positions and comparisons. ASCII strings with a non-empty pattern.
std::pair<Positions, long long> naive(const std::string& text, const std::string& pattern) {
    Positions found;
    long long compared = 0;
    for (std::size_t start = 0; start + pattern.size() <= text.size(); ++start) {
        std::size_t offset = 0;
        while (offset < pattern.size()) {
            ++compared;
            if (text[start + offset] != pattern[offset]) break;
            ++offset;
        }
        if (offset == pattern.size()) found.push_back(start);
    }
    return {found, compared};
}

// The pattern is not empty.
std::vector<std::size_t> prefix_table(const std::string& pattern) {
    std::vector<std::size_t> table(pattern.size());
    for (std::size_t i = 1, matched = 0; i < pattern.size(); ++i) {
        while (matched > 0 && pattern[i] != pattern[matched]) matched = table[matched - 1];
        if (pattern[i] == pattern[matched]) ++matched;
        table[i] = matched;
    }
    return table;
}

// The same contract as naive.
std::pair<Positions, long long> kmp(const std::string& text, const std::string& pattern) {
    auto table = prefix_table(pattern);
    Positions found;
    long long compared = 0;
    std::size_t matched = 0;
    for (std::size_t i = 0; i < text.size(); ++i) {
        while (true) {
            ++compared;
            if (text[i] == pattern[matched]) {
                ++matched;
                break;
            }
            if (matched == 0) break;
            matched = table[matched - 1];
        }
        if (matched == pattern.size()) {
            found.push_back(i + 1 - matched);
            matched = table[matched - 1];
        }
    }
    return {found, compared};
}

// ASCII, a non-empty pattern, 128 <= base < prime <= 1'000'000'007.
Positions rabin_karp(const std::string& text, const std::string& pattern,
                     long long base = 131, long long prime = 1'000'000'007) {
    std::size_t n = text.size(), m = pattern.size();
    Positions found;
    if (m > n) return found;
    long long lead = 1, wanted = 0, window = 0;
    for (std::size_t i = 1; i < m; ++i) lead = lead * base % prime;
    for (std::size_t i = 0; i < m; ++i) {
        wanted = (wanted * base + pattern[i]) % prime;
        window = (window * base + text[i]) % prime;
    }
    for (std::size_t start = 0; start + m <= n; ++start) {
        if (window == wanted && text.compare(start, m, pattern) == 0) found.push_back(start);
        if (start + m < n) {
            window = (window - text[start] * lead % prime + prime) % prime;
            window = (window * base + text[start + m]) % prime;
        }
    }
    return found;
}

// The shortest block that the non-empty row is a repetition of.
std::string unit(const std::string& row) {
    std::size_t period = row.size() - prefix_table(row).back();
    return row.size() % period == 0 ? row.substr(0, period) : row;
}

template <typename T>
void show(const std::string& label, const std::vector<T>& values) {
    std::cout << label << ":";
    for (const T& v : values) std::cout << ' ' << v;
    std::cout << "\n";
}

int main() {
    std::string row = "pkkpkkkpkkkppkkpkkkp", motif = "kkpkkkp";
    show("table", prefix_table(motif));
    show("simple", naive(row, motif).first);
    show("kmp", kmp(row, motif).first);
    show("hashing", rabin_karp(row, motif));
    std::string plain(1000, 'k'), hard = std::string(9, 'k') + "p";
    std::cout << "comparisons: " << naive(plain, hard).second << " simple, "
              << kmp(plain, hard).second << " kmp\n";
    std::cout << "repeat: " << unit("kppkkppkkppk") << "\n";
}
```

```typescript
/** Returns positions and comparisons. ASCII strings with a non-empty pattern. */
function naive(text: string, pattern: string): [number[], number] {
  const found: number[] = [];
  let compared = 0;
  for (let start = 0; start + pattern.length <= text.length; start++) {
    let offset = 0;
    while (offset < pattern.length) {
      compared++;
      if (text[start + offset] !== pattern[offset]) break;
      offset++;
    }
    if (offset === pattern.length) found.push(start);
  }
  return [found, compared];
}

/** The pattern is not empty. */
function prefixTable(pattern: string): number[] {
  const table = Array<number>(pattern.length).fill(0);
  for (let i = 1, matched = 0; i < pattern.length; i++) {
    while (matched > 0 && pattern[i] !== pattern[matched]) matched = table[matched - 1]!;
    if (pattern[i] === pattern[matched]) matched++;
    table[i] = matched;
  }
  return table;
}

/** The same contract as naive. */
function kmp(text: string, pattern: string): [number[], number] {
  const table = prefixTable(pattern);
  const found: number[] = [];
  let compared = 0;
  let matched = 0;
  for (let i = 0; i < text.length; i++) {
    while (true) {
      compared++;
      if (text[i] === pattern[matched]) {
        matched++;
        break;
      }
      if (matched === 0) break;
      matched = table[matched - 1]!;
    }
    if (matched === pattern.length) {
      found.push(i - matched + 1);
      matched = table[matched - 1]!;
    }
  }
  return [found, compared];
}

/** ASCII, a non-empty pattern, 128 <= base < prime <= 1_000_000_007, base <= 1_000_000. */
function rabinKarp(text: string, pattern: string, base = 131, prime = 1_000_000_007): number[] {
  const n = text.length;
  const m = pattern.length;
  const found: number[] = [];
  if (m > n) return found;
  // With a base of at most a million, every intermediate value stays below 2^53.
  let lead = 1;
  for (let i = 1; i < m; i++) lead = (lead * base) % prime;
  let wanted = 0;
  let window = 0;
  for (let i = 0; i < m; i++) {
    wanted = (wanted * base + pattern.charCodeAt(i)) % prime;
    window = (window * base + text.charCodeAt(i)) % prime;
  }
  for (let start = 0; start + m <= n; start++) {
    if (window === wanted && text.startsWith(pattern, start)) found.push(start);
    if (start + m < n) {
      window = (window - ((text.charCodeAt(start) * lead) % prime) + prime) % prime;
      window = (window * base + text.charCodeAt(start + m)) % prime;
    }
  }
  return found;
}

/** The shortest block that the non-empty row is a repetition of. */
function unit(row: string): string {
  const period = row.length - prefixTable(row)[row.length - 1]!;
  return row.length % period === 0 ? row.slice(0, period) : row;
}

const row = "pkkpkkkpkkkppkkpkkkp";
const motif = "kkpkkkp";
console.log(`table: ${prefixTable(motif).join(" ")}`);
console.log(`simple: ${naive(row, motif)[0].join(" ")}`);
console.log(`kmp: ${kmp(row, motif)[0].join(" ")}`);
console.log(`hashing: ${rabinKarp(row, motif).join(" ")}`);
const plain = "k".repeat(1000);
const hard = "k".repeat(9) + "p";
console.log(`comparisons: ${naive(plain, hard)[1]} simple, ${kmp(plain, hard)[1]} kmp`);
console.log(`repeat: ${unit("kppkkppkkppk")}`);
```

All four print:

```text
table: 0 1 0 1 2 2 3
simple: 1 5 13
kmp: 1 5 13
hashing: 1 5 13
comparisons: 9910 simple, 1991 kmp
repeat: kppk
```

The hash arithmetic differs by language. Python's `%` returns a non-negative result for a positive modulus. In Java, C++ and JavaScript the remainder of a negative number is negative, so the code adds the prime before the last `%`. Java and C++ need 64-bit values, since a hash times the base passes 32 bits.

The base here is fixed so that runs repeat. If someone else chooses the input, pick the base at random at run time, or they can construct collisions.

## Complexity

n is the text length, m the pattern length, and z the number of matches.

| Method | Time | Extra space, without the result |
|---|---|---|
| Simple | O(nm) worst case | O(1) |
| KMP | O(n + m) always | O(m) for the table |
| Rabin-Karp with checking | O(n + m + zm) expected with a random base; O(nm) worst case | O(1), plus a slice of m in Python |

**Why KMP is linear.** `matched` rises by at most 1 per text character, and every fallback lowers it. It can't fall more often than it rose, so there are at most 2n comparisons. The same argument makes the table O(m). It takes at most 3m comparisons, since this code compares in the `while` test and again in the `if`.

**The z term.** Each true match is checked character by character. With `kkk` in a row of all `k`, every position matches, and Rabin-Karp does O(nm) work even without one collision.

## Common mistakes

- **Restarting from 0 after a mismatch** in KMP. In `kkpkkpkkkp`, the occurrence at 3 disappears.
- **Setting `matched` to 0 after a full match.** In the row above, the occurrence at 5 overlaps the one at 1 and is lost.
- **Using `if` instead of `while` for the fallback.** One step back may still not fit. In `kkpkpkpkkkp` this reports a match at 4 that doesn't exist.
- **Forgetting to add the prime** in Java or C++. The hash turns negative and matches are missed.
- **Trusting equal hashes.** With base 128 and prime 131, `kppppkk` has the same hash as the motif.

## When to use it

In real code, call the library's search. Don't assume that it is linear in the worst case unless its documentation says so.

Write KMP when the text arrives as a stream, since it never goes back, or when the interviewer asks for a guaranteed linear bound. Use hashing for many equal-length patterns or substring comparisons. For many searches in one fixed text, build a suffix array or another index instead.
