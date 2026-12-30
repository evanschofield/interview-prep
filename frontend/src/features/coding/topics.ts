/** The topics of `schemas/problem.schema.json` in study order, with the names that people know them by. */
const TOPICS = new Map(
  Object.entries({
    "arrays-hashing": "Arrays and hashing",
    "two-pointers": "Two pointers",
    "sliding-window": "Sliding window",
    stacks: "Stacks",
    "binary-search": "Binary search",
    "linked-lists": "Linked lists",
    trees: "Trees",
    tries: "Tries",
    heaps: "Heaps",
    intervals: "Intervals",
    greedy: "Greedy algorithms",
    backtracking: "Backtracking",
    graphs: "Graphs",
    "advanced-graphs": "Advanced graphs",
    "dp-1d": "1-D dynamic programming",
    "dp-2d": "2-D dynamic programming",
    "bit-manipulation": "Bit manipulation",
    "math-geometry": "Math and geometry",
    "class-design": "Class design",
  }),
);

/** Every topic ID in study order. */
export const TOPIC_IDS: readonly string[] = [...TOPICS.keys()];

/** The name of a topic. An ID that isn't in the schema is shown as it is. */
export function topicName(id: string): string {
  return TOPICS.get(id) ?? id;
}
