---
id: lesson-019
slug: tries
title: Tries
section: data-structures
order: 12
summary: Store words letter by letter in a tree so that shared prefixes are stored once and prefix queries are fast.
minutes: 8
has_code: true
related_lessons: [trees, hash-tables, strings, recursion]
related_problems: []
rapid_fire_topics: [tries]
self_check:
  - question: Why does a node need an end-of-word mark?
    answer: A stored word can be a prefix of another, such as "car" and "cart". Without the mark you can't tell a stored word from a prefix that only leads to longer words.
  - question: How long does it take to look up a word of length L in a trie of a million words?
    answer: O(L) steps, assuming constant time to find a child. The number of stored words doesn't matter.
  - question: What can a trie do that a hash set can't do efficiently?
    answer: List or count the words that start with a prefix. A hash set has to examine every word.
  - question: How do you count the words with a given prefix without walking the subtree?
    answer: Keep in each node the number of words at or below it, and update the counts along the path when you add a new word.
---

A **trie**, or **prefix tree**, stores strings in a tree where each edge is one character. The path from the root to a node spells a prefix, and all words with that prefix live below the node.

Interviewers ask you to implement insert, search and prefix search, to build autocomplete, to match patterns with wildcards, and to find many words in a letter grid. They also ask when a trie beats a hash set.

## Intuition

A phone's contact search narrows the list with every letter you type. It doesn't need to reread every name from the start each time. A trie works that way: each letter moves you one node down, and everything below is still a candidate.

## How it works

Here is a trie with `car`, `cart`, `cat`, `do` and `dog`. A star marks a node where a word ends.

```text
(root)
├─ c ─ a ─┬─ r* ─ t*
│         └─ t*
└─ d ─ o* ─ g*
```

Each node holds a map from character to child, and the end-of-word mark. The mark matters: `do` is a stored word, `ca` is only a prefix.

- **Search:** follow one child per character. The word is present if the path exists and its last node is marked.
- **Prefix test:** the same walk without checking the mark.
- **Insert:** walk, create missing children, and mark the last node.
- **Delete:** clear the mark, then remove nodes from the bottom up while they have no children and no mark.

Deletion matters for memory, and also for the prefix test: a leftover branch would still report a prefix. If you keep counts, a count of zero means that no word is left below.

### Children: array or map

| Storage | Child lookup | Memory per node |
|---|---|---|
| Array with one slot per letter | O(1) | One slot per letter of the alphabet, even if empty |
| Hash map | O(1) on average | Only for existing children, plus map overhead |
| Sorted map | O(log c) for c children | Only for existing children, plus tree overhead |

An array of 26 is simple for lowercase English words. For Unicode text, use a map.

### Wildcards and grids

To match a pattern such as `c.t`, where the dot stands for any character, follow every child at a dot. Ordinary characters still follow one child.

To find many words in a letter grid, walk the grid and the trie together with depth-first search from every cell, and don't reuse a cell within one word. As soon as the letters so far aren't a path in the trie, stop exploring that direction. One search then serves all words at once. For an R by C grid with four neighbors per cell and words of at most L letters, this takes O(R × C × 4 × 3^(L-1)) time in the worst case, after building the trie, and O(L) space for the current path.

## Code

The program adds six words, one of them twice. It then tests two strings, counts and lists the words that start with `ca`, and counts all words with the empty prefix.

