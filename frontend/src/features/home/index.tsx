import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { api, type Schemas } from "../../api/client";
import { buttonClasses } from "../../design/Button";
import { unwrap } from "../../shell/api";
import { formatDateTime, labelOf } from "../../shell/format";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";

function ContinueLink({ item }: { item: NonNullable<Schemas["Home"]["continue"]> }) {
  const className = buttonClasses("primary");
  const params = { slug: item.slug };
  switch (item.page_type) {
    case "problem":
      return (
        <Link to="/problems/$slug" params={params} className={className}>
          Continue
        </Link>
      );
    case "lesson":
      return (
        <Link to="/learn/$slug" params={params} className={className}>
          Continue
        </Link>
      );
    case "design":
      return (
        <Link to="/system-design/$slug" params={params} className={className}>
          Continue
        </Link>
      );
    case "rapid_fire":
      return (
        <Link to="/rapid-fire" className={className}>
          Continue
        </Link>
      );
    case "app":
      return null;
  }
}

function Row({
  heading,
  detail,
  action,
  children,
}: {
  heading: string;
  detail?: string | undefined;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="grid items-center gap-x-6 gap-y-2 border-b border-border py-4 @xl:grid-cols-[10rem_1fr_auto]">
      <h2 className="text-text-secondary">{heading}</h2>
      <div>
        <p className="font-semibold">{children}</p>
        {detail && <p className="text-text-secondary">{detail}</p>}
      </div>
      {action}
    </section>
  );
}

/** Answers "What should I do next?" */
export default function Home() {
  const home = useQuery({
    queryKey: ["home"],
    queryFn: ({ signal }) => unwrap(api.GET("/home", { signal })),
  });
  return (
    <Page title="Home">
      <QueryView query={home} loading="Loading your next steps" error="Can't load your next steps">
        {({ continue: last, reviews_due: due, suggested_problem: suggested }) => (
          <div className="border-t border-border">
            {last ? (
              <Row
                heading="Where you left off"
                detail={`Opened ${formatDateTime(last.last_opened_at)}`}
                action={<ContinueLink item={last} />}
              >
                {last.title}
              </Row>
            ) : (
              <Row
                heading="Where to start"
                detail="Lessons explain one topic at a time and take about 10 minutes."
                action={
                  <Link to="/learn" className={buttonClasses(suggested ? "secondary" : "primary")}>
                    Open Learn
                  </Link>
                }
              >
                {suggested ? "Read a lesson, or start with the problem below" : "Read a lesson"}
              </Row>
            )}
            <Row
              heading="Reviews due"
              detail={
                due === 0 ? "Questions come back here some time after you answer them." : undefined
              }
              action={
                <Link
                  to="/rapid-fire"
                  {...(due > 0 ? { hash: "due" } : {})}
                  className={buttonClasses()}
                >
                  Open rapid fire
                </Link>
              }
            >
              {due === 0 ? "Nothing is due" : due === 1 ? "1 question" : `${String(due)} questions`}
            </Row>
            {suggested ? (
              <Row
                heading="Suggested problem"
                detail={`${labelOf(suggested.difficulty)}. ${suggested.reason}`}
                action={
                  <Link
                    to="/problems/$slug"
                    params={{ slug: suggested.slug }}
                    className={buttonClasses(last ? "secondary" : "primary")}
                  >
                    Open problem
                  </Link>
                }
              >
                {suggested.title}
              </Row>
            ) : (
              <Row
                heading="Suggested problem"
                action={
                  <Link to="/problems" className={buttonClasses()}>
                    Open Problems
                  </Link>
                }
              >
                There is no suggestion right now
              </Row>
            )}
          </div>
        )}
      </QueryView>
    </Page>
  );
}
