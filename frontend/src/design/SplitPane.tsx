import {
  useId,
  useRef,
  useState,
  type KeyboardEvent,
  type PointerEvent,
  type ReactNode,
} from "react";

import { cx } from "./cx";

export interface SplitPaneProps {
  /** Accessible name of the divider, such as "Resize statement and editor". */
  label: string;
  /** `horizontal` puts the panes side by side. */
  direction?: "horizontal" | "vertical";
  first: ReactNode;
  second: ReactNode;
  /** Size of the first pane in percent. */
  defaultSize?: number;
  min?: number;
  max?: number;
  /** Remembers the size in this browser under this name. */
  storageKey?: string;
}

const STEP = 2;

function readSize(storageKey: string | undefined): number | undefined {
  const stored = storageKey && localStorage.getItem(`split:${storageKey}`);
  const size = stored ? Number(stored) : NaN;
  return Number.isFinite(size) ? size : undefined;
}

/**
 * Two panes with a divider. Drag it, or focus it and use the arrow keys, Home and End.
 * A double click or Enter restores the default size. The panes don't scroll by themselves.
 */
export function SplitPane({
  label,
  direction = "horizontal",
  first,
  second,
  defaultSize = 50,
  min = 20,
  max = 80,
  storageKey,
}: SplitPaneProps) {
  const id = useId();
  const container = useRef<HTMLDivElement>(null);
  const clamp = (value: number) => Math.min(max, Math.max(min, value));
  const [size, setSize] = useState(() => clamp(readSize(storageKey) ?? defaultSize));
  const horizontal = direction === "horizontal";

  const resize = (value: number) => {
    const next = Math.round(clamp(value) * 10) / 10;
    setSize(next);
    if (storageKey) localStorage.setItem(`split:${storageKey}`, String(next));
  };

  const onKeyDown = (event: KeyboardEvent) => {
    const targets: Record<string, number> = {
      [horizontal ? "ArrowLeft" : "ArrowUp"]: size - STEP,
      [horizontal ? "ArrowRight" : "ArrowDown"]: size + STEP,
      Home: min,
      End: max,
      Enter: defaultSize,
    };
    const target = targets[event.key];
    if (target === undefined) return;
    event.preventDefault();
    resize(target);
  };

  const onPointerMove = (event: PointerEvent) => {
    const box = container.current?.getBoundingClientRect();
    if (!box || !event.currentTarget.hasPointerCapture(event.pointerId)) return;
    resize(
      horizontal
        ? ((event.clientX - box.left) / box.width) * 100
        : ((event.clientY - box.top) / box.height) * 100,
    );
  };

  return (
    <div ref={container} className={cx("flex h-full min-h-0 w-full", !horizontal && "flex-col")}>
      <div
        id={id}
        className="min-h-0 min-w-0 shrink-0 overflow-hidden"
        style={{ flexBasis: `${String(size)}%` }}
      >
        {first}
      </div>
      <div
        role="separator"
        tabIndex={0}
        aria-label={label}
        aria-controls={id}
        aria-orientation={horizontal ? "vertical" : "horizontal"}
        aria-valuenow={Math.round(size)}
        aria-valuemin={min}
        aria-valuemax={max}
        onKeyDown={onKeyDown}
        onDoubleClick={() => {
          resize(defaultSize);
        }}
        onPointerDown={(event) => {
          event.currentTarget.setPointerCapture(event.pointerId);
        }}
        onPointerMove={onPointerMove}
        className={cx(
          "group relative z-10 flex shrink-0 touch-none items-center justify-center bg-border hover:bg-accent focus-visible:bg-accent",
          // The line is thin, and the area that reacts to the pointer is 24px as WCAG 2.5.8 asks.
          "after:absolute after:content-['']",
          horizontal
            ? "w-px cursor-col-resize after:inset-y-0 after:-inset-x-3"
            : "h-px cursor-row-resize after:inset-x-0 after:-inset-y-3",
        )}
      />
      <div className="min-h-0 min-w-0 flex-1 overflow-hidden">{second}</div>
    </div>
  );
}
