import { useQuery } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { DescriptionList } from "../../design/DescriptionList";
import { unwrap } from "../../shell/api";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";

const LANGUAGES: Record<Schemas["Language"], string> = {
  python: "Python",
  java: "Java",
  cpp: "C++",
  javascript: "JavaScript",
  typescript: "TypeScript",
};
const onOff = (value: boolean) => (value ? "On" : "Off");

/** The saved settings. */
export default function Settings() {
  const settings = useQuery({
    queryKey: ["settings"],
    queryFn: ({ signal }) => unwrap(api.GET("/settings", { signal })),
  });
  return (
    <Page title="Settings">
      <QueryView query={settings} loading="Loading settings" error="Can't load the settings">
        {(data) => (
          <>
            <h2 className="text-lg font-semibold">Editor</h2>
            <DescriptionList
              items={[
                ["Default language", LANGUAGES[data.default_language]],
                ["Font size", `${String(data.editor_font_size)} px`],
                ["Vim keybindings", onOff(data.vim_mode)],
                ["Timer", onOff(data.show_timer)],
              ]}
            />
            <h2 className="mt-2 text-lg font-semibold">Tutor</h2>
            <DescriptionList
              items={[
                ["Tutor", onOff(data.tutor_enabled)],
                ["Model tier", data.tutor_tier ?? "Recommended for this computer"],
                [
                  "Unload when idle",
                  data.tutor_idle_minutes === 0
                    ? "Never"
                    : `After ${String(data.tutor_idle_minutes)} minutes`,
                ],
                ["Server", data.tutor_endpoint ?? "Bundled"],
              ]}
            />
          </>
        )}
      </QueryView>
    </Page>
  );
}
