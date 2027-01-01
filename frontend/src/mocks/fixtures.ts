import type { Schemas } from "../api/client";

const NOW = Date.UTC(2027, 0, 4, 9, 0, 0);

export const health: Schemas["Health"] = {
  version: "0.0.0-mock",
  product_name: "Interview prep",
  sandbox: "ready",
  tutor: "ready",
};

export const settings: Schemas["Settings"] = {
  default_language: "python",
  editor_font_size: 14,
  vim_mode: false,
  show_timer: false,
  tutor_enabled: true,
  tutor_tier: "12gb",
  tutor_idle_minutes: 15,
  tutor_endpoint: null,
};

export const problems: Schemas["ProblemSummary"][] = [
  {
    slug: "shortest-return",
    title: "Shortest return",
    difficulty: "easy",
    topics: ["arrays-hashing"],
    bank: "core",
    status: "attempted",
    solutions_viewed: false,
  },
  {
    slug: "larger-than-parent",
    title: "Larger than parent",
    difficulty: "medium",
    topics: ["trees"],
    bank: "core",
    status: "not_started",
    solutions_viewed: false,
  },
  {
    slug: "seat-holds",
    title: "Seat holds",
    difficulty: "medium",
    topics: ["class-design", "arrays-hashing"],
    bank: "core",
    status: "solved",
    solutions_viewed: true,
  },
  {
    slug: "longest-steady-run",
    title: "Longest steady run",
    difficulty: "easy",
    topics: ["sliding-window", "arrays-hashing"],
    bank: "community",
    status: "not_started",
    solutions_viewed: false,
  },
  {
    slug: "count-stair-routes",
    title: "Count stair routes",
    difficulty: "medium",
    topics: ["dp-1d", "math-geometry"],
    bank: "community",
    status: "attempted",
    solutions_viewed: true,
  },
];

export const problem: Schemas["Problem"] = {
  slug: "shortest-return",
  title: "Shortest return",
  difficulty: "easy",
  topics: ["arrays-hashing"],
  bank: "core",
  status: "attempted",
  solutions_viewed: false,
  statement:
    "A toll gate records the plate of every vehicle that passes, in order. The operator wants to know how quickly any vehicle has come back.\n\nYou are given `plates`, the recorded plates. When the same plate appears at positions `i` and `j`, with `i < j`, its *return distance* is `j - i`.\n\nReturn the smallest return distance in the record. If no plate appears twice, return `-1`.",
  examples: [
    {
      test_id: "two-plates-return",
      input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
      output: "1",
      explanation: "`LM2` returns after 1 position.",
    },
    {
      test_id: "no-returns",
      input: 'plates = ["A1", "B2", "C3"]',
      output: "-1",
      explanation: "Every plate is different.",
    },
  ],
  constraints: [
    "`1 <= plates.length <= 100001`",
    "Each plate has 1 to 10 characters, all uppercase letters or digits.",
  ],
  params: [{ name: "plates", type_label: "list of strings" }],
  starter_code: {
    python: "class Solution:\n    def shortest_return(self, plates: list[str]) -> int:\n        ",
    java: "class Solution {\n    public int shortestReturn(List<String> plates) {\n        \n    }\n}\n",
    cpp: "class Solution {\npublic:\n    int shortestReturn(std::vector<std::string>& plates) {\n        \n    }\n};\n",
    javascript:
      "/**\n * @param {string[]} plates\n * @returns {number}\n */\nexport function shortestReturn(plates) {\n  \n}\n",
    typescript: "export function shortestReturn(plates: string[]): number {\n  \n}\n",
  },
  drafts: {},
  solution_languages: ["python", "java", "cpp", "javascript", "typescript"],
  hint_level: 0,
};

