import type { Schemas } from "../../../api/client";

type Language = Schemas["Language"];

/** One program in one or more languages. */
export type ExampleCode = Partial<Record<Language, string>>;

/** A piece of a lesson, in reading order. */
export type Segment =
  | { kind: "text"; markdown: string }
  | { kind: "example"; code: ExampleCode }
  | { kind: "visualization" };

/** A heading of a lesson. */
export interface Heading {
  id: string;
  title: string;
  level: number;
}

const RUNNABLE: readonly string[] = [
  "python",
  "java",
  "cpp",
  "javascript",
  "typescript",
] satisfies Language[];

const FENCE = /^ {0,3}(`{3,}|~{3,})(.*)$/;
const HEADING = /^ {0,3}(#{1,6})(?:[ \t]+(.*?))??(?:[ \t]+#+)?[ \t]*$/;

interface Line {
  text: string;
  /** Inside a code block, including its fences. */
  code: boolean;
  /** The language of the code block that starts here. */
  opens?: string;
  closes?: boolean;
}

function readLines(body: string): Line[] {
  let mark = "";
  return body.split(/\r?\n/).map((text) => {
    const match = FENCE.exec(text);
    if (!match) return { text, code: mark !== "" };
    const [, fence = "", info = ""] = match;
    if (mark === "") {
      mark = fence;
      return { text, code: true, opens: info.trim().split(/\s/)[0] ?? "" };
    }
    // Only a fence of the same kind, at least as long and without text, ends a block.
    const closes = fence.startsWith(mark) && info.trim() === "";
    if (closes) mark = "";
    return { text, code: true, closes };
  });
}

/**
 * Splits a lesson into text and runnable examples. Neighboring blocks in different languages are one example, because
 * they contain the same program. With `visualization`, the place for the figure is before the section with the first
 * example, or at the end of a lesson without examples.
 */
export function splitLesson(body: string, visualization = false): Segment[] {
  const lines = readLines(body);
  const segments: Segment[] = [];
  let text: string[] = [];
  let example: ExampleCode | undefined;
  /** Where the current section starts in `text`. */
  let section: number | undefined;
  let placed = !visualization;

  const flush = () => {
    const markdown = text.join("\n").trim();
    if (markdown) segments.push({ kind: "text", markdown });
    text = [];
    section = undefined;
  };
  const place = () => {
    if (placed) return;
    placed = true;
    const rest = section === undefined ? [] : text.splice(section);
    flush();
    segments.push({ kind: "visualization" });
    text = rest;
  };

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    if (!line) continue;
    if (line.opens !== undefined && RUNNABLE.includes(line.opens)) {
      const language = line.opens as Language;
      const code: string[] = [];
      for (i++; i < lines.length && !lines[i]?.closes; i++) code.push(lines[i]?.text ?? "");
      if (!example || text.join("").trim() !== "" || language in example) {
        place();
        flush();
        example = {};
        segments.push({ kind: "example", code: example });
      }
      example[language] = code.join("\n");
      text = [];
      continue;
    }
    if (!line.code && /^ {0,3}##?[ \t]/.test(line.text)) section = text.length;
    text.push(line.text);
  }
  section = undefined;
  if (!placed) {
    flush();
    place();
  }
  flush();
  return segments;
}

/** The ID of a heading before numbering, as the API contract defines it for the anchors of search results. */
function anchor(title: string): string {
  return title
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s-]/gu, "")
    .trim()
    .replace(/\s+/g, "-");
}

/** Lists the headings of a lesson with the IDs that search results point to. */
export function outline(body: string): Heading[] {
  const used = new Map<string, number>();
  return readLines(body).flatMap(({ text, code }) => {
    const match = code ? null : HEADING.exec(text);
    if (!match) return [];
    const title = (match[2] ?? "").replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1").replace(/[`*]/g, "");
    const base = anchor(title);
    const count = used.get(base) ?? 0;
    used.set(base, count + 1);
    return {
      id: count ? `${base}-${String(count)}` : base,
      title,
      level: Math.max(2, match[1]?.length ?? 2),
    };
  });
}
