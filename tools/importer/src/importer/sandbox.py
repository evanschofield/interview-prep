"""Runs reference solutions and starter code in the project's sandbox. Nothing of the dataset runs on the host."""

import json
import os
import re
import subprocess
import threading
from collections.abc import Callable, Iterable

from .config import IMPORTER, REPOSITORY


class SandboxError(RuntimeError):
    """The sandbox can't be reached or broke down."""


def run(jobs: Iterable[dict], parallel: int, on_result: Callable[[dict], None]):
    """Sends jobs to sandboxrun and calls ``on_result`` for each finished one."""
    if "SANDBOX_URL" not in os.environ or "SANDBOX_TOKEN" not in os.environ:
        raise SandboxError('no sandbox. Run: eval "$(bash sandbox/dev.sh up 8120 importer)"')
    binary = IMPORTER / ".cache" / "sandboxrun.exe"
    build = ["go", "build", "-o", str(binary), "./tools/importer/sandboxrun"]
    subprocess.run(build, cwd=REPOSITORY, check=True)  # noqa: S603
    process = subprocess.Popen(  # noqa: S603
        [str(binary), "-j", str(parallel)], stdin=subprocess.PIPE, stdout=subprocess.PIPE, encoding="utf-8"
    )

    def feed():
        try:
            with process.stdin as pipe:
                for job in jobs:
                    pipe.write(json.dumps(job, ensure_ascii=False) + "\n")
        except (BrokenPipeError, OSError):
            pass  # The exit code below reports why the program stopped.

    feeder = threading.Thread(target=feed, daemon=True)
    feeder.start()
    for line in process.stdout:
        on_result(json.loads(line))
    if process.wait() != 0:
        raise SandboxError("sandboxrun failed")


def job(key: str, problem: dict, language: str = "python", starter: bool = False) -> dict:
    """Describes one run. The expected values stay here."""
    tests = [{"id": str(i), "args": t["args"]} for i, t in enumerate(problem["tests"])]
    return {
        "key": key,
        "language": language,
        "source": problem["solutions"][0]["code"]["python"] if language == "python" and not starter else "",
        "starter": starter,
        "signature": problem["signature"],
        "tests": tests[:1] if starter else tests,
        "time_ms": problem["limits"]["time_ms"] * {"python": 4, "cpp": 1}.get(language, 2),
        "memory_mb": problem["limits"]["memory_mb"],
    }


def normalize(value, t: dict):
    """Brings expected and actual values to one form: numbers as numbers, and maps without an order."""
    kind = t["kind"]
    if value is None:
        return None
    if kind == "nullable":
        return normalize(value, t["of"])
    if kind == "long" and isinstance(value, str):
        return int(value)
    if kind == "list":
        return [normalize(v, t["of"]) for v in value]
    if kind == "map":
        pairs = [[normalize(k, t["key"]), normalize(v, t["value"])] for k, v in value]
        return sorted(pairs, key=lambda p: json.dumps(p[0]))
    return value


def matches(expected, actual, returns: dict, comparator: dict) -> bool:
    """Compares like the backend's judge. The final check of the bank uses the real one."""
    a, b = normalize(expected, returns), normalize(actual, returns)
    if comparator["kind"] == "unordered":
        return _unordered(a, comparator["depth"]) == _unordered(b, comparator["depth"])
    if comparator["kind"] == "float":
        return _near(a, b, comparator["tolerance"])
    return json.dumps(_plain(a)) == json.dumps(_plain(b))


def _plain(v):
    if isinstance(v, list):
        return [_plain(x) for x in v]
    return int(v) if isinstance(v, float) and v.is_integer() else v


def _unordered(v, depth: int) -> str:
    if isinstance(v, list) and depth > 0:
        return "[" + ",".join(sorted(_unordered(x, depth - 1) for x in v)) + "]"
    return json.dumps(_plain(v))


def _near(a, b, tolerance: float) -> bool:
    if isinstance(a, list):
        return (
            isinstance(b, list) and len(a) == len(b) and all(_near(x, y, tolerance) for x, y in zip(a, b, strict=True))
        )
    if isinstance(a, (int, float)) and not isinstance(a, bool) and isinstance(b, (int, float)):
        return abs(a - b) <= max(tolerance, tolerance * abs(a))
    return a == b


def verdict(problem: dict, result: dict) -> str:
    """Returns "ok", or why the reference solution fails."""
    if result["status"] == "compile_error":
        return "doesn't compile"
    if result["status"] != "ok":
        return {
            "runtime_error": "fails with an error",
            "time_limit_exceeded": "is too slow",
            "memory_limit_exceeded": "needs too much memory",
        }.get(result["status"], "returns a value of another type")
    outputs = result.get("outputs", [])
    if len(outputs) != len(problem["tests"]):
        return "stops early"
    returns, comparator = problem["signature"]["returns"], problem["comparator"]
    for t, actual in zip(problem["tests"], outputs, strict=True):
        if not matches(t["expected"], actual, returns, comparator):
            return "disagrees with an example of the statement" if _from_statement(t["id"]) else "gives a wrong result"
    limit = problem["limits"]["time_ms"] * 4 / 3
    return "ok" if result["max_ms"] < limit else "is too slow"


def _from_statement(test_id: str) -> bool:
    return bool(re.fullmatch(r"(example|hidden-statement)(-\d+)?", test_id))
