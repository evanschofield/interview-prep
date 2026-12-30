import { indentUnit } from "@codemirror/language";
import { EditorState, type Extension } from "@codemirror/state";

import type { Schemas } from "../../../../api/client";

type Language = Schemas["Language"];

// Each language is its own download.
const LOADERS: Record<Language, () => Promise<Extension>> = {
  python: () => import("@codemirror/lang-python").then((m) => m.python()),
  java: () => import("@codemirror/lang-java").then((m) => m.java()),
  cpp: () => import("@codemirror/lang-cpp").then((m) => m.cpp()),
  javascript: () => import("@codemirror/lang-javascript").then((m) => m.javascript()),
  typescript: () =>
    import("@codemirror/lang-javascript").then((m) => m.javascript({ typescript: true })),
};

/** Loads the grammar of a language. */
export function loadGrammar(language: Language): Promise<Extension> {
  return LOADERS[language]();
}

/** Indents like the starter code: two spaces in JavaScript and TypeScript, and four elsewhere. */
export function indentation(language: Language): Extension {
  const size = language === "javascript" || language === "typescript" ? 2 : 4;
  return [indentUnit.of(" ".repeat(size)), EditorState.tabSize.of(size)];
}
