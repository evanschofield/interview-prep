---
id: lesson-099
slug: object-oriented-design
title: Object-oriented design
section: core-cs
order: 10
summary: Turn loose requirements into objects and functions, give each rule one owner, and absorb changes without a rewrite.
minutes: 8
has_code: true
related_lessons: [design-patterns, testing, problem-solving-method, concurrency]
related_problems: []
rapid_fire_topics: [object-oriented-design]
self_check:
  - question: When does a piece of behavior deserve a class instead of a function?
    answer: When there is state that must stay consistent across several operations, so that one owner can enforce the rule. A calculation from its arguments to a result can stay a function.
  - question: Why is a SealedFiring subclass whose add method always fails a poor design?
    answer: Code that accepts any Firing expects add to work when there is room. A subclass that breaks that promise violates the Liskov substitution principle. Make sealed a state of the one class instead.
  - question: The studio now has two kilns with different loading rules. What would you change first?
    answer: Ask what differs. A different capacity or peak temperature is just constructor data. A different rule for what fits can be passed in as a function or small interface, without a class hierarchy for kilns.
---

**Object-oriented design** divides a program into objects that each hold some state and the operations that protect it.

Interviewers give a vague system to see how you ask questions, name things, place rules and react when a requirement changes. They grade the reasoning more than the diagram.

## Intuition

A pottery studio shares one kiln among its users. They put pieces into the next **firing** (one heating of a loaded kiln) and pay by the shelf area that each piece takes.

Ask before you design. What limits a firing? Can a piece be refused? When can people still add? Who pays what? Suppose the answers are these:

1. The shelves hold a fixed area.
2. Each clay has a highest safe temperature. A piece whose clay can't take the firing's peak would melt.
3. After the kiln is sealed, nothing changes.
4. The price is 2 cents per square centimeter.

Three of these are rules that must never break, and all three concern one firing. So the firing owns them.

## How it works

### A method

1. **Collect the use cases:** add a piece, seal, charge.
2. **Write down the invariants**, the statements that must always be true.
3. **Give each invariant one owner.** Keep its data private and change it only through methods that check.
4. **Keep the rest simple:** plain records for data, functions for calculations.
5. **Walk through a use case** aloud, then ask what is likely to change.

```text
Firing                         Piece (plain data)
  peak temperature               owner, area, max temperature
  shelf capacity
  used area, sealed, pieces    price(piece, is_member)  (a function)
  add(piece), seal()
```

### Class or function

A class earns its cost when it has state with a rule, a lifecycle (open, then sealed), or several implementations that callers switch between. A function is enough when the result depends only on the arguments. The price here is such a function.

### The terms interviewers expect

- **Encapsulation:** outside code can't break the state, because it can reach it only through methods. TypeScript's `private` is checked only at compile time, while a `#` field is also private at run time.
- **Polymorphism:** one call works on different types, each with its own behavior. In C++, only a `virtual` function is chosen by the object's real type, and a non-virtual call follows the type of the pointer or reference.
- **Composition** builds an object from parts that it holds. **Inheritance** says that a subtype can stand in for its parent. Prefer composition when you only want to reuse code. A built-in class's other methods may skip the method that you override, as Python's `dict.update` skips your `__setitem__`.
- **SOLID** is five guidelines. Single responsibility: one reason to change. Open-closed: add behavior without editing tested code. Liskov substitution: a subtype keeps its parent's promises, so a `SealedFiring` subclass whose `add` always fails would break it. Interface segregation: don't force callers to depend on methods they don't use. Dependency inversion: depend on an interface that your code defines, not on a concrete detail. Use them to explain a choice, not as a checklist.

## Code

`add` returns a result from a fixed set, an enum or a union of literals, because a full shelf is an ordinary answer and not a failure of the program. The member discount rounds down to a whole cent. It compares `area` with the space left, not `used + area` with the capacity, so that a huge area can't overflow in Java or C++.

