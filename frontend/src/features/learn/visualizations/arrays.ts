import { at, cells, marksAt, plural, type Step, type Visualization } from "./model";

/** Insertion sort. The value being placed is held outside the array, which leaves a gap. */
export function insertionSort(input: readonly number[]): Step[] {
  const values: (number | "")[] = [...input];
  const steps: Step[] = [];
  const show = (text: string, sorted: number, active: number | undefined, held?: number) =>
    steps.push({
      text,
      figures: [
        {
          kind: "cells",
          label: "Array",
          indexes: true,
          cells: cells(values, (i) => ({
            tone: i === active ? "active" : i < sorted ? "chosen" : undefined,
          })),
        },
        { kind: "cells", label: "Held value", cells: held === undefined ? [] : cells([held]) },
      ],
    });
  show("The first value on its own is a sorted part of length 1.", 1, undefined);
  for (let i = 1; i < values.length; i++) {
    const held = at(input, i);
    values[i] = "";
    show(
      `Take out ${String(held)}. The values before it are sorted, and it needs a place among them.`,
      i,
      undefined,
      held,
    );
    let gap = i;
    while (gap > 0 && Number(values[gap - 1]) > held) {
      const larger = at(values, gap - 1);
      values[gap] = larger;
      values[gap - 1] = "";
      show(
        `${String(larger)} is larger than ${String(held)}, so it moves one place to the right.`,
        i + 1,
        gap,
        held,
      );
      gap--;
    }
    const left = gap > 0 ? values[gap - 1] : undefined;
    values[gap] = held;
    show(
      left === undefined
        ? `Nothing is left to compare. ${String(held)} goes to the start.`
        : `${String(left)} isn't larger than ${String(held)}, so ${String(held)} goes into the gap.`,
      i + 1,
      gap,
    );
  }
  show("Every value is in place. The array is sorted.", values.length, undefined);
  return steps;
}

/** Merge sort, with each merge shown value by value. */
export function mergeSort(input: readonly number[]): Step[] {
  const values = [...input];
  const steps: Step[] = [];
  const show = (
    text: string,
    [start, end]: readonly [number, number],
    left: readonly number[] = [],
    right: readonly number[] = [],
    merged: readonly number[] = [],
    taken: readonly [number, number] = [0, 0],
  ) =>
    steps.push({
      text,
      figures: [
        {
          kind: "cells",
          label: "Array",
          indexes: true,
          cells: cells(values, (i) => ({ tone: i >= start && i < end ? "chosen" : undefined })),
        },
        ...([left, right] as const).map((half, side) => ({
          kind: "cells" as const,
          label: side ? "Right half" : "Left half",
          cells: cells(half, (i) => ({
            tone: i < at(taken, side) ? "muted" : i === at(taken, side) ? "active" : undefined,
          })),
        })),
        { kind: "cells", label: "Merged", cells: cells(merged) },
      ],
    });
  const sort = (start: number, end: number) => {
    if (end - start < 2) return;
    const middle = Math.floor((start + end) / 2);
    show(
      `Split ${values.slice(start, end).join(", ")} into ${values.slice(start, middle).join(", ")} and ${values.slice(middle, end).join(", ")}. Sort each half first.`,
      [start, end],
    );
    sort(start, middle);
    sort(middle, end);
    const left = values.slice(start, middle);
    const right = values.slice(middle, end);
    const merged: number[] = [];
    let i = 0;
    let j = 0;
    show(
      `Both halves are sorted. Merge them by comparing their first remaining values.`,
      [start, end],
      left,
      right,
      merged,
    );
    while (i < left.length || j < right.length) {
      const a = left[i];
      const b = right[j];
      let text;
      if (b === undefined || (a !== undefined && a <= b)) {
        text =
          b === undefined
            ? `The right half is empty, so take ${String(a)}.`
            : `${String(a)} isn't larger than ${String(b)}, so take ${String(a)} from the left half.`;
        merged.push(at(left, i++));
      } else {
        text =
          a === undefined
            ? `The left half is empty, so take ${String(b)}.`
            : `${String(b)} is smaller than ${String(a)}, so take ${String(b)} from the right half.`;
        merged.push(at(right, j++));
      }
      show(text, [start, end], left, right, merged, [i, j]);
    }
    values.splice(start, merged.length, ...merged);
    show(`Copy the merged values back. This part is sorted.`, [start, end]);
  };
  sort(0, values.length);
  return steps;
}

