import { useQuery } from "@tanstack/react-query";
import { getRouteApi } from "@tanstack/react-router";

import { api } from "../../../api/client";
import { Markdown } from "../../../design/Markdown";
import { unwrap } from "../../../shell/api";
import { labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";

/** One system design prompt with its clarifications. */
export default function DesignPrompt() {
  const { slug } = getRouteApi("/system-design/$slug").useParams();
  const prompt = useQuery({
    queryKey: ["design-prompt", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/design-prompts/{slug}", { params: { path: { slug } }, signal })),
  });
  return (
    <Page
      title={prompt.data?.title ?? (prompt.isError ? "System design prompt" : undefined)}
      layout="prose"
    >
      <QueryView query={prompt} loading="Loading the prompt" error="Can't open this prompt">
        {(data) => (
          <>
            <p className="text-text-secondary">
              {[labelOf(data.difficulty), ...data.categories.map(labelOf)].join(", ")}
            </p>
            <Markdown>{data.prompt}</Markdown>
            <h2 className="mt-2 text-lg font-semibold">Clarifications</h2>
            <dl className="flex flex-col gap-3">
              {data.clarifications.map((item) => (
                <div key={item.question}>
                  <dt className="font-semibold">{item.question}</dt>
                  <dd className="text-text-secondary">{item.answer}</dd>
                </div>
              ))}
            </dl>
          </>
        )}
      </QueryView>
    </Page>
  );
}
