import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { ConfirmDialog } from "../../../design/Dialog";
import { Markdown } from "../../../design/Markdown";
import { SplitPane } from "../../../design/SplitPane";
import { Tabs } from "../../../design/Tabs";
import { unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import { InlineMarkdown } from "../../rapid-fire/InlineMarkdown";
import { STAGES, type Notes } from "../stages";
import { FeedbackPanel } from "./FeedbackPanel";
import { Rubric } from "./Rubric";
import { useFeedback } from "./useFeedback";

function YourNotes({ prompt, notes }: { prompt: string; notes: Notes }) {
  return (
    <div className="flex max-w-prose flex-col gap-4 pr-4 pb-4">
      <h2 className="text-lg font-semibold">Your notes</h2>
      <details>
        <summary className="w-fit cursor-pointer text-text-secondary hover:text-text">
          Prompt
        </summary>
        <div className="mt-2">
          <Markdown minHeadingLevel={3}>{prompt}</Markdown>
        </div>
      </details>
      {STAGES.map(({ id, name }) => (
        <section key={id}>
          <h3 className="font-semibold">{name}</h3>
          {notes[id].trim() ? (
            // The user's own text, shown as it was typed.
            <p className="mt-1 break-words whitespace-pre-wrap">{notes[id]}</p>
          ) : (
            <p className="mt-1 text-text-secondary">No notes.</p>
          )}
        </section>
      ))}
    </div>
  );
}

function SampleAnswer({ review }: { review: Schemas["DesignReview"] }) {
  const { sample_answer, alternatives, follow_ups } = review;
  return (
    <div className="flex max-w-prose flex-col gap-5 px-4 py-3">
      <div>
        <h2 className="text-lg font-semibold">Sample answer</h2>
        <p className="text-text-secondary">This is one good design, not the only one.</p>
      </div>
      {STAGES.map(
        ({ id, name }) =>
          sample_answer[id] && (
            <section key={id} className="flex flex-col gap-1">
              <h3 className="font-semibold">{name}</h3>
              <Markdown minHeadingLevel={4}>{sample_answer[id]}</Markdown>
            </section>
          ),
      )}
      {alternatives.length > 0 && (
        <section>
          <h3 className="font-semibold">Alternatives</h3>
          <dl className="mt-1 flex flex-col gap-3">
            {alternatives.map(({ choice, when_better }) => (
              <div key={choice}>
                <dt>
                  <InlineMarkdown>{choice}</InlineMarkdown>
                </dt>
                <dd className="text-text-secondary">
                  <Markdown>{when_better}</Markdown>
                </dd>
              </div>
            ))}
          </dl>
        </section>
      )}
      {follow_ups.length > 0 && (
        <section>
          <h3 className="font-semibold">Follow-up questions</h3>
          <p className="text-text-secondary">An interviewer might ask these next.</p>
          <ol className="mt-1 flex list-decimal flex-col gap-2 pl-5">
            {follow_ups.map((question) => (
              <li key={question}>
                <Markdown>{question}</Markdown>
              </li>
            ))}
          </ol>
        </section>
      )}
    </div>
  );
}

/** A finished attempt: the notes on the left, and the rubric, AI feedback and sample answer on the right. */
export function Review({
  prompt,
  onRestart,
}: {
  prompt: Schemas["DesignPrompt"];
  onRestart: () => void;
}) {
  const { slug } = prompt;
  const [asking, setAsking] = useState(false);
  // Here and not in its tab, so that switching tabs doesn't stop it.
  const feedback = useFeedback(slug);
  const review = useQuery({
    queryKey: ["design-review", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/design-prompts/{slug}/review", { params: { path: { slug } }, signal })),
  });
  return (
    <Page
      title={prompt.title}
      layout="fill"
      actions={
        <Button
          onClick={() => {
            setAsking(true);
          }}
        >
          Start a new attempt
        </Button>
      }
    >
      <QueryView query={review} loading="Loading the review" error="Can't open the review">
        {(data) => (
          <div className="min-h-0 flex-1">
            <SplitPane
              label="Resize notes and review"
              storageKey="design-review"
              defaultSize={42}
              first={
                <div
                  tabIndex={0}
                  role="region"
                  aria-label="Your notes"
                  className="h-full overflow-y-auto -outline-offset-2"
                >
                  <YourNotes prompt={prompt.prompt} notes={data.notes} />
                </div>
              }
              second={
                <Tabs
                  label="Review"
                  tabs={[
                    {
                      id: "rubric",
                      label: "Rubric",
                      keepMounted: true,
                      content: <Rubric slug={slug} review={data} />,
                    },
                    {
                      id: "feedback",
                      label: "AI feedback",
                      content: (
                        <FeedbackPanel
                          feedback={feedback}
                          hasNotes={STAGES.some(({ id }) => data.notes[id].trim() !== "")}
                        />
                      ),
                    },
                    {
                      id: "sample",
                      label: "Sample answer",
                      keepMounted: true,
                      content: <SampleAnswer review={data} />,
                    },
                  ]}
                />
              }
            />
          </div>
        )}
      </QueryView>
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title="Start a new attempt?"
        description="You start with empty notes and an empty canvas. When you first change something, this review closes, and your notes and marks from it can't be opened again."
        confirmLabel="Start a new attempt"
        onConfirm={onRestart}
      />
    </Page>
  );
}
