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

The manager rejects a value outside these limits. It never accepts an image, command, mount or Docker option. Other statuses: `400` invalid request, `401` wrong token, `411` missing `Content-Length`, `429` too many waiting submissions. Lesson snippets use the same request with an empty `driver` and one empty input.

`GET /v1/ready` returns `200`, or `503` when Docker doesn't answer, applies no seccomp profile or lacks an image.

## Manager response

| Field | Type | Meaning |
|---|---|---|
| `status` | `ok`, `compile_error` or `internal_error` | Outcome of the whole request |
| `compile_output` | string | At most 64 KiB, with paths reduced to the file name |
| `tests[]` | array | In input order. Stops after the first limit violation or crash. The backend reports later tests as `not_run`. |
| `tests[].status` | `ok`, `runtime_error`, `time_limit_exceeded`, `memory_limit_exceeded` or `output_limit_exceeded` | |
| `tests[].output` | string | The encoded return value, only when `ok` |
| `tests[].stdout`, `tests[].stderr` | string | At most 64 KiB each |
| `tests[].stdout_truncated`, `tests[].stderr_truncated` | boolean | Whether text was cut |
| `tests[].time_ms` | number | Wall-clock time for the call, without process startup |

A test ends with `output_limit_exceeded` when it prints more than 4 MiB or returns more than 16 MiB. All results of a request together can have 24 MiB.

`accepted` and `wrong_answer` don't appear here because only the backend can decide them.

## Runner framing

The manager and the runner take turns:

1. The manager writes one JSON header line to the runner's stdin. It holds a 128-bit random nonce, the code, the limits and the length of each input.
2. The runner compiles the code and sends a `compiled` frame.
3. The manager lowers the container's memory limit from the compiler's to the problem's and pins the container to two CPUs. It then writes a start byte (`\n`) and the inputs without separators. No user code runs before the start byte.
4. The runner sends one `test` frame for each input that ran, and then `done`. A `failed` frame means that the runner itself failed.

The manager waits for each frame as long as the runner's own limits allow, plus 2 seconds. It then kills the container and reports the current test as `time_limit_exceeded`, or as `memory_limit_exceeded` if the kernel killed a process for using too much memory. A late `compiled` frame gives `compile_error`.

The runner writes frames to its own stdout:

```text
<nonce> <type> <payload-byte-length>\n<payload>\n
```

The manager discards the run and returns `internal_error` if a nonce is wrong or a frame is malformed.

The runner must do the following before it starts any user code:

1. Read the nonce from stdin. Never place it in an argument, environment variable or file.
2. Call `prctl(PR_SET_DUMPABLE, 0)`, so a program with the same user ID can't read its memory or open its descriptors through `/proc/1`.
3. Start the program with only descriptors 0 to 3 open.

The program runs all tests in one process after a single compile step. The driver writes one record per test to descriptor 3: `<index> <status> <time_us> <byte-length>\n<output>\n`. The runner enforces the time limit for each test and kills every process in the container on a violation.

A driver or the runner reports an uncaught error in stderr, as a block that starts with the byte `0x1E`. It holds the line in the user's code, the message and the trace.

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

`list<list<int>>` maps to `int[][]` in Java. Functions are methods of a class named `Solution` in Python, Java and C++, and exported top-level functions in JavaScript and TypeScript. Python names use `snake_case`; the other languages use `camelCase`. JavaScript starter code carries the types as JSDoc comments. A name that is reserved in a language gets a trailing underscore.

Java code gets `java.util`, `java.util.function` and `java.util.stream` imported on its first line, so line numbers don't change. C++ code gets the standard library headers. The Java stack has 32 MB.

## Default time multipliers

Four typical loops took 1.6 to 5.6 times as long as C++ in Java, 2.2 to 5.3 times in JavaScript and 8 to 60 times in Python. The factors are smaller on purpose, so that slow algorithms still fail. If the intended solution is too slow in one language, raise that problem's `time_multiplier`.

| Python | Java | C++ | JavaScript | TypeScript |
|---|---|---|---|---|
| 4 | 2 | 1 | 2 | 2 |