/** One partition step of quicksort, with the last value as the pivot (Lomuto). */
export function partition(input: readonly number[]): Step[] {
  const values = [...input];
  const last = values.length - 1;
  const pivot = at(values, last);
  const steps: Step[] = [];
  let boundary = 0;
  const show = (text: string, scan: number, done = false) =>
    steps.push({
      text,
      figures: [
        {
          kind: "cells",
          label: "Array",
          indexes: true,
          cells: cells(values, (i) => ({
            tone: i === (done ? boundary : scan) ? "active" : i < boundary ? "chosen" : undefined,
            mark: marksAt(done ? { pivot: boundary } : { boundary, scan, pivot: last }, i),
          })),
        },
      ],
    });
  show(
    `The last value, ${String(pivot)}, is the pivot. Values up to the pivot will go before the boundary.`,
    -1,
  );
  for (let scan = 0; scan < last; scan++) {
    const value = at(values, scan);
    if (value > pivot) {
      show(`${String(value)} is larger than ${String(pivot)}, so it stays where it is.`, scan);
      continue;
    }
    const other = at(values, boundary);
    show(`${String(value)} isn't larger than ${String(pivot)}, so it belongs on the left.`, scan);
    values[boundary] = value;
    values[scan] = other;
    boundary++;
    show(
      scan === boundary - 1
        ? `It is already at the boundary. The boundary moves one place.`
        : `Swap ${String(value)} with ${String(other)} at the boundary. The boundary moves one place.`,
      scan,
    );
  }
  values[last] = at(values, boundary);
  values[boundary] = pivot;
  show(
    `Swap the pivot into the boundary. ${String(pivot)} is now at index ${String(boundary)}, its final place. Quicksort continues with the parts on both sides.`,
    -1,
    true,
  );
  return steps;
}

/** Binary search in a sorted array. */
export function binarySearch(values: readonly number[], target: number): Step[] {
  const steps: Step[] = [];
  let low = 0;
  let high = values.length - 1;
  const show = (text: string, mid = -1) =>
    steps.push({
      text,
      figures: [
        {
          kind: "cells",
          label: "Sorted array",
          indexes: true,
          cells: cells(values, (i) => ({
            tone: i === mid ? "active" : i < low || i > high ? "muted" : undefined,
            mark: marksAt({ low, mid, high }, i),
          })),
        },
      ],
    });
  show(`Look for ${String(target)}. It can be anywhere between low and high.`);
  while (low <= high) {
    const mid = low + Math.floor((high - low) / 2);
    const value = at(values, mid);
    show(`The middle of ${String(low)} and ${String(high)} is index ${String(mid)}.`, mid);
    if (value === target) {
      show(`The value is ${String(target)}. The search ends at index ${String(mid)}.`, mid);
      return steps;
    }
    if (value < target) {
      low = mid + 1;
      show(
        `${String(value)} is smaller than ${String(target)}, so everything up to index ${String(mid)} is out. Low moves to ${String(low)}.`,
      );
    } else {
      high = mid - 1;
      show(
        `${String(value)} is larger than ${String(target)}, so everything from index ${String(mid)} is out. High moves to ${String(high)}.`,
      );
    }
  }
  show(`Low has passed high, so nothing is left. ${String(target)} isn't in the array.`);
  return steps;
}

/** Finds two values with a given sum in a sorted array. */
export function twoPointers(values: readonly number[], target: number): Step[] {
  const steps: Step[] = [];
  let left = 0;
  let right = values.length - 1;
  const show = (text: string) =>
    steps.push({
      text,
      figures: [
        {
          kind: "cells",
          label: "Sorted array",
          indexes: true,
          cells: cells(values, (i) => ({
            tone:
              i === left || i === right ? "active" : i < left || i > right ? "muted" : undefined,
            mark: marksAt({ left, right }, i),
          })),
        },
      ],
    });
  show(`Find two values with the sum ${String(target)}. Start at both ends.`);
  while (left < right) {
    const a = at(values, left);
    const b = at(values, right);
    const sum = `${String(a)} + ${String(b)} = ${String(a + b)}`;
    if (a + b === target) {
      show(`${sum}. That is the target, so the search ends.`);
      return steps;
    }
    if (a + b < target) {
      left++;
      show(
        `${sum} is too small. ${String(a)} can't reach the target with any smaller partner, so left moves on.`,
      );
    } else {
      right--;
      show(
        `${sum} is too large. ${String(b)} can't reach the target with any larger partner, so right moves back.`,
      );
    }
  }
  show(`The pointers met, so no two values have the sum ${String(target)}.`);
  return steps;
}

