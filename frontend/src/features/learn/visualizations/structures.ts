import { at, cells, marksAt, type Cell, type Step, type Visualization } from "./model";

/** Reverses a linked list with three pointers. */
export function reverseList(values: readonly number[]): Step[] {
  const steps: Step[] = [];
  const gap = 90;
  /** Links that already point backward. */
  let turned = 0;
  const show = (text: string, pointers: Record<string, number>) => {
    const name = (index: number | undefined) =>
      index === undefined || index < 0 || index >= values.length ? "null" : String(values[index]);
    steps.push({
      text,
      figures: [
        {
          kind: "graph",
          label: "Linked list",
          width: gap * values.length,
          height: 80,
          nodes: values.map((value, i) => ({
            id: String(value),
            x: gap / 2 + i * gap,
            y: 28,
            tone: i === pointers["current"] ? "active" : i < turned ? "chosen" : undefined,
            note: marksAt(pointers, i),
          })),
          edges: values.slice(1).flatMap((value, i) => {
            const nodes = [String(at(values, i)), String(value)] as const;
            // The link after the current node disappears once it points backward.
            if (i === turned - 1) return [];
            return i < turned - 1
              ? [{ from: nodes[1], to: nodes[0], directed: true, tone: "chosen" as const }]
              : [{ from: nodes[0], to: nodes[1], directed: true }];
          }),
        },
        {
          kind: "cells",
          label: "Pointers",
          cells: ["previous", "current", "next"].map((pointer) => ({
            value: pointer in pointers ? name(pointers[pointer]) : "",
            mark: pointer,
          })),
        },
      ],
    });
  };
  show("Start with previous at null and current at the first node.", { previous: -1, current: 0 });
  for (let current = 0; current < values.length; current++) {
    const node = String(values[current]);
    const previous = current ? String(values[current - 1]) : "null";
    const next = current + 1 < values.length ? String(values[current + 1]) : "null";
    show(`Save the node after ${node} in next. It is ${next}.`, {
      previous: current - 1,
      current,
      next: current + 1,
    });
    turned = current + 1;
    show(`Point ${node} back to previous, which is ${previous}.`, {
      previous: current - 1,
      current,
      next: current + 1,
    });
    show(`Move both pointers one node on. Previous is ${node} and current is ${next}.`, {
      previous: current,
      current: current + 1,
    });
  }
  show(
    `Current is null, so the list is reversed. Its new first node is ${String(values.at(-1))}.`,
    {
      previous: values.length - 1,
      current: values.length,
    },
  );
  return steps;
}

/** Inserts keys into a hash table with chaining, and looks one of them up. */
export function chaining(keys: readonly number[], size: number, lookup: number): Step[] {
  const steps: Step[] = [];
  const buckets: number[][] = Array.from({ length: size }, () => []);
  const show = (text: string, bucket = -1, position = -1) =>
    steps.push({
      text,
      figures: [
        {
          kind: "rows",
          label: "Buckets",
          rows: buckets.map((chain, b) => ({
            name: String(b),
            cells: cells(chain, (i) =>
              b === bucket ? { tone: i === position ? "active" : "chosen" } : undefined,
            ),
          })),
        },
      ],
    });
  show(`The table has ${String(size)} buckets. A key goes to bucket key % ${String(size)}.`);
  for (const key of keys) {
    const bucket = key % size;
    const chain = at(buckets, bucket);
    const taken = chain.length > 0;
    chain.push(key);
    show(
      `${String(key)} % ${String(size)} = ${String(bucket)}. ${taken ? `Bucket ${String(bucket)} is in use, so this is a collision. ${String(key)} joins its chain.` : `Bucket ${String(bucket)} is empty, so ${String(key)} goes there.`}`,
      bucket,
      chain.length - 1,
    );
  }
  const bucket = lookup % size;
  const chain = at(buckets, bucket);
  for (const [i, key] of chain.entries()) {
    show(
      `Look up ${String(lookup)} in bucket ${String(bucket)}. ${String(key)} ${key === lookup ? `matches after ${String(i + 1)} comparisons.` : "is a different key, so go on."}`,
      bucket,
      i,
    );
    if (key === lookup) return steps;
  }
  show(`The chain has ended, so ${String(lookup)} isn't in the table.`, bucket);
  return steps;
}

/** Inserts keys into a hash table with linear probing, and looks one of them up. */
export function probing(keys: readonly number[], size: number, lookup: number): Step[] {
  const steps: Step[] = [];
  const slots: (number | undefined)[] = Array.from({ length: size }, () => undefined);
  const show = (text: string, probed: readonly number[] = []) =>
    steps.push({
      text,
      figures: [
        {
          kind: "cells",
          label: "Slots",
          indexes: true,
          cells: slots.map((key, i): Cell => ({
            value: key === undefined ? "" : String(key),
            tone: i === probed.at(-1) ? "active" : probed.includes(i) ? "chosen" : undefined,
          })),
        },
      ],
    });
  show(
    `The table has ${String(size)} slots with one key each. A key starts at slot key % ${String(size)}.`,
  );
  const probe = (key: number, prefix: string) => {
    const probed: number[] = [];
    for (let i = 0; i < size; i++) {
      const slot = (key + i) % size;
      const found = slots[slot];
      probed.push(slot);
      const start =
        i === 0
          ? `${prefix}${String(key)} % ${String(size)} = ${String(slot)}.`
          : slot === 0
            ? "After the last slot, go on at slot 0."
            : `Try slot ${String(slot)}.`;
      if (found === undefined || found === key) return { slot, probed, start, found };
      show(`${start} It holds ${String(found)}, so go on to the next slot.`, probed);
    }
    return undefined;
  };
  for (const key of keys) {
    const result = probe(key, "");
    if (!result) {
      show(`The table is full, so ${String(key)} doesn't fit.`);
      continue;
    }
    slots[result.slot] = key;
    show(`${result.start} It is free, so ${String(key)} goes there.`, result.probed);
  }
  const result = probe(lookup, `Look up ${String(lookup)}. `);
  show(
    result?.found === lookup
      ? `${result.start} It holds ${String(lookup)}, found after ${String(result.probed.length)} comparisons.`
      : `${result?.start ?? "Every slot was tried."} The search ends, because ${String(lookup)} isn't in the table.`,
    result?.probed,
  );
  return steps;
}

