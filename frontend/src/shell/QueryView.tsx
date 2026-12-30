import type { UseQueryResult } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { ErrorState, LoadingState, OfflineState } from "../design/States";
import { UnreachableError } from "./api";

export interface QueryViewProps<Data> {
  query: UseQueryResult<Data>;
  /** Such as "Loading problems". */
  loading: string;
  /** Such as "Can't load the problems". */
  error: string;
  children: (data: Data) => ReactNode;
}

/** Shows the loading, error and offline states of a query, and its data when there is some. */
export function QueryView<Data>({ query, loading, error: title, children }: QueryViewProps<Data>) {
  const [lastError, setLastError] = useState<Error | null>(null);
  if (query.error && query.error !== lastError) setLastError(query.error);
  if (query.data !== undefined) return children(query.data);
  // A retry clears the error and starts over as pending. Keep the message on screen until the retry finishes.
  const error = query.error ?? (query.errorUpdateCount > 0 ? lastError : null);
  if (!error) return <LoadingState label={loading} />;
  const retry = {
    onRetry: () => {
      void query.refetch();
    },
    retrying: query.isFetching,
  };
  if (error instanceof UnreachableError) return <OfflineState {...retry} />;
  return <ErrorState title={title} message={error.message} {...retry} />;
}