/** A class-design problem. It has no parameters, and its input is a list of calls. */
export const classProblem: Schemas["Problem"] = {
  slug: "seat-holds",
  title: "Seat holds",
  difficulty: "medium",
  topics: ["class-design", "arrays-hashing"],
  bank: "core",
  status: "solved",
  solutions_viewed: true,
  statement:
    "A theater lets a visitor hold a seat for a short time while they pay. Design the class `SeatHolds` that tracks these holds.\n\n- `SeatHolds(seatCount, holdSeconds)` creates a theater with seats `0` to `seatCount - 1`, none of them held.\n- `hold(seat, time)` holds the seat and returns `true`. If the seat is already held at `time`, it changes nothing and returns `false`.\n- `release(seat, time)` ends the hold and returns `true`. If the seat is not held at `time`, it returns `false`.\n- `heldCount(time)` returns the number of seats held at `time`.\n\nA hold made at time `t` covers every moment from `t` up to, but not including, `t + holdSeconds`.",
  examples: [
    {
      test_id: "hold-and-expire",
      input: "SeatHolds(2, 10)\nhold(0, 1)\nhold(0, 5)\nheldCount(10)\nheldCount(11)",
      output: "true\nfalse\n1\n0",
      explanation: "Seat 0 is held from 1 up to, but not including, 11.",
    },
  ],
  constraints: ["`1 <= seatCount <= 1000`", "At most 1000 calls are made."],
  params: [],
  starter_code: {
    python:
      "class SeatHolds:\n    def __init__(self, seat_count: int, hold_seconds: int):\n        \n\n    def hold(self, seat: int, time: int) -> bool:\n        \n\n    def release(self, seat: int, time: int) -> bool:\n        \n\n    def held_count(self, time: int) -> int:\n        \n",
    java: "class SeatHolds {\n    public SeatHolds(int seatCount, int holdSeconds) {\n        \n    }\n}\n",
    cpp: "class SeatHolds {\npublic:\n    SeatHolds(int seatCount, int holdSeconds) {\n        \n    }\n};\n",
    javascript:
      "export class SeatHolds {\n  /**\n   * @param {number} seatCount\n   * @param {number} holdSeconds\n   */\n  constructor(seatCount, holdSeconds) {\n    \n  }\n}\n",
    typescript:
      "export class SeatHolds {\n  constructor(seatCount: number, holdSeconds: number) {\n    \n  }\n}\n",
  },
  drafts: {},
  solution_languages: ["python", "java", "cpp", "javascript", "typescript"],
  hint_level: 0,
};

export const passed: Schemas["RunResult"] = {
  verdict: "accepted",
  passed_count: 2,
  total_count: 2,
  tests: [
    {
      id: "two-plates-return",
      kind: "sample",
      verdict: "accepted",
      time_ms: 0.4,
      input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
      expected: "1",
      actual: "1",
      stdout: "",
    },
    {
      id: "no-returns",
      kind: "sample",
      verdict: "accepted",
      time_ms: 0.2,
      input: 'plates = ["A1", "B2", "C3"]',
      expected: "-1",
      actual: "-1",
      stdout: "",
    },
  ],
};

