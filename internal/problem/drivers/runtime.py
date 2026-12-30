# Generated test driver. Reads inputs from fd 0 and writes one record per test to fd 3.
import os
import sys
import time
import types

_write, _clock, _MemoryError = os.write, time.perf_counter_ns, MemoryError
_MAX_NODES = 2_000_000
_FILE = "solution.py"
#NODES#

class _Mismatch(Exception):
    pass


class _Reader:
    """Reads codec tokens. Inputs without strings are split once, which is much faster for long lists."""

    def __init__(self, data, has_strings):
        self.data, self.pos = data, 0
        self.tokens = None if has_strings else data.split(b" ")

    def token(self):
        start = self.pos
        if self.tokens is not None:
            self.pos = start + 1
            return self.tokens[start]
        end = self.data.find(b" ", start)
        if end < 0:
            end = len(self.data)
        self.pos = end + 1
        return self.data[start:end]

    def string(self):
        colon = self.data.index(b":", self.pos)
        start = colon + 1
        end = start + int(self.data[self.pos:colon])
        self.pos = end + 1
        return self.data[start:end].decode()

    def numbers(self, convert, count):
        if self.tokens is None:
            return [convert(self.token()) for _ in range(count)]
        start = self.pos
        self.pos = start + count
        return list(map(convert, self.tokens[start:self.pos]))


def _decode(t, r):
    kind = t[0]
    if kind == "int" or kind == "long":
        return int(r.token())
    if kind == "float":
        return float(r.token())
    if kind == "bool":
        return r.token() == b"1"
    if kind == "string":
        return r.string()
    if kind == "nullable":
        return _decode(t[1], r) if r.token() == b"1" else None
    if kind == "list":
        n, item = int(r.token()), t[1]
        if item[0] in ("int", "long"):
            return r.numbers(int, n)
        if item[0] == "float":
            return r.numbers(float, n)
        return [_decode(item, r) for _ in range(n)]
    if kind == "map":
        out = {}
        for _ in range(int(r.token())):
            key = _decode(t[1], r)
            out[key] = _decode(t[2], r)
        return out
    if kind == "graph":
        return [r.numbers(int, int(r.token())) for _ in range(int(r.token()))]
    if kind == "linked_list":
        head = tail = ListNode()
        for value in r.numbers(int, int(r.token())):
            tail.next = ListNode(value)
            tail = tail.next
        return head.next
    values = [int(r.token()) if r.token() == b"1" else None for _ in range(int(r.token()))]
    if not values:
        return None
    root = TreeNode(values[0])
    level, i = [root], 1
    for node in level:
        if i < len(values):
            if values[i] is not None:
                node.left = TreeNode(values[i])
                level.append(node.left)
            i += 1
        if i < len(values):
            if values[i] is not None:
                node.right = TreeNode(values[i])
                level.append(node.right)
            i += 1
    return root


def _name(t):
    kind = t[0]
    if kind == "list":
        return f"list[{_name(t[1])}]"
    if kind == "map":
        return f"dict[{_name(t[1])}, {_name(t[2])}]"
    if kind == "nullable":
        return _name(t[1]) + " | None"
    names = {"long": "int", "string": "str", "graph": "list[list[int]]"}
    return names.get(kind, {"linked_list": "ListNode | None", "binary_tree": "TreeNode | None"}.get(kind, kind))


def _mismatch(t, v):
    got = "None" if v is None else type(v).__name__
    raise _Mismatch(f"Expected a return value of type {_name(t)}, but got {got}.")


def _number(v):
    if isinstance(v, int):
        return str(int(v))
    if v != v:
        return "nan"
    return repr(float(v))


def _encode(t, v, out):
    kind = t[0]
    if kind == "int" or kind == "long" or kind == "float":
        if not isinstance(v, (int, float)):
            _mismatch(t, v)
        out.append(_number(v))
    elif kind == "bool":
        if not isinstance(v, bool) and not (isinstance(v, int) and v in (0, 1)):
            _mismatch(t, v)
        out.append("1" if v else "0")
    elif kind == "string":
        if not isinstance(v, str):
            _mismatch(t, v)
        text = v.encode("utf-8", "replace").decode()
        out.append(f"{len(text.encode())}:{text}")
    elif kind == "nullable":
        if v is None:
            out.append("0")
        else:
            out.append("1")
            _encode(t[1], v, out)
    elif kind == "list" or kind == "graph":
        if not isinstance(v, (list, tuple)):
            _mismatch(t, v)
        item = ("list", ("int",)) if kind == "graph" else t[1]
        out.append(str(len(v)))
        for x in v:
            _encode(item, x, out)
    elif kind == "map":
        if not isinstance(v, dict):
            _mismatch(t, v)
        out.append(str(len(v)))
        for key, value in v.items():
            _encode(t[1], key, out)
            _encode(t[2], value, out)
    elif kind == "linked_list":
        items = []
        while v is not None:
            if not hasattr(v, "val") or not hasattr(v, "next"):
                _mismatch(t, v)
            if len(items) >= _MAX_NODES:
                raise _Mismatch("The returned linked list has a cycle or is too long.")
            items.append(v.val)
            v = v.next
        _encode(("list", ("int",)), items, out)
    else:
        _encode(("list", ("nullable", ("int",))), _tree_values(t, v), out)


