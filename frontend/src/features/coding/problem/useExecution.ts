import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";

import { api, type Schemas } from "../../../api/client";
import { announce, toast } from "../../../design/toast";
import { unwrap } from "../../../shell/api";
import { summarize, type RunKind } from "./verdicts";

/** What was sent, so the page can tell whether the code has changed since. */
export interface Execution extends Readonly<Schemas["CodeRequest"]> {
  kind: RunKind;
  customInputs: string[];
}

/**
 * Runs or submits code. Only one request per problem runs at a time. It continues when the user leaves the page,
 * and its result then arrives as a notification.
 */
export function useExecution({ slug, title }: Schemas["Problem"]) {
  const client = useQueryClient();
  const mutationKey = ["execute", slug];
  const mounted = useRef(false);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);

  const mutation = useMutation({
    mutationKey,
    mutationFn: async ({ kind, language, code, customInputs }: Execution) => {
      const params = { path: { slug } };
      if (kind === "run")
        return unwrap(
          api.POST("/problems/{slug}/run", {
            params,
            body: { language, code, custom_inputs: customInputs },
          }),
        );
      const { result } = await unwrap(
        api.POST("/problems/{slug}/submissions", { params, body: { language, code } }),
      );
      return result;
    },
    onSuccess: (result, { kind }) => {
      const summary = summarize(result, kind);
      if (mounted.current) announce(summary);
      else toast(`${title}: ${summary}`, result.verdict === "accepted" ? "success" : "info");
    },
    onError: (error, { kind }) => {
      if (!mounted.current) toast(`${title}: Can't ${kind} your code. ${error.message}`, "error");
    },
    onSettled: (_result, _error, { kind }) => {
      if (kind === "run") return;
      for (const queryKey of [
        ["submissions", slug],
        ["problem", slug],
        ["problems"],
        ["home"],
        ["progress"],
      ])
        void client.invalidateQueries({ queryKey });
    },
  });

  return {
    ...mutation,
    /** Checks the running requests themselves, because a second key press can come before the next render. */
    execute: (execution: Execution): boolean => {
      if (client.isMutating({ mutationKey }) > 0) return false;
      mutation.mutate(execution);
      return true;
    },
  };
}
