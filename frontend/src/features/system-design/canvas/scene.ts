import type { ExcalidrawElement } from "@excalidraw/excalidraw/element/types";
import type {
  AppState,
  BinaryFiles,
  ExcalidrawInitialDataState,
} from "@excalidraw/excalidraw/types";

import type { Canvas } from "../attempt";

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

/** Leaves out shapes that show another website, because this app makes no requests to other hosts. */
export function localElements(elements: readonly unknown[]): ExcalidrawElement[] {
  return elements.filter(
    (element) =>
      isRecord(element) &&
      typeof element["type"] === "string" &&
      !["embeddable", "iframe", "magicframe"].includes(element["type"]),
  ) as ExcalidrawElement[];
}

/** Keeps only pictures that are part of the data. An address could point to another host. */
export function localFiles(files: unknown): BinaryFiles {
  return Object.fromEntries(
    Object.entries(isRecord(files) ? files : {}).filter(
      ([, file]) =>
        isRecord(file) &&
        typeof file["dataURL"] === "string" &&
        file["dataURL"].startsWith("data:"),
    ),
  ) as BinaryFiles;
}

/** Reads a saved canvas. Excalidraw repairs what is wrong with single shapes. */
export function toInitialData(canvas: Canvas): ExcalidrawInitialDataState | null {
  if (!canvas || !Array.isArray(canvas["elements"])) return null;
  const appState = isRecord(canvas["appState"]) ? canvas["appState"] : {};
  const color = appState["viewBackgroundColor"];
  return {
    elements: localElements(canvas["elements"]),
    appState: {
      ...(typeof color === "string" ? { viewBackgroundColor: color } : {}),
      gridModeEnabled: appState["gridModeEnabled"] === true,
    },
    files: localFiles(canvas["files"]),
    scrollToContent: true,
  };
}

/** Whether a saved canvas has anything to show. */
export function hasShapes(canvas: Canvas): boolean {
  return (toInitialData(canvas)?.elements ?? []).some(({ isDeleted }) => !isDeleted);
}

type View = Pick<AppState, "scrollX" | "scrollY" | "zoom" | "width" | "height">;

/** The view after a change of zoom that keeps the middle of the canvas in place. */
export function zoomBy(factor: number, { scrollX, scrollY, zoom, width, height }: View) {
  const value = Math.min(30, Math.max(0.1, zoom.value * factor));
  const shift = (1 / value - 1 / zoom.value) / 2;
  return {
    zoom: { value: value as typeof zoom.value },
    scrollX: scrollX + width * shift,
    scrollY: scrollY + height * shift,
  };
}

/** What to save: the shapes that still exist, the pictures that they use and the look of the canvas. */
export function toCanvas(
  elements: readonly ExcalidrawElement[],
  {
    viewBackgroundColor,
    gridModeEnabled,
  }: Pick<AppState, "viewBackgroundColor" | "gridModeEnabled">,
  files: BinaryFiles,
): Canvas {
  const kept = elements.filter(({ isDeleted }) => !isDeleted);
  const used = new Set<string | null>(
    kept.map((element) => (element.type === "image" ? element.fileId : null)),
  );
  return {
    type: "excalidraw",
    version: 2,
    elements: kept,
    appState: { viewBackgroundColor, gridModeEnabled },
    files: Object.fromEntries(Object.entries(files).filter(([, { id }]) => used.has(id))),
  };
}

/**
 * Excalidraw downloads the pictures in text that was copied from a website, before its own `onPaste` runs. This returns
 * the same paste with only the plain text, or undefined when there is nothing to download.
 */
export function withoutWebPictures(event: ClipboardEvent): ClipboardEvent | undefined {
  const data = event.clipboardData;
  if (!data || data.files.length > 0 || !/<img\b/i.test(data.getData("text/html"))) return;
  const plain = new DataTransfer();
  plain.setData("text/plain", data.getData("text/plain"));
  return new ClipboardEvent("paste", { clipboardData: plain, bubbles: true, cancelable: true });
}
