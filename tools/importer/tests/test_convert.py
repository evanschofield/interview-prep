"""Tests for the filters that compare tests with the constraints."""

import pytest

from importer import convert


def test_recognizes_statements_whose_inputs_start_at_one():
    for text in (
        "1 <= arr.length <= 100",
        "`1 ≤ n ≤ 10^5`",
        "The length of the list is between 1 and 100",
        "at least one item",
    ):
        assert convert._FROM_ONE.search(text), text
    assert not convert._FROM_ONE.search("a list of integers")
    assert convert._MENTIONS_EMPTY.search("If the list is empty, return 0.")
    assert not convert._MENTIONS_EMPTY.search("a list of 10 integers")


def test_compares_a_number_with_the_length_of_a_list():
    assert convert._UP_TO_LENGTH.findall("1 <= k <= arr.length") == [("k", "arr", "")]
    assert convert._UP_TO_LENGTH.findall("(1 ≤ `k` ≤ length of `nums`)") == [("k", "", "nums")]
    assert convert._is_longer(4, [1, 2, 3])
    assert not convert._is_longer(3, [1, 2, 3])
    assert not convert._is_longer(True, [])


def test_reads_a_minimum_length():
    assert convert._AT_LEAST.search("The length of the list `nums` is at least 2.")[1] == "2"
    assert convert._AT_LEAST.search("The list will contain at least two elements.")[1] == "two"
    assert not convert._AT_LEAST.search("Return `true` if at least two items are equal.")


def test_the_limit_of_a_length_does_not_hide_the_limit_on_the_next_line():
    assert ("k", "value", -26.0, 26.0) in convert.bounds("1 <= length of `s` <= 1000\n-26 <= `k` <= 26", ["s", "k"])


def test_recognizes_items_that_are_never_empty():
    for text in (
        "Each product will have at least one review.",
        "`1 <= length of each string in `strs` <= 100`",
        "1 ≤ the length of `names[i]` ≤ 10",
    ):
        assert convert._ITEMS_FROM_ONE.search(text), text
    assert not convert._ITEMS_FROM_ONE.search("Each list holds numbers.")
    assert convert._has_empty_item([["a", []]])
    assert convert._has_empty_item(["", "a"])
    assert not convert._has_empty_item([])


def test_hidden_tests_have_distinctive_ids():
    used = {"example-1"}
    assert convert._test_id("test_empty", "add_all", used) == "hidden-empty"
    assert convert._test_id("test_empty", "add_all", used) == "hidden-empty-2"
    assert convert._test_id("test_add_all", "add_all", used) == "hidden-case"
    assert len(convert._test_id("test_" + "word_" * 20, "add_all", used)) <= 36


@pytest.mark.parametrize("name", ["test_returns_true", "test_draw", "test_no_valid_result"])
def test_ids_do_not_name_the_result(name):
    assert convert._test_id(name, "f", set()) == "hidden-case"
