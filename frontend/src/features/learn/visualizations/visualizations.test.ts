import { readFileSync } from "node:fs";

import { describe as group, expect, test } from "vitest";

import * as arrays from "./arrays";
import { findVisualization, VISUALIZATION_SLUGS } from "./catalog";
import { describe as describeFigure } from "./Figures";
import * as graphs from "./graphs";
import type { Figure, Step, Tone } from "./model";
import * as structures from "./structures";
import * as trees from "./trees";

/** The values of a named row of cells. */
function row(step: Step | undefined, label: string): string[] {
  const figure = step?.figures.find((item) => item.label === label);
  if (figure?.kind !== "cells") throw new Error(`No cells named ${label}.`);
  return figure.cells.map(({ value }) => value);
}
function graph(step: Step | undefined): Extract<Figure, { kind: "graph" }> {
  const figure = step?.figures.find((item) => item.kind === "graph");
  if (figure?.kind !== "graph") throw new Error("No graph.");
  return figure;
}
const sorted = (values: readonly number[]) => [...values].sort((a, b) => a - b);
const LISTS = [[31, 12, 44, 27, 8, 36], [1], [2, 1], [3, 3, 1, 3], [1, 2, 3], [9, 7, 5, 3, 1, -2]];

group("catalog", () => {
  test("has every slug of the content plan and no other", () => {
    const plan = readFileSync("../docs/reference/content-plan.md", "utf8");
    const slugs = [...plan.matchAll(/^\| `lesson-\d+` .*\| `([a-z-]+)` \|$/gm)].map((m) => m[1]);
    expect(slugs.length).toBeGreaterThanOrEqual(12);
    expect([...VISUALIZATION_SLUGS].sort()).toEqual([...slugs].sort());
    expect(findVisualization("constructor")).toBeUndefined();
  });

  test.each(VISUALIZATION_SLUGS)("%s explains every step", (slug) => {
    const visualization = findVisualization(slug);
    for (const example of visualization?.examples ?? []) {
      const steps = example.steps();
      expect(steps.length).toBeGreaterThan(4);
      expect(steps).toEqual(example.steps());
      const labels = steps.map(({ figures }) => figures.map(({ label }) => label).join());
      expect(new Set(labels).size).toBe(1);
      for (const { text, figures } of steps) {
        expect(text).toMatch(/^[A-Z0-9].*\.$/);
        expect(text).not.toMatch(/undefined|NaN|\[object/);
        for (const figure of figures) {
          expect(describeFigure(figure)).not.toMatch(/undefined|NaN/);
          if (figure.kind !== "graph") continue;
          const ids = figure.nodes.map(({ id }) => id);
          expect(new Set(ids).size).toBe(ids.length);
          for (const { from, to } of figure.edges) {
            expect(ids).toContain(from);
            expect(ids).toContain(to);
          }
          for (const { x, y } of figure.nodes) {
            expect(x).toBeGreaterThanOrEqual(17);
            expect(x).toBeLessThanOrEqual(figure.width - 17);
            expect(y).toBeLessThanOrEqual(figure.height - 17);
          }
        }
      }
      // Every tone in use is in the legend.
      const tones = steps
        .flatMap(({ figures }) => figures)
        .flatMap((figure): { tone?: Tone | undefined }[] => {
          if (figure.kind === "graph") return [...figure.nodes, ...figure.edges];
          return figure.kind === "cells" ? figure.cells : figure.rows.flatMap((r) => r.cells);
        })
        .map(({ tone }) => tone);
      for (const tone of tones) if (tone) expect(visualization?.legend).toHaveProperty(tone);
    }
  });
});

group("arrays", () => {
  test.each(LISTS)("sorts %j", (...list) => {
    const want = sorted(list).map(String);
    expect(row(arrays.insertionSort(list).at(-1), "Array")).toEqual(want);
    if (list.length > 1) expect(row(arrays.mergeSort(list).at(-1), "Array")).toEqual(want);
  });

  test.each(LISTS)("partitions %j", (...list) => {
    const steps = arrays.partition(list);
    const values = row(steps.at(-1), "Array").map(Number);
    const pivot = list.at(-1) ?? 0;
    const place = Number(/index (\d+)/.exec(steps.at(-1)?.text ?? "")?.[1]);
    expect(values[place]).toBe(pivot);
    expect(values.slice(0, place).every((value) => value <= pivot)).toBe(true);
    expect(values.slice(place + 1).every((value) => value > pivot)).toBe(true);
    expect(sorted(values)).toEqual(sorted(list));
  });

  test("binary search finds every value and only those", () => {
    const values = [4, 9, 13, 20, 27, 34, 45];
    for (let target = 0; target < 50; target++) {
      const text = arrays.binarySearch(values, target).at(-1)?.text;
      const index = values.indexOf(target);
      expect(text).toContain(index < 0 ? "isn't in the array" : `ends at index ${String(index)}.`);
    }
  });

  test("two pointers agree with checking every pair", () => {
    const values = [2, 5, 9, 14, 18, 23];
    for (let target = 0; target < 45; target++) {
      const exists = values.some((a, i) => values.slice(i + 1).some((b) => a + b === target));
      const text = arrays.twoPointers(values, target).at(-1)?.text ?? "";
      expect(text.includes("That is the target")).toBe(exists);
    }
  });

  test.each(["banking", "tttt", "lanternlane", "q", "noon", "kiosk"])(
    "finds the window in %s",
    (s) => {
      let best = 0;
      for (let i = 0; i < s.length; i++)
        for (let j = i + 1; j <= s.length; j++)
          if (new Set(s.slice(i, j)).size === j - i) best = Math.max(best, j - i);
      expect(row(arrays.slidingWindow(s).at(-1), "Longest so far")).toHaveLength(best);
    },
  );
});

group("graphs", () => {
  const { NETWORK, ROADS, TASKS } = graphs.GRAPHS;

  test("breadth-first search finds the fewest edges", () => {
    const steps = graphs.breadthFirst(NETWORK, "A");
    expect(row(steps.at(-1), "Finished")).toEqual(["A", "B", "C", "D", "E", "F"]);
    expect(graph(steps.at(-1)).nodes.map(({ note }) => note)).toEqual(
      [0, 1, 1, 2, 2, 3].map((d) => `distance ${String(d)}`),
    );
  });

  test("depth-first search goes deep first and unwinds its stack", () => {
    const steps = graphs.depthFirst(NETWORK, "A");
    expect(row(steps.at(-1), "Order of the first visit")).toEqual(["A", "B", "D", "C", "E", "F"]);
    expect(row(steps.at(-1), "Call stack, newest last")).toEqual([]);
  });

  test("topological order puts every edge forward and notices a cycle", () => {
    const order = row(graphs.topologicalSort(TASKS).at(-1), "Order");
    expect(order).toHaveLength(6);
    for (const { from, to } of TASKS.edges)
      expect(order.indexOf(from)).toBeLessThan(order.indexOf(to));
    const cycle = { ...TASKS, edges: [...TASKS.edges, { from: "F", to: "B" }] };
    expect(graphs.topologicalSort(cycle).at(-1)?.text).toContain("cycle");
  });

  test("Dijkstra agrees with repeated relaxation", () => {
    const distance = new Map([["A", 0]]);
    for (let round = 0; round < 6; round++)
      for (const { from, to, weight = 0 } of ROADS.edges)
        for (const [a, b] of [
          [from, to],
          [to, from],
        ] as const)
          distance.set(
            b,
            Math.min(distance.get(b) ?? Infinity, (distance.get(a) ?? Infinity) + weight),
          );
    const { nodes, edges } = graph(graphs.dijkstra(ROADS, "A").at(-1));
    expect(nodes.map(({ id, note }) => [id, Number(note)])).toEqual(
      ROADS.nodes.map(({ id }) => [id, distance.get(id)]),
    );
    expect(edges.filter(({ tone }) => tone === "chosen")).toHaveLength(5);
  });
});

group("trees", () => {
  const TREE = [20, 11, 32, null, 15, 27, 41];

  test.each([
    ["pre", [20, 11, 15, 32, 27, 41]],
    ["in", [11, 15, 20, 27, 32, 41]],
    ["post", [15, 11, 27, 41, 32, 20]],
  ] as const)("%sorder", (order, want) => {
    const last = trees.depthFirstTraversal(TREE, order).at(-1);
    expect(row(last, "Visited")).toEqual(want.map(String));
    expect(row(last, "Call stack, newest last")).toEqual([]);
  });

  test("level order", () => {
    expect(row(trees.levelOrder(TREE).at(-1), "Visited")).toEqual(
      [20, 11, 32, 15, 27, 41].map(String),
    );
  });

  test("a heap stays a heap", () => {
    const check = (steps: Step[], want: number[]) => {
      const heap = row(steps.at(-1), "Array").map(Number);
      expect(sorted(heap)).toEqual(sorted(want));
      for (let i = 1; i < heap.length; i++)
        expect(heap[Math.floor((i - 1) / 2)]).toBeLessThanOrEqual(heap[i] ?? 0);
    };
    const heap = [2, 5, 3, 9, 6, 8];
    for (const value of [1, 4, 7, 10]) check(trees.heapInsert(heap, value), [...heap, value]);
    check(trees.heapRemove([1, 5, 2, 9, 6, 8, 3]), [2, 3, 5, 6, 8, 9]);
    check(trees.heapRemove([1, 2]), [2]);
  });
});

group("structures", () => {
  test("a reversed list has every link the other way", () => {
    const { edges } = graph(structures.reverseList([14, 6, 21, 9]).at(-1));
    expect(edges.map(({ from, to }) => `${from}${to}`)).toEqual(["614", "216", "921"]);
  });

  test("chaining and probing find a key and notice a missing one", () => {
    const keys = [10, 24, 17, 4, 6];
    const final = (steps: Step[]) => steps.at(-1)?.text;
    expect(final(structures.chaining(keys, 7, 17))).toContain("matches after 3 comparisons");
    expect(final(structures.chaining(keys, 7, 31))).toContain("isn't in the table");
    expect(final(structures.probing(keys, 7, 17))).toContain("found after 3 comparisons");
    expect(final(structures.probing(keys, 7, 31))).toContain("isn't in the table");
    expect(row(structures.probing(keys, 7, 17).at(-1), "Slots")).toEqual([
      "6",
      "",
      "",
      "10",
      "24",
      "17",
      "4",
    ]);
  });

  test("the table finds a longest common subsequence", () => {
    const isSubsequence = (part: string, whole: string) => {
      let at = 0;
      for (const letter of whole) if (letter === part[at]) at++;
      return at === part.length;
    };
    for (const [a, b, length] of [
      ["PLANE", "PANEL", 4],
      ["STREAM", "MASTER", 3],
      ["AB", "CD", 0],
    ] as const) {
      const found = row(structures.commonSubsequence(a, b).at(-1), "Subsequence").join("");
      expect(found).toHaveLength(length);
      expect(isSubsequence(found, a) && isSubsequence(found, b)).toBe(true);
    }
  });
});
