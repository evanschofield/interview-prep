"""Identifier conversion that matches internal/problem/names.go."""

import re

# Words that no parameter may have, because a language would rename it and the statement names it.
RESERVED = frozenset(
    [
        "and",
        "as",
        "assert",
        "async",
        "await",
        "break",
        "class",
        "continue",
        "def",
        "del",
        "elif",
        "else",
        "except",
        "finally",
        "for",
        "from",
        "global",
        "if",
        "import",
        "in",
        "is",
        "lambda",
        "nonlocal",
        "not",
        "or",
        "pass",
        "raise",
        "return",
        "try",
        "while",
        "with",
        "yield",
        "self",
        "abstract",
        "boolean",
        "byte",
        "case",
        "catch",
        "char",
        "const",
        "default",
        "do",
        "double",
        "enum",
        "extends",
        "final",
        "float",
        "goto",
        "implements",
        "instanceof",
        "int",
        "interface",
        "long",
        "native",
        "new",
        "package",
        "private",
        "protected",
        "public",
        "short",
        "static",
        "strictfp",
        "super",
        "switch",
        "synchronized",
        "this",
        "throw",
        "throws",
        "transient",
        "void",
        "volatile",
        "true",
        "false",
        "null",
        "notify",
        "wait",
        "auto",
        "bool",
        "compl",
        "concept",
        "constexpr",
        "decltype",
        "delete",
        "explicit",
        "export",
        "extern",
        "friend",
        "inline",
        "mutable",
        "namespace",
        "noexcept",
        "nullptr",
        "operator",
        "register",
        "requires",
        "signed",
        "sizeof",
        "struct",
        "template",
        "typedef",
        "typeid",
        "typename",
        "union",
        "unsigned",
        "using",
        "virtual",
        "arguments",
        "debugger",
        "eval",
        "function",
        "let",
        "typeof",
        "undefined",
        "var",
        "xor",
        "bitand",
        "bitor",
        "asm",
    ]
)


def camel_case(name: str) -> str | None:
    """Converts a snake_case or camelCase name. Returns None when a language couldn't use the result as it is."""
    parts = [p for p in name.split("_") if p]
    if not parts or name.startswith("_") or name.endswith("_"):
        return None
    result = parts[0][0].lower() + parts[0][1:] + "".join(p[0].upper() + p[1:] for p in parts[1:])
    if not re.fullmatch(r"[a-z][a-zA-Z0-9]*", result) or len(result) > 40 or result in RESERVED:
        return None
    return result


def snake_case(name: str) -> str:
    """Converts camelCase like snakeCase in names.go, so parseURL becomes parse_url."""
    out = []
    for i, c in enumerate(name):
        next_lower = i + 1 < len(name) and name[i + 1].islower()
        if c.isupper() and i > 0 and (not name[i - 1].isupper() or next_lower):
            out.append("_")
        out.append(c.lower())
    return "".join(out)


def round_trips(name: str) -> bool:
    """Reports whether Python code can keep a name that the other languages show in camelCase."""
    camel = camel_case(name)
    return camel is not None and snake_case(camel) == name


def words(name: str) -> list[str]:
    """Splits an identifier into lowercase words."""
    return snake_case(camel_case(name) or name).replace("_", " ").split()
