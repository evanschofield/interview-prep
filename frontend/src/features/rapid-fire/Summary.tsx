import { Link } from "@tanstack/react-router";
import { useEffect, useRef } from "react";

import { Button } from "../../design/Button";
import { Markdown } from "../../design/Markdown";
import { Table, type Column } from "../../design/Table";
import { InlineMarkdown } from "./InlineMarkdown";
import { byTopic, type Session, type TopicResult } from "./session";
import { topicLabel } from "./topics";

const COLUMNS: Column<TopicResult>[] = [
  { id: "topic", header: "Topic", cell: ({ topic }) => topicLabel(topic) },
  { id: "correct", header: "Right", cell: ({ correct }) => correct, align: "right", width: "6rem" },
  { id: "total", header: "Answered", cell: ({ total }) => total, align: "right", width: "7rem" },
];

const WHY = {
  time: "The time is up.",
  stopped: "You ended the session.",
  no_questions: "There are no more questions for these filters.",
};

/** What went well in a session and what to read again. */
export function Summary({
  session: { answered, ended = "stopped", filters },
  onAgain,
  onClose,
}: {
  session: Session;
  onAgain: () => void;
  onClose: () => void;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, []);
  const missed = answered.filter(({ correct }) => !correct);
  const reviewsDone = ended === "no_questions" && filters.dueOnly;
  return (
    <div className="flex max-w-prose flex-col gap-5">
      <div>
        <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold outline-none">
          Summary
        </h2>
        <p className="text-text-secondary">
          {reviewsDone ? "You have answered everything that was due." : WHY[ended]}
        </p>
        <p className="mt-2">
          {answered.length === 0
            ? "You answered no questions."
            : `${String(answered.length - missed.length)} of ${String(answered.length)} right.`}
          {missed.length > 0 && " The missed questions come back for review tomorrow."}
        </p>
      </div>
      <div className="flex flex-wrap gap-2">
        {!reviewsDone && (
          <Button variant="primary" onClick={onAgain}>
            Practice again
          </Button>
        )}
        <Button onClick={onClose}>Choose topics</Button>
      </div>
      {answered.length > 0 && (
        <Table
          label="Results by topic"
          columns={COLUMNS}
          rows={byTopic(answered)}
          rowKey={({ topic }) => topic}
        />
      )}
      {missed.length > 0 && (
        <section>
          <h3 className="font-semibold">Missed questions</h3>
          <ul className="mt-1">
            {missed.map(({ item, answer, lesson_slug }) => (
              <li
                key={item.item_id}
                className="flex flex-col gap-2 border-b border-border py-3 last:border-0"
              >
                <Markdown minHeadingLevel={4}>{item.prompt}</Markdown>
                <div className="text-text-secondary">
                  {item.options ? (
                    <p>
                      Answer: <InlineMarkdown>{answer}</InlineMarkdown>
                    </p>
                  ) : (
                    <Markdown minHeadingLevel={4}>{answer}</Markdown>
                  )}
                </div>
                <Link to="/learn/$slug" params={{ slug: lesson_slug }} className="link w-fit">
                  Read the lesson
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
