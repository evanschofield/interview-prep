import type { Schemas } from "../../../api/client";

type RunResult = Schemas["RunResult"];
type TestResult = Schemas["TestResult"];

/** `run` covers the sample tests and custom inputs, and `submit` covers all tests. */
export type RunKind = "run" | "submit";

/** Names of every outcome of a run, a submission or a test. */
export const VERDICTS: Record<Schemas["Verdict"] | "not_run", string> = {
  accepted: "Accepted",
  wrong_answer: "Wrong answer",
  compile_error: "Compile error",
  runtime_error: "Runtime error",
  time_limit_exceeded: "Time limit exceeded",
  memory_limit_exceeded: "Memory limit exceeded",
  output_limit_exceeded: "Output limit exceeded",
  internal_error: "Test runner error",
  not_run: "Not run",
};

/** Whether a test ran and went wrong. Custom inputs without an error have no verdict. */
export function hasFailed(test: TestResult): boolean {
  return test.verdict !== null && test.verdict !== "accepted" && test.verdict !== "not_run";
}

const plural = (count: number, one: string, many = `${one}s`) =>
  `${String(count)} ${count === 1 ? one : many}`;

/** One or two plain sentences about a result, for the screen and for screen readers. */
export function summarize(result: RunResult, kind: RunKind): string {
  const { verdict, passed_count: passed, total_count: total, tests } = result;
  if (verdict === "compile_error") return "Your code doesn't compile, so no tests ran.";
  if (verdict === "internal_error")
    return "The test runner stopped working. This may not be caused by your code. Try again.";

  const judged = tests.filter((test) => test.kind !== "custom");
  const notRun = judged.filter((test) => test.verdict === "not_run").length;
  const failed = Math.max(0, total - passed - notRun);
  const customFailed = tests.filter((test) => test.kind === "custom" && hasFailed(test)).length;

  const sentences: string[] = [];
  if (failed > 0) {
    const reason =
      verdict === "wrong_answer" || verdict === "accepted"
        ? ""
        : `: ${VERDICTS[verdict].toLowerCase()}`;
    sentences.push(`${String(failed)} of ${plural(total, "test")} failed${reason}.`);
  } else if (notRun === 0 && total > 0) {
    const name = kind === "submit" ? "test" : "sample test";
    const all = total === 1 ? `The ${name} passed.` : `All ${plural(total, name)} passed.`;
    sentences.push(kind === "submit" ? `Accepted. ${all}` : all);
  }
  if (notRun > 0) sentences.push(`${plural(notRun, "test")} didn't run.`);
  if (customFailed > 0)
    sentences.push(
      `${plural(customFailed, "custom input")} failed: ${VERDICTS[verdict].toLowerCase()}.`,
    );
  return sentences.join(" ") || "Your code ran.";
}

/** A test with the name that the user sees, such as "Sample test 1". */
export interface NamedTest {
  name: string;
  test: TestResult;
}

const KINDS: Record<TestResult["kind"], string> = {
  sample: "Sample test",
  hidden: "Hidden test",
  custom: "Custom input",
};

/** Numbers the tests of each kind. */
export function nameTests(tests: readonly TestResult[]): NamedTest[] {
  const counts = { sample: 0, hidden: 0, custom: 0 };
  return tests.map((test) => {
    counts[test.kind]++;
    return { name: `${KINDS[test.kind]} ${String(counts[test.kind])}`, test };
  });
}
