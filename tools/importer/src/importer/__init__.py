"""Turns the pinned KodCode-V1 dataset into the community bank.

Everything in the dataset is untrusted. This package parses its code with ``ast`` and never imports, evaluates or runs
it. Reference solutions run only in the project's sandbox.
"""
