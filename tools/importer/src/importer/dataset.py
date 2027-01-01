"""Downloads the pinned files and extracts the rows of the two subsets."""

import hashlib
import json
import urllib.request
from pathlib import Path

import pyarrow.compute as pc
import pyarrow.parquet as pq

from .config import CACHE, DATASET, REVISION, SHARDS, SUBSETS

COLUMNS = [
    "subset", "style", "question_id", "question", "solution", "test", "gpt_pass_percentage", "gpt_difficulty",
    "benchmark_similarity",
]  # fmt: skip


def _digest(file: Path) -> str:
    with file.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def download() -> list[Path]:
    """Downloads each missing file and checks the hashes of all files."""
    folder = CACHE / "raw"
    folder.mkdir(parents=True, exist_ok=True)
    files = []
    for path, expected in SHARDS.items():
        target = folder / Path(path).name
        if not target.exists():
            print("downloading", path, flush=True)
            url = f"https://huggingface.co/datasets/{DATASET}/resolve/{REVISION}/{path}"
            partial = target.with_suffix(".part")
            urllib.request.urlretrieve(url, partial)
            partial.replace(target)
        # The file is hashed each time, because it could have changed since the download.
        if _digest(target) != expected:
            target.unlink()
            raise RuntimeError(f"{path} has the wrong hash. It was deleted, so run the import again.")
        files.append(target)
    return files


def rows() -> tuple[list[dict], dict[str, int]]:
    """Returns the rows of both subsets in the order of their IDs, and how many rows each filter left."""
    cached = CACHE / "rows.jsonl"
    counts_file = CACHE / "rows.counts.json"
    signature = json.dumps([SHARDS, SUBSETS, COLUMNS])
    if cached.exists() and counts_file.exists():
        saved = json.loads(counts_file.read_text())
        # The hash belongs to the rows that were read from files with the right hashes.
        if saved.pop("signature") == signature and saved.pop("rows_hash", None) == _digest(cached):
            with cached.open(encoding="utf-8") as f:
                return [json.loads(line) for line in f], saved
    counts = {"files": 0, "subsets": 0, "instruct": 0}
    out = []
    for file in download():
        table = pq.read_table(file, columns=COLUMNS)
        counts["files"] += table.num_rows
        table = table.filter(pc.is_in(table["subset"], value_set=pc.cast(list(SUBSETS), "string")))
        counts["subsets"] += table.num_rows
        # The "complete" rows repeat the same questions as docstrings.
        out += [r for r in table.to_pylist() if r["style"] == "instruct"]
    counts["instruct"] = len(out)
    out.sort(key=lambda r: (r["subset"], int(r["question_id"].split("_")[-2])))
    with cached.open("w", encoding="utf-8", newline="\n") as f:
        f.writelines(json.dumps(r, ensure_ascii=False) + "\n" for r in out)
    counts_file.write_text(json.dumps(counts | {"signature": signature, "rows_hash": _digest(cached)}))
    return out, counts