/** Fills the table for the longest common subsequence and walks back through it. */
export function commonSubsequence(a: string, b: string): Step[] {
  const steps: Step[] = [];
  const table: (number | undefined)[][] = Array.from({ length: a.length + 1 }, (_, row) =>
    Array.from({ length: b.length + 1 }, (_, column) =>
      row === 0 || column === 0 ? 0 : undefined,
    ),
  );
  const value = (row: number, column: number) => table[row]?.[column] ?? 0;
  const result: string[] = [];
  const show = (
    text: string,
    active?: readonly [number, number],
    chosen: readonly (readonly [number, number])[] = [],
  ) =>
    steps.push({
      text,
      figures: [
        {
          kind: "table",
          label: "Length of the longest common subsequence",
          columns: ["none", ...Array.from(b)],
          rows: table.map((cellsInRow, row) => ({
            name: row ? a.charAt(row - 1) : "none",
            cells: cellsInRow.map((cell, column) => ({
              value: cell === undefined ? "" : String(cell),
              tone:
                active?.[0] === row && active[1] === column
                  ? "active"
                  : chosen.some(([r, c]) => r === row && c === column)
                    ? "chosen"
                    : undefined,
            })),
          })),
        },
        { kind: "cells", label: "Subsequence", cells: cells(result) },
      ],
    });
  show(
    `Each cell compares a start of ${a} with a start of ${b}. With no letters on one side, the length is 0.`,
  );
  for (let row = 1; row <= a.length; row++)
    for (let column = 1; column <= b.length; column++) {
      const x = a.charAt(row - 1);
      const y = b.charAt(column - 1);
      const cellsInRow = at(table, row);
      if (x === y) {
        cellsInRow[column] = value(row - 1, column - 1) + 1;
        show(
          `Both end in ${x}. Take the diagonal cell and add 1: ${String(cellsInRow[column])}.`,
          [row, column],
          [[row - 1, column - 1]],
        );
      } else {
        const above = value(row - 1, column);
        const left = value(row, column - 1);
        cellsInRow[column] = Math.max(above, left);
        show(
          `${x} and ${y} differ. Take the larger of above, ${String(above)}, and left, ${String(left)}: ${String(cellsInRow[column])}.`,
          [row, column],
          [
            [row - 1, column],
            [row, column - 1],
          ],
        );
      }
    }
  const path: [number, number][] = [];
  let row = a.length;
  let column = b.length;
  show(
    `The last cell has the answer, ${String(value(row, column))}. Walk back to find the letters.`,
    [row, column],
  );
  while (row > 0 && column > 0) {
    const letter = a.charAt(row - 1);
    path.push([row, column]);
    if (letter === b.charAt(column - 1)) {
      result.unshift(letter);
      show(`Both letters are ${letter}. Keep it and go diagonally.`, [row, column], path);
      row--;
      column--;
    } else if (value(row - 1, column) >= value(row, column - 1)) {
      show(
        "The letters differ, and the value above is at least as large. Go up.",
        [row, column],
        path,
      );
      row--;
    } else {
      show(
        "The letters differ, and the value on the left is larger. Go left.",
        [row, column],
        path,
      );
      column--;
    }
  }
  show(`The longest common subsequence is ${result.join("")}.`, undefined, path);
  return steps;
}

export const structureVisualizations: Record<string, Visualization> = {
  "linked-list-reversal": {
    title: "Reversing a linked list",
    legend: { active: "Current node", chosen: "Reversed" },
    examples: [{ id: "reverse", label: "4 nodes", steps: () => reverseList([14, 6, 21, 9]) }],
  },
  "hash-collisions": {
    title: "Hash collisions",
    legend: { active: "Looked at now", chosen: "Same chain or probe sequence" },
    examples: [
      { id: "chaining", label: "Chaining", steps: () => chaining([10, 24, 17, 4, 6], 7, 17) },
      {
        id: "probing",
        label: "Open addressing with linear probing",
        steps: () => probing([10, 24, 17, 4, 6], 7, 17),
      },
    ],
  },
  "dp-table": {
    title: "Filling a dynamic programming table",
    legend: { active: "Computed now", chosen: "Used for it, or on the way back" },
    examples: [
      { id: "lcs", label: "PLANE and PANEL", steps: () => commonSubsequence("PLANE", "PANEL") },
    ],
  },
};
