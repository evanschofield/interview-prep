import { useRef, useState, type ReactNode } from "react";

import { cx } from "./cx";
import { useResize } from "./useResize";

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
  const [overflows, setOverflows] = useState(false);
  useResize(ref, (element) => {
    setOverflows(element.scrollWidth > element.clientWidth);
  });
  return (
    <div
      ref={ref}
      {...(overflows ? { tabIndex: 0, role: "group", "aria-label": label } : {})}
      className={cx("overflow-x-auto", className)}
    >
      {children}
    </div>
  );
}
