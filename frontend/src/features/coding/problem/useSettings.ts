import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api, type Schemas } from "../../../api/client";
import { toast } from "../../../design/toast";
import { unwrap } from "../../../shell/api";

type Settings = Schemas["Settings"];

/** The settings that the problem page uses. */
export type EditorSettings = Pick<
  Settings,
  "default_language" | "editor_font_size" | "vim_mode" | "show_timer"
>;

const FALLBACK: EditorSettings = {
  default_language: "python",
  editor_font_size: 14,
  vim_mode: false,
  show_timer: false,
};

export const settingsQuery = queryOptions({
  queryKey: ["settings"],
  queryFn: ({ signal }) => unwrap(api.GET("/settings", { signal })),
});

/** The editor settings, and a function that changes some of them for good. */
export function useSettings(): [EditorSettings, (change: Partial<EditorSettings>) => void] {
  const client = useQueryClient();
  const settings = useQuery(settingsQuery);
  const update = useMutation({
    // One at a time, because each request replaces all settings.
    scope: { id: "settings" },
    mutationFn: async (change: Partial<EditorSettings>) => {
      const current = await unwrap(api.GET("/settings"));
      return unwrap(api.PUT("/settings", { body: { ...current, ...change } }));
    },
    onMutate: (change) => {
      client.setQueryData<Settings>(["settings"], (old) => old && { ...old, ...change });
    },
    onError: (error) => {
      toast(`Can't save the settings. ${error.message}`, "error");
    },
    onSettled: () => client.invalidateQueries({ queryKey: ["settings"] }),
  });
  return [settings.data ?? FALLBACK, update.mutate];
}
