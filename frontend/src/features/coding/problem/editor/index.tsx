import { useEffect, useId, useImperativeHandle, useRef, type Ref } from "react";

import type { Schemas } from "../../../../api/client";
import { EditorSession, type EditorEvents } from "./session";

/** What the page can ask the editor to do. */
export type EditorHandle = Pick<
  EditorSession,
  "dismiss" | "focus" | "goToLine" | "openSearch" | "replace" | "reveal" | "snapshot"
>;

export interface EditorProps extends EditorEvents {
  ref: Ref<EditorHandle>;
  /** Reads the code to start with when a language is first opened. */
  read: (language: Schemas["Language"]) => string;
  language: Schemas["Language"];
  fontSize: number;
  vim: boolean;
  activeHighlight: string | undefined;
}

/** The code editor. Load it on demand, because it brings in CodeMirror. */
export default function Editor(props: EditorProps) {
  const { ref, language, fontSize, vim, activeHighlight } = props;
  const host = useRef<HTMLDivElement>(null);
  const session = useRef<EditorSession>(null);
  const helpId = useId();
  const latest = useRef(props);
  useEffect(() => {
    latest.current = props;
  });

  useEffect(() => {
    if (!host.current) return;
    const { read, ...options } = latest.current;
    const created = new EditorSession(
      host.current,
      read,
      { ...options, describedBy: helpId },
      {
        onChange: (...args) => {
          latest.current.onChange(...args);
        },
        onHighlightsLost: (...args) => {
          latest.current.onHighlightsLost(...args);
        },
        onHighlightSelect: (...args) => {
          latest.current.onHighlightSelect(...args);
        },
      },
    );
    session.current = created;
    return () => {
      created.destroy();
      session.current = null;
    };
  }, [helpId]);

  useEffect(() => session.current?.setLanguage(language), [language]);
  useEffect(() => session.current?.setFontSize(fontSize), [fontSize]);
  useEffect(() => session.current?.setVim(vim), [vim]);
  useEffect(() => session.current?.setActiveHighlight(activeHighlight), [activeHighlight]);

  useImperativeHandle(ref, () => {
    const current = () => {
      if (!session.current) throw new Error("The editor is closed.");
      return session.current;
    };
    return {
      dismiss: (ids) => {
        current().dismiss(ids);
      },
      focus: () => {
        current().focus();
      },
      goToLine: (line, column) => {
        current().goToLine(line, column);
      },
      openSearch: () => {
        current().openSearch();
      },
      replace: (code) => {
        current().replace(code);
      },
      reveal: (id) => {
        current().reveal(id);
      },
      snapshot: () => current().snapshot(),
    };
  }, []);

  return (
    <>
      {/* The gutter would hide a part of the editor's own outline, so this one is drawn on top. */}
      <div
        ref={host}
        className="relative h-full min-h-0 after:pointer-events-none after:absolute after:inset-0 after:border after:border-transparent has-[.cm-focused]:after:border-accent"
      />
      <p id={helpId} className="sr-only">
        Tab indents the code. To leave the editor with the keyboard, press Escape and then Tab.
      </p>
    </>
  );
}
