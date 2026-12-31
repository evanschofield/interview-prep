import { useQuery, useQueryClient } from "@tanstack/react-query";
import { getRouteApi, Link } from "@tanstack/react-router";
import { useState } from "react";

import { api, type Schemas } from "../../../api/client";
import { buttonClasses } from "../../../design/Button";
import { ErrorState } from "../../../design/States";
import { announce } from "../../../design/toast";
import { ApiError, unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import { unsavedAttempt } from "../attempt";
import { Review } from "./Review";
import { Workspace } from "./Workspace";

function Prompt({ prompt }: { prompt: Schemas["DesignPrompt"] }) {
  const client = useQueryClient();
  // An attempt stays open here until the user finishes it, even if the prompt is read again meanwhile.
  const [working, setWorking] = useState(
    () => prompt.status !== "reviewed" || unsavedAttempt(client, prompt.slug) !== undefined,
  );
  if (working)
    return (
      <Workspace
        prompt={prompt}
        onReviewed={() => {
          setWorking(false);
        }}
      />
    );
  return (
    <Review
      prompt={prompt}
      onRestart={() => {
        localStorage.removeItem(`design-clarifications:${prompt.slug}`);
        announce("You can start your new attempt.");
        setWorking(true);
      }}
    />
  );
}

/** One system design prompt: the open attempt, or the review of the finished one. */
export default function DesignPrompt() {
  const { slug } = getRouteApi("/system-design/$slug").useParams();
  const prompt = useQuery({
    queryKey: ["design-prompt", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/design-prompts/{slug}", { params: { path: { slug } }, signal })),
  });
  if (prompt.data) return <Prompt key={slug} prompt={prompt.data} />;
  const { error } = prompt;
  return (
    <Page title={prompt.isError ? "System design prompt" : undefined}>
      {error instanceof ApiError && error.status === 404 ? (
        <>
          <ErrorState title="Can't find this prompt" message={error.message} />
          <div>
            <Link to="/system-design" className={buttonClasses()}>
              Go to System design
            </Link>
          </div>
        </>
      ) : (
        <QueryView query={prompt} loading="Loading the prompt" error="Can't open this prompt">
          {() => null}
        </QueryView>
      )}
    </Page>
  );
}
