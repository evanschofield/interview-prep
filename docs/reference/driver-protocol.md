# Driver protocol

This page defines how the backend, `sandbox-manager` and the in-container runner exchange code, inputs and results. Protocol version: **1**.

## Roles

```mermaid
flowchart LR
  B[Backend] -- "HTTP + token, internal network" --> M[sandbox-manager]
  M -- "stdin / stdout" --> R[runner, PID 1]
  R -- "fd 0 input, fd 3 results, fd 1 and 2 user output" --> U[user program + generated driver]
```

- **Backend** generates the driver from the problem signature, encodes inputs, and compares outputs.
- **`sandbox-manager`** creates and destroys containers. It doesn't parse programs or results beyond framing and size limits.
- **runner** is a small static Go binary in every image. It compiles the code, starts the program, enforces limits and reports.

**Expected outputs never enter the container.** The backend compares results outside it. A program that forges its result channel can therefore only submit a wrong answer.

## Manager request

`POST /v1/execute` with `Authorization: Bearer <token>`. Unknown fields are rejected.

| Field | Type | Limit |
|---|---|---|
| `language` | `python`, `java`, `cpp`, `javascript` or `typescript` | |
| `source` | string, the user's code | 64 KiB |
| `driver` | string, the generated driver | 256 KiB |
| `inputs` | array of encoded test inputs | 200 items, 16 MiB total |
| `limits.time_ms` | integer, per test, multiplier already applied | 100 to 60000 |
| `limits.memory_mb` | integer | 64 to 1024 |

The manager rejects a value outside these limits. It never accepts an image, command, mount or Docker option. Lesson snippets use the same request with an empty `driver` and one empty input.

## Manager response

| Field | Type | Meaning |
|---|---|---|
| `status` | `ok`, `compile_error` or `internal_error` | Outcome of the whole request |
| `compile_output` | string | At most 64 KiB, with paths reduced to the file name |
| `tests[]` | array | In input order. Stops after the first limit violation. |
| `tests[].status` | `ok`, `runtime_error`, `time_limit_exceeded`, `memory_limit_exceeded` or `output_limit_exceeded` | |
| `tests[].output` | string | The encoded return value, only when `ok` |
| `tests[].stdout`, `tests[].stderr` | string | At most 64 KiB each, with a `truncated` flag |
| `tests[].time_ms` | number | Wall-clock time for the call, without process startup |

`accepted` and `wrong_answer` don't appear here because only the backend can decide them.

## Runner framing

The manager writes one JSON header line to the runner's stdin, followed by the inputs. The header holds a 128-bit random nonce. The runner writes frames to its own stdout:

```text
<nonce> <type> <payload-byte-length>\n<payload>\n
```

The manager discards the run and returns `internal_error` if a nonce is wrong or a frame is malformed.

The runner must do the following before it starts any user code:

1. Read the nonce from stdin. Never place it in an argument, environment variable or file.
2. Call `prctl(PR_SET_DUMPABLE, 0)`, so a program with the same user ID can't read its memory or open its descriptors through `/proc/1`.
3. Start the program with only descriptors 0 to 3 open.

The program runs all tests in one process after a single compile step. The driver writes one record per test to descriptor 3: `<index> <status> <time_us> <byte-length>\n<output>\n`. The runner enforces the time limit for each test and kills the whole process group on a violation.

## Value codec

Drivers read inputs and write outputs as space-separated tokens. No language needs a JSON library.

| Type | Encoding | Example |
|---|---|---|
| `int`, `long` | Decimal | `-12` |
| `float` | Shortest decimal that round-trips; `nan`, `inf`, `-inf` | `0.5` |
| `bool` | `0` or `1` | `1` |
| `string` | UTF-8 byte length, colon, raw bytes. Always read by length, because the bytes can contain spaces and newlines. | `5:he lo` |
| `list` | Count, then items | `3 1 2 3` |
| `map` | Count, then key and value pairs | `1 2:ab 7` |
| `nullable` | `0`, or `1` and then the value | `1 42` |
| `linked_list` | Same as a list of `int` | `2 4 5` |
| `binary_tree` | Same as a list of nullable `int`, in level order, without trailing nulls | `3 1 1 0 1 3` |
| `graph` | Same as a list of lists of `int`; item *i* holds the neighbors of node *i* | `2 1 1 1 0` |

A function input is its arguments in order. A class input is the constructor arguments, the call count, and then the method index and arguments of each call. A class output is the return value of each non-void call, in order.

## JSON encoding in problem files

| Type | JSON |
|---|---|
| `int` | Number from -2^31 to 2^31-1 |
| `long` | Number, or a decimal string when the magnitude is above 2^53-1 |
| `map` | Array of `[key, value]` pairs with unique keys |
| `nullable` | `null` or the value |
| `linked_list`, `binary_tree`, `graph` | Arrays, as in the codec |

## Language mapping

| Type | Python | Java | C++ | TypeScript |
|---|---|---|---|---|
| `int` | `int` | `int` | `int` | `number` |
| `long` | `int` | `long` | `long long` | `bigint` |
| `float` | `float` | `double` | `double` | `number` |
| `bool` | `bool` | `boolean` | `bool` | `boolean` |
| `string` | `str` | `String` | `std::string` | `string` |
| `list<int>` | `list[int]` | `int[]` | `std::vector<int>` | `number[]` |
| `list<T>` | `list[T]` | `List<T>`, or a primitive array for `long`, `float` and `bool` | `std::vector<T>` | `T[]` |
| `map<K,V>` | `dict[K, V]` | `Map<K, V>` | `std::unordered_map<K, V>` | `Map<K, V>` |
| `nullable<T>` | `T \| None` | Boxed `T` | `std::optional<T>` | `T \| null` |
| `linked_list` | `ListNode \| None` | `ListNode` | `ListNode*` | `ListNode \| null` |
| `binary_tree` | `TreeNode \| None` | `TreeNode` | `TreeNode*` | `TreeNode \| null` |
| `graph` | `list[list[int]]` | `int[][]` | `std::vector<std::vector<int>>` | `number[][]` |

`list<list<int>>` maps to `int[][]` in Java. Functions are methods of a class named `Solution` in Python, Java and C++, and exported top-level functions in JavaScript and TypeScript. Python names use `snake_case`; the other languages use `camelCase`. JavaScript starter code carries the types as JSDoc comments.

## Default time multipliers

These are starting values. The `sandbox-engineer` agent calibrates them in Phase 1.

| Python | Java | C++ | JavaScript | TypeScript |
|---|---|---|---|---|
| 4 | 2 | 1 | 2 | 2 |
