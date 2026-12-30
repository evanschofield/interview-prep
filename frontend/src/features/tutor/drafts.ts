import { useSyncExternalStore } from "react";

import type { Schemas } from "../../api/client";

/** Limits from the API contract. */
export const MAX_MESSAGE = 4000;
export const MAX_SELECTION = 2000;

/** What the user is about to send from a page. */
export interface Draft {
  text: string;
  /** Lesson text from "Ask about this". */
  selection?: string | undefined;
  /** The message box should take focus. */
  focus?: boolean;
}

const EMPTY: Draft = { text: "" };
// Outside React, because the panel unmounts when it closes and "Ask about this" works while it is closed.
const drafts = new Map<string, Draft>();
const listeners = new Set<() => void>();

/** Identifies a page in maps and query keys. */
export function pageKey({ page_type, page_id }: Schemas["PageRef"]): string {
  return `${page_type}/${page_id}`;
}

export function getDraft(key: string): Draft {
  return drafts.get(key) ?? EMPTY;
}

export function updateDraft(key: string, change: Partial<Draft>): void {
  drafts.set(key, { ...getDraft(key), ...change });
  for (const listener of listeners) listener();
}

/** Forgets all drafts. For tests. */
export function resetDrafts(): void {
  drafts.clear();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** The unsent message of a page. It survives closing the panel and changing pages, but not a reload. */
export function useDraft(key: string): Draft {
  return useSyncExternalStore(subscribe, () => getDraft(key));
}

/** Shortens selected text to what the contract allows, without cutting a character in half. */
export function limitSelection(text: string): string {
  if (text.length <= MAX_SELECTION) return text;
  return text.slice(0, MAX_SELECTION).replace(/[\uD800-\uDBFF]$/, "");
}
