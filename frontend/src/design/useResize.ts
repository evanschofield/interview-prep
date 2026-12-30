import { useEffect, useRef, type RefObject } from "react";

/** Calls back when an element first appears and when its size changes. */
export function useResize(
  ref: RefObject<HTMLElement | null>,
  onResize: (element: HTMLElement) => void,
): void {
  const latest = useRef(onResize);
  useEffect(() => {
    latest.current = onResize;
  });
  useEffect(() => {
    const element = ref.current;
    // jsdom has no ResizeObserver.
    if (!element || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(() => {
      latest.current(element);
    });
    observer.observe(element);
    return () => {
      observer.disconnect();
    };
  }, [ref]);
}
