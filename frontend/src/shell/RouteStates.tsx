import { Link, type ErrorComponentProps } from "@tanstack/react-router";

import { buttonClasses } from "../design/Button";
import { EmptyState, ErrorState } from "../design/States";
import { Page } from "./Page";

/** For an address that no route matches. */
export function NotFound() {
  return (
    <Page title="Page not found">
      <EmptyState
        title="Nothing is at this address."
        action={
          <Link to="/" className={buttonClasses()}>
            Go to Home
          </Link>
        }
      />
    </Page>
  );
}

/** For a page that failed to load or threw while rendering. */
export function RouteError({ error }: ErrorComponentProps) {
  return (
    <Page title="This page stopped working">
      <ErrorState
        title="Reload the page to continue"
        message={error instanceof Error ? error.message : "Unknown error"}
        onRetry={() => {
          window.location.reload();
        }}
      />
    </Page>
  );
}