/** One result per failure kind, so the results panel can be built against all of them. */
export const failures: Record<Exclude<Schemas["Verdict"], "accepted">, Schemas["RunResult"]> = {
  wrong_answer: {
    verdict: "wrong_answer",
    passed_count: 1,
    total_count: 2,
    tests: [
      {
        id: "two-plates-return",
        kind: "sample",
        verdict: "wrong_answer",
        time_ms: 0.4,
        input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
        expected: "1",
        actual: "2",
        stdout: "checking KX1\n",
      },
      {
        id: "no-returns",
        kind: "sample",
        verdict: "accepted",
        time_ms: 0.2,
        input: 'plates = ["A1", "B2", "C3"]',
        expected: "-1",
        actual: "-1",
        stdout: "",
      },
    ],
  },
  compile_error: {
    verdict: "compile_error",
    passed_count: 0,
    total_count: 2,
    diagnostics: [{ line: 3, column: 9, message: "expected ';' before 'return'" }],
    tests: [],
  },
  runtime_error: {
    verdict: "runtime_error",
    passed_count: 0,
    total_count: 2,
    tests: [
      {
        id: "two-plates-return",
        kind: "sample",
        verdict: "runtime_error",
        input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
        error: {
          message: "IndexError: list index out of range",
          line: 3,
          trace: "line 3, in shortest_return\nline 9, in find_previous",
        },
        stdout: "checking KX1\n",
        stdout_truncated: true,
      },
      { id: "no-returns", kind: "sample", verdict: "not_run" },
    ],
  },
  time_limit_exceeded: {
    verdict: "time_limit_exceeded",
    passed_count: 0,
    total_count: 2,
    tests: [
      {
        id: "two-plates-return",
        kind: "sample",
        verdict: "time_limit_exceeded",
        time_ms: 4000,
        input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
      },
      { id: "no-returns", kind: "sample", verdict: "not_run" },
    ],
  },
  memory_limit_exceeded: {
    verdict: "memory_limit_exceeded",
    passed_count: 1,
    total_count: 2,
    tests: [
      {
        id: "two-plates-return",
        kind: "sample",
        verdict: "accepted",
        time_ms: 0.4,
        input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
        expected: "1",
        actual: "1",
        stdout: "",
      },
      {
        id: "no-returns",
        kind: "sample",
        verdict: "memory_limit_exceeded",
        input: 'plates = ["A1", "B2", "C3"]',
      },
    ],
  },
  output_limit_exceeded: {
    verdict: "output_limit_exceeded",
    passed_count: 0,
    total_count: 2,
    tests: [
      {
        id: "two-plates-return",
        kind: "sample",
        verdict: "output_limit_exceeded",
        input: 'plates = ["KX1", "LM2", "KX1", "LM2", "LM2"]',
        stdout: "checking KX1\n".repeat(200),
        stdout_truncated: true,
      },
      { id: "no-returns", kind: "sample", verdict: "not_run" },
    ],
  },
  internal_error: {
    verdict: "internal_error",
    passed_count: 0,
    total_count: 2,
    tests: [],
  },
};

export const submissions: Schemas["Submission"][] = [
  {
    id: 1,
    language: "python",
    code: "class Solution:\n    def shortest_return(self, plates):\n        return -1\n",
    verdict: "wrong_answer",
    passed_count: 5,
    total_count: 16,
    runtime_ms: 31,
    created_at: NOW - 86_400_000,
  },
];

export const solutions: Schemas["Solution"][] = [
  {
    name: "Remember the last position",
    explanation: "Read the record once and store the latest position of each plate in a hash map.",
    time_complexity: "O(n)",
    space_complexity: "O(n)",
    trade_offs: "It uses memory for every distinct plate in exchange for a single pass.",
    code: {
      python:
        "class Solution:\n    def shortest_return(self, plates: list[str]) -> int:\n        last_seen: dict[str, int] = {}\n        best = -1\n        for i, plate in enumerate(plates):\n            if plate in last_seen:\n                distance = i - last_seen[plate]\n                if best == -1 or distance < best:\n                    best = distance\n            last_seen[plate] = i\n        return best\n",
      java: "class Solution {\n    public int shortestReturn(List<String> plates) {\n        Map<String, Integer> lastSeen = new HashMap<>();\n        int best = -1;\n        for (int i = 0; i < plates.size(); i++) {\n            Integer previous = lastSeen.put(plates.get(i), i);\n            if (previous != null && (best == -1 || i - previous < best)) best = i - previous;\n        }\n        return best;\n    }\n}\n",
      cpp: "class Solution {\npublic:\n    int shortestReturn(std::vector<std::string>& plates) {\n        std::unordered_map<std::string, int> lastSeen;\n        int best = -1;\n        for (int i = 0; i < static_cast<int>(plates.size()); i++) {\n            auto found = lastSeen.find(plates[i]);\n            if (found != lastSeen.end() && (best == -1 || i - found->second < best)) best = i - found->second;\n            lastSeen[plates[i]] = i;\n        }\n        return best;\n    }\n};\n",
      javascript:
        "export function shortestReturn(plates) {\n  const lastSeen = new Map();\n  let best = -1;\n  plates.forEach((plate, i) => {\n    const previous = lastSeen.get(plate);\n    if (previous !== undefined && (best === -1 || i - previous < best)) best = i - previous;\n    lastSeen.set(plate, i);\n  });\n  return best;\n}\n",
      typescript:
        "export function shortestReturn(plates: string[]): number {\n  const lastSeen = new Map<string, number>();\n  let best = -1;\n  plates.forEach((plate, i) => {\n    const previous = lastSeen.get(plate);\n    if (previous !== undefined && (best === -1 || i - previous < best)) best = i - previous;\n    lastSeen.set(plate, i);\n  });\n  return best;\n}\n",
    },
  },
  {
    name: "Compare every pair",
    explanation: "For each position, look at every later position until the same plate appears.",
    time_complexity: "O(n^2)",
    space_complexity: "O(1)",
    trade_offs: "It needs no extra memory, but it is too slow for the longest records.",
    code: {
      python:
        "class Solution:\n    def shortest_return(self, plates: list[str]) -> int:\n        best = -1\n        for i in range(len(plates)):\n            for j in range(i + 1, len(plates)):\n                if plates[i] == plates[j]:\n                    if best == -1 or j - i < best:\n                        best = j - i\n                    break\n        return best\n",
    },
  },
];

