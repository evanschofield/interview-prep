"""Reports a syntax error in a file as "<file>:<line>:<column>: error: <message>"."""

import sys

path = sys.argv[1]
try:
    with open(path, encoding="utf-8") as f:
        compile(f.read(), path, "exec", dont_inherit=True)
except SyntaxError as e:
    print(f"{path}:{e.lineno or 0}:{e.offset or 0}: error: {type(e).__name__}: {e.msg}", file=sys.stderr)
    sys.exit(1)
except ValueError as e:
    print(f"{path}:0:0: error: {e}", file=sys.stderr)
    sys.exit(1)
