import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { Schemas } from "../../api/client";
import { Button } from "../../design/Button";
import { Select } from "../../design/Select";
import { TextField } from "../../design/TextField";
import { Switch } from "../../design/Toggles";
import { statusQuery } from "../tutor/useChat";
import { withValue } from "./EditorSettings";
import { formatBytes, modelsQuery } from "./models";
import { useSaveSettings, type SettingsChange } from "./useSaveSettings";

const RECOMMENDED = "recommended";
const IDLE_MINUTES = [0, 5, 10, 15, 30, 60, 120, 240];
const EXAMPLE = "http://localhost:11434/v1";

/** The address of a model server that the user runs, such as Ollama. It has its own button, because half an address is wrong. */
function Endpoint({ saved }: { saved: string | null }) {
  const save = useSaveSettings();
  const [text, setText] = useState(saved ?? "");
  const address = text.trim();
  return (
    <form
      className="flex max-w-prose flex-col gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate({ tutor_endpoint: address || null });
      }}
    >
      <TextField
        label="Your own model server (optional)"
        type="url"
        inputMode="url"
        placeholder={EXAMPLE}
        description="An OpenAI-compatible server on this computer, such as Ollama. Leave it empty to use the built-in one."
        value={text}
        error={save.error?.message}
        onValueChange={(value) => {
          setText(value);
          save.reset();
        }}
      />
      <div className="flex gap-2">
        <Button type="submit" pending={save.isPending} disabled={address === (saved ?? "")}>
          Save address
        </Button>
        {saved !== null && (
          <Button
            variant="quiet"
            disabled={save.isPending}
            onClick={() => {
              setText("");
              save.mutate({ tutor_endpoint: null });
            }}
          >
            Use the built-in server
          </Button>
        )}
      </div>
    </form>
  );
}

/** Settings of the AI tutor. */
export function TutorSettings({
  settings,
  onChange,
}: {
  settings: Schemas["Settings"];
  onChange: (change: SettingsChange) => void;
}) {
  const status = useQuery(statusQuery).data;
  const models = useQuery(modelsQuery).data;
  const { tutor_tier: tier, tutor_idle_minutes: idle, tutor_endpoint: endpoint } = settings;
  const tiers = models?.tiers ?? [];
  const recommended = tiers.find(({ id }) => id === models?.recommended_tier);
  const chosen = tiers.find(({ id }) => id === tier);
  const options = [
    {
      value: RECOMMENDED,
      label: recommended
        ? `Recommended for this computer (${recommended.model_name})`
        : "Recommended for this computer",
    },
    ...tiers.map(({ id, model_name, size_bytes }) => ({
      value: id,
      label: `${model_name}, ${formatBytes(size_bytes)}`,
    })),
  ];
  // The list of models may not have loaded, or the saved one is from another version.
  if (tier !== null && !chosen) options.push({ value: tier, label: tier });

  return (
    <section aria-labelledby="tutor" className="flex flex-col gap-4">
      <h2 id="tutor" className="text-lg font-semibold">
        AI tutor
      </h2>
      <Switch
        label="Tutor"
        description="Runs on this computer. Without it, everything else still works."
        checked={settings.tutor_enabled}
        onCheckedChange={(tutor_enabled) => {
          onChange({ tutor_enabled });
        }}
      />
      {endpoint === null && (
        <div className="flex max-w-96 flex-col gap-1">
          <Select
            label="Model"
            options={options}
            value={tier ?? RECOMMENDED}
            onValueChange={(value) => {
              onChange({ tutor_tier: value === RECOMMENDED ? null : value });
            }}
          />
          <p className="text-sm text-text-secondary">
            {chosen && chosen.state !== "ready"
              ? "This model isn't downloaded yet, so the tutor can't answer. Download it below."
              : status?.model_name
                ? `In use: ${status.model_name}`
                : status?.state === "off"
                  ? "The tutor is off, so no model is in use."
                  : status && "No model is in use. Download one below."}
          </p>
        </div>
      )}
      <div className="w-60">
        <Select
          label="Free the memory when idle"
          options={withValue(IDLE_MINUTES, idle).map((minutes) => ({
            value: String(minutes),
            label: minutes === 0 ? "Never" : `After ${String(minutes)} minutes`,
          }))}
          value={String(idle)}
          onValueChange={(minutes) => {
            onChange({ tutor_idle_minutes: Number(minutes) });
          }}
        />
      </div>
      <Endpoint saved={endpoint} />
    </section>
  );
}
