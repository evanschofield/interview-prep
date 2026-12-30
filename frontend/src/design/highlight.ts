import { parser as cpp } from "@lezer/cpp";
import { classHighlighter, highlightCode } from "@lezer/highlight";
import { parser as java } from "@lezer/java";
import { parser as javascript } from "@lezer/javascript";
import { parser as python } from "@lezer/python";

// The same parsers as the editor, so code looks the same everywhere and there is no second highlighter to load.
const typescript = javascript.configure({ dialect: "ts" });
const PARSERS = new Map(
  Object.entries({
    python,
    py: python,
    java,
    cpp,
    "c++": cpp,
    javascript,
    js: javascript,
    typescript,
    ts: typescript,
  }),
);

/** A piece of code with its `tok-*` classes. */
export interface Token {
  text: string;
  className: string;
}

/** Splits code into highlighted pieces. Unknown languages give one plain piece. */
export function tokenize(code: string, language: string): Token[] {
  const parser = PARSERS.get(language.toLowerCase());
  if (!parser) return [{ text: code, className: "" }];
  const tokens: Token[] = [];
  highlightCode(
    code,
    parser.parse(code),
    classHighlighter,
    (text, className) => tokens.push({ text, className }),
    () => tokens.push({ text: "\n", className: "" }),
  );
  return tokens;
}
