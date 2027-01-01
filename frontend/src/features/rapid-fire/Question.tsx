import { Link } from "@tanstack/react-router";
import { useLayoutEffect, useRef, useState, type ReactNode } from "react";

import { Button } from "../../design/Button";
import { cx } from "../../design/cx";
import { CheckIcon, CloseIcon } from "../../design/icons";
import { Markdown } from "../../design/Markdown";
import { TextArea } from "../../design/TextField";
import { labelOf } from "../../shell/format";
import { useTutorPage } from "../../shell/tutor";
import { InlineMarkdown } from "./InlineMarkdown";
import type { Session } from "./session";
import { topicLabel } from "./topics";
import { useKeys } from "./useKeys";
import type { AnswerBody } from "./useSession";

const FORMATS: Record<NonNullable<Session["current"]>["item"]["format"], string> = {
  flashcard: "Flashcard",
  multiple_choice: "Multiple choice",
  true_false: "True or false",
  complexity: "Complexity",
  which_structure: "Which structure fits",
};

function Digit({ children }: { children: ReactNode }) {
  return (
    <kbd
      aria-hidden="true"
      className="flex size-5 shrink-0 items-center justify-center rounded-sm border border-control font-sans text-xs text-text-secondary"
    >
      {children}
    </kbd>
  );
}

