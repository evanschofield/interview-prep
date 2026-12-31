import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { CheckIcon } from "../../design/icons";
import { EmptyState } from "../../design/States";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";
import { bySection, lessonsQuery, sectionName } from "./lessons";

/** All lessons by section, in the order of the backend. */
export default function Learn() {
  const lessons = useQuery(lessonsQuery);
  return (
    <Page title="Learn">
      <QueryView query={lessons} loading="Loading lessons" error="Can't load the lessons">
        {(all) =>
          all.length === 0 ? (
            <EmptyState title="No lessons are installed." />
          ) : (
            <div className="flex flex-col gap-6">
              {bySection(all).map(([section, items]) => (
                <section key={section} aria-labelledby={`section-${section}`}>
                  <div className="flex items-baseline justify-between border-b border-border pb-2">
                    <h2 id={`section-${section}`} className="text-lg font-semibold">
                      {sectionName(section)}
                    </h2>
                    <p className="text-text-secondary">
                      {items.filter(({ completed }) => completed).length} of {items.length} read
                    </p>
                  </div>
                  <ul>
                    {items.map((lesson) => (
                      <li
                        key={lesson.slug}
                        className="grid grid-cols-[1fr_auto] gap-x-6 border-b border-border py-2 @2xl:grid-cols-[14rem_1fr_4rem]"
                      >
                        <Link
                          to="/learn/$slug"
                          params={{ slug: lesson.slug }}
                          className="text-accent hover:underline"
                        >
                          {lesson.title}
                        </Link>
                        <span className="col-span-2 row-start-2 text-text-secondary @2xl:col-span-1 @2xl:row-start-auto">
                          {lesson.summary}
                        </span>
                        <span className="text-right text-text-secondary">
                          {lesson.completed ? (
                            <span className="inline-flex items-center gap-1.5">
                              <CheckIcon className="size-3.5 text-success" />
                              Read
                            </span>
                          ) : (
                            `${String(lesson.minutes)} min`
                          )}
                        </span>
                      </li>
                    ))}
                  </ul>
                </section>
              ))}
            </div>
          )
        }
      </QueryView>
    </Page>
  );
}
