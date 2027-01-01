import { useLayoutEffect, useRef } from "react";

const isMac = () => /Mac|iPhone|iPad/.test(navigator.userAgent);

const NAMES: Record<string, string> = { Mod: "Ctrl", Enter: "Enter", Escape: "Esc" };
const MAC_NAMES: Record<string, string> = { Mod: "\u2318", Shift: "\u21e7", Alt: "\u2325" };

function keysOf(shortcut: string): string[] {
  const names = isMac() ? { ...NAMES, ...MAC_NAMES } : NAMES;
  return shortcut.split("+").map((key) => names[key] ?? key);
}

/** The value for `aria-keyshortcuts`. */
export function ariaShortcut(shortcut: string): string {
  return shortcut.replace("Mod", isMac() ? "Meta" : "Control");
}

/** Shows a shortcut such as `Mod+Enter` with the key names of this computer. */
export function Shortcut({ keys }: { keys: string }) {
  return (
    <kbd className="font-sans text-xs whitespace-nowrap text-text-secondary">
      {keysOf(keys).join(isMac() ? "" : "+")}
    </kbd>
  );
}

/**
 * Runs a handler for a shortcut anywhere on the page. `Mod` is Command on macOS and Ctrl elsewhere.
 * It runs before other handlers, so the code editor can't take the key first.
 */
export function useShortcut(shortcut: string, handler: () => void, enabled = true): void {
  const latest = useRef(handler);
  // Layout effects run before the page is painted. With a normal effect, a key pressed right after that would be lost.
  useLayoutEffect(() => {
    latest.current = handler;
  });
  useLayoutEffect(() => {
    if (!enabled) return;
    const parts = shortcut.split("+");
    const key = parts.at(-1)?.toLowerCase();
    const mod = parts.includes("Mod");
    const onKeyDown = (event: KeyboardEvent) => {
      const modPressed = isMac()
        ? event.metaKey && !event.ctrlKey
        : event.ctrlKey && !event.metaKey;
      if (
        event.key.toLowerCase() !== key ||
        modPressed !== mod ||
        event.shiftKey !== parts.includes("Shift") ||
        event.altKey !== parts.includes("Alt")
      )
        return;
      event.preventDefault();
      event.stopPropagation();
      if (!event.repeat) latest.current();
    };
    window.addEventListener("keydown", onKeyDown, { capture: true });
    return () => {
      window.removeEventListener("keydown", onKeyDown, { capture: true });
    };
  }, [shortcut, enabled]);
}
