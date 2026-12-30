import { Tooltip as Base } from "@base-ui/react/tooltip";
import type { ReactElement, ReactNode } from "react";

import { Shortcut } from "./shortcuts";

export interface TooltipProps {
  content: ReactNode;
  /** Such as `Mod+Enter`. */
  shortcut?: string | undefined;
  /** One focusable element, which must have its own accessible name. */
  children: ReactElement;
}

/** Extra help on hover and focus. Touch and screen reader users don't get it, so never put needed information here. */
export function Tooltip({ content, shortcut, children }: TooltipProps) {
  return (
    <Base.Root>
      <Base.Trigger delay={400} render={children} />
      <Base.Portal>
        <Base.Positioner sideOffset={6} className="z-50">
          <Base.Popup className="flex max-w-72 items-baseline gap-2 rounded-sm border border-control bg-raised px-2 py-1 text-sm text-text">
            {content}
            {shortcut && <Shortcut keys={shortcut} />}
          </Base.Popup>
        </Base.Positioner>
      </Base.Portal>
    </Base.Root>
  );
}
