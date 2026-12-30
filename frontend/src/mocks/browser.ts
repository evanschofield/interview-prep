import { setupWorker } from "msw/browser";

import { handlers } from "./handlers";

/** Intercepts API requests in the browser when Vite runs in mock mode. */
export const worker = setupWorker(...handlers);
