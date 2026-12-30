import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { ErrorIcon, WarningIcon } from "../../../design/icons";
import { useShortcut } from "../../../design/shortcuts";
import { SplitPane } from "../../../design/SplitPane";
import { EmptyState, ErrorState, LoadingState } from "../../../design/States";
import { Tabs } from "../../../design/Tabs";
import { announce, toast } from "../../../design/toast";
import { healthQuery, unwrap } from "../../../shell/api";
import { Page } from "../../../shell/Page";
import { useTutorPage } from "../../../shell/tutor";
import { readLanguage, rememberLanguage } from "../languages";
import { isValid, toRequest, type CustomInput } from "./customInputs";
import { Description } from "./Description";
import { keepDrafts, openDrafts } from "./drafts";
import type { EditorHandle } from "./editor";
import type { TutorHighlight } from "./editor/highlights";
import { EditorBar } from "./EditorBar";
import { CATEGORIES, Hint } from "./Hint";
import { Results } from "./Results";
import { Solutions } from "./Solutions";
import { Submissions } from "./Submissions";
import { TestCases } from "./TestCases";
import { useExecution } from "./useExecution";
import { useSettings } from "./useSettings";
import type { RunKind } from "./verdicts";
import { Waiting } from "./Waiting";

type Language = Schemas["Language"];

const Editor = lazy(() => import("./editor"));

const SANDBOX_DOWN =
  "Code can't run because the sandbox isn't available. Check that Docker is running.";

/** Dialogs and the search box cover the page, so its shortcuts must wait. */
const dialogIsOpen = () => document.querySelector('[role="dialog"], [role="alertdialog"]') !== null;

let hintCount = 0;

