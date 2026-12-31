import { queryOptions } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { unwrap } from "../../shell/api";

export type Tier = Schemas["ModelTier"];

export const isBusy = ({ state }: Tier) => state === "downloading" || state === "verifying";

/** The models of this app and the hardware. Polled only while a download runs. */
export const modelsQuery = queryOptions({
  queryKey: ["models"],
  queryFn: ({ signal }) => unwrap(api.GET("/models", { signal })),
  refetchInterval: ({ state }) =>
    state.status !== "error" && state.data?.tiers.some(isBusy) ? 1_000 : false,
});

/** Formats a size as "6.5 GB". Model pages and disk tools of most systems count in powers of ten. */
export function formatBytes(bytes: number): string {
  return `${(bytes / 1e9).toFixed(1)} GB`;
}

/** Formats memory, which comes in powers of two, as "16 GB". */
export function formatMemory(megabytes: number): string {
  return `${String(Math.round(megabytes / 1024))} GB`;
}
