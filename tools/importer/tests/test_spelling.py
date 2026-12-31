from importer.spelling import frequencies, odd_words


def test_words_that_no_other_question_has():
    known = frequencies(["Return the largest number.", "Return the largest nunmber.", "The number of trains."])
    assert odd_words("Return the largest nunmber.", known) == ["nunmber"]
    assert odd_words("Return the largest number.", known) == []


def test_code_and_names_do_not_count():
    known = frequencies(["Return the number."] * 2)
    assert odd_words('Return `zzyzxx` and "qwertz" for the well-knownish usr/binaries.', known) == []
