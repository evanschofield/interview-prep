import { useRef, type ReactNode } from "react";

import { cx } from "./cx";
import { useScrollFocus } from "./useResize";

/** Scrolls sideways when its content is too wide, and only then takes keyboard focus. */
export function Scrollable({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const focus = useScrollFocus(ref, label);
  return (
    <div ref={ref} {...focus} className={cx("overflow-x-auto", className)}>
      {children}
    </div>
  );
}
