import { memo, type ReactNode } from "react";

import type { Schemas } from "../../../api/client";
import { Markdown, type MarkdownHighlight } from "../../../design/Markdown";
import { labelOf } from "../../../shell/format";
import { topicName } from "../topics";
import { Output } from "./Output";

function Heading({ children }: { children: ReactNode }) {
  return <h2 className="mt-2 text-lg font-semibold">{children}</h2>;
}

/** The statement with examples and constraints. The tutor's highlights are marked in the statement. */
export const Description = memo(function Description({
  problem,
  highlights,
  activeHighlight,
  onHighlightSelect,
}: {
  problem: Schemas["Problem"];
  highlights: readonly MarkdownHighlight[];
  activeHighlight: string | undefined;
  onHighlightSelect: (id: string) => void;
}) {
  return (
    <div className="flex max-w-prose flex-col gap-3 px-5 py-3">
      <p className="text-text-secondary">
        {[
          labelOf(problem.difficulty),
          problem.topics.map(topicName).join(", "),
          problem.bank === "community" && "Community bank",
          problem.status !== "not_started" && labelOf(problem.status),
          problem.solutions_viewed && "Solutions viewed",
        ]
          .filter(Boolean)
          .join(" \u00b7 ")}
      </p>
      <Markdown
        highlights={highlights}
        activeHighlight={activeHighlight}
        onHighlightSelect={onHighlightSelect}
      >
        {problem.statement}
      </Markdown>
      {problem.examples.length > 0 && <Heading>Examples</Heading>}
      {problem.examples.map((example, index) => (
        <section
          key={example.test_id}
          aria-label={`Example ${String(index + 1)}`}
          className="@container flex flex-col gap-2 not-first:mt-1"
        >
          <Output label="Input" text={example.input} />
          <Output label="Output" text={example.output} />
          {example.explanation && <Markdown>{example.explanation}</Markdown>}
        </section>
      ))}
      <Heading>Constraints</Heading>
      <Markdown>{problem.constraints.map((line) => `- ${line}`).join("\n")}</Markdown>
    </div>
  );
});
