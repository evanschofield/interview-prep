import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";

import { Markdown } from "./Markdown";
import { sourceOffsets } from "./markdownPlugins";

const ATTACKS = [
  "<script>window.hacked = true</script>",
  '<img src=x onerror="window.hacked = true">',
  '<iframe src="https://example.com"></iframe>',
  "[link](javascript:window.hacked=true)",
  "[link](JaVaScRiPt:alert(1))",
  "[link](data:text/html;base64,PHNjcmlwdD4=)",
  "![x](javascript:alert(1))",
  "![x](data:image/svg+xml;base64,PHN2Zz4=)",
  '<a href="javascript:alert(1)" onclick="alert(1)">x</a>',
  '<style>body { display: none }</style><svg onload="alert(1)">',
  '[x](https://example.com "\\" onmouseover=alert(1)")',
];

test.each(ATTACKS)("renders %s safely", (source) => {
  const { container } = render(<Markdown>{source}</Markdown>);
  expect(container.querySelector("script, iframe, style, img, object, embed, form")).toBeNull();
  for (const element of container.querySelectorAll("*")) {
    for (const { name, value } of element.attributes) {
      expect(name).not.toMatch(/^on/);
      expect(value).not.toMatch(/^\s*(javascript|data):/i);
    }
  }
});

test.each(["https://example.com/a.png", "//example.com/a.png"])(
  "turns the remote image %s into a link",
  (url) => {
    const { container } = render(<Markdown>{`![Chart](${url})`}</Markdown>);
    expect(container.querySelector("img")).toBeNull();
    expect(screen.getByRole("link", { name: /Image: Chart.*external site/ })).toBeVisible();
  },
);

test("shows local images", () => {
  render(<Markdown>{"![Tree](/images/tree.svg)"}</Markdown>);
  expect(screen.getByRole("img", { name: "Tree" })).toHaveAttribute("src", "/images/tree.svg");
});

test("marks external links and leaves internal ones alone", () => {
  render(<Markdown>{"[out](https://example.com) [in](/learn/hash-tables)"}</Markdown>);
  const external = screen.getByRole("link", { name: "out, external site, opens in a new tab" });
  expect(external).toHaveAttribute("target", "_blank");
  expect(external).toHaveAttribute("rel", "noopener noreferrer");
  expect(screen.getByRole("link", { name: "in" })).not.toHaveAttribute("target");
});

test("never renders an h1, and adds unique heading IDs on request", () => {
  render(<Markdown headingIds>{"# Big O\n\n## Code\n\n## Code"}</Markdown>);
  expect(screen.queryByRole("heading", { level: 1 })).toBeNull();
  expect(screen.getAllByRole("heading").map((h) => h.id)).toEqual(["big-o", "code", "code-1"]);
});

test("colors code", async () => {
  const { container } = render(<Markdown>{"```python\nreturn 1\n```"}</Markdown>);
  await vi.waitFor(() => {
    expect(container.querySelector(".tok-keyword")).toHaveTextContent("return");
  });
  expect(container.querySelector("pre")).toHaveTextContent("return 1");
});

const mark = (source: string, quote: string) => {
  const start = source.indexOf(quote);
  return [{ id: "a", start, end: start + quote.length, category: "clue" as const }];
};
const markedText = (container: HTMLElement) =>
  [...container.querySelectorAll("mark")].map((m) => m.textContent).join("");

test.each([
  ["If no plate appears twice, return `-1`.", "twice, return `-1`", "twice, return -1"],
  ["The **first** and *last* item", "first** and *last", "first and last"],
  ["Tom &amp; Jerry \\* star", "Jerry \\* star", "Jerry * star"],
  ["one\n  two three", "two", "two"],
  ["```python\npython = 1\n```", "python = 1", "python = 1"],
  ["- first item\n- second item", "second", "second"],
])("highlights source text in %j", (source, quote, expected) => {
  const { container } = render(<Markdown highlights={mark(source, quote)}>{source}</Markdown>);
  expect(markedText(container)).toBe(expected);
});

test("a highlight is one button for the keyboard, even across formatting", async () => {
  const source = "Return the *smallest* distance";
  const onSelect = vi.fn();
  render(
    <Markdown highlights={mark(source, "the *smallest* distance")} onHighlightSelect={onSelect}>
      {source}
    </Markdown>,
  );
  expect(screen.getAllByRole("button")).toHaveLength(1);
  await userEvent.tab();
  await userEvent.keyboard("{Enter}");
  await userEvent.click(screen.getByText("smallest"));
  expect(onSelect.mock.calls).toEqual([["a"], ["a"]]);
});

test("maps characters after an entity to their source", () => {
  expect(sourceOffsets("a & b", "a &amp; b", 10)).toEqual([10, 11, 12, 17, 18]);
});
