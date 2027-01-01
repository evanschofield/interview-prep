import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";

import { api, type Schemas } from "../../api/client";
import { Button } from "../../design/Button";
import { DescriptionList } from "../../design/DescriptionList";
import { CheckIcon, ErrorIcon } from "../../design/icons";
import { announce, toast } from "../../design/toast";
import { unwrap } from "../../shell/api";
import { labelOf } from "../../shell/format";
import { QueryView } from "../../shell/QueryView";
import { formatBytes, formatMemory, modelsQuery, type Tier } from "./models";

const ACTIONS: Partial<Record<Tier["state"], string>> = {
  not_downloaded: "Download",
  paused: "Resume",
  failed: "Try again",
  downloading: "Pause",
};

function StateText({ tier }: { tier: Tier }) {
  const { state, size_bytes: size, downloaded_bytes: done } = tier;
  const progress = `${formatBytes(done)} of ${formatBytes(size)}`;
  switch (state) {
    case "ready":
      return (
        <span className="flex items-center gap-1.5">
          <CheckIcon className="size-4 text-success" />
          Downloaded
        </span>
      );
    case "failed":
      return (
        <span className="flex items-center gap-1.5">
          <ErrorIcon className="size-4 text-error" />
          The download failed
        </span>
      );
    case "verifying":
      return "Checking the file";
    case "downloading":
      return `Downloading, ${progress}`;
    case "paused":
      return `Paused, ${progress}`;
    case "not_downloaded":
      return "Not downloaded";
  }
}

function ModelRow({ tier, recommended }: { tier: Tier; recommended: boolean }) {
  const { id, model_name: name, state } = tier;
  const client = useQueryClient();
  const change = useMutation({
    mutationFn: () => {
      const params = { params: { path: { tier: id } } };
      return state === "downloading"
        ? unwrap(api.DELETE("/models/{tier}/download", params))
        : unwrap(api.POST("/models/{tier}/download", params));
    },
    onError: (error) => {
      toast(`Can't change the download of ${name}. ${error.message}`, "error");
    },
    onSettled: () => client.invalidateQueries({ queryKey: ["models"] }),
  });

  const previous = useRef(state);
  useEffect(() => {
    if (previous.current !== state) {
      if (state === "ready") {
        announce(`${name} is downloaded.`);
        void client.invalidateQueries({ queryKey: ["tutor-status"] });
      }
      if (state === "failed") announce(`The download of ${name} failed.`, "assertive");
    }
    previous.current = state;
  }, [state, name, client]);

  const action = ACTIONS[state];
  const partial = state === "downloading" || state === "paused";
  return (
    <li className="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1 border-b border-border py-3">
      <div>
        <h3 className="font-semibold">{name}</h3>
        <p className="text-text-secondary">
          {[
            formatBytes(tier.size_bytes),
            tier.license,
            recommended && "recommended for this computer",
          ]
            .filter(Boolean)
            .join(", ")}
        </p>
        <p className="mt-1 max-w-prose">{tier.quality_note}</p>
        <p className="mt-1">
          <StateText tier={tier} />
        </p>
      </div>
      {action && (
        <Button
          aria-label={`${action}: ${name}`}
          pending={change.isPending}
          onClick={() => {
            change.mutate();
          }}
        >
          {action}
        </Button>
      )}
      {partial && (
        <progress
          aria-label={`Download of ${name}`}
          max={tier.size_bytes}
          value={tier.downloaded_bytes}
          className="col-span-2 h-2 w-full appearance-none overflow-hidden rounded-sm bg-raised [&::-moz-progress-bar]:bg-accent [&::-webkit-progress-bar]:bg-raised [&::-webkit-progress-value]:bg-accent"
        />
      )}
    </li>
  );
}

function hardwareItems({ os, ram_mb, gpus }: Schemas["Hardware"]): [string, string][] {
  return [
    ["System", os === "darwin" ? "macOS" : labelOf(os)],
    ["Memory", formatMemory(ram_mb)],
    [
      "Graphics",
      gpus.map((gpu) => `${gpu.name}, ${formatMemory(gpu.memory_mb)}`).join("; ") ||
        "None that the tutor can use",
    ],
  ];
}

/** The models that this version can run, and their downloads. */
export function ModelList({ ownServer }: { ownServer: boolean }) {
  const models = useQuery(modelsQuery);
  return (
    <section aria-labelledby="models" className="flex flex-col gap-3">
      <h2 id="models" className="text-lg font-semibold">
        Models
      </h2>
      <p className="max-w-prose text-text-secondary">
        {ownServer
          ? "The tutor uses your own server, so it doesn't need these."
          : "A larger model needs more memory. The notes come from our own tests. Only the download uses the internet."}
      </p>
      <QueryView query={models} loading="Loading the models" error="Can't load the models">
        {({ hardware, recommended_tier, tiers }) => (
          <>
            <DescriptionList items={hardwareItems(hardware)} />
            <ul className="border-t border-border">
              {tiers.map((tier) => (
                <ModelRow key={tier.id} tier={tier} recommended={tier.id === recommended_tier} />
              ))}
            </ul>
          </>
        )}
      </QueryView>
    </section>
  );
}
