"""The table of second solutions."""

from collections.abc import Callable
from dataclasses import dataclass, field

from .inputs import Inputs


@dataclass(frozen=True)
class Second:
    """A second solution of a problem. It takes and returns values in the JSON form of the tests, or a dict for a map."""

    slug: str
    inputs: Callable[[Inputs], list]
    solve: Callable
    # Inputs that become tests: each one fails an error that was found, or a limit that no test reaches.
    extra: list = field(default_factory=list)
    # The most items of a large input. It is lower if one of the solutions is slow.
    big: int = 20_000


SECOND: dict[str, Second] = {}


def solves(slug: str, inputs: Callable[[Inputs], list], extra: list | None = None, big: int = 20_000):
    """Registers the decorated function as the second solution of the problem with this slug."""

    def register(solve):
        if slug in SECOND:
            raise ValueError(f"{slug} has two second solutions")
        SECOND[slug] = Second(slug, inputs, solve, extra or [], big)
        return solve

    return register
