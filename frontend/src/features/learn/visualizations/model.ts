/** How a part of a figure stands out. Every tone also changes the outline, so nothing depends on color alone. */
export type Tone = "active" | "chosen" | "muted";

/** One value in an array, list or table. */
export interface Cell {
  value: string;
  tone?: Tone | undefined;
  /** A short name below the value, such as `low`. */
  mark?: string | undefined;
}

/** A node of a tree, graph or linked list. */
export interface FigureNode {
  id: string;
  x: number;
  y: number;
  tone?: Tone | undefined;
  /** A short text below the node, such as its distance. */
  note?: string | undefined;
}

export interface FigureEdge {
  from: string;
  to: string;
  directed?: boolean | undefined;
  weight?: number | undefined;
  tone?: Tone | undefined;
}

/** What a step draws. Each figure has a visible name. */
export type Figure =
  | { kind: "cells"; label: string; cells: Cell[]; indexes?: boolean }
  | { kind: "rows"; label: string; rows: { name: string; cells: Cell[] }[] }
  | {
      kind: "graph";
      label: string;
      width: number;
      height: number;
      nodes: FigureNode[];
      edges: FigureEdge[];
    }
  | { kind: "table"; label: string; columns: string[]; rows: { name: string; cells: Cell[] }[] };

/** One moment of an algorithm. The text explains it without the figures. */
export interface Step {
  text: string;
  figures: Figure[];
}

export interface Example {
  id: string;
  label: string;
  /** Computes all steps. It is pure, so tests can check the algorithm itself. */
  steps: () => Step[];
}

export interface Visualization {
  title: string;
  /** What each tone means in this figure. */
  legend: Partial<Record<Tone, string>>;
  /** With more than one, the user chooses. */
  examples: [Example, ...Example[]];
}

/** Turns values into cells. */
export function cells(
  values: readonly (string | number)[],
  style?: (index: number) => Omit<Cell, "value"> | undefined,
): Cell[] {
  return values.map((value, index) => ({ value: String(value), ...style?.(index) }));
}

/** Joins the marks of pointers that are at the same place, such as `low, mid`. */
export function marksAt(pointers: Record<string, number>, index: number): string | undefined {
  const names = Object.keys(pointers).filter((name) => pointers[name] === index);
  return names.length ? names.join(", ") : undefined;
}

/** Reads an element that must exist. */
export function at<Value>(values: readonly Value[], index: number): Value {
  const value = values[index];
  if (value === undefined) throw new Error(`No value at ${String(index)}.`);
  return value;
}

/** Says a number of things, such as "1 letter" or "3 letters". */
export function plural(count: number, word: string): string {
  return `${String(count)} ${word}${count === 1 ? "" : "s"}`;
}
