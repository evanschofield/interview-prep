"""Settings that decide which problems the import keeps. A change here changes the bank."""

from pathlib import Path

DATASET = "KodCode/KodCode-V1"
REVISION = "97d81f0695ddd7c5c02bfe16436db9a17a4a21e5"

# Only these files of the revision contain the two subsets. All 15 "train" files were inspected for this list. The
# "use_with_caution" split is a separate file that the importer never downloads.
SHARDS = {
    "data/train-00003-of-00015.parquet": "aadbbf5182fd77ca9256d778c368f801eabf9ab093935101362808a28c5a6a45",
    "data/train-00004-of-00015.parquet": "ffef5bb1949c1481d5e6f7fd7339b99610f8e459153a6824c37c9a23d2eeae3f",
    "data/train-00011-of-00015.parquet": "1eca0b968b4ce285d40da86dd4e7ccb0ac4c8bb92f8a9e1019ea1b36804a78a0",
    "data/train-00012-of-00015.parquet": "3dc3a7f5f118ff6082722582822ed7608c677926cbf6421af287d280b87ced16",
}
SUBSETS = ("Algorithm", "Data_Structure")

IMPORTER = Path(__file__).resolve().parents[2]
REPOSITORY = IMPORTER.parents[1]
CACHE = IMPORTER / ".cache"
BANK = REPOSITORY / "content" / "problems" / "community"
CORE = REPOSITORY / "content" / "problems" / "core"
REPORT = REPOSITORY / "docs" / "reference" / "import-report.md"

MIN_TESTS = 5
MAX_TESTS = 20
# The largest JSON form of one test, and of all tests of a problem.
MAX_TEST_BYTES = 4_000
MAX_TESTS_BYTES = 12_000

# Whether to leave out trivial exercises: easy list and string problems whose reference solution has at most
# TRIVIAL_LINES lines without its signature, and easy problems that only name a sorting method.
DROP_TRIVIAL = False
TRIVIAL_LINES = 8

# How many random inputs compare a reference solution with the second solution, and the largest JSON form of the one
# large test of a problem. A trivial exercise has one way to solve it, so its large test is smaller.
RANDOM_INPUTS = 200
LARGE_BYTES_MEDIUM = 120_000
LARGE_BYTES = 40_000
LARGE_BYTES_TRIVIAL = 12_000
