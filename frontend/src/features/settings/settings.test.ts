import { expect, test } from "vitest";

import { withValue } from "./EditorSettings";
import { formatBytes, formatMemory } from "./models";
import { parseExport } from "./YourData";

test("accepts only an export file of this version", () => {
  const file = { format_version: 1, exported_at: 5, tables: { drafts: [] } };
  expect(parseExport(JSON.stringify(file))).toEqual(file);
  for (const bad of ["", "{", "null", "[]", "{}", '{"format_version":1,"tables":{}}'])
    expect(() => parseExport(bad)).toThrow("This isn't an export file.");
  expect(() => parseExport(JSON.stringify({ ...file, format_version: 2 }))).toThrow(
    "newer version",
  );
});

test("formats sizes", () => {
  expect(formatBytes(6_975_879_296)).toBe("7.0 GB");
  expect(formatMemory(16_303)).toBe("16 GB");
});

test("a saved value outside the list stays selectable", () => {
  expect(withValue([10, 20], 15)).toEqual([10, 15, 20]);
  expect(withValue([10, 20], 20)).toEqual([10, 20]);
});