```python
from dataclasses import dataclass
from enum import Enum


class AddResult(Enum):
    ADDED = "added"
    SEALED = "sealed"
    BAD_SIZE = "bad size"
    WOULD_MELT = "clay would melt"
    NO_ROOM = "no room"


@dataclass(frozen=True)
class Piece:
    name: str
    owner: str
    area: int  # square centimeters, at least 1
    max_temp: int  # degrees Celsius that the clay survives


class Firing:
    def __init__(self, peak: int, capacity: int) -> None:
        """capacity is shelf area in square centimeters, at least 0."""
        self._peak = peak
        self._capacity = capacity
        self._used = 0
        self._sealed = False
        self._pieces: list[Piece] = []

    def add(self, piece: Piece) -> AddResult:
        if self._sealed:
            return AddResult.SEALED
        if not isinstance(piece.area, int) or piece.area < 1:
            return AddResult.BAD_SIZE
        if not piece.max_temp >= self._peak:  # also refuses NaN
            return AddResult.WOULD_MELT
        if piece.area > self._capacity - self._used:
            return AddResult.NO_ROOM
        self._used += piece.area
        self._pieces.append(piece)
        return AddResult.ADDED

    def seal(self) -> None:
        self._sealed = True

    def pieces(self) -> tuple[Piece, ...]:
        return tuple(self._pieces)


def price_cents(piece: Piece, member: bool) -> int:
    """For areas from 1 to 1,000,000. The discount rounds down."""
    full = piece.area * 2
    return full * 80 // 100 if member else full


firing = Firing(peak=1240, capacity=2000)
for piece in (
    Piece("mug", "Ada", 100, 1280),
    Piece("vase", "Ben", 1500, 1060),
    Piece("bowl", "Cy", 900, 1280),
    Piece("platter", "Di", 1200, 1280),
):
    print(f"{piece.name}: {firing.add(piece).value}")
firing.seal()
print(f"cup: {firing.add(Piece('cup', 'Ed', 80, 1280)).value}")
members = {"Ada"}
for piece in firing.pieces():
    print(f"{piece.owner} owes {price_cents(piece, piece.owner in members)}")
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.Set;

public class Main {
    // area: square centimeters, at least 1. maxTemp: degrees Celsius that the clay survives.
    record Piece(String name, String owner, int area, int maxTemp) {}

    enum AddResult {
        ADDED("added"), SEALED("sealed"), BAD_SIZE("bad size"), WOULD_MELT("clay would melt"), NO_ROOM("no room");

        final String text;

        AddResult(String text) {
            this.text = text;
        }
    }

    static final class Firing {
        private final int peak;
        private final int capacity;
        private int used = 0;
        private boolean sealed = false;
        private final List<Piece> pieces = new ArrayList<>();

        /** capacity is shelf area in square centimeters, at least 0. */
        Firing(int peak, int capacity) {
            this.peak = peak;
            this.capacity = capacity;
        }

        AddResult add(Piece piece) {
            if (sealed) return AddResult.SEALED;
            if (piece.area() < 1) return AddResult.BAD_SIZE;
            if (piece.maxTemp() < peak) return AddResult.WOULD_MELT;
            if (piece.area() > capacity - used) return AddResult.NO_ROOM;
            used += piece.area();
            pieces.add(piece);
            return AddResult.ADDED;
        }

        void seal() {
            sealed = true;
        }

        List<Piece> pieces() {
            return List.copyOf(pieces);
        }
    }

    /** For areas from 1 to 1,000,000. The discount rounds down. */
    static int priceCents(Piece piece, boolean member) {
        int full = piece.area() * 2;
        return member ? full * 80 / 100 : full;
    }

    public static void main(String[] args) {
        Firing firing = new Firing(1240, 2000);
        List<Piece> requests = List.of(
                new Piece("mug", "Ada", 100, 1280),
                new Piece("vase", "Ben", 1500, 1060),
                new Piece("bowl", "Cy", 900, 1280),
                new Piece("platter", "Di", 1200, 1280));
        for (Piece piece : requests) System.out.println(piece.name() + ": " + firing.add(piece).text);
        firing.seal();
        System.out.println("cup: " + firing.add(new Piece("cup", "Ed", 80, 1280)).text);
        Set<String> members = Set.of("Ada");
        for (Piece piece : firing.pieces()) {
            System.out.println(piece.owner() + " owes " + priceCents(piece, members.contains(piece.owner())));
        }
    }
}
```

```cpp
#include <iostream>
#include <set>
#include <string>
#include <vector>

struct Piece {
    std::string name;
    std::string owner;
    int area;      // square centimeters, at least 1
    int max_temp;  // degrees Celsius that the clay survives
};

enum class AddResult { added, sealed, bad_size, would_melt, no_room };

std::string text(AddResult result) {
    switch (result) {
        case AddResult::added: return "added";
        case AddResult::sealed: return "sealed";
        case AddResult::bad_size: return "bad size";
        case AddResult::would_melt: return "clay would melt";
        case AddResult::no_room: return "no room";
    }
    return "unknown";
}

class Firing {
public:
    // capacity is shelf area in square centimeters, at least 0.
    Firing(int peak, int capacity) : peak_(peak), capacity_(capacity) {}

    AddResult add(const Piece& piece) {
        if (sealed_) return AddResult::sealed;
        if (piece.area < 1) return AddResult::bad_size;
        if (piece.max_temp < peak_) return AddResult::would_melt;
        if (piece.area > capacity_ - used_) return AddResult::no_room;
        used_ += piece.area;
        pieces_.push_back(piece);
        return AddResult::added;
    }

    void seal() { sealed_ = true; }

    const std::vector<Piece>& pieces() const { return pieces_; }

private:
    int peak_;
    int capacity_;
    int used_ = 0;
    bool sealed_ = false;
    std::vector<Piece> pieces_;
};

// For areas from 1 to 1,000,000. The discount rounds down.
int price_cents(const Piece& piece, bool member) {
    const int full = piece.area * 2;
    return member ? full * 80 / 100 : full;
}

int main() {
    Firing firing(1240, 2000);
    const std::vector<Piece> requests{
        {"mug", "Ada", 100, 1280},
        {"vase", "Ben", 1500, 1060},
        {"bowl", "Cy", 900, 1280},
        {"platter", "Di", 1200, 1280},
    };
    for (const Piece& piece : requests) std::cout << piece.name << ": " << text(firing.add(piece)) << '\n';
    firing.seal();
    std::cout << "cup: " << text(firing.add({"cup", "Ed", 80, 1280})) << '\n';
    const std::set<std::string> members{"Ada"};
    for (const Piece& piece : firing.pieces()) {
        std::cout << piece.owner << " owes " << price_cents(piece, members.contains(piece.owner)) << '\n';
    }
}
```

