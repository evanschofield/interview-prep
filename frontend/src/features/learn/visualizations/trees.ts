import { at, cells, type Figure, type Step, type Tone, type Visualization } from "./model";

/** A binary tree in array order: the children of index i are at 2i + 1 and 2i + 2. */
export type TreeValues = readonly (number | null)[];

const TREE: TreeValues = [20, 11, 32, null, 15, 27, 41];
const WIDTH = 400;

function place(index: number, levels: number) {
  const depth = Math.floor(Math.log2(index + 1));
  const inRow = 2 ** depth;
  return {
    x: (WIDTH / inRow) * (index - inRow + 1.5),
    y: 25 + depth * 62,
    height: 50 + (levels - 1) * 62,
  };
}

function drawTree(
  values: TreeValues,
  tone: (index: number) => Tone | undefined,
  slots = values.length,
): Figure {
  const levels = Math.floor(Math.log2(slots)) + 1;
  const present = values.flatMap((value, index) => (value === null ? [] : [{ value, index }]));
  return {
    kind: "graph",
    label: "Tree",
    width: WIDTH,
    height: place(0, levels).height,
    nodes: present.map(({ value, index }) => {
      const { x, y } = place(index, levels);
      return { id: String(value), x, y, tone: tone(index) };
    }),
    edges: present
      .filter(({ index }) => index > 0)
      .map(({ value, index }) => ({
        from: String(values[Math.floor((index - 1) / 2)]),
        to: String(value),
      })),
  };
}

const hasNode = (values: TreeValues, index: number) => typeof values[index] === "number";

/** Preorder, inorder or postorder traversal with the call stack. */
export function depthFirstTraversal(values: TreeValues, order: "pre" | "in" | "post"): Step[] {
  const steps: Step[] = [];
  const stack: number[] = [];
  const visited: number[] = [];
  const show = (text: string) =>
    steps.push({
      text,
      figures: [
        drawTree(values, (i) =>
          i === stack.at(-1) ? "active" : visited.includes(i) ? "chosen" : undefined,
        ),
        {
          kind: "cells",
          label: "Call stack, newest last",
          cells: cells(stack.map((i) => at(values, i) ?? "")),
        },
        {
          kind: "cells",
          label: "Visited",
          cells: cells(visited.map((i) => at(values, i) ?? "")),
        },
      ],
    });
  const RULES = {
    pre: "Visit the node first, then its left subtree, then its right subtree.",
    in: "Visit the left subtree, then the node, then the right subtree.",
    post: "Visit the left subtree, then the right subtree, and the node last.",
  };
  show(`${RULES[order]} Start at the root.`);
  const walk = (index: number) => {
    const value = String(values[index]);
    const left = 2 * index + 1;
    const right = left + 1;
    const visit = (reason: string) => {
      visited.push(index);
      show(`${reason} Visit ${value}.`);
    };
    stack.push(index);
    if (order === "pre") visit(`Arrive at ${value}.`);
    else if (hasNode(values, left))
      show(`Arrive at ${value}. Its left subtree comes first, so ${value} waits.`);
    else if (order === "post" && hasNode(values, right))
      show(`Arrive at ${value}. Its right subtree comes first, so ${value} waits.`);
    if (hasNode(values, left)) walk(left);
    if (order === "in")
      visit(
        hasNode(values, left)
          ? `The left subtree of ${value} is done.`
          : `${value} has no left child.`,
      );
    if (hasNode(values, right)) walk(right);
    if (order === "post")
      visit(
        hasNode(values, left) || hasNode(values, right)
          ? `Everything below ${value} is done.`
          : `${value} has no children.`,
      );
    stack.pop();
  };
  if (hasNode(values, 0)) walk(0);
  show(
    `Finished.${order === "in" ? " This tree is a search tree, so the inorder result is sorted." : ""}`,
  );
  return steps;
}

/** Level-order traversal with a queue. */
export function levelOrder(values: TreeValues): Step[] {
  const steps: Step[] = [];
  const queue = hasNode(values, 0) ? [0] : [];
  const visited: number[] = [];
  const show = (text: string, current?: number) =>
    steps.push({
      text,
      figures: [
        drawTree(values, (i) =>
          i === current ? "active" : visited.includes(i) ? "chosen" : undefined,
        ),
        {
          kind: "cells",
          label: "Queue, front first",
          cells: cells(queue.map((i) => at(values, i) ?? "")),
        },
        {
          kind: "cells",
          label: "Visited",
          cells: cells(visited.map((i) => at(values, i) ?? "")),
        },
      ],
    });
  show("Visit the tree level by level. Put the root in the queue.");
  for (let index = queue.shift(); index !== undefined; index = queue.shift()) {
    const children = [2 * index + 1, 2 * index + 2].filter((i) => hasNode(values, i));
    visited.push(index);
    queue.push(...children);
    show(
      `Take ${String(values[index])} from the front and visit it. ${children.length ? `Queue ${children.map((i) => String(values[i])).join(" and ")}.` : "It has no children."}`,
      index,
    );
  }
  show("The queue is empty, so every level is done.");
  return steps;
}

