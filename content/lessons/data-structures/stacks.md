---
id: lesson-012
slug: stacks
title: Stacks
section: data-structures
order: 5
summary: Take the newest item first, which fits nesting, undo and finding the next larger value in one pass.
minutes: 7
has_code: true
related_lessons: [arrays, queues, recursion, amortized-analysis]
related_problems: []
rapid_fire_topics: [stacks-and-queues]
self_check:
  - question: Why does a stack fit bracket matching better than a counter?
    answer: A counter can't tell which kind of bracket is open or in which order, so it accepts "[(])". A stack holds the open brackets, and each closing one must match the newest.
  - question: A monotonic stack loop has a while loop inside a for loop. Why is it O(n) and not O(n^2)?
    answer: Each index is pushed once and popped at most once, so the while loop runs at most n times over the whole input.
  - question: How can a stack report its minimum in constant time?
    answer: Store with each value the minimum of everything at or below it. The top then holds the current minimum, and popping restores the previous one. It costs O(n) extra space.
  - question: In what order do you take operands when you evaluate "8 2 -" with a stack?
    answer: Push 8, push 2, then on the minus pop the right operand (2) first and the left (8) second, and compute 8 - 2.
---

A **stack** is a collection where you add and remove at one end, the **top**. The last item in is the first out, called **LIFO**. Adding is **push**, removing is **pop**, and looking at the top without removing it is **peek**.

Interviewers ask about stacks for matching brackets, evaluating expressions, a stack that tracks its minimum, and finding the next larger element. They want you to notice that the newest unfinished thing is the one to handle next.

## Intuition

Undo in an editor works on the most recent change first. You can't sensibly undo the first change while later ones build on it. Nested things behave the same way: the bracket you opened last must close first.

## How it works

```text
push 3      push 7      push 5      pop -> 5

                        | 5 |  top
            | 7 |       | 7 |       | 7 |  top
| 3 |       | 3 |       | 3 |       | 3 |
```

A dynamic array gives you a stack: its end is the top. A linked list with operations at the head also works, with constant worst-case time and more memory per item.

| Language | Stack |
|---|---|
| Python | `list` with `append`, `pop` and `[-1]` |
| Java | `ArrayDeque` with `push`, `pop` and `peek`. The documentation of the older `Stack` class says to prefer a `Deque` |
| C++ | `std::stack`, an adapter over `std::deque` by default. `pop` returns nothing, so read `top` first |
| TypeScript | `Array` with `push`, `pop` and `at(-1)` |

The **call stack** that runs your functions is a stack too, which is why any recursion can become a loop with your own stack.

### Matching brackets

Push each opening bracket. For a closing bracket, pop and check that the two belong together. At the end the stack must be empty.

### Minimum in constant time

Push pairs of (value, smallest value so far). The top pair answers "what is the minimum now?" and a pop restores the earlier answer by itself.

### Monotonic stack

A **monotonic stack** keeps its contents in increasing or decreasing order. To find, for each element, the next larger one to its right, keep the indexes that still wait for an answer. A new value answers all waiting values smaller than itself, and those sit on top.

```text
values: 4  2  3  7  1

read 4: stack [4]
read 2: stack [4, 2]
read 3: 3 > 2, answer 2 with 3 -> stack [4, 3]
read 7: answers 3 and 4         -> stack [7]
read 1: stack [7, 1]
end:    7 and 1 have no larger value
```

The stack shows values for clarity. The code stores indexes, so it knows where to write each answer.

### Postfix expressions

In **postfix notation** the operator follows its operands: `8 2 - 3 *` means `(8 - 2) * 3`. Push numbers. On an operator, pop the right operand, then the left, and push the result. One stack evaluates it with no precedence rules.

## Code

The program checks brackets, finds next larger values (-1 if none) and runs a minimum stack.

```python
def balanced(text):
    pairs = {")": "(", "]": "[", "}": "{"}
    stack = []
    for c in text:
        if c in "([{":
            stack.append(c)
        elif c in pairs:
            if not stack or stack.pop() != pairs[c]:
                return False
    return not stack


def next_larger(values):
    result = [-1] * len(values)
    waiting = []
    for i, value in enumerate(values):
        while waiting and values[waiting[-1]] < value:
            result[waiting.pop()] = value
        waiting.append(i)
    return result


for text in ("f(x[2])", "a[(i])", "((n)"):
    print(text, "yes" if balanced(text) else "no")
print(*next_larger([4, 2, 3, 7, 1]))

stack = []
for value in (5, 3, 8, 1):
    stack.append((value, min(value, stack[-1][1]) if stack else value))
mins = []
while stack:
    mins.append(stack[-1][1])
    stack.pop()
print(*mins)
```

```java
import java.util.ArrayDeque;
import java.util.Arrays;
import java.util.StringJoiner;

public class Main {
    static boolean balanced(String text) {
        var stack = new ArrayDeque<Character>();
        for (char c : text.toCharArray()) {
            if (c == '(' || c == '[' || c == '{') {
                stack.push(c);
            } else if (c == ')' || c == ']' || c == '}') {
                char open = c == ')' ? '(' : c == ']' ? '[' : '{';
                if (stack.isEmpty() || stack.pop() != open) return false;
            }
        }
        return stack.isEmpty();
    }

    static int[] nextLarger(int[] values) {
        int[] result = new int[values.length];
        Arrays.fill(result, -1);
        var waiting = new ArrayDeque<Integer>();
        for (int i = 0; i < values.length; i++) {
            while (!waiting.isEmpty() && values[waiting.peek()] < values[i]) result[waiting.pop()] = values[i];
            waiting.push(i);
        }
        return result;
    }

    record Entry(int value, int min) {}

    public static void main(String[] args) {
        for (String text : new String[] {"f(x[2])", "a[(i])", "((n)"}) {
            System.out.println(text + " " + (balanced(text) ? "yes" : "no"));
        }
        var line = new StringJoiner(" ");
        for (int value : nextLarger(new int[] {4, 2, 3, 7, 1})) line.add(String.valueOf(value));
        System.out.println(line);

        var stack = new ArrayDeque<Entry>();
        for (int value : new int[] {5, 3, 8, 1}) {
            stack.push(new Entry(value, stack.isEmpty() ? value : Math.min(value, stack.peek().min())));
        }
        var mins = new StringJoiner(" ");
        while (!stack.isEmpty()) mins.add(String.valueOf(stack.pop().min()));
        System.out.println(mins);
    }
}
```