```python
class Node:
    def __init__(self):
        self.children = {}
        self.is_word = False
        self.words = 0  # how many words pass through or end at this node


class Trie:
    def __init__(self):
        self.root = Node()

    def _find(self, prefix):
        node = self.root
        for c in prefix:
            node = node.children.get(c)
            if node is None:
                return None
        return node

    def contains(self, word):
        node = self._find(word)
        return node is not None and node.is_word

    def add(self, word):
        if self.contains(word):
            return
        node = self.root
        node.words += 1
        for c in word:
            if c not in node.children:
                node.children[c] = Node()
            node = node.children[c]
            node.words += 1
        node.is_word = True

    def count(self, prefix):
        node = self._find(prefix)
        return node.words if node else 0

    def complete(self, prefix):
        found = []

        def walk(node, word):
            if node.is_word:
                found.append(word)
            for c in sorted(node.children):
                walk(node.children[c], word + c)

        start = self._find(prefix)
        if start:
            walk(start, prefix)
        return found


trie = Trie()
for word in ("cat", "cart", "dog", "car", "do", "cat"):
    trie.add(word)
print("yes" if trie.contains("car") else "no")
print("yes" if trie.contains("ca") else "no")
print(trie.count("ca"))
print(*trie.complete("ca"))
print(trie.count(""))
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.TreeMap;

public class Main {
    static class Node {
        final TreeMap<Character, Node> children = new TreeMap<>(); // iterates in letter order
        boolean isWord;
        int words; // how many words pass through or end at this node
    }

    static class Trie {
        private final Node root = new Node();

        private Node find(String prefix) {
            Node node = root;
            for (int i = 0; node != null && i < prefix.length(); i++) node = node.children.get(prefix.charAt(i));
            return node;
        }

        boolean contains(String word) {
            Node node = find(word);
            return node != null && node.isWord;
        }

        void add(String word) {
            if (contains(word)) return;
            Node node = root;
            node.words++;
            for (char c : word.toCharArray()) {
                node = node.children.computeIfAbsent(c, key -> new Node());
                node.words++;
            }
            node.isWord = true;
        }

        int count(String prefix) {
            Node node = find(prefix);
            return node == null ? 0 : node.words;
        }

        List<String> complete(String prefix) {
            var found = new ArrayList<String>();
            Node start = find(prefix);
            if (start != null) walk(start, new StringBuilder(prefix), found);
            return found;
        }

        private void walk(Node node, StringBuilder word, List<String> found) {
            if (node.isWord) found.add(word.toString());
            node.children.forEach((c, child) -> {
                word.append(c);
                walk(child, word, found);
                word.setLength(word.length() - 1);
            });
        }
    }

    public static void main(String[] args) {
        var trie = new Trie();
        for (String word : new String[] {"cat", "cart", "dog", "car", "do", "cat"}) trie.add(word);
        System.out.println(trie.contains("car") ? "yes" : "no");
        System.out.println(trie.contains("ca") ? "yes" : "no");
        System.out.println(trie.count("ca"));
        System.out.println(String.join(" ", trie.complete("ca")));
        System.out.println(trie.count(""));
    }
}
```

```cpp
#include <cstddef>
#include <iostream>
#include <map>
#include <memory>
#include <string>
#include <vector>

struct Node {
    std::map<char, std::unique_ptr<Node>> children;  // iterates in letter order
    bool is_word = false;
    int words = 0;  // how many words pass through or end at this node
};

class Trie {
public:
    bool contains(const std::string& word) const {
        const Node* node = find(word);
        return node && node->is_word;
    }

    void add(const std::string& word) {
        if (contains(word)) return;
        Node* node = &root;
        ++node->words;
        for (char c : word) {
            auto& child = node->children[c];
            if (!child) child = std::make_unique<Node>();
            node = child.get();
            ++node->words;
        }
        node->is_word = true;
    }

    int count(const std::string& prefix) const {
        const Node* node = find(prefix);
        return node ? node->words : 0;
    }

    std::vector<std::string> complete(const std::string& prefix) const {
        std::vector<std::string> found;
        std::string word = prefix;
        if (const Node* start = find(prefix)) walk(*start, word, found);
        return found;
    }

private:
    Node root;

    const Node* find(const std::string& prefix) const {
        const Node* node = &root;
        for (char c : prefix) {
            auto it = node->children.find(c);
            if (it == node->children.end()) return nullptr;
            node = it->second.get();
        }
        return node;
    }

    static void walk(const Node& node, std::string& word, std::vector<std::string>& found) {
        if (node.is_word) found.push_back(word);
        for (const auto& [c, child] : node.children) {
            word.push_back(c);
            walk(*child, word, found);
            word.pop_back();
        }
    }
};

int main() {
    Trie trie;
    for (const char* word : {"cat", "cart", "dog", "car", "do", "cat"}) trie.add(word);
    std::cout << (trie.contains("car") ? "yes" : "no") << "\n";
    std::cout << (trie.contains("ca") ? "yes" : "no") << "\n";
    std::cout << trie.count("ca") << "\n";
    auto found = trie.complete("ca");
    for (std::size_t i = 0; i < found.size(); ++i) std::cout << (i ? " " : "") << found[i];
    std::cout << "\n" << trie.count("") << "\n";
}
```

