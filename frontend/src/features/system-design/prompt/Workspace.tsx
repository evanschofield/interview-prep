import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState, useSyncExternalStore } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { ConfirmDialog } from "../../../design/Dialog";
import { ErrorIcon } from "../../../design/icons";
import { SplitPane } from "../../../design/SplitPane";
import { Tabs } from "../../../design/Tabs";
import { announce, toast } from "../../../design/toast";
import { unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { keepAttempt, openAttempt } from "../attempt";
import { DesignCanvas } from "../canvas";
import { Countdown } from "../Countdown";
import { STAGES } from "../stages";
import { Brief } from "./Brief";
import { NotesEditor } from "./NotesEditor";

/** An open attempt: the prompt on the left, the notes and the canvas on the right. */
export function Workspace({
  prompt,
  onReviewed,
}: {
  prompt: Schemas["DesignPrompt"];
  onReviewed: () => void;
}) {
  const { slug } = prompt;
  const client = useQueryClient();
  const [store] = useState(() => openAttempt(client, prompt));
  const save = useSyncExternalStore(store.subscribe, () => store.state);
  const [tab, setTab] = useState<"notes" | "canvas">("notes");
  const [canvasOpened, setCanvasOpened] = useState(false);
  const [asking, setAsking] = useState(false);

  useEffect(() => {
    keepAttempt(client, slug, store);
    // The browser can throw a hidden tab away without another event.
    const onHide = () => {
      if (document.visibilityState === "hidden") store.flush(true);
    };
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (store.unsaved) event.preventDefault();
    };
    document.addEventListener("visibilitychange", onHide);
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => {
      document.removeEventListener("visibilitychange", onHide);
      window.removeEventListener("beforeunload", onBeforeUnload);
      store.flush();
    };
  }, [client, slug, store]);

  const finish = useMutation({
    mutationFn: async () => {
      // The review shows the saved notes, so the last words must arrive first.
      if (!(await store.finish()))
        throw new Error(store.state.status === "failed" ? store.state.reason : "Try again.");
      return unwrap(api.POST("/design-prompts/{slug}/review", { params: { path: { slug } } }));
    },
    onSuccess: (review) => {
      client.setQueryData(["design-review", slug], review);
      client.setQueryData<Schemas["DesignPrompt"]>(
        ["design-prompt", slug],
        (old) => old && { ...old, status: "reviewed", attempt: null },
      );
      localStorage.removeItem(`design-timer:${slug}`);
      for (const queryKey of [["design-prompts"], ["home"], ["progress"]])
        void client.invalidateQueries({ queryKey });
      announce("The review is open.");
      onReviewed();
    },
    onError: (error) => {
      toast(`Can't open the review. ${error.message}`, "error");
    },
  });

  const empty = STAGES.filter(({ id }) => store.notes[id].trim() === "").length;
  return (
    <Page
      title={prompt.title}
      layout="fill"
      actions={
        <>
          <p className="flex items-center gap-1.5 text-sm text-text-secondary">
            {save.status === "saving" && "Saving"}
            {save.status === "saved" && "Saved"}
            {save.status === "failed" && (
              <>
                <ErrorIcon className="size-4 text-error" />
                Not saved
              </>
            )}
          </p>
          <Countdown slug={slug} />
          <Button
            variant="primary"
            pending={finish.isPending}
            onClick={() => {
              setAsking(true);
            }}
          >
            Finish and review
          </Button>
        </>
      }
    >
      {save.status === "failed" && (
        <div
          role="alert"
          className="-mt-1 flex shrink-0 flex-wrap items-center gap-3 border-l-2 border-error pl-3"
        >
          <p>Your work isn&apos;t saved. {save.reason} Keep this tab open, or copy your notes.</p>
          <Button
            onClick={() => {
              store.flush();
            }}
          >
            Try again
          </Button>
        </div>
      )}
      {/* Nothing may change between the last save and the review. */}
      <div inert={finish.isPending} className="min-h-0 flex-1">
        <SplitPane
          label="Resize prompt and notes"
          storageKey="design"
          defaultSize={34}
          first={
            <div
              // A scroll area without controls needs focus for the keyboard.
              tabIndex={0}
              role="region"
              aria-label="Prompt"
              className="h-full overflow-y-auto -outline-offset-2"
            >
              <Brief prompt={prompt} />
            </div>
          }
          second={
            <Tabs
              label="Your design"
              value={tab}
              onValueChange={(next) => {
                setTab(next);
                if (next === "canvas") setCanvasOpened(true);
              }}
              tabs={[
                {
                  id: "notes",
                  label: "Notes",
                  keepMounted: true,
                  content: <NotesEditor store={store} guidance={prompt.stage_guidance} />,
                },
                {
                  id: "canvas",
                  label: "Canvas",
                  keepMounted: true,
                  content: canvasOpened && (
                    <div className="flex h-full min-h-96 flex-col">
                      <p className="border-b border-border px-4 py-1.5 text-sm text-text-secondary">
                        The tutor and the AI feedback can&apos;t see the canvas. Describe the
                        important parts in your notes.
                      </p>
                      <div className="min-h-0 flex-1">
                        <DesignCanvas
                          read={() => store.readCanvas()}
                          onChange={(read) => {
                            store.setCanvas(read);
                          }}
                          visible={tab === "canvas"}
                        />
                      </div>
                    </div>
                  ),
                },
              ]}
            />
          }
        />
      </div>
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title="Finish and review?"
        description={[
          empty === STAGES.length
            ? "You have no notes yet."
            : empty > 0
              ? `${String(empty)} of ${String(STAGES.length)} stages have no notes.`
              : "",
          "This shows the rubric and the sample answer next to your notes and your drawing, and ends this attempt.",
        ]
          .join(" ")
          .trim()}
        confirmLabel="Finish and review"
        onConfirm={() => {
          finish.mutate();
        }}
      />
    </Page>
  );
}