function heapFigures(heap: readonly number[], active: readonly number[], slots: number): Figure[] {
  const tone = (i: number) => (active.includes(i) ? "active" : undefined);
  return [
    drawTree(heap, tone, slots),
    {
      kind: "cells",
      label: "Array",
      indexes: true,
      cells: cells(heap, (i) => ({ tone: tone(i) })),
    },
  ];
}

/** Adds a value to a min-heap. */
export function heapInsert(input: readonly number[], value: number): Step[] {
  const heap = [...input];
  const slots = heap.length + 1;
  const steps: Step[] = [];
  const show = (text: string, ...active: number[]) =>
    steps.push({ text, figures: heapFigures(heap, active, slots) });
  show("In a min-heap, no parent is larger than its children, so the smallest value is on top.");
  heap.push(value);
  let index = heap.length - 1;
  show(`Add ${String(value)} at the end of the array, which is the next free place.`, index);
  while (index > 0) {
    const parent = Math.floor((index - 1) / 2);
    const above = at(heap, parent);
    if (above <= value) {
      show(
        `Its parent ${String(above)} isn't larger, so the heap is in order again.`,
        index,
        parent,
      );
      return steps;
    }
    show(`Its parent ${String(above)} is larger than ${String(value)}.`, index, parent);
    heap[parent] = value;
    heap[index] = above;
    index = parent;
    show(`Swap them. ${String(value)} moves up one level.`, index);
  }
  show(`${String(value)} is on top, so there is nothing left to compare.`, 0);
  return steps;
}

/** Removes the smallest value from a min-heap. */
export function heapRemove(input: readonly number[]): Step[] {
  const heap = [...input];
  const slots = heap.length;
  const steps: Step[] = [];
  const show = (text: string, ...active: number[]) =>
    steps.push({ text, figures: heapFigures(heap, active, slots) });
  const smallest = at(heap, 0);
  show(`The smallest value, ${String(smallest)}, is on top. It is the result.`, 0);
  const last = heap.pop() ?? smallest;
  if (heap.length > 0) heap[0] = last;
  show(`Move the last value, ${String(last)}, to the top. The array is one shorter.`, 0);
  let index = 0;
  for (;;) {
    const children = [2 * index + 1, 2 * index + 2].filter((i) => i < heap.length);
    const child = children.sort((a, b) => at(heap, a) - at(heap, b))[0];
    if (child === undefined) {
      show(`${String(last)} has no children, so the heap is in order again.`, index);
      return steps;
    }
    const below = at(heap, child);
    if (below >= last) {
      show(
        `Its smallest child, ${String(below)}, isn't smaller, so the heap is in order again.`,
        index,
        child,
      );
      return steps;
    }
    show(`Its smallest child, ${String(below)}, is smaller than ${String(last)}.`, index, child);
    heap[index] = below;
    heap[child] = last;
    index = child;
    show(`Swap them. ${String(last)} moves down one level.`, index);
  }
}

export const treeVisualizations: Record<string, Visualization> = {
  "tree-traversals": {
    title: "Tree traversals",
    legend: { active: "Current node", chosen: "Visited" },
    examples: [
      { id: "in", label: "Inorder", steps: () => depthFirstTraversal(TREE, "in") },
      { id: "pre", label: "Preorder", steps: () => depthFirstTraversal(TREE, "pre") },
      { id: "post", label: "Postorder", steps: () => depthFirstTraversal(TREE, "post") },
      { id: "level", label: "Level order", steps: () => levelOrder(TREE) },
    ],
  },
  "heap-operations": {
    title: "Min-heap operations",
    legend: { active: "Compared or moved" },
    examples: [
      { id: "insert", label: "Insert 1", steps: () => heapInsert([2, 5, 3, 9, 6, 8], 1) },
      {
        id: "remove",
        label: "Remove the smallest",
        steps: () => heapRemove([1, 5, 2, 9, 6, 8, 3]),
      },
    ],
  },
};
