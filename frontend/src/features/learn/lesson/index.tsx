import { useQuery } from "@tanstack/react-query";
import { getRouteApi, Link } from "@tanstack/react-router";

import { api } from "../../../api/client";
import { Markdown } from "../../../design/Markdown";
import { unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";

/** One lesson with its self-check and related problems. */
export default function Lesson() {
  const { slug } = getRouteApi("/learn/$slug").useParams();
  const lesson = useQuery({
    queryKey: ["lesson", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/lessons/{slug}", { params: { path: { slug } }, signal })),
  });
  return (
    <Page title={lesson.data?.title ?? (lesson.isError ? "Lesson" : undefined)} layout="prose">
      <QueryView query={lesson} loading="Loading the lesson" error="Can't open this lesson">
        {(data) => (
          <>
            <Markdown variant="prose" headingIds>
              {data.body}
            </Markdown>
            <h2 className="mt-4 text-xl font-semibold">Self-check</h2>
            {data.self_check.map((item) => (
              <details key={item.question} className="border-b border-border pb-3">
                <summary className="cursor-pointer">{item.question}</summary>
                <p className="mt-2 text-text-secondary">{item.answer}</p>
              </details>
            ))}
            {data.related_problems.length > 0 && (
              <>
                <h2 className="mt-4 text-xl font-semibold">Practice</h2>
                <ul>
                  {data.related_problems.map((problem) => (
                    <li key={problem.slug}>
                      <Link to="/problems/$slug" params={{ slug: problem.slug }} className="link">
                        {problem.title}
                      </Link>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </>
        )}
      </QueryView>
    </Page>
  );
}
