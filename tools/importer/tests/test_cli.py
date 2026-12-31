"""Tests for the export that the solution check reads."""

import json

import yaml

from importer import cli


def test_the_export_keeps_small_numbers_as_numbers(tmp_path, monkeypatch):
    problem = {"comparator": {"kind": "float", "tolerance": 1e-06}, "tests": [{"args": ["1e-06", None, "é"]}]}
    bank = tmp_path / "bank"
    bank.mkdir()
    (bank / "a.json").write_text(json.dumps(problem), encoding="utf-8")
    monkeypatch.setattr(cli, "BANK", bank)
    cli._export(tmp_path / "out")
    assert yaml.safe_load((tmp_path / "out" / "a.yaml").read_text(encoding="utf-8")) == problem