```cpp
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <stack>
#include <string>
#include <utility>
#include <vector>

bool balanced(const std::string& text) {
    std::stack<char> open;
    for (char c : text) {
        if (c == '(' || c == '[' || c == '{') {
            open.push(c);
        } else if (c == ')' || c == ']' || c == '}') {
            char expected = c == ')' ? '(' : c == ']' ? '[' : '{';
            if (open.empty() || open.top() != expected) return false;
            open.pop();
        }
    }
    return open.empty();
}

std::vector<int> next_larger(const std::vector<int>& values) {
    std::vector<int> result(values.size(), -1);
    std::stack<std::size_t> waiting;
    for (std::size_t i = 0; i < values.size(); ++i) {
        while (!waiting.empty() && values[waiting.top()] < values[i]) {
            result[waiting.top()] = values[i];
            waiting.pop();
        }
        waiting.push(i);
    }
    return result;
}

int main() {
    for (const std::string text : {"f(x[2])", "a[(i])", "((n)"}) {
        std::cout << text << " " << (balanced(text) ? "yes" : "no") << "\n";
    }
    auto larger = next_larger({4, 2, 3, 7, 1});
    for (std::size_t i = 0; i < larger.size(); ++i) std::cout << (i ? " " : "") << larger[i];
    std::cout << "\n";

    std::stack<std::pair<int, int>> stack;
    for (int value : {5, 3, 8, 1}) {
        stack.push({value, stack.empty() ? value : std::min(value, stack.top().second)});
    }
    for (bool first = true; !stack.empty(); first = false) {
        std::cout << (first ? "" : " ") << stack.top().second;
        stack.pop();
    }
    std::cout << "\n";
}
```

```typescript
function balanced(text: string): boolean {
  const pairs: Record<string, string> = { ")": "(", "]": "[", "}": "{" };
  const stack: string[] = [];
  for (const c of text) {
    if (c === "(" || c === "[" || c === "{") stack.push(c);
    else if (c in pairs && stack.pop() !== pairs[c]) return false;
  }
  return stack.length === 0;
}

function nextLarger(values: number[]): number[] {
  const result = new Array<number>(values.length).fill(-1);
  const waiting: number[] = [];
  values.forEach((value, i) => {
    while (waiting.length > 0 && values[waiting.at(-1)!] < value) result[waiting.pop()!] = value;
    waiting.push(i);
  });
  return result;
}

for (const text of ["f(x[2])", "a[(i])", "((n)"]) {
  console.log(`${text} ${balanced(text) ? "yes" : "no"}`);
}
console.log(nextLarger([4, 2, 3, 7, 1]).join(" "));

const stack: [value: number, min: number][] = [];
for (const value of [5, 3, 8, 1]) {
  stack.push([value, stack.length > 0 ? Math.min(value, stack.at(-1)![1]) : value]);
}
const mins: number[] = [];
while (stack.length > 0) mins.push(stack.pop()![1]);
console.log(mins.join(" "));
```

All four print:

```text
f(x[2]) yes
a[(i]) no
((n) no
7 3 7 -1 -1
1 3 3 5
```

## Complexity

| Operation | Array-backed stack | Linked stack |
|---|---|---|
| Push | O(1) amortized, O(n) when it resizes | O(1) |
| Pop and peek | O(1) (amortized for pop if the array shrinks) | O(1) |
| Search | O(n) | O(n) |

C++'s default `std::deque` doesn't copy all elements to grow, so its cost differs from a single array, but push at the end still takes constant time per element.

**Bracket matching** takes O(n) time and O(n) space, because a text of only opening brackets fills the stack.

**Next larger element** takes O(n) time. The inner loop looks expensive, but each index is pushed once and popped at most once. It uses O(n) space for the stack, and O(n) for the result.

**Minimum stack** gives push, pop, top and minimum in the same bounds as a plain stack, with O(n) extra space.

## Common mistakes

- **Popping an empty stack.** A closing bracket can come first. Check before you pop.
- **Forgetting the final check.** `((n)` has no mismatch, but it isn't balanced.
- **Swapping operands.** Subtraction and division care which value you popped first.
- **Choosing the wrong comparison.** In a monotonic stack, `<` or `<=` decides how equal values behave. Test a list with duplicates.
- **Keeping only one minimum variable.** If you store plain values, popping the minimum leaves you without the previous one.
- **Division rules.** Postfix problems often truncate toward zero, but Python's `//` rounds down, so `-7 // 2` is -4.

## When to use it

Use a stack when the most recent unfinished item must be handled first: nesting, backtracking, depth-first search, undo, or waiting for a later element to answer an earlier one.

Use a queue when the oldest item goes first, and a heap when priority decides. If you need items from both ends, use a deque.
