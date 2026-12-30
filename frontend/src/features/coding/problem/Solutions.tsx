import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { CodeBlock } from "../../../design/CodeBlock";
import { DescriptionList } from "../../../design/DescriptionList";
import { ConfirmDialog } from "../../../design/Dialog";
import { Markdown } from "../../../design/Markdown";
import { Select } from "../../../design/Select";
import { ErrorState } from "../../../design/States";
import { unwrap } from "../../../shell/api";
import { QueryView } from "../../../shell/QueryView";
import { LANGUAGE_NAMES, LANGUAGE_OPTIONS } from "../languages";

type Language = Schemas["Language"];

function Approaches({ problem, preferred }: { problem: Schemas["Problem"]; preferred: Language }) {
  const { slug } = problem;
  const available = LANGUAGE_OPTIONS.filter(({ value }) =>
    problem.solution_languages.includes(value),
  );
  const [chosen, setChosen] = useState<Language>();
  const wanted = chosen ?? preferred;
  const language = available.some(({ value }) => value === wanted)
    ? wanted
    : (available[0]?.value ?? "python");
  const solutions = useQuery({
    queryKey: ["solutions", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/problems/{slug}/solutions", { params: { path: { slug } }, signal })),
    staleTime: Infinity,
  });
  return (
    <QueryView query={solutions} loading="Loading the solutions" error="Can't load the solutions">
      {(all) => (
        <div className="flex max-w-[52rem] flex-col gap-4">
          {available.length > 1 ? (
            <div className="w-40">
              <Select
                label="Solution language"
                options={available}
                value={language}
                onValueChange={setChosen}
              />
            </div>
          ) : (
            <p>
              Solutions for this problem are only available in {LANGUAGE_NAMES[language]}. You can
              still solve it in any language.
            </p>
          )}
          {all.map((solution) => (
            <section
              key={solution.name}
              className="flex flex-col gap-3 not-first:border-t not-first:border-border not-first:pt-4"
            >
              <h2 className="text-lg font-semibold">{solution.name}</h2>
              <Markdown minHeadingLevel={3}>{solution.explanation}</Markdown>
              <DescriptionList
                items={[
                  ["Time", solution.time_complexity],
                  ["Space", solution.space_complexity],
                ]}
              />
              <div className="flex flex-col gap-1">
                <h3 className="font-semibold">Trade-offs</h3>
                <Markdown minHeadingLevel={4}>{solution.trade_offs}</Markdown>
              </div>
              {solution.code[language] === undefined ? (
                <p className="text-text-secondary">
                  This approach has no {LANGUAGE_NAMES[language]} code. It is available in{" "}
                  {LANGUAGE_OPTIONS.filter(({ value }) => solution.code[value] !== undefined)
                    .map(({ label }) => label)
                    .join(", ")}
                  .
                </p>
              ) : (
                <CodeBlock code={solution.code[language].trimEnd()} language={language} />
              )}
            </section>
          ))}
        </div>
      )}
    </QueryView>
  );
}

/** The solutions, after the user confirms once. The backend records the reveal. */
export function Solutions({
  problem,
  preferred,
}: {
  problem: Schemas["Problem"];
  /** The language of the editor. */
  preferred: Language;
}) {
  const { slug } = problem;
  const client = useQueryClient();
  const [asking, setAsking] = useState(false);
  const reveal = useMutation({
    mutationFn: () =>
      unwrap(api.POST("/problems/{slug}/solutions/reveal", { params: { path: { slug } } })),
    onSuccess: () => {
      client.setQueryData<Schemas["Problem"]>(
        ["problem", slug],
        (old) => old && { ...old, solutions_viewed: true },
      );
      for (const queryKey of [["problems"], ["progress"]])
        void client.invalidateQueries({ queryKey });
    },
  });
  return (
    <div className="px-5 py-3">
      {problem.solutions_viewed ? (
        <Approaches problem={problem} preferred={preferred} />
      ) : (
        <div className="flex max-w-prose flex-col items-start gap-3">
          <p className="text-text-secondary">
            Solutions explain one or more approaches, with their complexity and code.
          </p>
          <Button
            pending={reveal.isPending}
            onClick={() => {
              setAsking(true);
            }}
          >
            View solutions
          </Button>
          {reveal.isError && (
            <ErrorState title="Can't open the solutions" message={reveal.error.message} />
          )}
        </div>
      )}
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title="View solutions?"
        description="Working it out first is better practice."
        confirmLabel="View solutions"
        onConfirm={() => {
          reveal.mutate();
        }}
      />
    </div>
  );
}
