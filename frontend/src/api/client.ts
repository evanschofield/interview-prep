import createClient from "openapi-fetch";

import type { components, paths } from "./schema.gen";

/** Named schemas from the API contract. */
export type Schemas = components["schemas"];

/** Typed client for the local backend. */
export const api = createClient<paths>({
  baseUrl: `${window.location.origin}/api/v1`,
  // Looks up fetch on each call. The library otherwise keeps the original, which the mocks can't replace.
  fetch: (request) => globalThis.fetch(request),
});