export const hints = [
  "The goal is the smallest gap between two sightings of the same plate. Look again at what the result must be when nothing repeats.",
  "Suppose you compare every pair of positions. How many comparisons is that for one hundred thousand plates, and which of them repeat work?",
  "Standing at one position, think about which earlier sighting of this plate could possibly matter. Is it ever an older one?",
  "A structure that finds a plate's stored information in constant time on average would remove the inner search.",
  "Take the record A, B, A, A. Walk through it by hand and write down what you would need to remember about A after each step.",
] as const;

const exchange = (id: number, question: string, answer: string): Schemas["ChatMessage"][] => [
  { id, role: "user", content: question, created_at: NOW - 60_000 },
  { id: id + 1, role: "assistant", content: answer, created_at: NOW - 55_000 },
];

/** Saved conversations by page. Other pages start empty, such as the problem `seat-holds`. */
export const conversations: Record<string, Schemas["ChatMessage"][]> = {
  "problem/shortest-return": exchange(
    1,
    "Does the order of the plates matter?",
    "Yes. The distance depends on the positions. Which two positions matter for a plate that appears three times?",
  ),
  "lesson/hash-tables": exchange(
    3,
    "Why does the table grow before it is full?",
    "Collisions become common long before the last slot is taken. Growing early keeps each lookup short.",
  ),
  "design/clinic-reminders": exchange(
    5,
    "Where should I start?",
    "Start with the requirements. How late may a reminder arrive and still be useful?",
  ),
  "app/app": exchange(
    7,
    "What should I study first?",
    "Read the lesson on **hash tables**, then try *Shortest return*. It uses the same idea.",
  ),
};

/** What the tutor answers on each kind of page. */
export const replies: Partial<Record<Schemas["PageType"], string>> = {
  problem: "Start with the smallest input. What does your code do when there is **one** plate?",
  lesson:
    "A hash table turns a key into a slot number:\n\n```python\nslot = hash(key) % len(slots)\n```\n\nTwo keys can get the same slot. That is a *collision*.",
  design: "What is the peak number of reminders per minute, and how did you estimate it?",
  rapid_fire: "The question asks about the average case, not the worst case.",
  app: "Open **Learn** and read *Hash tables*. Then solve one problem on the same topic.",
};

