import pytest

from importer import values as T

INT, STRING = {"kind": "int"}, {"kind": "string"}


def many(of):
    return {"kind": "list", "of": of}


def infer(values, declared=None):
    return T.infer(values, declared or T.annotation(None))


@pytest.mark.parametrize(
    ("values", "expected"),
    [
        ([1, 2], INT),
        ([1, 2**40], {"kind": "long"}),
        ([1, 2.5], {"kind": "float"}),
        ([True, False], {"kind": "bool"}),
        ([[], [1]], many(INT)),
        ([[(1, 2)], []], many(many(INT))),
        ([{"a": 1}, {}], {"kind": "map", "key": STRING, "value": INT}),
        ([None, 3], {"kind": "nullable", "of": INT}),
    ],
)
def test_inferred_types(values, expected):
    assert infer(values) == expected


@pytest.mark.parametrize("values", [[1, "a"], [[1, "a"]], [True, 1], [[], []], [2**70], [{1, 2}], [{1.5: 1}]])
def test_ambiguous_values_are_rejected(values):
    with pytest.raises(T.Ambiguous):
        infer(values)


def test_json_form():
    assert T.to_json((1, 2), many(INT)) == [1, 2]
    assert T.to_json({"b": 1}, {"kind": "map", "key": STRING, "value": INT}) == [["b", 1]]
    assert T.to_json(2**60, {"kind": "long"}) == str(2**60)
