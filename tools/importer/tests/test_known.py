import pytest

from importer import known


@pytest.mark.parametrize(
    "name", ["minimum_depth", "find_first_duplicate", "is_bst", "reverse_words_in_text", "generate_unique_subsets",
             "find_kth_smallest", "stutter_stack", "canFormByDeletion"]
)  # fmt: skip
def test_renamed_and_shortened_titles_are_known(name):
    assert known.is_known(name, [], "")


@pytest.mark.parametrize("name", ["custom_rank", "sum_unique_odds", "maximum_height_difference", "segment_array"])
def test_other_names_with_a_shared_word_are_not_known(name):
    assert known.is_known(name, [], "") is None


def test_tree_examples_are_known():
    assert known.copies_example([{"args": [[3, 9, 20, None, None, 15, 7]]}])