/** One question, and after the answer its explanation. */
export function Question({
  current: { item, option: chosen, reveal },
  busy,
  onAnswer,
  onNext,
  last,
}: {
  current: NonNullable<Session["current"]>;
  busy: boolean;
  onAnswer: (body: AnswerBody) => void;
  onNext: () => void;
  /** The time is up, so the summary comes next. */
  last: boolean;
}) {
  const { item_id, format, topic, difficulty, prompt, options } = item;
  useTutorPage({ page_type: "rapid_fire", page_id: String(item_id) });
  const [reason, setReason] = useState("");
  const heading = useRef<HTMLHeadingElement>(null);
  const next = useRef<HTMLButtonElement>(null);
  const grade = useRef<HTMLButtonElement>(null);

  const graded = typeof reveal?.correct === "boolean";
  const revealed = reveal !== undefined;
  // Focus goes to what comes next, so the whole session works with one hand on the keyboard.
  useLayoutEffect(() => {
    (graded ? next : revealed ? grade : heading).current?.focus();
  }, [graded, revealed]);

  const choose = (option: number) => {
    onAnswer({
      option,
      ...(format === "true_false" && reason.trim() ? { reason: reason.trim() } : {}),
    });
  };
  const keys: Partial<Record<string, () => void>> = {};
  if (options && !revealed)
    options.forEach((_, index) => {
      keys[String(index + 1)] = () => {
        choose(index);
      };
    });
  if (!options && !revealed)
    keys["Enter"] = () => {
      onAnswer({});
    };
  if (revealed && !graded) {
    keys["1"] = () => {
      onAnswer({ self_correct: true });
    };
    keys["2"] = () => {
      onAnswer({ self_correct: false });
    };
  }
  if (graded) keys["Enter"] = onNext;
  useKeys(keys);

  return (
    <article className="flex max-w-prose flex-col gap-4">
      <div>
        <h2 ref={heading} tabIndex={-1} className="text-sm text-text-secondary outline-none">
          {FORMATS[format]}, {topicLabel(topic)}, {labelOf(difficulty).toLowerCase()}
        </h2>
        <div className="mt-2">
          <Markdown variant="prose" minHeadingLevel={3}>
            {prompt}
          </Markdown>
        </div>
      </div>

      {format === "true_false" && !revealed && (
        <TextArea
          label="Your reason (optional)"
          rows={2}
          maxLength={1000}
          value={reason}
          onChange={(event) => {
            setReason(event.target.value);
          }}
        />
      )}
      {options && (
        <ol className="flex flex-col gap-2" aria-label="Options">
          {options.map((option, index) => {
            const right = reveal?.correct_option === index;
            const picked = chosen === index;
            return (
              <li key={option}>
                {revealed ? (
                  <div
                    className={cx(
                      "flex min-h-10 items-center gap-3 rounded-sm border px-3 py-2",
                      right
                        ? "border-success"
                        : picked
                          ? "border-error"
                          : "border-border text-text-secondary",
                    )}
                  >
                    <Digit>{index + 1}</Digit>
                    <span className="min-w-0 flex-1 break-words">
                      <InlineMarkdown>{option}</InlineMarkdown>
                    </span>
                    {(right || picked) && (
                      <span className="flex shrink-0 items-center gap-1.5 text-sm">
                        {right ? (
                          <CheckIcon className="size-4 text-success" />
                        ) : (
                          <CloseIcon className="size-4 text-error" />
                        )}
                        {right ? (picked ? "Your answer, right" : "Right answer") : "Your answer"}
                      </span>
                    )}
                  </div>
                ) : (
                  <button
                    type="button"
                    aria-keyshortcuts={String(index + 1)}
                    aria-disabled={busy || undefined}
                    onClick={() => {
                      choose(index);
                    }}
                    className="flex min-h-10 w-full items-center gap-3 rounded-sm border border-control px-3 py-2 text-left hover:bg-raised"
                  >
                    <Digit>{index + 1}</Digit>
                    <span className="min-w-0 flex-1 break-words">
                      <InlineMarkdown>{option}</InlineMarkdown>
                    </span>
                  </button>
                )}
              </li>
            );
          })}
        </ol>
      )}
      {!options && !revealed && (
        <div className="flex items-center gap-3">
          <Button
            pending={busy}
            onClick={() => {
              onAnswer({});
            }}
          >
            Show the answer
          </Button>
          <p className="text-text-secondary">Say your answer first.</p>
        </div>
      )}

      {reveal && (
        <section aria-label="Answer" className="flex flex-col gap-3 border-l-2 border-control pl-4">
          {graded && (
            <p className="flex items-center gap-2 font-semibold">
              {reveal.correct ? (
                <CheckIcon className="size-4 text-success" />
              ) : (
                <CloseIcon className="size-4 text-error" />
              )}
              {reveal.correct ? "Right" : "Not right"}
            </p>
          )}
          {!options && <Markdown>{reveal.answer}</Markdown>}
          <div className="text-text-secondary">
            <Markdown>{reveal.explanation}</Markdown>
          </div>
          {reason.trim() && (
            <div>
              <p className="text-sm text-text-secondary">Your reason</p>
              <p className="break-words whitespace-pre-wrap">{reason}</p>
            </div>
          )}
          <Link to="/learn/$slug" params={{ slug: reveal.lesson_slug }} className="link w-fit">
            Read the lesson
          </Link>
        </section>
      )}
      {revealed && !graded && (
        <div className="flex flex-wrap items-center gap-2">
          <Button
            ref={grade}
            pending={busy}
            aria-keyshortcuts="1"
            onClick={() => {
              onAnswer({ self_correct: true });
            }}
          >
            <Digit>1</Digit>I knew it
          </Button>
          <Button
            pending={busy}
            aria-keyshortcuts="2"
            onClick={() => {
              onAnswer({ self_correct: false });
            }}
          >
            <Digit>2</Digit>I didn&apos;t know it
          </Button>
        </div>
      )}
      {graded && (
        <div className="flex flex-wrap items-center gap-2">
          <Button ref={next} variant="primary" pending={busy} onClick={onNext}>
            {last ? "Show the summary" : "Next question"}
          </Button>
          {format === "true_false" && reveal.correct && (
            <Button
              variant="quiet"
              disabled={busy}
              onClick={() => {
                onAnswer({ self_correct: false });
              }}
            >
              My reason was wrong
            </Button>
          )}
        </div>
      )}
    </article>
  );
}
