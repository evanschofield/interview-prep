import { useEffect, useRef } from "react";

import type { Schemas } from "../../../api/client";
import { Button, IconButton } from "../../../design/Button";
import { cx } from "../../../design/cx";
import { CloseIcon } from "../../../design/icons";
import { Markdown } from "../../../design/Markdown";
import type { TutorHighlight } from "./editor/highlights";

/** Names of the kinds of highlight. */
export const CATEGORIES: Record<Schemas["Highlight"]["category"], string> = {
  clue: "Clue",
  mistake: "Possible mistake",
  consider: "Something to consider",
};

function Note({
  highlight,
  active,
  onSelect,
  onDismiss,
}: {
  highlight: TutorHighlight;
  active: boolean;
  onSelect: () => void;
  onDismiss: () => void;
}) {
  const item = useRef<HTMLLIElement>(null);
  useEffect(() => {
    if (active) item.current?.scrollIntoView({ block: "nearest" });
  }, [active]);
  const { category, note, quote, target } = highlight;
  return (
    <li
      ref={item}
      className={cx(
        "flex items-start gap-1 rounded-sm border border-border",
        active && "bg-selected",
      )}
    >
      <button
        type="button"
        aria-pressed={active}
        onClick={onSelect}
        className="flex min-w-0 flex-1 flex-col gap-0.5 rounded-sm px-2 py-1.5 text-left hover:bg-raised"
      >
        <span className="text-sm text-text-secondary">
          {CATEGORIES[category]}, in {target === "code" ? "your code" : "the problem"}
        </span>
        <span>{note}</span>
        <span className="max-w-full truncate">
          <span className="tutor-mark font-mono text-sm" data-category={category}>
            {target === "code" ? quote : quote.replace(/`|\*\*/g, "")}
          </span>
        </span>
      </button>
      <IconButton label={`Dismiss note: ${note}`} icon={<CloseIcon />} onClick={onDismiss} />
    </li>
  );
}

/** One hint from Help Me: a message, a question and notes about highlighted text. */
export function Hint({
  hint,
  highlights,
  active,
  pending,
  onSelect,
  onDismiss,
  onMoreHelp,
}: {
  hint: Schemas["HelpResponse"];
  /** Those that are still on screen. */
  highlights: readonly TutorHighlight[];
  active: string | undefined;
  pending: boolean;
  onSelect: (id: string) => void;
  onDismiss: (ids: readonly string[]) => void;
  onMoreHelp: () => void;
}) {
  const last = hint.hint_level >= hint.max_level;
  return (
    <div className="flex max-w-[52rem] flex-col gap-3 px-5 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="font-semibold">
          Hint level {hint.hint_level} of {hint.max_level}
        </h2>
        <Button pending={pending} disabled={last} onClick={onMoreHelp}>
          More help
        </Button>
      </div>
      {hint.source === "authored" && (
        <p className="text-text-secondary">
          The tutor is unavailable, so this hint was written in advance. It doesn&apos;t take your
          code into account.
        </p>
      )}
      <Markdown minHeadingLevel={3}>{hint.message}</Markdown>
      {hint.question && (
        <div className="font-semibold">
          <Markdown minHeadingLevel={3}>{hint.question}</Markdown>
        </div>
      )}
      {highlights.length > 0 && (
        <>
          <ul aria-label="Notes" className="flex flex-col gap-2">
            {highlights.map((highlight) => (
              <Note
                key={highlight.id}
                highlight={highlight}
                active={highlight.id === active}
                onSelect={() => {
                  onSelect(highlight.id);
                }}
                onDismiss={() => {
                  onDismiss([highlight.id]);
                }}
              />
            ))}
          </ul>
          <div>
            <Button
              variant="quiet"
              onClick={() => {
                onDismiss(highlights.map(({ id }) => id));
              }}
            >
              Clear highlights
            </Button>
          </div>
        </>
      )}
      <p className="text-sm text-text-secondary">
        {last && "This is the last level. "}
        {hint.source === "model" && "The tutor can be wrong."}
      </p>
    </div>
  );
}
