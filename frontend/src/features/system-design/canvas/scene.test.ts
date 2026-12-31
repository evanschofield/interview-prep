import { expect, test } from "vitest";

import { hasShapes, toCanvas, toInitialData, zoomBy } from "./scene";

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

test("a drawing has something to show only when a shape is left", () => {
  expect(hasShapes(null)).toBe(false);
  expect(hasShapes({ elements: [] })).toBe(false);
  expect(hasShapes({ elements: [element("a", { isDeleted: true })] })).toBe(false);
  expect(hasShapes({ elements: [element("a", { type: "embeddable" })] })).toBe(false);
  expect(hasShapes({ elements: [element("a")] })).toBe(true);
});

test("zooming keeps the middle in place and stays within what Excalidraw allows", () => {
  type View = Parameters<typeof zoomBy>[1];
  const view = { scrollX: 10, scrollY: -20, zoom: { value: 1 }, width: 800, height: 400 } as View;
  const middle = ({ scrollX, scrollY, zoom }: Pick<View, "scrollX" | "scrollY" | "zoom">) => [
    400 / zoom.value - scrollX,
    200 / zoom.value - scrollY,
  ];
  const closer = zoomBy(1.25, view);
  expect(closer.zoom.value).toBe(1.25);
  expect(middle(closer)).toEqual(middle(view));
  expect(zoomBy(0.001, view).zoom.value).toBe(0.1);
  expect(zoomBy(1000, view).zoom.value).toBe(30);
});
