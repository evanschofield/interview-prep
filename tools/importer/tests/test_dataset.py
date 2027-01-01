import hashlib

import pytest

from importer import dataset


def test_files_are_hashed_each_time(monkeypatch, tmp_path):
    (tmp_path / "raw").mkdir()
    file = tmp_path / "raw" / "a.parquet"
    file.write_bytes(b"data")
    monkeypatch.setattr(dataset, "CACHE", tmp_path)
    monkeypatch.setattr(dataset, "SHARDS", {"data/a.parquet": hashlib.sha256(b"data").hexdigest()})
    assert dataset.download() == [file]
    file.write_bytes(b"changed")
    with pytest.raises(RuntimeError, match="wrong hash"):
        dataset.download()
    assert not file.exists()
