import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { ApiError } from "../../shell/api";
import { AttemptStore, type Attempt, type SaveAttempt } from "./attempt";
import { EMPTY_NOTES } from "./stages";

const save = vi.fn<SaveAttempt>();
beforeEach(() => {
  vi.useFakeTimers();
  save.mockReset().mockResolvedValue(undefined);
});
afterEach(() => {
  vi.useRealTimers();
});
const saved = (call: number): Attempt | undefined => save.mock.calls[call]?.[0];

test("saves once after a pause, with the notes and the canvas", async () => {
  const store = new AttemptStore(null, save);
  expect(store.state.status).toBe("idle");
  store.setNote("api", "GET");
  store.setNote("api", "GET /x");
  store.setCanvas(() => ({ elements: [1] }));
  expect(store.unsaved).toBe(true);
  await vi.advanceTimersByTimeAsync(1_000);
  expect(save).toHaveBeenCalledTimes(1);
  expect(saved(0)).toEqual({
    notes: { ...EMPTY_NOTES, api: "GET /x" },
    canvas: { elements: [1] },
  });
  expect(store.state.status).toBe("saved");
  expect(store.unsaved).toBe(false);
});

test("a change that isn't one saves nothing", async () => {
  const store = new AttemptStore({ notes: { ...EMPTY_NOTES, api: "a" }, canvas: null }, save);
  store.setNote("api", "a");
  await vi.advanceTimersByTimeAsync(5_000);
  expect(save).not.toHaveBeenCalled();
});

test("saves run one after another and send the newest state", async () => {
  const { promise, resolve } = Promise.withResolvers<unknown>();
  save.mockReturnValueOnce(promise);
  const store = new AttemptStore(null, save);
  store.setNote("api", "1");
  await vi.advanceTimersByTimeAsync(1_000);
  store.setNote("api", "2");
  await vi.advanceTimersByTimeAsync(1_000);
  expect(save).toHaveBeenCalledTimes(1);
  expect(store.state.status).toBe("saving");
  resolve(undefined);
  expect(await store.finish()).toBe(true);
  expect(saved(1)?.notes.api).toBe("2");
});

test("tries again after a failure and keeps the text", async () => {
  save.mockRejectedValueOnce(new Error("Offline."));
  const store = new AttemptStore(null, save);
  store.setNote("api", "x");
  expect(await store.finish()).toBe(false);
  expect(store.state).toEqual({ status: "failed", reason: "Offline." });
  await vi.advanceTimersByTimeAsync(5_000);
  expect(save).toHaveBeenCalledTimes(2);
  expect(store.state.status).toBe("saved");
});

test("doesn't repeat what the backend refused until it changes", async () => {
  save.mockRejectedValueOnce(new ApiError(413, { code: "too_large", message: "Too large." }));
  const store = new AttemptStore(null, save);
  store.setNote("api", "x");
  await vi.advanceTimersByTimeAsync(60_000);
  expect(save).toHaveBeenCalledTimes(1);
  store.setNote("api", "y");
  await vi.advanceTimersByTimeAsync(1_000);
  expect(store.state.status).toBe("saved");
});
