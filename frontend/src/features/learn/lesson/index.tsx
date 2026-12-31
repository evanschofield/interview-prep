import { useQuery } from "@tanstack/react-query";
import { getRouteApi, Link } from "@tanstack/react-router";
import { useMemo } from "react";

import { api } from "../../../api/client";
import { buttonClasses } from "../../../design/Button";
import { ErrorState } from "../../../design/States";
import { ApiError, unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import { Contents, contentsOf, LessonContent } from "./Lesson";
import { Sidebar } from "./Sidebar";

/** One lesson, with the list of all lessons on the left and its own headings on the right. */
export default function LessonPage() {
  const { slug } = getRouteApi("/learn/$slug").useParams();
  const lesson = useQuery({
    queryKey: ["lesson", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/lessons/{slug}", { params: { path: { slug } }, signal })),
  });
  const { data, error } = lesson;
  const headings = useMemo(() => contentsOf(data?.body ?? ""), [data?.body]);
  return (
    <div className="flex">
      <Sidebar current={slug} />
      <div className="min-w-0 flex-1">
        <Page title={data?.title ?? (lesson.isError ? "Lesson" : undefined)} layout="prose">
          <Link to="/learn" className="link -order-1 w-fit @3xl:hidden">
            All lessons
          </Link>
          {error instanceof ApiError && error.status === 404 ? (
            <>
              <ErrorState title="Can't find this lesson" message={error.message} />
              <div>
                <Link to="/learn" className={buttonClasses()}>
                  Go to Learn
                </Link>
              </div>
            </>
          ) : (
            <QueryView query={lesson} loading="Loading the lesson" error="Can't open this lesson">
              {(loaded) => <LessonContent key={slug} lesson={loaded} headings={headings} />}
            </QueryView>
          )}
        </Page>
      </div>
      {data && (
        <nav
          aria-labelledby="on-this-page"
          className="sticky top-0 hidden max-h-[calc(100dvh-3rem)] w-52 shrink-0 self-start overflow-y-auto py-5 pr-4 @6xl:block"
        >
          <h2 id="on-this-page" className="mb-2 text-sm font-semibold">
            On this page
          </h2>
          <Contents headings={headings} />
        </nav>
      )}
    </div>
  );
}
