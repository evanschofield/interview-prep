import { useLayoutEffect, useRef } from "react";

/**
 * Runs single keys such as `1` anywhere on the page, for a page that is used without a mouse. It ignores keys that belong
 * to a text field, a dialog, a menu or a browser shortcut.
 */
export function useKeys(handlers: Partial<Record<string, () => void>>): void {
  const latest = useRef(handlers);
  // Layout effects run before the page is painted. With a normal effect, a key pressed right after that would be lost.
  useLayoutEffect(() => {
    latest.current = handlers;
  });
  useLayoutEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.repeat) return;
      if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
      const { target } = event;
      if (!(target instanceof HTMLElement)) return;
      if (target.closest("input, textarea, select, [contenteditable], [role=dialog], [role=menu]"))
        return;
      // The focused control handles Enter and Space itself.
      if (event.key === "Enter" && target.closest("a, button, summary, [role=separator]")) return;
      // The tutor panel is a page of its own next to this one.
      if (target !== document.body && !target.closest("main")) return;
      const handler = latest.current[event.key];
      if (!handler) return;
      event.preventDefault();
      handler();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
    };
  }, []);
}
