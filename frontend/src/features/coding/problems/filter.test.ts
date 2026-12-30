import { expect, test } from "vitest";

import type { Schemas } from "../../../api/client";
import { sortRows, type Column } from "../../../design/Table";
import { filterProblems, inBank, statusRank } from "./filter";

type Row = Schemas["ProblemSummary"];

const row = (fields: Partial<Row>): Row => ({
  slug: "a",
  title: "Parcel pair",
  difficulty: "easy",
  topics: ["trees"],
  bank: "core",
  status: "not_started",
  solutions_viewed: false,
  ...fields,
});

test("the bank is Core unless the URL says otherwise", () => {
  const rows = [row({}), row({ slug: "b", bank: "community" })];
  expect(inBank(rows).map((r) => r.slug)).toEqual(["a"]);
  expect(inBank(rows, "community").map((r) => r.slug)).toEqual(["b"]);
  expect(inBank(rows, "all")).toHaveLength(2);
});

test("filters combine", () => {
  const rows = [
    row({}),
    row({ slug: "b", title: "Pair of parcels", status: "solved", topics: ["graphs", "trees"] }),
    row({ slug: "c", title: "Parcel route", difficulty: "hard" }),
  ];
  const slugs = (search: Parameters<typeof filterProblems>[1]) =>
    filterProblems(rows, search).map((r) => r.slug);
  expect(slugs({})).toEqual(["a", "b", "c"]);
  expect(slugs({ q: " PARCEL pair " })).toEqual(["a", "b"]);
  expect(slugs({ topic: "graphs" })).toEqual(["b"]);
  expect(slugs({ topic: "trees", difficulty: "hard" })).toEqual(["c"]);
  expect(slugs({ status: "solved", q: "route" })).toEqual([]);
});

test("filtering and sorting 1,300 rows takes less than 50 ms", () => {
  const rows = Array.from({ length: 1300 }, (_, i) =>
    row({
      slug: `p-${String(i)}`,
      title: `Problem ${String((i * 7919) % 1300)}`,
      bank: i % 8 ? "community" : "core",
      status: i % 3 ? "not_started" : "solved",
    }),
  );
  const columns: Column<Row>[] = [
    { id: "title", header: "Title", cell: () => null, sortValue: (r) => r.title },
    { id: "status", header: "Status", cell: () => null, sortValue: statusRank },
  ];
  const start = performance.now();
  const found = filterProblems(inBank(rows, "all"), { q: "problem 1", topic: "trees" });
  sortRows(found, columns, { column: "title", direction: "ascending" });
  expect(performance.now() - start).toBeLessThan(50);
  expect(found.length).toBeGreaterThan(300);
});
