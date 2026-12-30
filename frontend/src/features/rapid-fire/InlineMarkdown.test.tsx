import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";

import { InlineMarkdown } from "./InlineMarkdown";

function show(text: string) {
  render(
    <button type="button">
      <InlineMarkdown>{text}</InlineMarkdown>
    </button>,
  );
  return screen.getByRole("button");
}

test("shows inline code, and the accessible name is the plain text", () => {
  const button = show("Use `Map<K, V>` with **care**");
  expect(button).toHaveAccessibleName("Use Map<K, V> with care");
  expect(button.querySelector("code")).toHaveTextContent("Map<K, V>");
  expect(button.querySelector("strong")).not.toBeNull();
  expect(button.querySelector("p")).toBeNull();
});

test.each([
  ["1. Sort the list", "1. Sort the list"],
  ["- 1", "- 1"],
  ["# of keys", "# of keys"],
  ["> 5", "> 5"],
  [">5", ">5"],
  ["2) Both", "2) Both"],
  ["O(n)\n\nand more", "O(n) and more"],
  ["[A link](https://example.com)", "A link"],
  ["![A picture](https://example.com/a.png)", ""],
  ["<b>x</b>", "<b>x</b>"],
  ["a * b * c", "a * b * c"],
])("keeps %j on one line", (text, name) => {
  const button = show(text);
  expect(button).toHaveAccessibleName(name);
  expect(button.querySelector("ul, ol, h1, blockquote, a, img, b, pre")).toBeNull();
});
