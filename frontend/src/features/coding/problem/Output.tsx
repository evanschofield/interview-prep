import { useState } from "react";

import { Button } from "../../../design/Button";
import { useResizeOverflow } from "./useResizeOverflow";

const PREVIEW = 4_000;

/** A labeled block of program text, inside a `@container`. It wraps, and long text starts shortened so the page stays fast. */
export function Output({
  label,
  text,
  note,
}: {
  label: string;
  text: string;
  note?: string | false | undefined;
}) {
  const [all, setAll] = useState(false);
  const { ref, overflows } = useResizeOverflow();
  const long = text.length > PREVIEW && !all;
  return (
    <div className="flex min-w-0 flex-col gap-1 @md:flex-row @md:gap-2">
      <p className="w-21 shrink-0 text-sm text-text-secondary @md:py-1.5">{label}</p>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <pre
          ref={ref}
          {...(overflows ? { tabIndex: 0, role: "group", "aria-label": label } : {})}
          className="max-h-48 overflow-y-auto rounded-sm border border-border bg-surface px-2 py-1 font-mono text-sm break-words whitespace-pre-wrap"
        >
          {text === "" ? (
            <span className="text-text-secondary">(empty)</span>
          ) : long ? (
            text.slice(0, PREVIEW)
          ) : (
            text
          )}
        </pre>
        {note && <p className="text-sm text-text-secondary">{note}</p>}
        {long && (
          <div className="flex items-center gap-2 text-sm text-text-secondary">
            This is the start of {text.length.toLocaleString()} characters.
            <Button
              variant="quiet"
              onClick={() => {
                setAll(true);
              }}
            >
              Show all
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