```typescript
class TrieNode {
  children = new Map<string, TrieNode>();
  isWord = false;
  words = 0; // how many words pass through or end at this node
}

class Trie {
  private root = new TrieNode();

  private find(prefix: string): TrieNode | undefined {
    let node: TrieNode | undefined = this.root;
    for (const c of prefix) {
      node = node.children.get(c);
      if (!node) return undefined;
    }
    return node;
  }

  contains(word: string): boolean {
    return this.find(word)?.isWord ?? false;
  }

  add(word: string): void {
    if (this.contains(word)) return;
    let node = this.root;
    node.words++;
    for (const c of word) {
      let child = node.children.get(c);
      if (!child) {
        child = new TrieNode();
        node.children.set(c, child);
      }
      node = child;
      node.words++;
    }
    node.isWord = true;
  }

  count(prefix: string): number {
    return this.find(prefix)?.words ?? 0;
  }

  complete(prefix: string): string[] {
    const found: string[] = [];
    const walk = (node: TrieNode, word: string): void => {
      if (node.isWord) found.push(word);
      for (const c of [...node.children.keys()].sort()) walk(node.children.get(c)!, word + c);
    };
    const start = this.find(prefix);
    if (start) walk(start, prefix);
    return found;
  }
}

const trie = new Trie();
for (const word of ["cat", "cart", "dog", "car", "do", "cat"]) trie.add(word);
console.log(trie.contains("car") ? "yes" : "no");
console.log(trie.contains("ca") ? "yes" : "no");
console.log(trie.count("ca"));
console.log(trie.complete("ca").join(" "));
console.log(trie.count(""));
```

All four print:

```text
yes
no
3
car cart cat
5
```

The duplicate `cat` doesn't change the counts, because `add` returns early for a word that is already stored. Each version visits children in letter order, so the list comes out alphabetically. Java and C++ use sorted maps, and Python and TypeScript sort the keys. The C++ version walks bytes and the Java version walks UTF-16 units, so one character outside ASCII or outside the basic range can take several nodes. Lookups stay correct, but anything that counts characters changes. The listing order can change too: C++ `char` can be signed, so a byte of a non-ASCII letter can sort before `a`.

## Complexity

Let L be the length of the word or prefix, and assume O(1) child lookup over a fixed alphabet.

| Operation | Time |
|---|---|
| Insert, search, prefix test, count | O(L) |
| Delete | O(L) |
| List the words with a prefix | O(L + size of the output and subtree) |
| Wildcard search | Up to the number of nodes within L levels |

Each character costs one child lookup, so the number of stored words has no effect. The list operation walks to the prefix node, then visits every node below it and builds each word. The Python and TypeScript versions copy the word at each step, which adds up to the word length per node.

**Space** is one node per distinct non-empty prefix, plus the root: at most 1 plus the total number of characters in all words. Words that share prefixes share nodes. Yet a node with a map can take far more memory than the single character it represents, so a trie isn't automatically smaller than a list of strings.

A hash set also needs O(L) to look up a word on average, because it hashes and compares the characters. The trie's advantage is prefix queries, not raw lookup speed. A sorted array can answer them too: binary search finds the first word with the prefix in O(L log n) for n words, and the matches sit next to each other. It suits a fixed word list.

A **radix tree** (compressed trie) merges each chain of single-child nodes into one edge labeled with a substring. It saves nodes at the price of splitting edges during insertion.

## Common mistakes

- **Forgetting the end mark.** Then every prefix looks like a word.
- **Counting a word twice.** Check whether it exists before you increase the counts.
- **Deleting a shared node.** Removing `cart` must keep the path for `car`.
- **Sharing one children container** between nodes by mistake, such as a mutable default argument in Python.
- **Indexing an array with an unexpected character.** `c - 'a'` is out of range for uppercase letters or punctuation.

Test the empty string, a word that is a prefix of another, and a prefix that matches nothing.

## When to use it

Use a trie for autocomplete, spell checking, longest-prefix matching as in routing tables, and searches that can abandon a branch early.

Use a hash set when you only need exact lookup: it is simpler and usually smaller. Use a sorted array or a sorted map when prefix queries are occasional.
