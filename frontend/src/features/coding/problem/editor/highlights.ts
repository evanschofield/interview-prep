import { StateEffect, StateField, type EditorState } from "@codemirror/state";
import { Decoration, EditorView, type DecorationSet } from "@codemirror/view";

import type { Schemas } from "../../../../api/client";

/** A highlight from the tutor with an ID that is unique on the page. */
export interface TutorHighlight extends Readonly<Schemas["Highlight"]> {
  id: string;
}

interface Marks {
  highlights: readonly TutorHighlight[];
  active: string | undefined;
  decorations: DecorationSet;
}

export const showHighlights = StateEffect.define<readonly TutorHighlight[]>();
export const dropHighlights = StateEffect.define<readonly string[]>();
export const activateHighlight = StateEffect.define<string | undefined>();

function decorate(highlights: readonly TutorHighlight[], active: string | undefined) {
  return Decoration.set(
    highlights.map(({ id, start, end, category }) =>
      Decoration.mark({
        class: "tutor-mark",
        attributes: {
          "data-highlight-id": id,
          "data-category": category,
          ...(id === active ? { "data-active": "" } : {}),
        },
      }).range(start, end),
    ),
    true,
  );
}

/** Moves a highlight along with the text around it. Gives undefined if its own text is no longer the same. */
export function moveHighlight(
  highlight: TutorHighlight,
  changes: { mapPos: (position: number, side: number) => number; length: number },
  text: (from: number, to: number) => string,
): TutorHighlight | undefined {
  if (highlight.end > changes.length) return undefined;
  const start = changes.mapPos(highlight.start, 1);
  const end = changes.mapPos(highlight.end, -1);
  return end > start && text(start, end) === highlight.quote
    ? { ...highlight, start, end }
    : undefined;
}

/** The tutor's highlights in the code. One disappears as soon as its text changes. */
export const highlightField = StateField.define<Marks>({
  create: () => ({ highlights: [], active: undefined, decorations: Decoration.none }),
  update(value, transaction) {
    let { highlights, active } = value;
    if (transaction.docChanged && highlights.length)
      highlights = highlights.flatMap(
        (highlight) =>
          moveHighlight(highlight, transaction.changes, (from, to) =>
            transaction.state.doc.sliceString(from, to),
          ) ?? [],
      );
    for (const effect of transaction.effects) {
      if (effect.is(showHighlights)) highlights = effect.value;
      else if (effect.is(dropHighlights))
        highlights = highlights.filter(({ id }) => !effect.value.includes(id));
      else if (effect.is(activateHighlight)) active = effect.value;
    }
    if (highlights === value.highlights && active === value.active) return value;
    return { highlights, active, decorations: decorate(highlights, active) };
  },
  provide: (field) => EditorView.decorations.from(field, (value) => value.decorations),
});

/** The highlight around a position. The shortest wins where several overlap. */
export function highlightAt(state: EditorState, position: number): TutorHighlight | undefined {
  return state
    .field(highlightField)
    .highlights.filter(({ start, end }) => position >= start && position < end)
    .toSorted((a, b) => a.end - a.start - (b.end - b.start))[0];
}
