import { QueryClient, queryOptions } from "@tanstack/react-query";

import { api, type Schemas } from "../api/client";

/** The backend answered with an `Error` body. Show `message`, and branch on `code`. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  constructor(status: number, body: Schemas["Error"]) {
    super(body.message);
    this.name = "ApiError";
    this.status = status;
    this.code = body.code;
  }
}

/** The backend didn't answer. The shell shows a banner, and pages show `OfflineState`. */
export class UnreachableError extends Error {
  constructor() {
    super("Can't reach the backend.");
    this.name = "UnreachableError";
  }
}

function isErrorBody(value: unknown): value is Schemas["Error"] {
  return typeof value === "object" && value !== null && "code" in value && "message" in value;
}

/**
 * Turns the result of an `api` call into data, or throws an `ApiError` or `UnreachableError`.
 *
 * @example queryFn: ({ signal }) => unwrap(api.GET("/problems", { signal }))
 */
export async function unwrap<Data>(
  call: Promise<{ data?: Data; error?: unknown; response: Response }>,
): Promise<Data> {
  let result;
  try {
    result = await call;
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new UnreachableError();
  }
  if (result.response.ok) return result.data as Data;
  // Anything but our own error body comes from a proxy in front of a stopped backend.
  if (!isErrorBody(result.error)) throw new UnreachableError();
  throw new ApiError(result.response.status, result.error);
}

/** Creates the query client. The backend is on this computer, so queries run without an internet connection too. */
export function createQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { networkMode: "always", retry: false, staleTime: 5_000 },
      mutations: { networkMode: "always", retry: false },
    },
  });
}

/**
 * Whether the last finished health check failed. The query's own status isn't enough,
 * because it goes back to "pending" during each new attempt.
 */
export function isDown(health: { errorUpdatedAt: number; dataUpdatedAt: number }): boolean {
  return health.errorUpdatedAt > health.dataUpdatedAt;
}

/** Component status and product name. Polled, and more often while the backend is unreachable. */
export const healthQuery = queryOptions({
  queryKey: ["health"],
  queryFn: ({ signal }) => unwrap(api.GET("/health", { signal })),
  refetchInterval: (query) => (isDown(query.state) ? 3_000 : 15_000),
});
