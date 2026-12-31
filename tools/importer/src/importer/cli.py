"""The command line of the importer."""

import argparse
import shutil
import sys
from pathlib import Path

from . import bank, pipeline, report, starters
from .config import BANK


def _export(folder: Path):
    """Copies the bank with the extension that check-solutions reads. JSON is valid YAML."""
    if folder.exists():
        shutil.rmtree(folder)
    folder.mkdir(parents=True)
    for file in sorted(BANK.glob("*.json")):
        shutil.copyfile(file, folder / f"{file.stem}.yaml")


def main():
    """Builds the community bank and its report."""
    parser = argparse.ArgumentParser(prog="importer", description=main.__doc__)
    parser.add_argument("-j", type=int, default=4, help="how many programs run at once in the sandbox")
    parser.add_argument("--export", type=Path, help="only copy the bank as YAML files to this folder")
    options = parser.parse_args()
    if options.export:
        _export(options.export)
        return
    found, rejected, counts = pipeline.candidates()
    chosen, later = pipeline.choose(found, options.j)
    problems = bank.write(chosen)
    compiled = starters.check(problems, options.j)
    size = sum(f.stat().st_size for f in BANK.glob("*.json"))
    report.write(problems, counts, rejected + later, compiled, size)
    print(f"{len(problems)} problems, {size / 1e6:.1f} MB")
    failed = {language: c["compile_error"] for language, c in compiled[1].items() if c["compile_error"]}
    if failed:
        sys.exit(f"starter code doesn't compile: {failed}")
