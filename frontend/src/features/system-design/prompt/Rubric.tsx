import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { ErrorIcon } from "../../../design/icons";
import { Markdown } from "../../../design/Markdown";
import { unwrap } from "../../../shell/api";
import { InlineMarkdown } from "../../rapid-fire/InlineMarkdown";
import { STAGES } from "../stages";

type Review = Schemas["DesignReview"];
type Mark = Schemas["RubricMarks"][string];

const MARKS: { id: Mark; label: string }[] = [
  { id: "covered", label: "Covered" },
  { id: "partly", label: "Partly" },
  { id: "missed", label: "Missed" },
];

/** What a good answer includes. The user compares it with the notes and marks each point. */
export function Rubric({ slug, review }: { slug: string; review: Review }) {
  const id = useId();
  const client = useQueryClient();
  const { rubric } = review;
  // The query cache tells the page about a change a moment later, which would undo a click on a radio button.
  const [marks, setMarks] = useState(review.marks);
  const save = useMutation({
    // One at a time, so the last of several quick marks wins.
    scope: { id: `marks-${slug}` },
    mutationFn: (body: Schemas["RubricMarks"]) =>
      unwrap(api.PUT("/design-prompts/{slug}/review/marks", { params: { path: { slug } }, body })),
  });
  const mark = (item: string, value: Mark) => {
    const next = { ...marks, [item]: value };
    setMarks(next);
    client.setQueryData<Review>(["design-review", slug], (old) => old && { ...old, marks: next });
    save.mutate(next);
  };
  const count = (value: Mark) => rubric.filter((item) => marks[item.id] === value).length;
  const marked = rubric.filter((item) => marks[item.id] !== undefined).length;

  return (
    <div className="flex max-w-prose flex-col gap-5 px-4 py-3">
      <div>
        <h2 className="text-lg font-semibold">Rubric</h2>
        <p className="text-text-secondary">
          Compare each point with your notes and mark it yourself. The marks are only for you.
        </p>
        <p className="mt-2">
          {marked} of {rubric.length} marked
          {marked > 0 &&
            `: ${MARKS.map((item) => `${String(count(item.id))} ${item.label.toLowerCase()}`).join(", ")}`}
        </p>
        {save.isError && (
          <div role="alert" className="mt-2 flex items-center gap-2">
            <ErrorIcon className="size-4 text-error" />
            <p>Can&apos;t save your marks. {save.error.message}</p>
            <Button
              onClick={() => {
                save.mutate(marks);
              }}
            >
              Try again
            </Button>
          </div>
        )}
      </div>
      {STAGES.map(({ id: stage, name }) => {
        const items = rubric.filter((item) => item.stage === stage);
        return (
          items.length > 0 && (
            <section key={stage} aria-labelledby={`${id}-${stage}`}>
              <h3 id={`${id}-${stage}`} className="border-b border-border pb-1 font-semibold">
                {name}
              </h3>
              {items.map((item) => (
                <fieldset key={item.id} className="border-b border-border py-3">
                  <legend className="float-left w-full">
                    <InlineMarkdown>{item.criterion}</InlineMarkdown>
                  </legend>
                  <div className="clear-both text-text-secondary">
                    <Markdown>{item.look_for}</Markdown>
                  </div>
                  <div className="mt-2 flex gap-5">
                    {MARKS.map(({ id: value, label }) => (
                      <label key={value} className="flex min-h-6 items-center gap-2">
                        <input
                          type="radio"
                          name={`${id}-${item.id}`}
                          checked={marks[item.id] === value}
                          onChange={() => {
                            mark(item.id, value);
                          }}
                          className="size-4 accent-accent"
                        />
                        {label}
                      </label>
                    ))}
                  </div>
                </fieldset>
              ))}
            </section>
          )
        );
      })}
    </div>
  );
}
