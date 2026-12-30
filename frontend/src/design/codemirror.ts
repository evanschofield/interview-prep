import { syntaxHighlighting } from "@codemirror/language";
import type { Extension } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { classHighlighter } from "@lezer/highlight";

const theme = EditorView.theme(
  {
    "&": {
      height: "100%",
      color: "var(--color-text)",
      backgroundColor: "var(--color-background)",
    },
    // The active line and the cursor show focus inside the editor. The outline shows it from outside.
    "&.cm-focused": { outline: "1px solid var(--color-accent)", outlineOffset: "-1px" },
    ".cm-scroller": { fontFamily: "var(--font-mono)", lineHeight: "1.55" },
    ".cm-content": { caretColor: "var(--color-text)", padding: "8px 0" },
    ".cm-cursor, .cm-dropCursor": { borderLeftColor: "var(--color-text)", borderLeftWidth: "2px" },
    ".cm-gutters": {
      color: "var(--color-text-secondary)",
      backgroundColor: "var(--color-background)",
      border: "none",
    },
    ".cm-lineNumbers .cm-gutterElement": { padding: "0 12px 0 16px" },
    ".cm-activeLine": {
      backgroundColor: "color-mix(in srgb, var(--color-raised) 55%, transparent)",
    },
    ".cm-activeLineGutter": {
      color: "var(--color-text)",
      backgroundColor: "color-mix(in srgb, var(--color-raised) 55%, transparent)",
    },
    ".cm-selectionBackground, &.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground":
      { backgroundColor: "color-mix(in srgb, var(--color-accent) 35%, transparent)" },
    ".cm-selectionMatch": {
      backgroundColor: "color-mix(in srgb, var(--color-accent) 18%, transparent)",
    },
    "&.cm-focused .cm-matchingBracket": {
      backgroundColor: "transparent",
      outline: "1px solid var(--color-control)",
    },
    "&.cm-focused .cm-nonmatchingBracket": {
      backgroundColor: "transparent",
      outline: "1px solid var(--color-error)",
    },
    ".cm-searchMatch": {
      backgroundColor: "color-mix(in srgb, var(--color-warning) 25%, transparent)",
    },
    ".cm-searchMatch-selected": {
      backgroundColor: "color-mix(in srgb, var(--color-warning) 45%, transparent)",
    },
    ".cm-foldPlaceholder": {
      color: "var(--color-text-secondary)",
      backgroundColor: "var(--color-raised)",
      border: "none",
    },
    ".cm-panels": {
      color: "var(--color-text)",
      backgroundColor: "var(--color-surface)",
      fontFamily: "var(--font-sans)",
    },
    ".cm-panels.cm-panels-top": { borderBottom: "1px solid var(--color-border)" },
    ".cm-panels.cm-panels-bottom": { borderTop: "1px solid var(--color-border)" },
    ".cm-textfield": {
      color: "var(--color-text)",
      backgroundColor: "var(--color-background)",
      border: "1px solid var(--color-control)",
      borderRadius: "var(--radius-sm)",
      fontSize: "var(--text-sm)",
    },
    ".cm-button": {
      color: "var(--color-text)",
      background: "var(--color-raised)",
      border: "1px solid var(--color-control)",
      borderRadius: "var(--radius-sm)",
      fontSize: "var(--text-sm)",
    },
    ".cm-tooltip": {
      color: "var(--color-text)",
      backgroundColor: "var(--color-raised)",
      border: "1px solid var(--color-control)",
      borderRadius: "var(--radius-sm)",
    },
    ".cm-tooltip-autocomplete > ul > li": { fontFamily: "var(--font-mono)" },
    ".cm-tooltip-autocomplete > ul > li[aria-selected]": {
      color: "var(--color-background)",
      backgroundColor: "var(--color-accent)",
    },
    ".cm-diagnostic-error": { borderLeft: "2px solid var(--color-error)" },
    ".cm-diagnostic-warning": { borderLeft: "2px solid var(--color-warning)" },
  },
  { dark: true },
);

/**
 * The editor theme. Colors come from the tokens in styles.css, and code gets the same `tok-*` classes as `CodeBlock`.
 * Import this file only from code that is itself loaded on demand, because it brings in CodeMirror.
 */
export const editorTheme: Extension = [theme, syntaxHighlighting(classHighlighter)];
