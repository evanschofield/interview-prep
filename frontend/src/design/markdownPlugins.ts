import type { Element, ElementContent, Root, RootContent, Text } from "hast";

/** A span of the Markdown source to mark. Offsets are UTF-16 code units, as in the `Highlight` API schema. */
export interface MarkdownHighlight {
  id: string;
  start: number;
  end: number;
  category: "clue" | "mistake" | "consider";
}

type Parent = Root | Element;

function textOf(node: RootContent): string {
  if (node.type === "text") return node.value;
  return node.type === "element" ? node.children.map(textOf).join("") : "";
}

/** Sets the lowest heading level and, if asked, IDs that search results and links can point to. */
export function rehypeHeadings(options: { minLevel: number; ids: boolean }) {
  return (tree: Root) => {
    const used = new Map<string, number>();
    const visit = (parent: Parent) => {
      for (const node of parent.children) {
        if (node.type !== "element") continue;
        const level = /^h([1-6])$/.exec(node.tagName)?.[1];
        if (!level) {
          visit(node);
          continue;
        }
        node.tagName = `h${String(Math.min(6, Math.max(options.minLevel, Number(level))))}`;
        if (!options.ids) continue;
        const slug = textOf(node)
          .toLowerCase()
          .replace(/[^\p{L}\p{N}\s-]/gu, "")
          .trim()
          .replace(/\s+/g, "-");
        const count = used.get(slug) ?? 0;
        used.set(slug, count + 1);
        node.properties["id"] = count ? `${slug}-${String(count)}` : slug;
      }
    };
    visit(tree);
  };
}

/**
 * Finds the source offset of every character of a text node. They differ from the node's own range
 * when the source has backslash escapes, entities, code fences or indentation.
 */
export function sourceOffsets(value: string, source: string, base: number): number[] {
  const at = source.lastIndexOf(value);
  if (at >= 0) return Array.from({ length: value.length }, (_, i) => base + at + i);
  const offsets: number[] = [];
  let position = 0;
  for (const character of value.split("")) {
    let next = position;
    while (next < source.length) {
      if (source[next] === "\\" && source[next + 1] === character) {
        next += 1;
        break;
      }
      if (source[next] === character) break;
      if (source[next] === "&") {
        const end = source.indexOf(";", next);
        if (end > 0) break;
      }
      next += 1;
    }
    offsets.push(base + Math.min(next, source.length));
    position = source[next] === "&" && character !== "&" ? source.indexOf(";", next) + 1 : next + 1;
  }
  return offsets;
}

/** Wraps highlighted text in `mark` elements. A highlight that crosses formatting becomes several marks. */
export function rehypeHighlights(options: {
  source: string;
  highlights: readonly MarkdownHighlight[];
}) {
  return (tree: Root) => {
    const started = new Set<string>();

    const split = (node: Text, range: Element["position"]): ElementContent[] => {
      const from = range?.start.offset;
      const to = range?.end.offset;
      if (from === undefined || to === undefined) return [node];
      const offsets = sourceOffsets(node.value, options.source.slice(from, to), from);
      const pieces: ElementContent[] = [];
      let current: MarkdownHighlight | undefined;
      let text = "";
      const flush = () => {
        if (!text) return;
        if (current) {
          pieces.push({
            type: "element",
            tagName: "mark",
            properties: {
              "data-highlight-id": current.id,
              "data-category": current.category,
              ...(started.has(current.id) ? {} : { "data-first": "" }),
            },
            children: [{ type: "text", value: text }],
          });
          started.add(current.id);
        } else pieces.push({ type: "text", value: text });
        text = "";
      };
      for (let i = 0; i < node.value.length; i++) {
        const offset = offsets[i] ?? -1;
        const highlight = options.highlights.find((h) => offset >= h.start && offset < h.end);
        if (highlight !== current) {
          flush();
          current = highlight;
        }
        text += node.value[i] ?? "";
      }
      flush();
      return pieces;
    };

    const visit = (parent: Parent) => {
      const children = (parent.children as ElementContent[]).flatMap((node): ElementContent[] => {
        if (node.type === "text")
          return split(
            node,
            node.position ?? (parent.type === "element" ? parent.position : undefined),
          );
        if (node.type === "element") visit(node);
        return [node];
      });
      parent.children = children;
    };
    visit(tree);
  };
}
