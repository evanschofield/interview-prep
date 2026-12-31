import { useMutation } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { api, type Schemas } from "../../api/client";
import { Button } from "../../design/Button";
import { ConfirmDialog, Dialog } from "../../design/Dialog";
import { TextField } from "../../design/TextField";
import { announce, toast } from "../../design/toast";
import { unwrap } from "../../shell/api";
import { formatDateTime } from "../../shell/format";

type Export = Schemas["DataExport"];

const NOTICE = "settings-notice";
const WORD = "erase";

/** Reads an export file. The backend checks the content again. */
export function parseExport(text: string): Export {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    throw new Error("This isn't an export file.");
  }
  const { format_version, exported_at, tables } = (value ?? {}) as Partial<Record<string, unknown>>;
  if (typeof format_version !== "number" || typeof tables !== "object" || tables === null)
    throw new Error("This isn't an export file.");
  if (format_version !== 1)
    throw new Error("This file is from a newer version of the app. Update the app first.");
  if (typeof exported_at !== "number") throw new Error("This isn't an export file.");
  return value as Export;
}

/** Loads the whole page again, because every page may still hold old data, and says what happened. */
function startOver(notice: string): void {
  sessionStorage.setItem(NOTICE, notice);
  window.location.reload();
}

function EraseDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [word, setWord] = useState("");
  const erase = useMutation({
    mutationFn: () => unwrap(api.POST("/data/erase", { body: { confirm: WORD } })),
    onSuccess: () => {
      localStorage.clear();
      sessionStorage.clear();
      startOver("All your data is erased.");
    },
  });
  const close = () => {
    setWord("");
    erase.reset();
    onClose();
  };
  const matches = word.trim().toLowerCase() === WORD;
  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !erase.isPending) close();
      }}
      title="Erase all your data?"
      description="This deletes your code, submissions, notes, progress, chats and settings. It can't be undone. Export your data first if you may need it. Downloaded models stay."
      footer={
        <>
          <Button onClick={close} disabled={erase.isPending}>
            Cancel
          </Button>
          <Button
            type="submit"
            form="erase-form"
            variant="danger"
            disabled={!matches}
            pending={erase.isPending}
          >
            Erase everything
          </Button>
        </>
      }
    >
      <form
        id="erase-form"
        onSubmit={(event) => {
          event.preventDefault();
          if (matches) erase.mutate();
        }}
      >
        <TextField
          label={`Type "${WORD}" to confirm`}
          autoComplete="off"
          value={word}
          onValueChange={setWord}
          error={erase.error ? `Nothing was erased. ${erase.error.message}` : undefined}
        />
      </form>
    </Dialog>
  );
}

/** Export, import and erase. */
export function YourData() {
  const file = useRef<HTMLInputElement>(null);
  const [chosen, setChosen] = useState<{ name: string; data: Export }>();
  const [erasing, setErasing] = useState(false);

  useEffect(() => {
    const notice = sessionStorage.getItem(NOTICE);
    if (!notice) return;
    sessionStorage.removeItem(NOTICE);
    toast(notice);
  }, []);

  const exportData = useMutation({
    mutationFn: () => unwrap(api.GET("/data/export")),
    onSuccess: (data) => {
      const url = URL.createObjectURL(
        new Blob([JSON.stringify(data)], { type: "application/json" }),
      );
      const link = document.createElement("a");
      link.href = url;
      link.download = `interview-prep-${new Date(data.exported_at).toISOString().slice(0, 10)}.json`;
      link.click();
      // The download reads the address after this function has ended.
      setTimeout(() => {
        URL.revokeObjectURL(url);
      }, 60_000);
      announce("The export is downloaded.");
    },
    onError: (error) => {
      toast(`Can't export your data. ${error.message}`, "error");
    },
  });
  const importData = useMutation({
    mutationFn: (body: Export) => unwrap(api.POST("/data/import", { body })),
    onSuccess: () => {
      startOver("Your data is imported.");
    },
    onError: (error) => {
      toast(`Nothing was imported. ${error.message}`, "error");
    },
  });

  return (
    <section aria-labelledby="data" className="flex flex-col gap-3">
      <h2 id="data" className="text-lg font-semibold">
        Your data
      </h2>
      <p className="max-w-prose text-text-secondary">
        Your code, notes, progress and chats are stored only on this computer. An export file has
        all of it.
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          pending={exportData.isPending}
          onClick={() => {
            exportData.mutate();
          }}
        >
          Export
        </Button>
        <Button pending={importData.isPending} onClick={() => file.current?.click()}>
          Import
        </Button>
        <Button
          variant="danger"
          onClick={() => {
            setErasing(true);
          }}
        >
          Erase all data
        </Button>
      </div>
      <input
        ref={file}
        type="file"
        accept="application/json,.json"
        aria-label="Export file"
        hidden
        onChange={(event) => {
          const input = event.target;
          const [picked] = input.files ?? [];
          if (!picked) return;
          picked
            .text()
            .then((text) => {
              setChosen({ name: picked.name, data: parseExport(text) });
            })
            .catch((error: unknown) => {
              toast(
                `Can't use ${picked.name}. ${error instanceof Error ? error.message : ""}`,
                "error",
              );
            })
            .finally(() => {
              // Lets the user pick the same file again.
              input.value = "";
            });
        }}
      />
      <ConfirmDialog
        open={chosen !== undefined}
        onOpenChange={(open) => {
          if (!open) setChosen(undefined);
        }}
        title="Replace all your data?"
        description={
          chosen
            ? `${chosen.name} was exported on ${formatDateTime(chosen.data.exported_at)}. It replaces your code, notes, progress, chats and settings on this computer.`
            : ""
        }
        confirmLabel="Replace my data"
        danger
        onConfirm={() => {
          if (chosen) importData.mutate(chosen.data);
        }}
      />
      <EraseDialog
        open={erasing}
        onClose={() => {
          setErasing(false);
        }}
      />
    </section>
  );
}