/** The problem page once its data is here: statement on the left, editor and results on the right. */
export function Workspace({ problem }: { problem: Schemas["Problem"] }) {
  const { slug } = problem;
  const client = useQueryClient();
  const sandboxDown = useQuery(healthQuery).data?.sandbox === "unavailable";
  const [settings, changeSettings] = useSettings();
  const [language, setLanguage] = useState(() => readLanguage(slug, settings.default_language));

  const [drafts] = useState(() => openDrafts(client, problem));
  const save = useSyncExternalStore(drafts.subscribe, () => drafts.state);
  const editor = useRef<EditorHandle>(null);

  const [leftTab, setLeftTab] = useState<"description" | "submissions" | "solutions">(
    "description",
  );
  const [rightTab, setRightTab] = useState<"cases" | "results" | "hint">("cases");
  const [inputs, setInputs] = useState<readonly CustomInput[]>([]);
  const [showInputErrors, setShowInputErrors] = useState(false);

  const execution = useExecution(problem);
  const { variables: executed, execute } = execution;
  const outdated = useSyncExternalStore(
    drafts.subscribe,
    () => !!executed && drafts.code(executed.language) !== executed.code,
  );

  const [highlights, setHighlights] = useState<readonly TutorHighlight[]>([]);
  const [activeHighlight, setActiveHighlight] = useState<string>();
  const statement = useRef<HTMLDivElement>(null);

  const getCode = () => ({ language, code: drafts.code(language) });
  useTutorPage({ page_type: "problem", page_id: slug, getCode });

  useEffect(() => {
    keepDrafts(client, slug, drafts);
    const onHide = () => {
      if (document.visibilityState === "hidden") drafts.flush(true);
    };
    const onLeave = () => {
      drafts.flush(true);
    };
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (drafts.state.status === "failed") event.preventDefault();
    };
    document.addEventListener("visibilitychange", onHide);
    window.addEventListener("pagehide", onLeave);
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => {
      document.removeEventListener("visibilitychange", onHide);
      window.removeEventListener("pagehide", onLeave);
      window.removeEventListener("beforeunload", onBeforeUnload);
      drafts.flush();
      void drafts.settled().then(() => {
        if (drafts.state.status === "failed")
          toast(
            `Your code for ${problem.title} isn't saved yet. Keep this window open. ${drafts.state.reason}`,
            "error",
          );
      });
    };
  }, [client, slug, drafts, problem.title]);

  const run = (kind: RunKind) => {
    if (dialogIsOpen()) return;
    if (sandboxDown) {
      announce(SANDBOX_DOWN);
      return;
    }
    const invalid = kind === "run" && inputs.some((input) => !input.values.every(isValid));
    if (invalid) {
      setShowInputErrors(true);
      setRightTab("cases");
      announce("A custom input isn't valid JSON.");
      requestAnimationFrame(() => {
        document.querySelector<HTMLElement>("[id^=custom-input] [aria-invalid=true]")?.focus();
      });
      return;
    }
    const started = execute({
      kind,
      ...getCode(),
      customInputs: kind === "run" ? inputs.map((input) => toRequest(input, problem.params)) : [],
    });
    if (!started) return;
    setRightTab("results");
    announce(kind === "run" ? "Running your code" : "Running all tests");
  };
  useShortcut("Mod+'", () => {
    run("run");
  });
  useShortcut("Mod+Enter", () => {
    run("submit");
  });

  const help = useMutation({
    mutationFn: ({ code, more, language }: { code: string; more: boolean; language: Language }) =>
      unwrap(
        api.POST("/problems/{slug}/help", {
          params: { path: { slug } },
          body: { language, code, more_help: more },
        }),
      ),
  });
  const [hint, setHint] = useState<Schemas["HelpResponse"]>();
  const askForHelp = (more: boolean) => {
    if (help.isPending) return;
    const snapshot = editor.current?.snapshot();
    const { code } = snapshot ?? getCode();
    setRightTab("hint");
    help.mutate(
      { code, more, language },
      {
        onSuccess: (response) => {
          const batch = `hint-${String(++hintCount)}`;
          const all = response.highlights.map((item, index) => ({
            ...item,
            id: `${batch}-${String(index)}`,
          }));
          const inProblem = all.filter(
            ({ target, start, end, quote }) =>
              target === "problem" && problem.statement.slice(start, end) === quote,
          );
          const inCode = snapshot?.place(all.filter(({ target }) => target === "code")) ?? [];
          setHint(response);
          setHighlights([...inProblem, ...inCode]);
          setActiveHighlight(undefined);
          announce(
            `Hint level ${String(response.hint_level)} of ${String(response.max_level)}. ${response.message} ${response.question ?? ""}`,
          );
        },
        onError: (error) => {
          announce(`Can't get a hint. ${error.message}`);
        },
      },
    );
  };

  const removeHighlights = useCallback((ids: readonly string[]) => {
    setHighlights((old) => old.filter(({ id }) => !ids.includes(id)));
  }, []);
  const dismiss = (ids: readonly string[]) => {
    editor.current?.dismiss(ids);
    removeHighlights(ids);
  };
  const showNote = (id: string) => {
    const highlight = highlights.find((item) => item.id === id);
    if (!highlight) return;
    setActiveHighlight(id);
    announce(`${CATEGORIES[highlight.category]}: ${highlight.note}`);
  };
  const latestShowNote = useRef(showNote);
  useEffect(() => {
    latestShowNote.current = showNote;
  });
  // The statement renders again when this changes, so it must stay the same.
  const selectInStatement = useCallback((id: string) => {
    latestShowNote.current(id);
    setRightTab("hint");
  }, []);
  const revealHighlight = (id: string) => {
    setActiveHighlight(id);
    if (highlights.find((item) => item.id === id)?.target === "code") {
      editor.current?.reveal(id);
      return;
    }
    setLeftTab("description");
    requestAnimationFrame(() => {
      const mark = statement.current?.querySelector<HTMLElement>(`[data-highlight-id="${id}"]`);
      mark?.scrollIntoView({ block: "center" });
      mark?.focus({ preventScroll: true });
    });
  };
  const inStatement = useMemo(
    () => highlights.filter(({ target }) => target === "problem"),
    [highlights],
  );

  const changeLanguage = (next: Language) => {
    rememberLanguage(slug, next);
    setLanguage(next);
    drafts.flush();
  };
  const goToLine = (line: number, column?: number) => {
    if (executed && executed.language !== language) {
      changeLanguage(executed.language);
      // The editor shows the other language after the next render.
      requestAnimationFrame(() => editor.current?.goToLine(line, column));
    } else editor.current?.goToLine(line, column);
  };

  const running = execution.isPending;
  const results = running ? (
    <div className="px-5">
      <Waiting
        key={executed?.kind}
        label={executed?.kind === "submit" ? "Running all tests" : "Running your code"}
        slow="It is still going. The first run after a break takes longer. You can keep working or leave this page."
      />
    </div>
  ) : execution.isError ? (
    <div className="px-5">
      <ErrorState
        title={executed?.kind === "submit" ? "Can't submit your code" : "Can't run your code"}
        message={`${execution.error.message} Your code is still here.`}
        onRetry={() => {
          run(executed?.kind ?? "run");
        }}
      />
    </div>
  ) : execution.data && executed ? (
    <Results
      // A new result starts with its own rows open.
      key={execution.submittedAt}
      result={execution.data}
      kind={executed.kind}
      outdated={outdated}
      onGoToLine={goToLine}
    />
  ) : (
    <div className="px-5">
      <EmptyState title="There are no results yet.">
        Run checks the sample tests. Submit checks all tests and records the result.
      </EmptyState>
    </div>
  );

  const hintContent = (
    <>
      {help.isPending && (
        <div className="px-5">
          <Waiting
            label="Reading your code"
            slow="The tutor is still thinking. You can keep working."
          />
        </div>
      )}
      {help.isError && (
        <div className="px-5">
          <ErrorState
            title="Can't get a hint"
            message={help.error.message}
            onRetry={() => {
              askForHelp(help.variables.more);
            }}
          />
        </div>
      )}
      {hint ? (
        <Hint
          hint={hint}
          highlights={highlights}
          active={activeHighlight}
          pending={help.isPending}
          onSelect={revealHighlight}
          onDismiss={dismiss}
          onMoreHelp={() => {
            askForHelp(true);
          }}
        />
      ) : (
        help.isIdle && (
          <div className="px-5">
            <EmptyState title="Stuck?">
              Help Me reads the problem and your code, and gives one hint at a time without the
              solution.
            </EmptyState>
          </div>
        )
      )}
    </>
  );

  return (
    <Page
      title={problem.title}
      layout="fill"
      actions={
        <>
          <Button
            pending={help.isPending}
            onClick={() => {
              askForHelp(false);
            }}
          >
            Help Me
          </Button>
          <Button
            shortcut="Mod+'"
            pending={running}
            disabled={sandboxDown}
            onClick={() => {
              run("run");
            }}
          >
            Run
          </Button>
          <Button
            variant="primary"
            shortcut="Mod+Enter"
            pending={running}
            disabled={sandboxDown}
            onClick={() => {
              run("submit");
            }}
          >
            Submit
          </Button>
        </>
      }
    >
      <div className="-mx-4 -mt-1 -mb-4 flex min-h-0 flex-1 flex-col border-t border-border lg:-mx-6">
        {sandboxDown && (
          <p
            role="status"
            className="flex shrink-0 items-center gap-2 border-b border-border bg-surface px-4 py-1.5"
          >
            <WarningIcon className="size-4 text-warning" />
            {SANDBOX_DOWN} Your code is still saved.
          </p>
        )}
        <div className="min-h-0 flex-1">
          <SplitPane
            label="Resize problem and editor"
            storageKey="problem"
            defaultSize={42}
            min={25}
            max={70}
            first={
              <Tabs
                label="Problem"
                value={leftTab}
                onValueChange={setLeftTab}
                tabs={[
                  {
                    id: "description",
                    label: "Description",
                    keepMounted: true,
                    content: (
                      <div ref={statement}>
                        <Description
                          problem={problem}
                          highlights={inStatement}
                          activeHighlight={activeHighlight}
                          onHighlightSelect={selectInStatement}
                        />
                      </div>
                    ),
                  },
                  { id: "submissions", label: "Submissions", content: <Submissions slug={slug} /> },
                  {
                    id: "solutions",
                    label: "Solutions",
                    content: <Solutions problem={problem} preferred={language} />,
                  },
                ]}
              />
            }
            second={
              <SplitPane
                label="Resize editor and results"
                direction="vertical"
                storageKey="editor"
                defaultSize={60}
                min={25}
                max={80}
                first={
                  <section aria-label="Editor" className="flex h-full min-h-0 flex-col">
                    <EditorBar
                      language={language}
                      onLanguageChange={changeLanguage}
                      saveStatus={save.status}
                      settings={settings}
                      onSettingsChange={changeSettings}
                      onFind={() => {
                        // The menu gives focus back to its button first.
                        requestAnimationFrame(() => editor.current?.openSearch());
                      }}
                      onReset={() => {
                        editor.current?.replace(drafts.starter(language));
                        drafts.reset(language);
                      }}
                    />
                    {save.status === "failed" && (
                      <div
                        role="alert"
                        className="flex shrink-0 items-center gap-2 border-b border-border bg-surface px-2 py-1"
                      >
                        <ErrorIcon className="size-4 text-error" />
                        <p className="flex-1">Your code isn&apos;t saved. {save.reason}</p>
                        <Button
                          onClick={() => {
                            drafts.flush();
                          }}
                        >
                          Save again
                        </Button>
                      </div>
                    )}
                    <div className="min-h-0 flex-1">
                      <Suspense
                        fallback={
                          <div className="px-5">
                            <LoadingState label="Loading the editor" />
                          </div>
                        }
                      >
                        <Editor
                          ref={editor}
                          read={(name) => drafts.code(name)}
                          language={language}
                          fontSize={settings.editor_font_size}
                          vim={settings.vim_mode}
                          activeHighlight={activeHighlight}
                          onChange={(name, code) => {
                            drafts.change(name, code);
                          }}
                          onHighlightsLost={removeHighlights}
                          onHighlightSelect={(id, how) => {
                            if (how === "click") setRightTab("hint");
                            if (how === "click" || id !== activeHighlight) showNote(id);
                          }}
                        />
                      </Suspense>
                    </div>
                  </section>
                }
                second={
                  <Tabs
                    label="Tests and hints"
                    value={rightTab}
                    onValueChange={setRightTab}
                    tabs={[
                      {
                        id: "cases",
                        label: "Test cases",
                        content: (
                          <TestCases
                            problem={problem}
                            inputs={inputs}
                            onChange={setInputs}
                            showErrors={showInputErrors}
                          />
                        ),
                      },
                      { id: "results", label: "Results", content: results },
                      { id: "hint", label: "Hint", content: hintContent },
                    ]}
                  />
                }
              />
            }
          />
        </div>
      </div>
    </Page>
  );
}
