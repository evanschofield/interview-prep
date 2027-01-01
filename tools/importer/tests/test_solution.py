import pytest

from importer import solution as S
from importer.literals import Unsupported

TESTS = "from solution import f\ndef test_a():\n    assert f(1) == 1\n"


def test_methods_and_helpers():
    checked = S.check("def helper(x):\n    return x\n\ndef f(a: int) -> int:\n    return helper(a)\n", TESTS)
    code = S.rewrite(checked, [{"kind": "int"}], {"kind": "int"})
    assert "class Solution:" in code
    assert "    def f(self, a: int) -> int:" in code


def test_tests_without_an_import():
    assert S.check("def f(a):\n    return a\n", "def test_a():\n    assert f(1) == 1\n").main.name == "f"


def test_common_node_classes_get_the_names_of_the_driver():
    source = """class Node:
    def __init__(self, data):
        self.data = data
        self.next = None

def f(head):
    return head.data
"""
    code, tests, _ = S.normalize_nodes(source, "from solution import Node, f\n", "")
    assert "class ListNode" in code
    assert "head.val" in code
    assert "ListNode" in tests


@pytest.mark.parametrize(
    "source",
    [
        "import os\ndef f(a):\n    return os.system(a)\n",
        "import subprocess\ndef f(a):\n    return a\n",
        "def f(a):\n    return eval(a)\n",
        "def f(a):\n    return open(a).read()\n",
        "def f(a):\n    return a.__class__.__bases__\n",
        "import random\ndef f(a):\n    return random.random()\n",
        "def f(*a):\n    return a\n",
        "print('x')\ndef f(a):\n    return a\n",
        "class f:\n    pass\n",
        "def f(a:\n",
    ],
)
def test_unsafe_or_unclear_code_is_rejected(source):
    with pytest.raises(Unsupported):
        S.check(source, TESTS)
