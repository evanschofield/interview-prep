import { useQuery } from "@tanstack/react-query";

import { toast } from "../../design/toast";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";
import { settingsQuery } from "../coding/problem/useSettings";
import { EditorSettings } from "./EditorSettings";
import { ModelList } from "./ModelList";
import { TutorSettings } from "./TutorSettings";
import { useSaveSettings, type SettingsChange } from "./useSaveSettings";
import { YourData } from "./YourData";

/** Every setting, the models of the tutor, and the user's data. A change is saved at once. */
export default function Settings() {
  const settings = useQuery(settingsQuery);
  const save = useSaveSettings();
  const change = (next: SettingsChange) => {
    save.mutate(next, {
      onError: (error) => {
        toast(`Can't save this setting. ${error.message}`, "error");
      },
    });
  };
  return (
    <Page title="Settings" layout="prose">
      <QueryView query={settings} loading="Loading settings" error="Can't load the settings">
        {(data) => (
          <div className="flex flex-col gap-8">
            <EditorSettings settings={data} onChange={change} />
            <TutorSettings settings={data} onChange={change} />
            <ModelList ownServer={data.tutor_endpoint !== null} />
            <YourData />
          </div>
        )}
      </QueryView>
    </Page>
  );
}