def _tree_values(t, root):
    values, level = [], [root]
    for node in level:
        if node is None:
            values.append(None)
            continue
        if not (hasattr(node, "val") and hasattr(node, "left") and hasattr(node, "right")):
            _mismatch(t, node)
        if len(level) > 2 * _MAX_NODES:
            raise _Mismatch("The returned tree has a cycle or is too large.")
        values.append(node.val)
        level.append(node.left)
        level.append(node.right)
    while values and values[-1] is None:
        values.pop()
    return values


def _send(index, status, micros, output):
    data = output.encode()
    data = f"{index} {status} {micros} {len(data)}\n".encode() + data + b"\n"
    view = memoryview(data)
    while view:
        view = view[_write(3, view):]


def _flush():
    for stream in {sys.stdout, sys.stderr, sys.__stdout__, sys.__stderr__}:
        try:
            stream.flush()
        except Exception:
            pass


def _report(error):
    """Writes the error to stderr as a block that the backend can parse, with frames from the user's file only."""
    line, frames = 0, []
    tb = error.__traceback__
    while tb is not None:
        if tb.tb_frame.f_code.co_filename == _FILE:
            line = tb.tb_lineno or line
            frames.append(f"{tb.tb_frame.f_code.co_name} (line {tb.tb_lineno})")
            if len(frames) > 40:
                del frames[10]
        tb = tb.tb_next
    if isinstance(error, SyntaxError) and error.filename == _FILE:
        line = error.lineno or 0
    if isinstance(error, _Mismatch):
        message = str(error)
    elif isinstance(error, SystemExit):
        message = "The program called exit() before returning a result."
    else:
        try:
            text = str(error)
        except Exception:
            text = ""
        message = type(error).__name__ + (": " + text if text else "")
    message = message[:2000].replace("\x1e", " ")
    trace = "\n".join("at " + f for f in reversed(frames))[:4000]
    text = f"\n\x1eerror {line}\n{message}\n\x1e\n{trace}\n"
    data = text.encode("utf-8", "replace")
    while data:
        data = data[_write(2, data):]


def _load():
    module = types.ModuleType("solution")
    module.__file__ = _FILE
#EXPORTS#
    sys.modules["solution"] = module
    with open(_FILE, encoding="utf-8") as f:
        code = compile(f.read(), _FILE, "exec", dont_inherit=True)
    exec(code, module.__dict__)
    return module


def _read_exactly(stream, count):
    data = stream.read(count)
    if len(data) != count:
        raise EOFError("test input ended early")
    return data


def _target(module, name):
    found = getattr(module, name, None)
    if found is None:
        raise _Mismatch(f"Your code must define a class named {name}.")
    return found


def _method(instance, owner, name):
    found = getattr(instance, name, None)
    if found is None:
        raise _Mismatch(f"The class {owner} must define a method named {name}.")
    return found


def _run_function(name, params, returns):
    def run(module, reader, out):
        method = _method(_target(module, "Solution")(), "Solution", name)
        args = [_decode(t, reader) for t in params]
        start = _clock()
        value = method(*args)
        spent = _clock() - start
        _encode(returns, value, out)
        return spent // 1000

    return run


def _run_class(name, params, methods):
    def run(module, reader, out):
        target = _target(module, name)
        args = [_decode(t, reader) for t in params]
        start = _clock()
        instance = target(*args)
        spent = _clock() - start
        for _ in range(int(reader.token())):
            method_name, method_params, returns = methods[int(reader.token())]
            method = _method(instance, name, method_name)
            args = [_decode(t, reader) for t in method_params]
            start = _clock()
            value = method(*args)
            spent += _clock() - start
            if returns is not None:
                _encode(returns, value, out)
        return spent // 1000

    return run


def _main():
    sys.setrecursionlimit(200_000)
    stream = sys.stdin.buffer
    module = load_error = None
    try:
        module = _load()
    except BaseException as e:
        load_error = e
    index = 0
    while True:
        header = stream.readline()
        if not header:
            break
        status, output, micros = "ok", "", 0
        try:
            reader = _Reader(_read_exactly(stream, int(header)), _HAS_STRINGS)
            if load_error is not None:
                raise load_error
            out = []
            micros = _run(module, reader, out)
            output = " ".join(out)
        except BaseException as e:
            status = "memory_limit_exceeded" if isinstance(e, _MemoryError) else "runtime_error"
            _report(e)
        _flush()
        _send(index, status, micros, output)
        index += 1


