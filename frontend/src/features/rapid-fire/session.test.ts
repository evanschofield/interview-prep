import { afterEach, expect, test } from "vitest";

import { byTopic, loadSession, newSession, storeSession, timeLeft, type Answered } from "./session";

const filters = { topics: ["graphs"], difficulties: [], dueOnly: false, minutes: 5 };
afterEach(() => {
  sessionStorage.clear();
});

test("a session comes back, and broken data starts over", () => {
  const session = newSession(filters);
  storeSession(session);
  expect(loadSession()).toEqual(session);
  for (const bad of ["{", "null", "[]", '{"id":1}']) {
    sessionStorage.setItem("rapid-fire-session", bad);
    expect(loadSession()).toBeUndefined();
  }
  storeSession(undefined);
  expect(loadSession()).toBeUndefined();
});

test("counts the time down only in a timed session", () => {
  const session = newSession(filters);
  expect(timeLeft({ ...session, elapsed: 60_000 })).toBe(240_000);
  expect(timeLeft({ ...session, elapsed: 600_000 })).toBe(0);
  expect(timeLeft({ ...session, filters: { ...filters, minutes: 0 } })).toBeUndefined();
});

test("lists the weakest topic first", () => {
  const answered = [
    ["arrays", true],
    ["graphs", false],
    ["graphs", true],
    ["trees", false],
  ].map(([topic, correct]) => ({ item: { topic }, correct }) as unknown as Answered);
  expect(byTopic(answered)).toEqual([
    { topic: "trees", correct: 0, total: 1 },
    { topic: "graphs", correct: 1, total: 2 },
    { topic: "arrays", correct: 1, total: 1 },
  ]);
});