/** Finds the longest run of different letters with a window that grows and shrinks. */
export function slidingWindow(text: string): Step[] {
  const letters = Array.from(text);
  const steps: Step[] = [];
  let start = 0;
  let best = "";
  const show = (message: string, end: number, active?: number) =>
    steps.push({
      text: message,
      figures: [
        {
          kind: "cells",
          label: "Text",
          indexes: true,
          cells: cells(letters, (i) => ({
            tone: i === active ? "active" : i >= start && i <= end ? "chosen" : undefined,
            mark: end < 0 ? undefined : marksAt({ start, end }, i),
          })),
        },
        { kind: "cells", label: "Longest so far", cells: cells(Array.from(best)) },
      ],
    });
  show("Find the longest run of letters without a repeat. The window is empty at first.", -1);
  for (let end = 0; end < letters.length; end++) {
    const letter = at(letters, end);
    const repeat = letters.indexOf(letter, start);
    if (repeat < end) {
      show(`The window grows by ${letter}, which it already contains.`, end, end);
      while (start <= repeat) {
        const removed = at(letters, start++);
        show(
          removed === letter
            ? `Remove ${removed} from the start. Now ${letter} is in the window only once.`
            : `Remove ${removed} from the start. The earlier ${letter} is still inside.`,
          end,
          end,
        );
      }
    }
    const size = end - start + 1;
    const longer = size > best.length;
    if (longer) best = letters.slice(start, end + 1).join("");
    show(
      `The window has ${plural(size, "different letter")}. ${longer ? "That is the longest so far." : `The longest still has ${String(best.length)}.`}`,
      end,
      end,
    );
  }
  show(`The longest run is ${best}, with ${plural(best.length, "letter")}.`, letters.length - 1);
  return steps;
}

export const arrayVisualizations: Record<string, Visualization> = {
  "insertion-sort": {
    title: "Insertion sort",
    legend: { active: "Moved in this step", chosen: "Sorted part" },
    examples: [
      { id: "sort", label: "6 values", steps: () => insertionSort([31, 12, 44, 27, 8, 36]) },
    ],
  },
  "merge-sort": {
    title: "Merge sort",
    legend: { active: "Compared next", chosen: "Part being sorted", muted: "Already taken" },
    examples: [{ id: "sort", label: "6 values", steps: () => mergeSort([6, 3, 8, 1, 7, 2]) }],
  },
  "quicksort-partition": {
    title: "Partition around a pivot",
    legend: { active: "Looked at now", chosen: "Not larger than the pivot" },
    examples: [{ id: "partition", label: "6 values", steps: () => partition([7, 2, 9, 4, 1, 5]) }],
  },
  "binary-search": {
    title: "Binary search",
    legend: { active: "Middle", muted: "Ruled out" },
    examples: [
      {
        id: "found",
        label: "Find 45",
        steps: () => binarySearch([4, 9, 13, 20, 27, 34, 45, 51, 68, 80], 45),
      },
      {
        id: "missing",
        label: "Find 40, which is missing",
        steps: () => binarySearch([4, 9, 13, 20, 27, 34, 45, 51, 68, 80], 40),
      },
    ],
  },
  "two-pointers": {
    title: "Two pointers from both ends",
    legend: { active: "The two pointers", muted: "Ruled out" },
    examples: [
      { id: "found", label: "Sum of 27", steps: () => twoPointers([2, 5, 9, 14, 18, 23], 27) },
      {
        id: "missing",
        label: "Sum of 24, which is missing",
        steps: () => twoPointers([2, 5, 9, 14, 18, 23], 24),
      },
    ],
  },
  "sliding-window": {
    title: "A window that grows and shrinks",
    legend: { active: "New letter", chosen: "Window" },
    examples: [{ id: "banking", label: "banking", steps: () => slidingWindow("banking") }],
  },
};
