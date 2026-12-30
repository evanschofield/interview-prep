import { readFileSync } from "node:fs";

import { expect, test } from "vitest";

// Vitest empties CSS imports, so read the file. Tests run in frontend/.
const css = readFileSync("src/styles.css", "utf8");

const tokens = new Map(
  [...css.matchAll(/--color-([a-z-]+): (#[0-9a-f]{6});/g)].map((m) => [m[1] ?? "", m[2] ?? ""]),
);

function luminance(name: string): number {
  const hex = tokens.get(name);
  if (!hex) throw new Error(`No token ${name}`);
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [light = 0, dark = 0] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (light + 0.05) / (dark + 0.05);
}

const SURFACES = ["background", "surface", "raised", "selected"];
const TEXT = ["text", "text-secondary", "accent", "accent-hover", "success", "warning", "error"];
const CODE = ["code-keyword", "code-string", "code-number", "code-type", "code-comment"];

test.each(SURFACES.flatMap((s) => [...TEXT, ...CODE].map((t) => [t, s] as const)))(
  "%s on %s has AA text contrast",
  (text, surface) => {
    expect(contrast(text, surface)).toBeGreaterThanOrEqual(4.5);
  },
);

test.each(SURFACES)("control outlines stand out on %s", (surface) => {
  expect(contrast("control", surface)).toBeGreaterThanOrEqual(3);
});

test("text on the accent has AA contrast", () => {
  expect(contrast("background", "accent")).toBeGreaterThanOrEqual(4.5);
});
