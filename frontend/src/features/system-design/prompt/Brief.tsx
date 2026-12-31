import { useEffect, useRef, useState } from "react";

import type { Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { Markdown } from "../../../design/Markdown";
import { labelOf } from "../../../shell/format";
import { InlineMarkdown } from "../../rapid-fire/InlineMarkdown";

/** The prompt, and the answers of the interviewer one at a time. */
export function Brief({ prompt }: { prompt: Schemas["DesignPrompt"] }) {
  const { slug, clarifications } = prompt;
  const key = `design-clarifications:${slug}`;
  const [shown, setShown] = useState(() => Number(localStorage.getItem(key)) || 0);
  const list = useRef<HTMLDListElement>(null);
  const revealed = useRef(false);
  const left = clarifications.length - shown;

  // The new answer is what the user wants to read next, also with a screen reader.
  useEffect(() => {
    if (revealed.current)
      list.current?.querySelector<HTMLElement>(":scope > div:last-child")?.focus();
  }, [shown]);

  return (
    <div className="flex max-w-prose flex-col gap-4 pr-4 pb-4">
      <p className="text-text-secondary">
        {[labelOf(prompt.difficulty), ...prompt.categories.map(labelOf)].join(", ")}
      </p>
      <Markdown minHeadingLevel={3}>{prompt.prompt}</Markdown>
      {clarifications.length > 0 && (
        <section aria-labelledby="clarifications" className="flex flex-col items-start gap-3">
          <h2 id="clarifications" className="text-lg font-semibold">
            Clarifications
          </h2>
          <p className="text-text-secondary">
            Decide what you would ask the interviewer first. Then compare it with these questions.
          </p>
          <dl ref={list} className="flex w-full flex-col gap-3">
            {clarifications.slice(0, shown).map((item) => (
              <div key={item.question} tabIndex={-1} className="outline-none">
                <dt className="font-semibold">
                  <InlineMarkdown>{item.question}</InlineMarkdown>
                </dt>
                <dd className="mt-1 text-text-secondary">
                  <Markdown>{item.answer}</Markdown>
                </dd>
              </div>
            ))}
          </dl>
          {left > 0 && (
            <Button
              onClick={() => {
                revealed.current = true;
                localStorage.setItem(key, String(shown + 1));
                setShown(shown + 1);
              }}
            >
              {shown === 0 ? "Show the first question" : "Show the next question"} ({left} left)
            </Button>
          )}
        </section>
      )}
    </div>
  );
}
