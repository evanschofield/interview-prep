import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { api } from "../../api/client";
import { EmptyState } from "../../design/States";
import { unwrap } from "../../shell/api";
import { labelOf } from "../../shell/format";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";

/** All lessons by section, in the order of the backend. */
export default function Learn() {
  const lessons = useQuery({
    queryKey: ["lessons"],
    queryFn: ({ signal }) => unwrap(api.GET("/lessons", { signal })),
  });
  return (
    <Page title="Learn">
      <QueryView query={lessons} loading="Loading lessons" error="Can't load the lessons">
        {(all) =>
          all.length === 0 ? (
            <EmptyState title="No lessons are installed." />
          ) : (
            [...Map.groupBy(all, (lesson) => lesson.section)].map(([section, items]) => (
              <section key={section}>
                <h2 className="border-b border-border pb-2 text-lg font-semibold">
                  {labelOf(section)}
                </h2>
                <ul>
                  {items.map((lesson) => (
                    <li
                      key={lesson.slug}
                      className="grid gap-x-6 border-b border-border py-2 @2xl:grid-cols-[14rem_1fr_auto]"
                    >
                      <Link
                        to="/learn/$slug"
                        params={{ slug: lesson.slug }}
                        className="text-accent hover:underline"
                      >
                        {lesson.title}
                      </Link>
                      <span className="text-text-secondary">{lesson.summary}</span>
                      <span className="text-text-secondary">
                        {lesson.completed ? "Read" : `${String(lesson.minutes)} min`}
                      </span>
                    </li>
                  ))}
                </ul>
              </section>
            ))
          )
        }
      </QueryView>
    </Page>
  );
}
