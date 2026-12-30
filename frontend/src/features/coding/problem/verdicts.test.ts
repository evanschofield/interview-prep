import { expect, test } from "vitest";

import { failures, passed } from "../../../mocks/fixtures";
import { isValid, toRequest } from "./customInputs";
import { nameTests, summarize } from "./verdicts";

test.each([
  ["wrong_answer", "1 of 2 tests failed."],
  ["compile_error", "Your code doesn't compile, so no tests ran."],
  ["runtime_error", "1 of 2 tests failed: runtime error. 1 test didn't run."],
  ["time_limit_exceeded", "1 of 2 tests failed: time limit exceeded. 1 test didn't run."],
  ["memory_limit_exceeded", "1 of 2 tests failed: memory limit exceeded."],
  ["output_limit_exceeded", "1 of 2 tests failed: output limit exceeded. 1 test didn't run."],
  [
    "internal_error",
    "The test runner stopped working. This may not be caused by your code. Try again.",
  ],
] as const)("%s reads as a sentence", (verdict, text) => {
  expect(summarize(failures[verdict], "run")).toBe(text);
});

test("counts what failed", () => {
  expect(
    summarize({ verdict: "wrong_answer", passed_count: 12, total_count: 15, tests: [] }, "submit"),
  ).toBe("3 of 15 tests failed.");
  expect(summarize(passed, "run")).toBe("All 2 sample tests passed.");
  expect(summarize(passed, "submit")).toBe("Accepted. All 2 tests passed.");
});

test("a custom input that crashes doesn't count as a failed test", () => {
  const custom = { id: "c", kind: "custom", verdict: "runtime_error" } as const;
  const result = { ...passed, verdict: "runtime_error", tests: [...passed.tests, custom] } as const;
  expect(summarize({ ...result, tests: [...result.tests] }, "run")).toBe(
    "All 2 sample tests passed. 1 custom input failed: runtime error.",
  );
  expect(nameTests(result.tests).map(({ name }) => name)).toEqual([
    "Sample test 1",
    "Sample test 2",
    "Custom input 1",
  ]);
});

test("custom inputs keep the user's own digits", () => {
  const params = [
    { name: "a", type_label: "64-bit integer" },
    { name: "b", type_label: "list of strings" },
  ];
  expect(toRequest({ id: 1, values: ["9007199254740993", '["x"]'] }, params)).toBe(
    '[9007199254740993, ["x"]]',
  );
  expect(toRequest({ id: 1, values: ["[]"] }, [])).toBe("[]");
  expect(["", "abc", "'a'", "[1,]"].some(isValid)).toBe(false);
  expect(['"a"', "null", "[1, 2]"].every(isValid)).toBe(true);
});
