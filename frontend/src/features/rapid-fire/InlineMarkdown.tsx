import { memo, type ReactNode } from "react";
import ReactMarkdown from "react-markdown";

const INLINE = ["p", "code", "em", "strong", "del"];
const components = { p: ({ children }: { children?: ReactNode }) => children };

/** Escapes a mark that would start a list, quote or heading, such as in "1. Sort" or "# of keys". */
function escapeBlocks(text: string): string {
  return text
    .replace(/\s+/g, " ")
    .trim()
    .replace(/^([-+*>]|#{1,6}|\d+[.)])(?= |$)/, (mark) =>
      /^\d/.test(mark) ? `${mark.slice(0, -1)}\\${mark.slice(-1)}` : `\\${mark}`,
    )
    .replace(/^>/, "\\>");
}

/**
 * Untrusted Markdown as one line, for text inside a button, summary or label. It keeps code and emphasis, and shows
 * links as plain text, because a control can't contain another one.
 */
export const InlineMarkdown = memo(function InlineMarkdown({ children }: { children: string }) {
  return (
    // The `markdown` class gives inline code its look.
    <span className="markdown">
      <ReactMarkdown allowedElements={INLINE} unwrapDisallowed components={components}>
        {escapeBlocks(children)}
      </ReactMarkdown>
    </span>
  );
});
