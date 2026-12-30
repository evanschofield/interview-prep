import { CSPProvider } from "@base-ui/react/csp-provider";
import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { useState } from "react";

import { createQueryClient } from "./shell/api";
import { createAppRouter } from "./shell/routes";

/** The whole app. Tests pass a router with a memory history. */
export function App({ router }: { router?: ReturnType<typeof createAppRouter> }) {
  const [state] = useState(() => ({
    client: createQueryClient(),
    router: router ?? createAppRouter(),
  }));
  return (
    <QueryClientProvider client={state.client}>
      {/* A strict Content Security Policy blocks style elements, and our components don't need the ones from Base UI. */}
      <CSPProvider disableStyleElements>
        <RouterProvider router={state.router} />
      </CSPProvider>
    </QueryClientProvider>
  );
}
