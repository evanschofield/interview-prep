import type { Schemas } from "../api/client";
import * as fx from "./fixtures";

type Summary = Schemas["ProblemSummary"];

/** What the mock backend remembers about coding practice, by problem. */
export interface CodingState {
  drafts: Record<string, Schemas["CodeByLanguage"]>;
  submissions: Record<string, Schemas["Submission"][]>;
  progress: Record<string, Partial<Pick<Summary, "status" | "solutions_viewed">>>;
  hintLevels: Record<string, number>;
}

/** Only the first problem starts with a submission. */
export const emptyCodingState = (): CodingState => ({
  drafts: {},
  submissions: { [fx.problem.slug]: [...fx.submissions] },
  progress: {},
  hintLevels: {},
});

/** The details of a problem with the user's progress, or undefined for an unknown name. */
export function problemFor(state: CodingState, slug: string): Schemas["Problem"] | undefined {
  const summary = fx.problems.find((problem) => problem.slug === slug);
  if (!summary) return undefined;
  return {
    ...(slug === fx.classProblem.slug ? fx.classProblem : fx.problem),
    ...summary,
    ...state.progress[slug],
    ...(summary.bank === "community" ? { solution_languages: ["python"] } : {}),
    drafts: state.drafts[slug] ?? {},
    hint_level: state.hintLevels[slug] ?? 0,
  };
}

/** Put a word such as `mock:wrong_answer` in the code, for example in a comment, to get that failure. */
function failureIn(code: string): Schemas["RunResult"] | undefined {
  return Object.entries(fx.failures).find(([name]) => code.includes(`mock:${name}`))?.[1];
}

/** The result of the sample tests and of each custom input. */
export function runFor(code: string, customInputs: readonly string[]): Schemas["RunResult"] {
  const result = failureIn(code) ?? fx.passed;
  if (result.tests.length === 0) return result;
  return {
    ...result,
    tests: [
      ...result.tests,
      ...customInputs.map((input, index): Schemas["TestResult"] => ({
        id: `custom-${String(index + 1)}`,
        kind: "custom",
        verdict: null,
        time_ms: 0.3,
        input,
        actual: "-1",
        stdout: "checking a custom input\n",
      })),
    ],
  };
}

const HIDDEN = 13;

/** The result of all 15 tests. A wrong answer fails 3 of them. */
function resultOfAll(code: string): Schemas["RunResult"] {
  const samples = failureIn(code) ?? fx.passed;
  if (samples.tests.length === 0) return { ...samples, total_count: samples.total_count + HIDDEN };
  const stopped = samples.tests.some((test) => test.verdict === "not_run");
  const wrong = samples.verdict === "wrong_answer";
  const limited = samples.verdict === "memory_limit_exceeded";
  const hidden = Array.from({ length: HIDDEN }, (_, index): Schemas["TestResult"] => {
    const id = `hidden-${String(index + 1)}`;
    if (stopped || limited) return { id, kind: "hidden", verdict: "not_run" };
    if (!wrong || index > 1) return { id, kind: "hidden", verdict: "accepted", time_ms: 1.2 };
    return {
      id,
      kind: "hidden",
      verdict: "wrong_answer",
      time_ms: 1.1,
      ...(index === 0 ? { input: 'plates = ["Q7", "Q7"]', expected: "1", actual: "2" } : {}),
    };
  });
  const tests = [...samples.tests, ...hidden];
  return {
    ...samples,
    tests,
    passed_count: tests.filter((test) => test.verdict === "accepted").length,
    total_count: tests.length,
  };
}

/** Judges a submission and records it. */
export function submitFor(
  state: CodingState,
  slug: string,
  { code, language }: Schemas["CodeRequest"],
): { submission: Schemas["Submission"]; result: Schemas["RunResult"] } {
  const result = resultOfAll(code);
  const earlier = state.submissions[slug] ?? [];
  const submission: Schemas["Submission"] = {
    id: earlier.length + 1,
    language,
    code,
    verdict: result.verdict,
    passed_count: result.passed_count,
    total_count: result.total_count,
    ...(result.verdict === "accepted" ? { runtime_ms: 28 } : {}),
    created_at: Date.now(),
  };
  state.submissions[slug] = [submission, ...earlier];
  const solved =
    result.verdict === "accepted" ||
    problemFor(state, slug)?.status === "solved" ||
    state.progress[slug]?.status === "solved";
  state.progress[slug] = { ...state.progress[slug], status: solved ? "solved" : "attempted" };
  return { submission, result };
}

function highlight(
  target: "problem" | "code",
  text: string,
  quote: string,
  category: Schemas["Highlight"]["category"],
  note: string,
): Schemas["Highlight"][] {
  const start = text.indexOf(quote);
  if (!quote || start < 0) return [];
  return [{ target, start, end: start + quote.length, quote, category, note }];
}

/** A hint with a highlight in the statement and up to two in the code. `mock:authored` gives the written hint. */
export function helpFor(
  state: CodingState,
  slug: string,
  { code, more_help }: { code: string; more_help: boolean },
): Schemas["HelpResponse"] {
  const level = Math.min(5, Math.max(1, (state.hintLevels[slug] ?? 0) + (more_help ? 1 : 0)));
  state.hintLevels[slug] = level;
  const authored = code.includes("mock:authored");
  const statement = problemFor(state, slug)?.statement ?? "";
  const lines = code.split("\n").map((line) => line.trim());
  const signature = lines.find((line) => /shortest_?return\(/i.test(line)) ?? "";
  const result = lines.find((line) => line.startsWith("return")) ?? "";
  return {
    source: authored ? "authored" : "model",
    message: fx.hints[level - 1] ?? fx.hints[0],
    question: authored ? null : "What should your code return when every plate is different?",
    hint_level: level,
    max_level: 5,
    highlights: authored
      ? []
      : [
          ...highlight(
            "problem",
            statement,
            "If no plate appears twice, return `-1`.",
            "clue",
            "This case needs its own result.",
          ),
          ...highlight(
            "code",
            code,
            signature,
            "consider",
            "How long can this list be? Look at the constraints.",
          ),
          ...highlight(
            "code",
            code,
            result,
            "mistake",
            "Which inputs reach this line, and what do they get?",
          ),
        ],
  };
}
