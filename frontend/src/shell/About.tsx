import { useQuery } from "@tanstack/react-query";

import attribution from "../../../ATTRIBUTION.md?raw";
import { DescriptionList } from "../design/DescriptionList";
import { Markdown } from "../design/Markdown";
import { healthQuery } from "./api";
import { Page } from "./Page";
import { QueryView } from "./QueryView";

const STATUS = { ready: "Ready", loading: "Loading", unavailable: "Unavailable", off: "Off" };

/** Version, component status, and the licenses and attribution from ATTRIBUTION.md. */
export default function About() {
  const health = useQuery(healthQuery);
  return (
    <Page title="About" layout="prose">
      <QueryView query={health} loading="Loading the version" error="Can't load the version">
        {(data) => (
          <DescriptionList
            items={[
              ["Version", data.version],
              ["Code sandbox", STATUS[data.sandbox]],
              ["Tutor", STATUS[data.tutor]],
            ]}
          />
        )}
      </QueryView>
      <p className="text-text-secondary">
        This app is free and non-commercial. It runs on this computer and sends no telemetry.
      </p>
      <Markdown>{attribution}</Markdown>
    </Page>
  );
}
