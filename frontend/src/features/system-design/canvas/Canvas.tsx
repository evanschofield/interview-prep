import "@excalidraw/excalidraw/index.css";
import "./canvas.css";

import { Excalidraw, hashElementsVersion, MainMenu } from "@excalidraw/excalidraw";
import type { ExcalidrawImperativeAPI } from "@excalidraw/excalidraw/types";
import { useEffect, useRef, useState, type DragEvent, type RefObject } from "react";

import { Button } from "../../../design/Button";
import type { Canvas as Scene } from "../attempt";
import {
  localElements,
  localFiles,
  toCanvas,
  toInitialData,
  withoutWebPictures,
  zoomBy,
} from "./scene";

const { SaveAsImage, SearchMenu, Help, ClearCanvas, ChangeCanvasBackground } =
  MainMenu.DefaultItems;

const UI_OPTIONS = {
  canvasActions: {
    // Notes and canvas are saved by the page, so Excalidraw's own files would only confuse.
    loadScene: false,
    saveToActiveFile: false,
    export: false,
    toggleTheme: false,
  },
} as const;

/**
 * Excalidraw's help dialog has only links to focus, and they are hidden. The dialog takes focus itself, so that Escape
 * closes it and the arrow keys scroll it. It appears a few frames after the state changes.
 */
function focusHelp(attempts = 20): void {
  const content = document.querySelector<HTMLElement>(".HelpDialog .Modal__content");
  if (content) {
    content.tabIndex = -1;
    content.focus();
  } else if (attempts > 0) {
    requestAnimationFrame(() => {
      focusHelp(attempts - 1);
    });
  }
}

export interface CanvasProps {
  /** Reads the scene to start with. */
  read: () => Scene;
  /** Gets a way to read the new scene after each change. Without it, the drawing can only be looked at. */
  onChange?: (read: () => Scene) => void;
  visible: boolean;
}

/** Excalidraw opens a dropped file even in its view mode. */
function refuseDrop(event: DragEvent): void {
  event.preventDefault();
  event.stopPropagation();
}

/** Shows all shapes, but none larger than they were drawn. */
function showAll(api: ExcalidrawImperativeAPI): void {
  api.scrollToContent(undefined, {
    fitToContent: true,
    animate: false,
    maxZoom: 1,
    // The menu covers the lower edge of a narrow canvas.
    canvasOffsets: { top: 16, right: 16, bottom: 80, left: 16 },
  });
}

/** Excalidraw has zoom buttons only on a wide canvas. */
function ViewControls({ api }: { api: RefObject<ExcalidrawImperativeAPI | null> }) {
  const zoom = (factor: number) => {
    if (!api.current) return;
    api.current.updateScene({ appState: zoomBy(factor, api.current.getAppState()) });
  };
  return (
    <div className="flex flex-wrap items-center gap-2 border-b border-border px-3 py-1.5">
      <Button
        variant="quiet"
        onClick={() => {
          zoom(1 / 1.25);
        }}
      >
        Zoom out
      </Button>
      <Button
        variant="quiet"
        onClick={() => {
          zoom(1.25);
        }}
      >
        Zoom in
      </Button>
      <Button
        variant="quiet"
        onClick={() => {
          if (api.current) showAll(api.current);
        }}
      >
        Show all
      </Button>
    </div>
  );
}

/** The drawing board of an attempt, or the finished drawing. */
export default function Canvas({ read, onChange, visible }: CanvasProps) {
  const readOnly = !onChange;
  const api = useRef<ExcalidrawImperativeAPI>(null);
  const [initial] = useState(() => toInitialData(read()));
  const board = useRef<HTMLDivElement>(null);
  const last = useRef<string>(undefined);
  const helpOpen = useRef(false);

  // Excalidraw measures its place on the page, and it has none while another tab is open.
  useEffect(() => {
    if (visible) api.current?.refresh();
  }, [visible]);

  useEffect(() => {
    if (!visible) return;
    const onPaste = (event: ClipboardEvent) => {
      if (!board.current?.contains(document.activeElement)) return;
      const plain = withoutWebPictures(event);
      if (!plain) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      document.dispatchEvent(plain);
    };
    // Before Excalidraw's listener on the document.
    window.addEventListener("paste", onPaste, { capture: true });
    return () => {
      window.removeEventListener("paste", onPaste, { capture: true });
    };
  }, [visible]);

  // In its view mode, Excalidraw can't stop the browser from zooming the whole page too.
  useEffect(() => {
    const element = board.current;
    if (!readOnly || !element) return;
    const onWheel = (event: WheelEvent) => {
      if (event.ctrlKey || event.metaKey) event.preventDefault();
    };
    element.addEventListener("wheel", onWheel, { passive: false });
    return () => {
      element.removeEventListener("wheel", onWheel);
    };
  }, [readOnly]);

  const drawing = (
    <div
      ref={board}
      className="design-canvas h-full min-h-0 flex-1"
      {...(readOnly && { onDragOverCapture: refuseDrop, onDropCapture: refuseDrop })}
    >
      <Excalidraw
        excalidrawAPI={(value) => {
          api.current = value;
        }}
        initialData={initial}
        theme="dark"
        viewModeEnabled={readOnly}
        aiEnabled={false}
        validateEmbeddable={false}
        UIOptions={UI_OPTIONS}
        onPaste={(data) => {
          if (data.elements) data.elements = localElements(data.elements);
          if (data.files) data.files = localFiles(data.files);
          return true;
        }}
        onChange={(elements, appState, files) => {
          // The library leads to another site. A shortcut can still open it.
          if (appState.openSidebar?.tab === "library")
            api.current?.updateScene({ appState: { openSidebar: null } });
          const help = appState.openDialog?.name === "help";
          if (help && !helpOpen.current) focusHelp();
          helpOpen.current = help;
          if (appState.isLoading) return;
          if (!onChange) {
            if (last.current === undefined && api.current) {
              last.current = "";
              showAll(api.current);
            }
            return;
          }
          const version = [
            hashElementsVersion(elements),
            elements.length,
            appState.viewBackgroundColor,
            appState.gridModeEnabled,
            Object.keys(files).length,
          ].join();
          // It also calls this for every pointer move and for its first drawing.
          if (last.current !== undefined && last.current !== version)
            onChange(() => toCanvas(elements, appState, files));
          last.current = version;
        }}
      >
        <MainMenu>
          <SaveAsImage />
          <SearchMenu />
          <Help />
          {!readOnly && (
            <>
              <ClearCanvas />
              <MainMenu.Separator />
              <ChangeCanvasBackground />
            </>
          )}
        </MainMenu>
      </Excalidraw>
    </div>
  );
  if (!readOnly) return drawing;
  return (
    <div className="flex h-full flex-col">
      <ViewControls api={api} />
      {drawing}
    </div>
  );
}