```typescript
type Piece = Readonly<{
  name: string;
  owner: string;
  area: number; // square centimeters, a whole number, at least 1
  maxTemp: number; // degrees Celsius that the clay survives
}>;

type AddResult = "added" | "sealed" | "bad size" | "clay would melt" | "no room";

class Firing {
  #used = 0;
  #sealed = false;
  #pieces: Piece[] = [];
  readonly #peak: number;
  readonly #capacity: number;

  /** capacity is shelf area in square centimeters, at least 0. */
  constructor(peak: number, capacity: number) {
    this.#peak = peak;
    this.#capacity = capacity;
  }

  add(piece: Piece): AddResult {
    if (this.#sealed) return "sealed";
    // NaN and fractions would pass a plain "area < 1" test.
    if (!Number.isInteger(piece.area) || piece.area < 1) return "bad size";
    if (!(piece.maxTemp >= this.#peak)) return "clay would melt"; // also refuses NaN
    if (piece.area > this.#capacity - this.#used) return "no room";
    this.#used += piece.area;
    this.#pieces.push(Object.freeze({ ...piece })); // the caller's object may change later
    return "added";
  }

  seal(): void {
    this.#sealed = true;
  }

  pieces(): readonly Piece[] {
    return [...this.#pieces];
  }
}

/** For areas from 1 to 1,000,000. The discount rounds down. */
function priceCents(piece: Piece, member: boolean): number {
  const full = piece.area * 2;
  return member ? Math.floor((full * 80) / 100) : full;
}

const firing = new Firing(1240, 2000);
const requests: Piece[] = [
  { name: "mug", owner: "Ada", area: 100, maxTemp: 1280 },
  { name: "vase", owner: "Ben", area: 1500, maxTemp: 1060 },
  { name: "bowl", owner: "Cy", area: 900, maxTemp: 1280 },
  { name: "platter", owner: "Di", area: 1200, maxTemp: 1280 },
];
for (const piece of requests) console.log(`${piece.name}: ${firing.add(piece)}`);
firing.seal();
console.log(`cup: ${firing.add({ name: "cup", owner: "Ed", area: 80, maxTemp: 1280 })}`);
const members = new Set(["Ada"]);
for (const piece of firing.pieces()) {
  console.log(`${piece.owner} owes ${priceCents(piece, members.has(piece.owner))}`);
}
```

All four print:

```text
mug: added
vase: clay would melt
bowl: added
platter: no room
cup: sealed
Ada owes 160
Cy owes 1800
```

## Requirements that change

The interviewer now adds requirements, one at a time. For each, say what moves.

| Change | Response |
|---|---|
| "Members get 20% off" | Only the price function (shown above) |
| "A second, cooler kiln for first firings" | Another `Firing` with its own peak and capacity. No new class |
| "Glazed pieces need a gap around them" | Ask if the gap is just extra area. If so, count it against the shelf in `add`. If rules diverge further, pass the firing a function that says how much shelf a piece takes |
| "Prices differ by kiln and season" | Give the billing code a price function to call. Store the price charged, since rules change later |
| "Members can withdraw a piece" | A `remove` method that refuses when sealed and returns the area. Only the class that owns the invariant changes |
| "Two people add from their phones at once" | The check and the update must be atomic: a lock, or a transaction in the database. See [concurrency](/learn/concurrency) |

Don't build for changes that nobody has asked for. Say where they would go.

## Cost

`add` takes O(1) amortized time, since appending to the list is amortized constant. `pieces` copies n entries in Python, Java and TypeScript, which is O(n). The C++ version returns a read-only reference, which the next `add` can invalidate for held iterators.

The design cost is indirection. Each interface adds a name to learn and a jump to follow, so add one when a second implementation or a test needs it.

## Common mistakes

- **Naming classes before knowing the rules**, which gives a `KilnManager` that does everything.
- **Records with public setters and the rules elsewhere.** Then every caller must remember to check.
- **Returning the internal list**, so that a caller can append past capacity. A read-only view, such as Python's `types.MappingProxyType`, blocks writes through it but still shows the owner's later changes, unlike a copy.
- **A class hierarchy for data differences.** A hot kiln and a cool kiln differ in numbers, not in behavior.
- **Silence.** State each assumption as you make it.

## When to use it

Use objects where state and rules travel together and live a while. In a script, a data transformation or a single calculation, functions and plain records are clearer. All four languages here let you mix them.
