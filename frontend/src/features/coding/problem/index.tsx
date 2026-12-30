import { useQuery } from "@tanstack/react-query";
import { getRouteApi, Link } from "@tanstack/react-router";

import { api } from "../../../api/client";
import { buttonClasses } from "../../../design/Button";
import { ErrorState, LoadingState } from "../../../design/States";
import { ApiError, unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import { settingsQuery } from "./useSettings";
import { Workspace } from "./Workspace";

/** One problem: its statement, the editor, and the results. */
export default function Problem() {
  const { slug } = getRouteApi("/problems/$slug").useParams();
  const problem = useQuery({
    queryKey: ["problem", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/problems/{slug}", { params: { path: { slug } }, signal })),
  });
  // The language to start with comes from the settings. Without them the page uses the defaults.
  // A failed query is pending again during each new attempt, so this asks whether it has finished once.
  const settings = useQuery(settingsQuery);

  if (problem.data && settings.isFetched) return <Workspace key={slug} problem={problem.data} />;
  const { error } = problem;
  return (
    <Page title={problem.isError ? "Problem" : undefined}>
      {error instanceof ApiError && error.status === 404 ? (
        <>
          <ErrorState title="Can't find this problem" message={error.message} />
          <div>
            <Link to="/problems" className={buttonClasses()}>
              Go to Problems
            </Link>
          </div>
        </>
      ) : (
        <QueryView query={problem} loading="Loading the problem" error="Can't open this problem">
          {() => <LoadingState label="Loading the problem" />}
        </QueryView>
      )}
    </Page>
  );
}
