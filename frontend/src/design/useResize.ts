import { useEffect, useRef, useState, type RefObject } from "react";

/**
 * Calls back when an element first appears, and when its size or the size of a direct child changes.
 * Children count because content can widen inside a box that keeps its size, for example when a font loads.
 */
export function useResize(
  ref: RefObject<HTMLElement | null>,
  onResize: (element: HTMLElement) => void,
): void {
  const latest = useRef(onResize);
  const observed = useRef<{ nodes: Element[]; observer: ResizeObserver }>(undefined);
  // Runs after every render, because the element or its children can be replaced.
  useEffect(() => {
    latest.current = onResize;
    const element = ref.current;
    const nodes = element ? [element, ...element.children] : [];
    const old = observed.current;
    if (old?.nodes.length === nodes.length && nodes.every((node, i) => node === old.nodes[i]))
      return;
    old?.observer.disconnect();
    observed.current = undefined;
    // jsdom has no ResizeObserver.
    if (!element || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(() => {
      latest.current(element);
    });
    for (const node of nodes) observer.observe(node);
    observed.current = { nodes, observer };
  });
  useEffect(
    () => () => {
      observed.current?.observer.disconnect();
      observed.current = undefined;
    },
    [],
  );
}

/** Attributes that let the keyboard scroll an element, present only while its content is too wide. */
export function useScrollFocus(ref: RefObject<HTMLElement | null>, label: string) {
  const [overflows, setOverflows] = useState(false);
  useResize(ref, (element) => {
    setOverflows(element.scrollWidth > element.clientWidth);
  });
  return overflows ? ({ tabIndex: 0, role: "group", "aria-label": label } as const) : {};
}