/** Long enough to scroll, with every kind of block. */
export const longReply = [
  "## Two ways to handle collisions",
  "Each choice trades memory for speed.",
  "| Method | Memory | Worst lookup |\n|---|---|---|\n| Chaining | Extra list per slot | O(n) |\n| Open addressing | None | O(n) |",
  "```python\ndef find(slots, key):\n    index = hash(key) % len(slots)\n    while slots[index] is not None and slots[index][0] != key:\n        index = (index + 1) % len(slots)\n    return slots[index]\n```",
  ...Array.from(
    { length: 12 },
    (_, i) =>
      `${String(i + 1)}. When the table has ${String((i + 1) * 100)} keys, compare the length of each chain with the load factor and decide whether to grow.`,
  ),
].join("\n\n");

export const tiers: Schemas["ModelTier"][] = [
  {
    id: "small",
    model_name: "Qwen3.5 4B",
    quality_note:
      "Often gives wrong hints, and can call correct code wrong. Sometimes gives a solution away. Without a graphics card, a hint can take 20 seconds or more.",
    size_bytes: 2_740_937_888,
    license: "Apache-2.0",
    state: "not_downloaded",
    downloaded_bytes: 0,
  },
  {
    id: "8gb",
    model_name: "Qwen3.5 9B",
    quality_note:
      "Fast, but often gives the key idea away when you ask for a solution. About one in five highlights points at the wrong place.",
    size_bytes: 5_680_522_464,
    license: "Apache-2.0",
    state: "paused",
    downloaded_bytes: 1_200_000_000,
  },
  {
    id: "12gb",
    model_name: "Gemma 4 12B",
    quality_note:
      "The best model tested. Most hints are accurate, but it can give the key idea away if you keep asking.",
    size_bytes: 6_975_879_296,
    license: "Apache-2.0",
    state: "ready",
    downloaded_bytes: 6_975_879_296,
  },
  {
    id: "24gb",
    model_name: "Qwen3.8 27B",
    quality_note: "Not tested with this app yet.",
    size_bytes: 16_564_259_744,
    license: "Apache-2.0",
    state: "not_downloaded",
    downloaded_bytes: 0,
  },
];

export const hardware: Schemas["Hardware"] = {
  os: "linux",
  ram_mb: 32_477,
  gpus: [{ name: "NVIDIA GeForce RTX 5070 Ti", memory_mb: 16_303, backend: "cuda" }],
};

export const lessons: Schemas["LessonSummary"][] = [
  {
    slug: "hash-tables",
    title: "Hash tables",
    section: "data-structures",
    order: 3,
    summary:
      "Store and find values by key in constant time on average, and know what that average depends on.",
    minutes: 15,
    completed: false,
  },
];

export const lesson: Omit<Schemas["Lesson"], "body"> = {
  slug: "hash-tables",
  title: "Hash tables",
  section: "data-structures",
  summary:
    "Store and find values by key in constant time on average, and know what that average depends on.",
  minutes: 15,
  completed: false,
  self_check: [
    {
      question: "Why must a table with chaining still compare keys after it finds the bucket?",
      answer:
        "Different keys can land in the same bucket, so a matching bucket doesn't prove a matching key.",
    },
  ],
  related_lessons: [],
  related_problems: [{ slug: "shortest-return", title: "Shortest return" }],
  rapid_fire_topics: ["hash-tables"],
};

export const searchResults: Schemas["SearchResult"][] = [
  {
    kind: "lesson",
    slug: "hash-tables",
    anchor: "complexity",
    title: "Hash tables",
    snippet: "If the hash function spreads keys evenly, a bucket holds n / b entries on average.",
  },
  {
    kind: "problem",
    slug: "shortest-return",
    title: "Shortest return",
    snippet: "A toll gate records the plate of every vehicle that passes, in order.",
  },
];

