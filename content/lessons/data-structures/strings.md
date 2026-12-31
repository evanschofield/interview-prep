---
id: lesson-009
slug: strings
title: Strings
section: data-structures
order: 2
summary: Treat text as a sequence of units, know which unit your language counts, and build long strings without copying them over and over.
minutes: 8
has_code: true
related_lessons: [arrays, hash-tables, complexity-analysis]
related_problems: [shortest-return]
rapid_fire_topics: [arrays-and-strings]
self_check:
  - question: Why can building a string with += in a loop take quadratic time?
    answer: If strings are immutable, each step creates a new string and copies all the text so far. The lengths add up to about n^2/2. Collect the pieces and join them once, or use a mutable builder.
  - question: A string holds one emoji from outside the Basic Multilingual Plane. What is its length in Python, Java and TypeScript?
    answer: Python says 1, because it counts code points. Java and TypeScript say 2, because they count UTF-16 code units.
  - question: How do you test whether two words are anagrams, and what does it cost?
    answer: Count each character of one word up and of the other down, and check that every count is zero. It takes O(n) time on average and O(k) space for k distinct characters. Sorting both words costs O(n log n).
  - question: Why is comparing two Java strings with == a bug?
    answer: It asks whether both variables refer to the same object, not whether the text is equal. Use equals.
---

A **string** is a sequence that represents text. Most string questions are array questions, with two extra traps: many languages don't let you change a string, and "character" means different things in different places.

Interviewers ask about strings for palindromes, anagrams, substrings and parsing. Behind those tasks they check that you know the cost of copying and what `length` counts. Questions about the longest substring with some property often use a sliding window, a range whose ends only move forward.

## Intuition

The text `né 🙂` looks like four characters. Ask four programs how long it is and you can get 4, 5 or 8, all correct, because each counts a different unit.

## How it works

### Immutability

In Python, Java and JavaScript, a string never changes after you create it. An operation that seems to edit one returns a new string. C++ `std::string` is mutable.

Immutability makes strings safe to share and to use as hash keys, but it affects loops:

```text
result = ""
result += "a"   -> new string "a"
result += "b"   -> copy "a", add "b"
result += "c"   -> copy "ab", add "c"
```

With n one-character pieces, the copies total about n²/2. Build instead with a structure that grows like a dynamic array, then make the string once:

| Language | Build with | Note about `+=` |
|---|---|---|
| Python | A list and `"".join(parts)` | CPython sometimes extends in place, but Python's style guide says not to rely on that |
| Java | `StringBuilder` | In a loop, each `+=` produces a new `String` |
| C++ | `std::string` with `+=`, and `reserve` if you know the size | Appends in place. `s = s + piece` builds a new string |
| TypeScript | An array and `join` | V8, the JavaScript engine in Node.js, joins strings lazily, so `+=` is often fast, but the language promises nothing |

### What is a character?

Unicode gives every character a number called a **code point**, such as U+00E9 for `é`. An **encoding** stores code points as **code units**. UTF-8 uses one to four 8-bit units. UTF-16 uses one 16-bit unit, or two (a **surrogate pair**) for code points above U+FFFF, which lie outside the **Basic Multilingual Plane**.

What you see as one character, a **grapheme cluster**, can be several code points. An `é` written as `e` plus a combining accent is two code points that look like one.

| Language | `length` of a string counts | Visit code points | `né 🙂` |
|---|---|---|---|
| Python `str` | Code points | `for c in s` | 4 |
| Java `String` | UTF-16 code units | `s.codePoints()` | 5 |
| C++ `std::string` | Bytes (`char`), UTF-8 only if you stored UTF-8 | Decode yourself, or use `std::u32string` | 8 |
| TypeScript `string` | UTF-16 code units | `for (const c of s)` | 5 |

For grapheme clusters, use `Intl.Segmenter` in JavaScript, the `\X` pattern in Java or `unicodedata.iter_graphemes` in Python 3.15 and later. C++'s standard library has no splitter.

In an interview, ask what characters the input can hold. "Lowercase English letters" means one unit per character, and you can count in an array of 26.

### Substrings and comparison

Taking a substring copies it in Python (a slice), Java (`substring`) and C++ (`substr`), so it costs its length. The JavaScript specification says nothing about cost. In C++, `std::string_view` refers to part of a string without copying, and stays valid only while the original does.

Comparing two strings for equality can take time in proportion to their length. Java's `==` compares object identity, so use `equals`.

## Code

The program counts one text in three units, builds a string from parts and tests for anagrams.

```python
def is_anagram(a, b):
    counts = {}
    for c in a:
        counts[c] = counts.get(c, 0) + 1
    for c in b:
        counts[c] = counts.get(c, 0) - 1
    return all(n == 0 for n in counts.values())


text = "n\u00e9 \U0001F642"
print("code points:", len(text))
print("UTF-16 units:", len(text.encode("utf-16-le")) // 2)
print("UTF-8 bytes:", len(text.encode("utf-8")))

parts = [str(i) for i in range(5)]
print(",".join(parts))

print("yes" if is_anagram("melons", "solemn") else "no")
print("yes" if is_anagram("seeds", "deeds") else "no")
```

