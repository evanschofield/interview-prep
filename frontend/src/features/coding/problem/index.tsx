import { useQuery } from "@tanstack/react-query";
import { getRouteApi } from "@tanstack/react-router";

import { api } from "../../../api/client";
import { CodeBlock } from "../../../design/CodeBlock";
import { Markdown } from "../../../design/Markdown";
import { unwrap } from "../../../shell/api";
import { labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";

/** One problem: its statement, examples and constraints. */
export default function Problem() {
  const { slug } = getRouteApi("/problems/$slug").useParams();
  const problem = useQuery({
    queryKey: ["problem", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/problems/{slug}", { params: { path: { slug } }, signal })),
  });
  return (
    <Page title={problem.data?.title ?? (problem.isError ? "Problem" : undefined)} layout="prose">
      <QueryView query={problem} loading="Loading the problem" error="Can't open this problem">
        {(data) => (
          <>
            <p className="text-text-secondary">
              {[labelOf(data.difficulty), ...data.topics.map(labelOf)].join(", ")}
            </p>
            <Markdown>{data.statement}</Markdown>
            <h2 className="mt-2 text-lg font-semibold">Examples</h2>
            {data.examples.map((example) => (
              <div key={example.test_id} className="flex flex-col gap-2">
                <CodeBlock code={`Input:  ${example.input}\nOutput: ${example.output}`} />
                {example.explanation && <Markdown>{example.explanation}</Markdown>}
              </div>
            ))}
            <h2 className="mt-2 text-lg font-semibold">Constraints</h2>
            <Markdown>{data.constraints.map((line) => `- ${line}`).join("\n")}</Markdown>
          </>
        )}
      </QueryView>
    </Page>
  );
}
