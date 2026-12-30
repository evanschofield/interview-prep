import { setupServer } from "msw/node";

import { handlers } from "./handlers";

/** Intercepts API requests in Vitest. */
export const server = setupServer(...handlers);
