import { useMutation, useQuery } from "@tanstack/react-query";
import { lazy, Suspense, useId, useRef, useState, type KeyboardEvent } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { CodeBlock } from "../../../design/CodeBlock";
import { CheckIcon, ErrorIcon, WarningIcon } from "../../../design/icons";
import { ErrorState } from "../../../design/States";
import { Tabs } from "../../../design/Tabs";
import { announce } from "../../../design/toast";
import { healthQuery, unwrap } from "../../../shell/api";
import { LANGUAGE_NAMES } from "../../coding/languages";
import type { EditorHandle } from "../../coding/problem/editor";
import { Output } from "../../coding/problem/Output";
import { useSettings } from "../../coding/problem/useSettings";
import { Waiting } from "../../coding/problem/Waiting";
import type { ExampleCode } from "./content";
import { availableLanguage } from "./useLessonLanguage";

type Language = Schemas["Language"];
type Result = Schemas["SnippetResult"];

const Editor = lazy(() => import("../../coding/problem/editor"));

const STATUS: Record<Exclude<Result["status"], "ok">, string> = {
  compile_error: "The program doesn't compile.",
  runtime_error: "The program stopped with an error.",
  time_limit_exceeded: "The program ran too long, so it was stopped.",
  memory_limit_exceeded: "The program needed too much memory, so it was stopped.",
  output_limit_exceeded: "The program printed too much, so it was stopped.",
  internal_error: "The program couldn't be run. This may not be caused by the code. Try again.",
};

/** Says how a run ended. */
export function summarizeRun({ status, time_ms }: Result): string {
  if (status !== "ok") return STATUS[status];
  return time_ms === undefined
    ? "The program finished."
    : `The program finished in ${String(Math.max(1, Math.round(time_ms)))} ms.`;
}

const LINE_HEIGHT = 1.55;
const lineCount = (code: string) => Math.min(Math.max(code.split("\n").length, 4), 24);
const nothing = () => undefined;

/** A program in tabs by language. The user can run it, change it and get the original back. */
export function RunnableExample({
  code,
  language: wanted,
  onLanguageChange,
}: {
  code: ExampleCode;
  language: Language;
  onLanguageChange: (language: Language) => void;
}) {
  const label = useId();
  const editor = useRef<EditorHandle>(null);
  const runButton = useRef<HTMLButtonElement>(null);
  const [settings] = useSettings();
  const [editing, setEditing] = useState(false);
  const [edits, setEdits] = useState<ExampleCode>({});
  const sandboxDown = useQuery(healthQuery).data?.sandbox === "unavailable";
  const language = availableLanguage(code, wanted);
  const original = code[language] ?? "";
  const codeIn = (id: Language) => edits[id] ?? code[id] ?? "";
  const current = codeIn(language);
  const changed = current !== original;

  const run = useMutation({
    mutationFn: (body: Schemas["CodeRequest"]) => unwrap(api.POST("/snippets/run", { body })),
    onSuccess: (result) => {
      announce(`${summarizeRun(result)} ${result.stdout.slice(0, 300)}`);
    },
    onError: (error) => {
      announce(`Can't run the program. ${error.message}`);
    },
  });
  const start = () => {
    if (run.isPending || sandboxDown) return;
    run.mutate({ language, code: current });
    announce("Running the program");
  };
  // Capture, because Enter with Ctrl also means something in the editor.
  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;
    event.preventDefault();
    event.stopPropagation();
    start();
  };

  const ran = run.variables;
  const outdated = ran && (ran.language !== language || ran.code !== current);
  return (
    <section
      aria-labelledby={label}
      onKeyDownCapture={onKeyDown}
      className="@container overflow-hidden rounded-md border border-border bg-surface"
    >
      <h3 id={label} className="sr-only">
        Example program
      </h3>
      <Tabs
        label="Language"
        value={language}
        onValueChange={(next) => {
          setEditing(false);
          onLanguageChange(next);
        }}
        tabs={(Object.keys(code) as Language[]).map((id) => ({
          id,
          label: LANGUAGE_NAMES[id],
          content: editing ? (
            <div
              style={{
                height: lineCount(current) * LINE_HEIGHT * settings.editor_font_size + 18,
              }}
            >
              <Suspense fallback={<CodeBlock code={codeIn(id)} language={id} />}>
                <Editor
                  ref={editor}
                  read={() => codeIn(id)}
                  language={id}
                  fontSize={settings.editor_font_size}
                  vim={settings.vim_mode}
                  activeHighlight={undefined}
                  onChange={(name, text) => {
                    setEdits((old) => ({ ...old, [name]: text }));
                  }}
                  onHighlightsLost={nothing}
                  onHighlightSelect={nothing}
                />
              </Suspense>
            </div>
          ) : (
            // The panel that is being left stays for a moment, so each one shows its own code.
            <CodeBlock code={codeIn(id)} language={id} />
          ),
        }))}
      />
      <div className="flex flex-wrap items-center gap-2 border-t border-border px-3 py-1.5">
        <Button
          ref={runButton}
          shortcut="Mod+Enter"
          pending={run.isPending}
          disabled={sandboxDown}
          onClick={start}
        >
          Run
        </Button>
        <Button
          variant="quiet"
          aria-pressed={editing}
          onClick={() => {
            setEditing(!editing);
          }}
        >
          Edit
        </Button>
        {changed && (
          <Button
            variant="quiet"
            onClick={() => {
              if (editing) editor.current?.replace(original);
              setEdits({ ...edits, [language]: original });
              // This button goes away. Focus must stay in the example, or Ctrl+Enter stops working.
              if (editing && editor.current) editor.current.focus();
              else runButton.current?.focus();
            }}
          >
            Reset
          </Button>
        )}
      </div>
      {(editing || changed) && (
        <p className="border-t border-border px-3 py-1.5 text-sm text-text-secondary">
          Changes to an example aren&apos;t saved when you leave the lesson.
        </p>
      )}
      {sandboxDown && (
        <p className="flex items-center gap-2 border-t border-border px-3 py-1.5">
          <WarningIcon className="size-4 text-warning" />
          Examples can&apos;t run because the sandbox isn&apos;t available. Check that Docker is
          running.
        </p>
      )}
      {!run.isIdle && (
        <div className="border-t border-border px-3 py-2">
          {run.isPending && (
            <Waiting
              label="Running the program"
              slow="It is still going. The first run after a break takes longer."
            />
          )}
          {run.isError && (
            <ErrorState title="Can't run the program" message={run.error.message} onRetry={start} />
          )}
          {run.data && ran && (
            <div className="flex flex-col gap-2">
              <p className="flex items-start gap-2">
                {run.data.status === "ok" ? (
                  <CheckIcon className="mt-0.5 size-4 text-success" />
                ) : (
                  <ErrorIcon className="mt-0.5 size-4 text-error" />
                )}
                <span>
                  {summarizeRun(run.data)}
                  {outdated &&
                    (ran.language === language
                      ? " The code has changed since."
                      : ` This was the ${LANGUAGE_NAMES[ran.language]} program.`)}
                </span>
              </p>
              {(run.data.stdout !== "" || run.data.status === "ok") && (
                <Output label="Output" text={run.data.stdout} />
              )}
              {run.data.stderr !== "" && <Output label="Errors" text={run.data.stderr} />}
            </div>
          )}
        </div>
      )}
    </section>
  );
}
