import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";

import { Button } from "../../design/Button";
import { announce } from "../../design/toast";
import { useShortcut } from "../../design/shortcuts";
import { useTutorSlot } from "../../shell/tutor";
import { limitSelection, pageKey, updateDraft } from "./drafts";

const SETTLE_MS = 200;
const GAP = 6;
const HEIGHT = 32;
const WIDTH = 128;

interface Offer {
  text: string;
  left: number;
  top: number;
}

/** Finds the selected text of the page and a visible place next to its end. */
function readSelection(): Offer | undefined {
  const main = document.getElementById("main");
  const selection = document.getSelection();
  if (!main || !selection || selection.isCollapsed || selection.rangeCount === 0) return undefined;
  const range = selection.getRangeAt(0).cloneRange();
  if (!range.intersectsNode(main)) return undefined;
  const inside = main.contains(range.commonAncestorContainer);
  if (!inside) {
    // "Select all" also takes the navigation. Keep the part that is on the page.
    if (!main.contains(range.startContainer)) range.setStart(main, 0);
    if (!main.contains(range.endContainer)) range.setEnd(main, main.childNodes.length);
  }
  const start = range.startContainer;
  const element = start instanceof Element ? start : start.parentElement;
  if (element?.closest("input, textarea, [contenteditable='true']")) return undefined;
  const text = (inside ? selection : range).toString().trim();
  if (!text) return undefined;

  const end = [...range.getClientRects()].findLast(({ width }) => width > 0);
  const page = main.getBoundingClientRect();
  if (!end || end.bottom < page.top || range.getBoundingClientRect().top > page.bottom)
    return undefined;
  return {
    text,
    left: Math.max(page.left + GAP, Math.min(end.right, page.right - WIDTH - GAP * 3)),
    top: Math.max(page.top + GAP, Math.min(end.bottom + GAP, page.bottom - HEIGHT - GAP)),
  };
}

/**
 * Offers "Ask about this" next to selected lesson text. The next Tab after a selection goes to the button, because it
 * comes after the page in the reading order and would otherwise be far away. The shell shows this on lessons.
 */
export default function AskAboutSelection() {
  const { page, setOpen } = useTutorSlot();
  const [offer, setOffer] = useState<Offer>();
  const button = useRef<HTMLButtonElement>(null);
  const dismissed = useRef<string>(undefined);
  /** The selection whose first Tab was already used. */
  const visited = useRef<string>(undefined);
  const visible = offer !== undefined;

  const refresh = useCallback(() => {
    const next = readSelection();
    if (next?.text !== dismissed.current) dismissed.current = undefined;
    if (!next) visited.current = undefined;
    setOffer(dismissed.current === undefined ? next : undefined);
  }, []);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    let pressed = false;
    const schedule = () => {
      clearTimeout(timer);
      // While the mouse is down the selection is still changing.
      if (!pressed) timer = setTimeout(refresh, SETTLE_MS);
    };
    const down = () => {
      pressed = true;
      clearTimeout(timer);
    };
    const up = () => {
      pressed = false;
      schedule();
    };
    // The user may have selected text before this code was loaded.
    schedule();
    const listeners = new AbortController();
    const { signal } = listeners;
    document.addEventListener("selectionchange", schedule, { signal });
    window.addEventListener("pointerdown", down, { signal });
    // A drag can start before this code is loaded.
    window.addEventListener(
      "pointermove",
      (event) => {
        if (event.buttons !== 0) down();
      },
      { signal },
    );
    window.addEventListener("pointerup", up, { signal });
    window.addEventListener("pointercancel", up, { signal });
    return () => {
      clearTimeout(timer);
      listeners.abort();
    };
  }, [refresh]);

  useEffect(() => {
    if (!visible) return;
    announce("Press Tab to ask the tutor about the selected text.");
    const move = () => {
      refresh();
    };
    window.addEventListener("scroll", move, { capture: true, passive: true });
    window.addEventListener("resize", move);
    return () => {
      window.removeEventListener("scroll", move, { capture: true });
      window.removeEventListener("resize", move);
    };
  }, [visible, refresh]);

  // A layout effect, so that Tab works from the moment the button is on screen.
  useLayoutEffect(() => {
    if (!offer) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Tab" || event.shiftKey || visited.current === offer.text) return;
      const active = document.activeElement;
      if (active !== document.body && !active?.closest("#main")) return;
      visited.current = offer.text;
      event.preventDefault();
      button.current?.focus();
    };
    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () => {
      window.removeEventListener("keydown", onKeyDown, { capture: true });
    };
  }, [offer]);

  useShortcut(
    "Escape",
    () => {
      dismissed.current = offer?.text;
      setOffer(undefined);
      if (document.activeElement === button.current) document.getElementById("main")?.focus();
    },
    visible,
  );

  if (!offer) return null;
  return (
    <section
      aria-label="Selected text"
      className="fixed z-30"
      style={{ left: offer.left, top: offer.top }}
      // Pressing the button must not clear the selection first.
      onMouseDown={(event) => {
        event.preventDefault();
      }}
    >
      <Button
        ref={button}
        onClick={() => {
          // The selection may have changed since the button was last placed.
          const { text } = readSelection() ?? offer;
          updateDraft(pageKey(page), { selection: limitSelection(text), focus: true });
          document.getSelection()?.removeAllRanges();
          setOffer(undefined);
          setOpen(true);
        }}
      >
        Ask about this
      </Button>
    </section>
  );
}
