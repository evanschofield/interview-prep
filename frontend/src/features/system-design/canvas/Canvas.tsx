import "@excalidraw/excalidraw/index.css";
import "./canvas.css";

import { Excalidraw, hashElementsVersion, MainMenu } from "@excalidraw/excalidraw";
import type { ExcalidrawImperativeAPI } from "@excalidraw/excalidraw/types";
import { useEffect, useMemo, useRef } from "react";

import type { AttemptStore } from "../attempt";
import { localElements, localFiles, toCanvas, toInitialData, withoutWebPictures } from "./scene";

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

/** The drawing board of an attempt. */
export default function Canvas({ store, visible }: { store: AttemptStore; visible: boolean }) {
  const api = useRef<ExcalidrawImperativeAPI>(null);
  const initial = useMemo(() => toInitialData(store.readCanvas()), [store]);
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

  return (
    <div ref={board} className="design-canvas h-full">
      <Excalidraw
        excalidrawAPI={(value) => {
          api.current = value;
        }}
        initialData={initial}
        theme="dark"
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
          const version = [
            hashElementsVersion(elements),
            elements.length,
            appState.viewBackgroundColor,
            appState.gridModeEnabled,
            Object.keys(files).length,
          ].join();
          // It also calls this for every pointer move and for its first drawing.
          if (last.current !== undefined && last.current !== version)
            store.setCanvas(() => toCanvas(elements, appState, files));
          last.current = version;
        }}
      >
        <MainMenu>
          <SaveAsImage />
          <SearchMenu />
          <Help />
          <ClearCanvas />
          <MainMenu.Separator />
          <ChangeCanvasBackground />
        </MainMenu>
      </Excalidraw>
    </div>
  );
}
