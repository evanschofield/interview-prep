import { EditorState } from "@codemirror/state";
import { expect, test } from "vitest";

import { highlightAt, highlightField, showHighlights, type TutorHighlight } from "./highlights";

const CODE = 'name = "\u{1F600}"\nreturn name\n';

function mark(quote: string, id = quote): TutorHighlight {
  const start = CODE.indexOf(quote);
  return {
    id,
    target: "code",
    start,
    end: start + quote.length,
    quote,
    category: "clue",
    note: "",
  };
}

function edit(from: number, to: number, insert: string) {
  const start = EditorState.create({ doc: CODE, extensions: highlightField }).update({
    effects: showHighlights.of([mark("return name"), mark("\u{1F600}")]),
  }).state;
  const { state } = start.update({ changes: { from, to, insert } });
  return state
    .field(highlightField)
    .highlights.map(({ start, end }) => state.doc.sliceString(start, end));
}

const at = CODE.indexOf("return name");

test("highlights move with their text, counted in UTF-16 units", () => {
  expect(edit(0, 0, "# \u{1F600}\n")).toEqual(["return name", "\u{1F600}"]);
});

test("text next to a highlight isn't part of it", () => {
  expect(edit(at, at, "x")).toContain("return name");
  expect(edit(at + 11, at + 11, "x")).toContain("return name");
});

test("an edit inside a highlight removes only that one", () => {
  expect(edit(at + 3, at + 3, "x")).toEqual(["\u{1F600}"]);
  expect(edit(at + 10, at + 11, "")).toEqual(["\u{1F600}"]);
  expect(edit(0, CODE.length, "")).toEqual([]);
});

test("the shortest highlight wins where two overlap", () => {
  const { state } = EditorState.create({ doc: CODE, extensions: highlightField }).update({
    effects: showHighlights.of([mark("return name"), mark("turn", "inner")]),
  });
  expect(highlightAt(state, at + 3)?.id).toBe("inner");
  expect(highlightAt(state, at)?.id).toBe("return name");
  expect(highlightAt(state, 0)).toBeUndefined();
});
