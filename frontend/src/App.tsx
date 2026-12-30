import { useQuery } from "@tanstack/react-query";

import { api } from "./api/client";

/** Shows whether the backend, sandbox and tutor are reachable. */
export function App() {
  const health = useQuery({
    queryKey: ["health"],
    queryFn: async () => {
      const { data } = await api.GET("/health");
      if (!data) throw new Error("The backend returned an error.");
      return data;
    },
    retry: false,
  });

  return (
    <main className="p-6">
      {health.isPending && <p role="status">Connecting to the backend</p>}
      {health.isError && (
        <p role="alert">Can&apos;t reach the backend. Check that it is running.</p>
      )}
      {health.data && (
        <>
          <h1 className="text-lg">{health.data.product_name}</h1>
          <dl className="mt-4 grid w-64 grid-cols-2 gap-1">
            <dt className="text-text-secondary">Code sandbox</dt>
            <dd>{health.data.sandbox}</dd>
            <dt className="text-text-secondary">Tutor</dt>
            <dd>{health.data.tutor}</dd>
          </dl>
        </>
      )}
    </main>
  );
}
