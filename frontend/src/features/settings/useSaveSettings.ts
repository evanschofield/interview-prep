import { useMutation, useQueryClient } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { announce } from "../../design/toast";
import { unwrap } from "../../shell/api";

type Settings = Schemas["Settings"];
export type SettingsChange = Schemas["SettingsChange"];

/** Saves only the given settings. The page shows a change at once and takes it back if saving fails. */
export function useSaveSettings() {
  const client = useQueryClient();
  return useMutation({
    // One at a time and in order, together with the settings on the problem page.
    scope: { id: "settings" },
    mutationFn: (body: SettingsChange) => unwrap(api.PATCH("/settings", { body })),
    onMutate: async (change) => {
      // The backend may refuse an address, so the page doesn't act on it before the answer.
      if ("tutor_endpoint" in change) return undefined;
      await client.cancelQueries({ queryKey: ["settings"] });
      const before = client.getQueryData<Settings>(["settings"]);
      client.setQueryData<Settings>(
        ["settings"],
        (old) => old && { ...old, ...(change as Partial<Settings>) },
      );
      return before;
    },
    onSuccess: (saved, change) => {
      // Another change may already be on its way, so this takes over only its own fields.
      const own = Object.keys(change).map((key) => [key, saved[key as keyof Settings]]);
      client.setQueryData<Settings>(
        ["settings"],
        (old) => old && { ...old, ...(Object.fromEntries(own) as Partial<Settings>) },
      );
      announce("Saved.");
      if (Object.keys(change).some((key) => key.startsWith("tutor_"))) {
        void client.invalidateQueries({ queryKey: ["tutor-status"] });
        void client.invalidateQueries({ queryKey: ["models"] });
      }
    },
    onError: (_, change, before) => {
      const own = Object.keys(change).map((key) => [key, before?.[key as keyof Settings]]);
      if (before)
        client.setQueryData<Settings>(
          ["settings"],
          (old) => old && { ...old, ...(Object.fromEntries(own) as Partial<Settings>) },
        );
      void client.invalidateQueries({ queryKey: ["settings"] });
    },
  });
}
