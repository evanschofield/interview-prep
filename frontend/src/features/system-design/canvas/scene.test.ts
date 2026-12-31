import { expect, test } from "vitest";

import { toCanvas, toInitialData } from "./scene";

type Elements = Parameters<typeof toCanvas>[0];
const element = (id: string, more: object = {}) => ({
  id,
  type: "rectangle",
  isDeleted: false,
  ...more,
});

test("keeps what is on the canvas and drops deleted shapes and unused pictures", () => {
  const elements = [
    element("a"),
    element("b", { isDeleted: true }),
    element("c", { type: "image", fileId: "f1" }),
  ] as unknown as Elements;
  const file = (id: string) => ({ id, dataURL: "data:image/png;base64,AA" });
  const files = { f1: file("f1"), f2: file("f2") } as unknown as Parameters<typeof toCanvas>[2];
  const canvas = toCanvas(elements, { viewBackgroundColor: "#fff", gridModeEnabled: true }, files);
  expect(canvas).toMatchObject({ elements: [{ id: "a" }, { id: "c" }], files: { f1: {} } });
  expect(Object.keys(canvas?.["files"] ?? {})).toEqual(["f1"]);
  expect(toInitialData(canvas)).toMatchObject({
    elements: [{ id: "a" }, { id: "c" }],
    appState: { viewBackgroundColor: "#fff", gridModeEnabled: true },
  });
});

test("a saved canvas can't load anything from another host", () => {
  const data = toInitialData({
    elements: [
      element("a"),
      element("b", { type: "embeddable", link: "https://example.com" }),
      element("c", { type: "iframe" }),
      "text",
    ],
    files: { f1: { id: "f1", dataURL: "https://example.com/a.png" } },
  });
  expect(data?.elements).toEqual([element("a")]);
  expect(data?.files).toEqual({});
});

test("a canvas that isn't one starts empty", () => {
  expect(toInitialData(null)).toBeNull();
  expect(toInitialData({ elements: "x" })).toBeNull();
  expect(toInitialData({ elements: [null, 3], appState: [], files: null })?.elements).toEqual([]);
});
