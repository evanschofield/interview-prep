import { useRef, useState, type RefObject } from "react";

import { useResize } from "../../../design/useResize";

/** Tells whether a box scrolls. Only then should it take keyboard focus. */
export function useResizeOverflow(): { ref: RefObject<HTMLPreElement | null>; overflows: boolean } {
  const ref = useRef<HTMLPreElement>(null);
  const [overflows, setOverflows] = useState(false);
  useResize(ref, (element) => {
    setOverflows(element.scrollHeight > element.clientHeight);
  });
  return { ref, overflows };
}
