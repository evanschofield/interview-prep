import { useId, useSyncExternalStore } from "react";

import { CheckIcon } from "../../../design/icons";
import { Markdown } from "../../../design/Markdown";
import { TextArea } from "../../../design/TextField";
import type { AttemptStore } from "../attempt";
import { STAGES, type Notes } from "../stages";

/** Same as the contract's `maxLength`. */
const MAX_LENGTH = 20_000;

/** One text box per stage, with what to think about in each. */
export function NotesEditor({ store, guidance }: { store: AttemptStore; guidance: Notes }) {
  const id = useId();
  const notes = useSyncExternalStore(store.subscribe, () => store.notes);
  return (
    <div className="@container">
      <div className="flex gap-6 px-4 py-3">
        <nav
          aria-label="Stages"
          className="sticky top-3 hidden w-40 shrink-0 self-start @2xl:block"
        >
          <ol className="flex flex-col">
            {STAGES.map(({ id: stage, name }, index) => (
              <li key={stage}>
                <a
                  href={`#${id}-${stage}`}
                  className="flex items-center gap-2 rounded-sm px-2 py-1 text-text-secondary hover:bg-raised hover:text-text"
                  onClick={(event) => {
                    // The address must stay the same, because it isn't a place that a link could open.
                    event.preventDefault();
                    document.getElementById(`${id}-${stage}`)?.scrollIntoView();
                    document
                      .querySelector<HTMLElement>(`#${CSS.escape(`${id}-${stage}`)} textarea`)
                      ?.focus({ preventScroll: true });
                  }}
                >
                  <span className="flex-1">
                    {index + 1}. {name}
                  </span>
                  {notes[stage].trim() !== "" && (
                    <>
                      <CheckIcon className="size-3.5 text-success" />
                      <span className="sr-only">, has notes</span>
                    </>
                  )}
                </a>
              </li>
            ))}
          </ol>
        </nav>
        <div className="flex max-w-prose min-w-0 flex-1 flex-col gap-6">
          {STAGES.map(({ id: stage, name }, index) => (
            <section key={stage} id={`${id}-${stage}`} className="flex scroll-mt-3 flex-col gap-2">
              <h2 className="text-lg font-semibold">
                {index + 1}. {name}
              </h2>
              <div className="text-text-secondary">
                <Markdown minHeadingLevel={3}>{guidance[stage]}</Markdown>
              </div>
              <TextArea
                label={`Notes on ${name}`}
                hideLabel
                rows={5}
                maxLength={MAX_LENGTH}
                value={notes[stage]}
                // Grows with the text where the browser can do that.
                style={{ fieldSizing: "content", minHeight: "7.5rem" }}
                onChange={(event) => {
                  store.setNote(stage, event.target.value);
                }}
              />
              {notes[stage].length > MAX_LENGTH - 500 && (
                <p className="text-sm text-text-secondary">
                  {MAX_LENGTH - notes[stage].length} characters left.
                </p>
              )}
            </section>
          ))}
        </div>
      </div>
    </div>
  );
}
