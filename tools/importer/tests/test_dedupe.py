import pytest

from importer.dedupe import Index, code_key, sort_method


def problem(name, statement, tests):
    return {"title": name, "statement": statement, "tests": [{"args": a, "expected": e} for a, e in tests]}


FIRST = problem(
    "count_vowels",
    "Return how many vowels a sentence of the visitor book has.",
    [(["a long sentence"], 5), (["another sentence"], 6)],
)
CODE = "def f(a):\n    total = 0\n    for x in a:\n        total += x\n    return total\n"


@pytest.fixture
def index():
    out = Index()
    out.learn([FIRST["statement"], "Reverse the order of all trains.", "Find the oldest tree in the forest."])
    out.add("count_sentence_vowels", FIRST, CODE)
    return out


def test_same_name(index):
    other = problem("vowels", "Something else entirely about trains.", [])
    assert index.find("calculate_vowels_in_sentence", other, None) == "has the same name"


def test_same_code_with_other_names(index):
    other = problem("x", "Reverse the order of all trains.", [])
    renamed = CODE.replace("total", "s").replace("x", "item")
    assert code_key(renamed) == code_key(CODE)
    assert index.find("sum_trains", other, renamed) == "has the same solution"


def test_same_behavior(index):
    other = problem("x", "Reverse the order of all trains.", [(["a long sentence"], 5), (["another sentence"], 6)])
    assert index.find("reverse_trains", other, None) == "gives the same results"


def test_similar_text(index):
    other = problem("x", "How many vowels does a sentence in the book of visitors have?", [])
    assert index.find("tally", other, None) == "has a similar statement"


def test_different_problem(index):
    other = problem("x", "Find the oldest tree in the forest.", [(["pine", "oak tree"], 100)])
    assert index.find("oldest_tree", other, "def f(a):\n    return max(a)\n") is None


@pytest.mark.parametrize(
    ("name", "method"),
    [("shell_sort", "shell"), ("cocktailSort", "other"), ("sort_words", None), ("optimized_merge_sort", "merge")],
)
def test_sorting_methods(name, method):
    assert sort_method(name) == method
