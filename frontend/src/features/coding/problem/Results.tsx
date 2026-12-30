import type { ReactNode } from "react";

import type { Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { cx } from "../../../design/cx";
import { CheckIcon, ChevronDownIcon, ErrorIcon, WarningIcon } from "../../../design/icons";
import { Output } from "./Output";
import {
  hasFailed,
  nameTests,
  summarize,
  VERDICTS,
  type NamedTest,
  type RunKind,
} from "./verdicts";

type RunResult = Schemas["RunResult"];
type TestResult = Schemas["TestResult"];

const EXPLANATIONS: Partial<Record<NonNullable<TestResult["verdict"]>, string>> = {
  time_limit_exceeded: "Your code was still running when the time limit ended, so it was stopped.",
  memory_limit_exceeded:
    "Your code was stopped because it needed more memory than this problem allows.",
  output_limit_exceeded: "Your code was stopped because it printed too much.",
};

const formatTime = (ms: number) =>
  ms >= 1000 ? `${(ms / 1000).toFixed(1)} s` : `${ms < 10 ? ms.toFixed(1) : ms.toFixed(0)} ms`;

function verdictOf(test: TestResult): string {
  return test.verdict === null
    ? "Ran"
    : test.verdict === "accepted"
      ? "Passed"
      : VERDICTS[test.verdict];
}

function StatusIcon({ test }: { test: TestResult }) {
  if (test.verdict === "accepted") return <CheckIcon className="size-4 text-success" />;
  if (hasFailed(test)) return <ErrorIcon className="size-4 text-error" />;
  return <span className="size-4 shrink-0" />;
}

function TestDetails({
  test,
  onGoToLine,
}: {
  test: TestResult;
  onGoToLine: (line: number) => void;
}) {
  const { error, verdict } = test;
  const line = error?.line;
  return (
    <div className="flex flex-col gap-3 pt-1 pb-3 pl-6">
      {verdict && EXPLANATIONS[verdict] && <p>{EXPLANATIONS[verdict]}</p>}
      {error && (
        <div className="flex flex-col items-start gap-2">
          <p className="font-mono text-sm break-words text-error">{error.message}</p>
          {line !== undefined && (
            <Button
              onClick={() => {
                onGoToLine(line);
              }}
            >
              Go to line {line}
            </Button>
          )}
          {error.trace && (
            <div className="w-full">
              <Output label="Stack trace" text={error.trace} />
            </div>
          )}
        </div>
      )}
      {test.input !== undefined && <Output label="Input" text={test.input} />}
      {test.expected !== undefined && <Output label="Expected" text={test.expected} />}
      {test.actual !== undefined && (
        <Output label={test.kind === "custom" ? "Returned" : "Actual"} text={test.actual} />
      )}
      {test.stdout && (
        <Output
          label="Printed output"
          text={test.stdout}
          note={test.stdout_truncated && "The rest was cut because your code printed too much."}
        />
      )}
    </div>
  );
}

function hasDetails(test: TestResult): boolean {
  return test.input !== undefined || !!test.error || test.actual !== undefined || !!test.stdout;
}

function TestRow({
  item: { name, test },
  open,
  onGoToLine,
}: {
  item: NamedTest;
  open: boolean;
  onGoToLine: (line: number) => void;
}) {
  const row = (
    <>
      <StatusIcon test={test} />
      <span>{name}</span>
      <span className={hasFailed(test) ? "text-error" : "text-text-secondary"}>
        {verdictOf(test)}
      </span>
      {test.time_ms !== undefined && (
        <span className="ml-auto text-sm text-text-secondary tabular-nums">
          {formatTime(test.time_ms)}
        </span>
      )}
    </>
  );
  if (!hasDetails(test)) return <li className="flex items-center gap-2 py-1.5 pr-6">{row}</li>;
  return (
    <li>
      <details open={open} className="group">
        <summary className="flex cursor-pointer list-none items-center gap-2 rounded-sm py-1.5 -outline-offset-2 hover:bg-surface">
          {row}
          <ChevronDownIcon
            className={cx(
              "size-4 text-text-secondary group-open:rotate-180",
              test.time_ms === undefined && "ml-auto",
            )}
          />
        </summary>
        <TestDetails test={test} onGoToLine={onGoToLine} />
      </details>
    </li>
  );
}

function Diagnostics({
  diagnostics,
  onGoToLine,
}: {
  diagnostics: NonNullable<RunResult["diagnostics"]>;
  onGoToLine: (line: number, column?: number) => void;
}) {
  return (
    <ul aria-label="Compile errors" className="flex flex-col divide-y divide-border">
      {diagnostics.map(({ line, column, message }, index) => (
        <li key={index} className="flex flex-col items-start gap-1 py-2">
          {line === null ? (
            <span className="text-text-secondary">No line</span>
          ) : (
            <button
              type="button"
              className="link"
              onClick={() => {
                onGoToLine(line, column);
              }}
            >
              Line {line}
              {column !== undefined && `, column ${String(column)}`}
            </button>
          )}
          <pre className="font-mono text-sm break-words whitespace-pre-wrap">{message}</pre>
        </li>
      ))}
    </ul>
  );
}

/** Tests that need no row of their own, as one line such as "11 hidden tests passed". */
function Group({ count, text, icon }: { count: number; text: string; icon: ReactNode }) {
  if (count === 0) return null;
  return (
    <li className="flex items-center gap-2 py-1.5 text-text-secondary">
      {icon}
      {count} {count === 1 ? "hidden test" : "hidden tests"} {text}
    </li>
  );
}

/** The outcome of a run or submission: a summary, then compile errors or the tests with failures first. */
export function Results({
  result,
  kind,
  outdated,
  onGoToLine,
}: {
  result: RunResult;
  kind: RunKind;
  /** The code has changed since. */
  outdated: boolean;
  onGoToLine: (line: number, column?: number) => void;
}) {
  const accepted = result.verdict === "accepted";
  const named = nameTests(result.tests);
  // Hidden tests without details would only repeat themselves, so they are counted instead.
  const rows = named.filter(({ test }) => test.kind !== "hidden" || hasDetails(test));
  const rest = named.filter((item) => !rows.includes(item)).map(({ test }) => test);
  const ordered = [
    ...rows.filter(({ test }) => hasFailed(test)),
    ...rows.filter(({ test }) => !hasFailed(test)),
  ];
  const first = ordered.find(({ test }) => hasDetails(test));
  const Icon = accepted ? CheckIcon : result.verdict === "internal_error" ? WarningIcon : ErrorIcon;
  const color = accepted
    ? "text-success"
    : result.verdict === "internal_error"
      ? "text-warning"
      : "text-error";
  return (
    <div className="@container flex flex-col gap-2 px-5 py-3">
      <h2 className="flex items-start gap-2 font-semibold">
        <Icon className={cx("mt-0.5 size-4", color)} />
        {summarize(result, kind)}
      </h2>
      {outdated && (
        <p className="text-sm text-text-secondary">
          Your code has changed since this result, so line numbers may differ.
        </p>
      )}
      {result.diagnostics && result.diagnostics.length > 0 && (
        <Diagnostics diagnostics={result.diagnostics} onGoToLine={onGoToLine} />
      )}
      {named.length > 0 && (
        <ul aria-label="Tests" className="flex flex-col divide-y divide-border">
          {ordered.map((item) => (
            <TestRow
              key={item.test.id}
              item={item}
              open={item === first || item.test.kind === "custom"}
              onGoToLine={onGoToLine}
            />
          ))}
          <Group
            count={rest.filter(hasFailed).length}
            text="also failed"
            icon={<ErrorIcon className="size-4 text-error" />}
          />
          <Group
            count={rest.filter((test) => test.verdict === "accepted").length}
            text="passed"
            icon={<CheckIcon className="size-4 text-success" />}
          />
          <Group
            count={rest.filter((test) => test.verdict === "not_run").length}
            text="didn't run"
            icon={<span className="size-4" />}
          />
        </ul>
      )}
    </div>
  );
}