export const rapidFire: { item: Schemas["RapidFireItem"]; answer: string; explanation: string }[] =
  [
    {
      item: {
        item_id: 1,
        format: "complexity",
        topic: "hash-tables",
        difficulty: "easy",
        prompt:
          "What is the average time to look up a key in a hash table with n entries, assuming a good hash function and a bounded load factor?",
        options: ["O(n)", "O(1)", "O(n log n)", "O(log n)"],
      },
      answer: "O(1)",
      explanation:
        "An even spread leaves a constant expected number of entries per bucket, so a lookup does a constant expected number of comparisons.",
    },
    {
      item: {
        item_id: 2,
        format: "flashcard",
        topic: "hash-tables",
        difficulty: "medium",
        prompt:
          "Why is inserting into a hash table O(1) amortized even though growing the table moves every entry?",
      },
      answer:
        "The table grows by a constant factor, so growth is rare. With doubling, all the moves over n insertions total less than 2n.",
      explanation:
        "Spread over n insertions, fewer than 2n moves is a constant cost each. A single insertion can still take O(n).",
    },
  ];

export const emptyStages: Schemas["DesignStages"] = {
  requirements: "",
  estimates: "",
  api: "",
  data_model: "",
  high_level: "",
  deep_dives: "",
  trade_offs: "",
};

export const designPrompt: Schemas["DesignPrompt"] = {
  slug: "clinic-reminders",
  title: "Clinic appointment reminders",
  difficulty: "medium",
  categories: ["notifications", "scheduling", "queues"],
  status: "not_started",
  prompt:
    "A company runs booking software for clinics. Patients often forget their appointments, so the company wants to send reminders by text message or email.\n\nDesign the service that schedules and sends these reminders.",
  clarifications: [
    {
      question: "How many appointments are there?",
      answer: "About 40,000 clinics have a total of 6 million appointments a day.",
    },
  ],
  stage_guidance: {
    requirements: "List what the service must do and what it may leave out.",
    estimates: "Work out the average rate first. Then think about the peak.",
    api: "Describe how the booking system reports new, moved and canceled appointments.",
    data_model: "Decide what you store for each reminder.",
    high_level: "Name the main components and follow one reminder through them.",
    deep_dives: "Pick the two parts most likely to fail or fall behind.",
    trade_offs: "Say what you gave up and what breaks first as volume grows.",
  },
  attempt: null,
};

export const designReview: Omit<Schemas["DesignReview"], "notes" | "canvas" | "marks"> = {
  rubric: [
    {
      id: "average-rate",
      stage: "estimates",
      criterion: "Calculates the average send rate",
      look_for: "About 12 million reminders a day, or roughly 140 a second.",
    },
  ],
  follow_ups: [
    "One provider is down for 40 minutes at the busiest time. What happens to the reminders that become due?",
  ],
  sample_answer: {
    requirements: "Reminders should leave within 5 minutes of their due time.",
    estimates: "12 million reminders a day is about 140 a second on average.",
    api: "The booking system publishes a versioned event for each change.",
    data_model: "Index reminders by status and due time.",
    high_level: "A scheduler claims due reminders and puts them on a durable queue.",
    deep_dives: "Leases let another worker take over when one stops.",
    trade_offs: "Polling is simple and adds a few seconds of delay.",
  },
  alternatives: [
    {
      choice: "A delay queue instead of polling",
      when_better: "Lead times are short and changes are rare.",
    },
  ],
};

export const home: Schemas["Home"] = {
  continue: {
    page_type: "problem",
    slug: "shortest-return",
    title: "Shortest return",
    last_opened_at: NOW - 3_600_000,
  },
  reviews_due: 2,
  suggested_problem: {
    slug: "larger-than-parent",
    title: "Larger than parent",
    difficulty: "medium",
    reason: "You have solved 0 of 1 tree problems.",
  },
};

export const progress: Schemas["Progress"] = {
  by_topic: [
    {
      bank: "core",
      name: "arrays-hashing",
      solved: 1,
      attempted: 2,
      solutions_viewed: 1,
      total: 2,
    },
    { bank: "core", name: "trees", solved: 0, attempted: 0, solutions_viewed: 0, total: 1 },
  ],
  by_difficulty: [
    { bank: "core", name: "easy", solved: 0, attempted: 1, solutions_viewed: 0, total: 1 },
    { bank: "core", name: "medium", solved: 1, attempted: 1, solutions_viewed: 1, total: 2 },
  ],
  lessons_completed: 0,
  lessons_total: 1,
};
