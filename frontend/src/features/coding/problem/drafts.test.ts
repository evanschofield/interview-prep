import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { ApiError, UnreachableError } from "../../../shell/api";
import { DraftStore, type DraftBackend } from "./drafts";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

function setup() {
  const save = vi.fn<DraftBackend["save"]>(() => Promise.resolve());
  const remove = vi.fn<DraftBackend["remove"]>(() => Promise.resolve());
  const store = new DraftStore(
    { python: "start", java: "class" },
    { java: "mine" },
    { save, remove },
  );
  return { save, remove, store };
}

test("starts from the draft, or else from the starter code", () => {
  const { store } = setup();
  expect(store.code("java")).toBe("mine");
  expect(store.code("python")).toBe("start");
  expect(store.state.status).toBe("idle");
});

test("saves once after typing stops, per language", async () => {
  const { store, save } = setup();
  store.change("python", "a");
  await vi.advanceTimersByTimeAsync(500);
  store.change("python", "ab");
  store.change("java", "j");
  expect(store.state.status).toBe("saving");
  await vi.advanceTimersByTimeAsync(799);
  expect(save).not.toHaveBeenCalled();
  await vi.advanceTimersByTimeAsync(1);
  expect(save.mock.calls).toEqual([
    ["python", "ab", false],
    ["java", "j", false],
  ]);
  expect(store.state.status).toBe("saved");
  expect(store.unsaved).toBe(false);
});

test("keeps the code, says why and tries again when saving fails", async () => {
  const { store, save } = setup();
  save.mockRejectedValueOnce(new UnreachableError());
  store.change("python", "a");
  await vi.advanceTimersByTimeAsync(800);
  expect(store.state).toEqual({ status: "failed", reason: "Can't reach the backend." });
  expect(store.unsaved).toBe(true);
  await vi.advanceTimersByTimeAsync(5_000);
  expect(save).toHaveBeenCalledTimes(2);
  expect(store.state.status).toBe("saved");
});

test("doesn't repeat a save that the backend refused", async () => {
  const { store, save } = setup();
  save.mockRejectedValueOnce(new ApiError(413, { code: "too_large", message: "Too long." }));
  store.change("python", "a");
  await vi.advanceTimersByTimeAsync(20_000);
  expect(save).toHaveBeenCalledTimes(1);
  store.change("python", "b");
  await vi.advanceTimersByTimeAsync(800);
  expect(store.state.status).toBe("saved");
});

test("a reset waits for a running save and drops waiting changes", async () => {
  const { store, save, remove } = setup();
  let finish: () => void = () => undefined;
  save.mockImplementationOnce(() => new Promise<void>((resolve) => (finish = resolve)));
  store.change("python", "a");
  await vi.advanceTimersByTimeAsync(800);
  store.change("python", "ab");
  store.reset("python");
  await vi.advanceTimersByTimeAsync(2_000);
  expect(remove).not.toHaveBeenCalled();
  finish();
  await vi.advanceTimersByTimeAsync(2_000);
  expect(remove).toHaveBeenCalledWith("python");
  expect(save).toHaveBeenCalledTimes(1);
  expect(store.code("python")).toBe("start");
});

test("leaving the page saves right away", () => {
  const { store, save } = setup();
  store.change("python", "a");
  store.flush(true);
  expect(save).toHaveBeenCalledWith("python", "a", true);
});
