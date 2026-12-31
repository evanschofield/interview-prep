import { expect, test } from "vitest";

import source from "../../../../../content/lessons/data-structures/hash-tables.md?raw";
import { outline, splitLesson } from "./content";

const FENCE = "```";
const block = (language: string, code: string) => `${FENCE}${language}\n${code}\n${FENCE}`;
const LESSON = [
  "Intro.",
  "## How it works",
  block("text", "# not a heading\n1 -> 2"),
  "## Code",
  "One program.",
  block("python", "print(1)"),
  block("java", "class Main {}"),
  "Both print 1.",
  block("python", "print(2)"),
  block("python", "print(3)"),
  "## Code",
  "The end.",
].join("\n\n");

test("groups neighboring languages into one example", () => {
  const [intro, ...rest] = splitLesson(LESSON);
  expect(intro).toMatchObject({ kind: "text" });
  expect(rest).toEqual([
    { kind: "example", code: { python: "print(1)", java: "class Main {}" } },
    { kind: "text", markdown: "Both print 1." },
    { kind: "example", code: { python: "print(2)" } },
    { kind: "example", code: { python: "print(3)" } },
    { kind: "text", markdown: "## Code\n\nThe end." },
  ]);
});

test("puts the figure before the section with the first example", () => {
  const segments = splitLesson(LESSON, true);
  expect(segments.map(({ kind }) => kind).slice(0, 4)).toEqual([
    "text",
    "visualization",
    "text",
    "example",
  ]);
  expect(segments[2]).toEqual({ kind: "text", markdown: "## Code\n\nOne program." });
  expect(segments.filter(({ kind }) => kind === "visualization")).toHaveLength(1);
  expect(splitLesson("## Only text", true)).toEqual([
    { kind: "text", markdown: "## Only text" },
    { kind: "visualization" },
  ]);
  expect(splitLesson(block("python", "x = 1"), true)).toEqual([
    { kind: "visualization" },
    { kind: "example", code: { python: "x = 1" } },
  ]);
});

test("reads unusual code blocks", () => {
  expect(splitLesson("```python\nx = 1")).toEqual([{ kind: "example", code: { python: "x = 1" } }]);
  expect(splitLesson("````python\n```\n````")).toEqual([
    { kind: "example", code: { python: "```" } },
  ]);
});

test("numbers repeated headings and ignores code", () => {
  expect(outline(LESSON)).toEqual([
    { id: "how-it-works", title: "How it works", level: 2 },
    { id: "code", title: "Code", level: 2 },
    { id: "code-1", title: "Code", level: 2 },
  ]);
  expect(outline("# Why `O(n)`, *really*?\n### See [the map](/learn/x) ###")).toEqual([
    { id: "why-on-really", title: "Why O(n), really?", level: 2 },
    { id: "see-the-map", title: "See the map", level: 3 },
  ]);
});

test("reads the sample lesson", () => {
  const segments = splitLesson(source.replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n/, ""));
  const examples = segments.filter((segment) => segment.kind === "example");
  expect(examples).toHaveLength(1);
  expect(Object.keys(examples[0]?.code ?? {})).toEqual(["python", "java", "cpp", "typescript"]);
});
