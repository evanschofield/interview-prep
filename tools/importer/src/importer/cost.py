"""Upper bounds as sums of products, such as n·log n + m."""

from fractions import Fraction

# A monomial maps a symbol to (power, power of its logarithm), stored as a sorted tuple. The empty one is 1.
Mono = tuple[tuple[str, Fraction, int], ...]


def _simplify(monos) -> frozenset[Mono]:
    monos = set(monos)
    return frozenset(m for m in monos if not any(o != m and _dominates(o, m) for o in monos))


def _dominates(a: Mono, b: Mono) -> bool:
    powers = {s: (p, q) for s, p, q in a}
    for s, p, q in b:
        pa, qa = powers.get(s, (Fraction(0), 0))
        # Any power of n grows faster than any logarithm of n.
        if pa < p or (pa == p and qa < q):
            return False
    return True


class Cost:
    """An immutable sum of monomials without constants."""

    __slots__ = ("monos",)

    def __init__(self, monos=((),)):
        self.monos = _simplify(monos)

    def __eq__(self, other):
        return isinstance(other, Cost) and self.monos == other.monos

    def __hash__(self):
        return hash(self.monos)

    def __add__(self, other: "Cost") -> "Cost":
        return Cost(self.monos | other.monos)

    def __mul__(self, other: "Cost") -> "Cost":
        return Cost(_times(a, b) for a in self.monos for b in other.monos)

    @property
    def constant(self) -> bool:
        """Whether the bound doesn't grow with the input."""
        return self.monos == frozenset([()])

    def log(self) -> "Cost":
        """The logarithm. The logarithm of a product is at most the sum of the logarithms."""
        out = set()
        for m in self.monos:
            for s, p, _ in m:
                if p > 0:
                    # log(2^n) is n.
                    out.add(((s[2:], Fraction(1), 0),) if s.startswith("2^") else ((s, Fraction(0), 1),))
        return Cost(out) if out else ONE

    def root(self) -> "Cost":
        """The square root."""
        return Cost(tuple((s, p / 2, q) for s, p, q in m if p) for m in self.monos)

    def symbols(self) -> set[str]:
        """The symbols that the bound uses."""
        return {s for m in self.monos for s, _, _ in m}

    def degree(self) -> Fraction:
        """The highest total power."""
        return max((sum((p for _, p, _ in m), Fraction(0)) for m in self.monos), default=Fraction(0))

    def show(self, names: dict[str, str], order: list[str]) -> str:
        """Renders the bound, with the symbols in a fixed order."""

        def rank(s):
            bare = s.removeprefix("2^").removesuffix("!")
            # Exponential factors come last, as in n * 2^n.
            return s != bare, order.index(bare) if bare in order else len(order)

        def factor(s, p, q):
            if s.startswith("2^"):
                base = f"2^{names[s[2:]]}"
            elif s.endswith("!"):
                base = f"{names[s[:-1]]}!"
            else:
                base = names[s]
            parts = []
            if p == Fraction(1, 2):
                parts.append(f"sqrt({base})")
            elif p == 1:
                parts.append(base)
            elif p.denominator == 2:
                parts += [base if p == Fraction(3, 2) else f"{base}^{int(p)}", f"sqrt({base})"]
            elif p:
                parts.append(f"{base}^{p}")
            if q:
                parts.append((f"log^{q} " if q > 1 else "log ") + base)
            return parts

        terms = []
        # The monomial itself decides ties. Without it, the order would change between runs, because a set has none.
        for m in sorted(self.monos, key=lambda m: (-sum(p for _, p, _ in m), [rank(s) for s, _, _ in m], m)):
            parts = [f for s, p, q in sorted(m, key=lambda x: rank(x[0])) for f in factor(s, p, q)]
            logs = [f for f in parts if f.startswith("log")]
            parts = [f for f in parts if not f.startswith("log")] + logs
            terms.append(" * ".join(parts[: len(parts) - len(logs)]) + ("".join(" " + x for x in logs)) or "1")
        return " + ".join(t.strip() for t in terms)


def _times(a: Mono, b: Mono) -> Mono:
    out = {s: [p, q] for s, p, q in a}
    for s, p, q in b:
        have = out.setdefault(s, [Fraction(0), 0])
        have[0] += p
        have[1] += q
    return tuple(sorted((s, p, q) for s, (p, q) in out.items()))


ONE = Cost()


def sym(name: str) -> Cost:
    """The bound that is one symbol."""
    return Cost([((name, Fraction(1), 0),)])
