import { useRouter, type RouterHistory } from "@tanstack/react-router";
import type { Element } from "hast";
import { createContext, memo, use, useEffect, useMemo, type ComponentProps } from "react";
import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";

import { CodeBlock, CodeFrame } from "./CodeBlock";
import { cx } from "./cx";
import { ExternalIcon } from "./icons";
import { rehypeHeadings, rehypeHighlights, type MarkdownHighlight } from "./markdownPlugins";
import { Scrollable } from "./Scrollable";

export type { MarkdownHighlight };

export interface MarkdownProps {
  /** Untrusted Markdown. Raw HTML shows as text. */
  children: string;
  /** `prose` for lessons, `compact` for statements, solutions and tutor messages. */
  variant?: "prose" | "compact";
  /** Headings above this level are lowered to it, so the page keeps one `h1`. */
  minHeadingLevel?: 2 | 3 | 4;
  /** Adds an ID to each heading and scrolls to the one in the URL. Use it for one text per page. */
  headingIds?: boolean;
  /** Spans that the tutor points at. */
  highlights?: readonly MarkdownHighlight[];
  /** The highlight whose note is open. */
  activeHighlight?: string | undefined;
  /** Makes highlights into buttons. */
  onHighlightSelect?: (id: string) => void;
}

const NO_HIGHLIGHTS: readonly MarkdownHighlight[] = [];

const HighlightContext = createContext<{
  active?: string | undefined;
  onSelect?: ((id: string) => void) | undefined;
}>({});
/** A link can't contain a button, so marks inside links are plain. */
const LinkContext = createContext(false);

function localUrl(value: string | undefined): URL | undefined {
  if (!value) return undefined;
  try {
    const url = new URL(value, window.location.href);
    return url.origin === window.location.origin ? url : undefined;
  } catch {
    return undefined;
  }
}

function MarkdownLink({ href, children }: ComponentProps<"a">) {
  // Null in tests and tools that render Markdown outside the app. Links then load the page normally.
  const router = useRouter({ warn: false }) as { history: RouterHistory } | null;
  const content = <LinkContext value={true}>{children}</LinkContext>;
  if (!href) return content;
  const url = localUrl(href);
  if (!url)
    return (
      <a href={href} target="_blank" rel="noopener noreferrer" className="link">
        {content}
        <ExternalIcon className="ml-0.5 inline size-3.5 align-baseline" />
        <span className="sr-only">, external site, opens in a new tab</span>
      </a>
    );
  return (
    <a
      href={href}
      className="link"
      onClick={(event) => {
        if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey)
          return;
        if (!router || href.startsWith("#")) return;
        event.preventDefault();
        router.history.push(url.pathname + url.search + url.hash);
      }}
    >
      {content}
    </a>
  );
}

function Mark({ children, node }: ComponentProps<"mark"> & { node?: Element | undefined }) {
  const { active, onSelect } = use(HighlightContext);
  const insideLink = use(LinkContext);
  const id = String(node?.properties["data-highlight-id"]);
  const first = node?.properties["data-first"] !== undefined;
  const common = {
    className: "tutor-mark",
    "data-highlight-id": id,
    "data-category": String(node?.properties["data-category"]),
    "data-active": active === id ? "" : undefined,
  };
  if (!onSelect || insideLink) return <mark {...common}>{children}</mark>;
  const select = () => {
    onSelect(id);
  };
  return (
    <mark
      {...common}
      onClick={select}
      {...(first
        ? {
            role: "button",
            tabIndex: 0,
            "aria-pressed": active === id,
            onKeyDown: (event) => {
              if (event.key !== "Enter" && event.key !== " ") return;
              event.preventDefault();
              select();
            },
          }
        : {})}
    >
      {children}
    </mark>
  );
}

function Pre({ children, node }: ComponentProps<"pre"> & { node?: Element | undefined }) {
  const code = node?.children[0];
  const only = code?.type === "element" ? code.children : [];
  const text = only[0];
  // Marks from the tutor matter more than colors, so a block with marks keeps its marks.
  if (code?.type !== "element" || only.length !== 1 || text?.type !== "text")
    return <CodeFrame>{children}</CodeFrame>;
  const classes = code.properties["className"];
  const language = Array.isArray(classes)
    ? classes.map(String).find((name) => name.startsWith("language-"))
    : undefined;
  return (
    <CodeBlock
      code={text.value.replace(/\n$/, "")}
      language={language?.slice("language-".length)}
    />
  );
}

const components: Components = {
  a: MarkdownLink,
  // A remote image would tell another server what the user is reading, so it becomes a link.
  img: ({ src, alt }) => {
    const url = typeof src === "string" ? src : undefined;
    if (localUrl(url)) return <img src={url} alt={alt ?? ""} className="max-w-full" />;
    return <MarkdownLink href={url}>{alt ? `Image: ${alt}` : "Image"}</MarkdownLink>;
  },
  mark: Mark,
  pre: Pre,
  table: ({ children }) => (
    <Scrollable label="Table">
      <table>{children}</table>
    </Scrollable>
  ),
};

const remarkPlugins = [remarkGfm];

/**
 * Renders Markdown from lessons, problems and the tutor. It builds React elements and never sets HTML,
 * so raw HTML and scripts show as text. Remote images become links, and external links are marked.
 */
export const Markdown = memo(function Markdown({
  children,
  variant = "compact",
  minHeadingLevel = 2,
  headingIds = false,
  highlights = NO_HIGHLIGHTS,
  activeHighlight,
  onHighlightSelect,
}: MarkdownProps) {
  const content = useMemo(
    () => (
      <ReactMarkdown
        remarkPlugins={remarkPlugins}
        rehypePlugins={[
          [rehypeHeadings, { minLevel: minHeadingLevel, ids: headingIds }],
          ...(highlights.length
            ? [
                [rehypeHighlights, { source: children, highlights }] as [
                  typeof rehypeHighlights,
                  never,
                ],
              ]
            : []),
        ]}
        components={components}
      >
        {children}
      </ReactMarkdown>
    ),
    [children, minHeadingLevel, headingIds, highlights],
  );

  useEffect(() => {
    if (!headingIds || !window.location.hash) return;
    document.getElementById(decodeURIComponent(window.location.hash.slice(1)))?.scrollIntoView();
  }, [headingIds]);

  const context = useMemo(
    () => ({ active: activeHighlight, onSelect: onHighlightSelect }),
    [activeHighlight, onHighlightSelect],
  );
  return (
    <HighlightContext value={context}>
      <div className={cx("markdown", variant === "prose" ? "markdown-prose" : "markdown-compact")}>
        {content}
      </div>
    </HighlightContext>
  );
});