```java
import java.nio.charset.StandardCharsets;
import java.util.HashMap;

public class Main {
    static boolean isAnagram(String a, String b) {
        var counts = new HashMap<Integer, Integer>();
        a.codePoints().forEach(c -> counts.merge(c, 1, Integer::sum));
        b.codePoints().forEach(c -> counts.merge(c, -1, Integer::sum));
        return counts.values().stream().allMatch(n -> n == 0);
    }

    public static void main(String[] args) {
        String text = "n\u00e9 \uD83D\uDE42";
        System.out.println("code points: " + text.codePointCount(0, text.length()));
        System.out.println("UTF-16 units: " + text.length());
        System.out.println("UTF-8 bytes: " + text.getBytes(StandardCharsets.UTF_8).length);

        var builder = new StringBuilder();
        for (int i = 0; i < 5; i++) {
            if (i > 0) builder.append(',');
            builder.append(i);
        }
        System.out.println(builder);

        System.out.println(isAnagram("melons", "solemn") ? "yes" : "no");
        System.out.println(isAnagram("seeds", "deeds") ? "yes" : "no");
    }
}
```

```cpp
#include <iostream>
#include <string>
#include <unordered_map>

bool is_anagram(const std::u32string& a, const std::u32string& b) {
    std::unordered_map<char32_t, int> counts;
    for (char32_t c : a) ++counts[c];
    for (char32_t c : b) --counts[c];
    for (const auto& [c, n] : counts) {
        if (n != 0) return false;
    }
    return true;
}

int main() {
    // One literal per encoding. size() counts that encoding's code units.
    std::cout << "code points: " << std::u32string(U"n\u00e9 \U0001F642").size() << "\n";
    std::cout << "UTF-16 units: " << std::u16string(u"n\u00e9 \U0001F642").size() << "\n";
    std::cout << "UTF-8 bytes: " << std::u8string(u8"n\u00e9 \U0001F642").size() << "\n";

    std::string built;
    for (int i = 0; i < 5; ++i) {
        if (i > 0) built += ',';
        built += std::to_string(i);
    }
    std::cout << built << "\n";

    std::cout << (is_anagram(U"melons", U"solemn") ? "yes" : "no") << "\n";
    std::cout << (is_anagram(U"seeds", U"deeds") ? "yes" : "no") << "\n";
}
```

```typescript
function isAnagram(a: string, b: string): boolean {
  const counts = new Map<string, number>();
  for (const c of a) counts.set(c, (counts.get(c) ?? 0) + 1);
  for (const c of b) counts.set(c, (counts.get(c) ?? 0) - 1);
  return [...counts.values()].every((n) => n === 0);
}

const text = "n\u00e9 \u{1F642}";
console.log(`code points: ${[...text].length}`);
console.log(`UTF-16 units: ${text.length}`);
console.log(`UTF-8 bytes: ${new TextEncoder().encode(text).length}`);

const parts: string[] = [];
for (let i = 0; i < 5; i++) parts.push(String(i));
console.log(parts.join(","));

console.log(isAnagram("melons", "solemn") ? "yes" : "no");
console.log(isAnagram("seeds", "deeds") ? "yes" : "no");
```

All four print:

```text
code points: 4
UTF-16 units: 5
UTF-8 bytes: 8
0,1,2,3,4
yes
no
```

## Complexity

Here n and m are string lengths in code units.

| Operation | Time | Extra space |
|---|---|---|
| Read a unit by index | O(1) | O(1) |
| Concatenate into a new string | O(n + m) | O(n + m) |
| Build from pieces of total length n, with a builder or join | O(n) plus the number of pieces | O(n) plus one reference per piece for join |
| Repeated concatenation that copies, n one-unit pieces | O(n²) | O(n) live at a time, plus garbage not yet reclaimed |
| Copy a substring of length k | O(k) | O(k) |
| Compare for equality | O(n) worst | O(1) |
| Find a pattern of length m, naive method | O(nm) worst | O(1) |
| Anagram check by counting | O(n + m) on average | O(k) for k distinct characters |

Reading a code point by position is O(1) in a CPython `str`, which uses 1, 2 or 4 bytes per code point, the same width throughout one string. In UTF-8 or UTF-16, without an extra index, you must scan, because code points have different widths.

The anagram bound is an average because it uses a hash table, and assumes that the characters spread evenly. With a fixed alphabet and an array of counts, it is O(n + m) in the worst case with O(1) space.

A palindrome check moves one index from each end toward the middle in O(n) time and O(1) space. Reversing the string and comparing is shorter, but allocates O(n).

## Common mistakes

- **Reversing by code unit.** It splits surrogate pairs. Reversing by code point still moves combining accents to the wrong letter.
- **Hidden copies in loops.** `s[i:]` inside a loop over `i` turns a linear scan into a quadratic one.
- **Assuming one case rule.** Changing case can change the length: German `ß` becomes `SS` in upper case.
- **Comparing text that looks equal.** A precomposed `é` and `e` plus an accent differ until you **normalize** both to one form.
- **Ignoring empty pieces.** Splitting `",a,"` on commas behaves differently across languages. Java drops trailing empty strings by default.

## When to use it

Use a string for text that you read, compare and pass around. When you edit characters many times, convert to a list or array of characters, make the changes and join once. For raw binary data, use bytes rather than a string. For many prefix lookups, a trie (a tree of prefixes) can beat scanning a list of strings.
