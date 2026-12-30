import { useQuery } from "@tanstack/react-query";
import { getRouteApi, Link } from "@tanstack/react-router";
import { useMemo } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { Select } from "../../../design/Select";
import { EmptyState } from "../../../design/States";
import { Table, type Column, type Sort } from "../../../design/Table";
import { TextField } from "../../../design/TextField";
import { unwrap } from "../../../shell/api";
import { difficultyRank, labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import type { ProblemSearch } from "../../../shell/routes";

type Row = Schemas["ProblemSummary"];

const COLUMNS: Column<Row>[] = [
  {
    id: "title",
    header: "Title",
    cell: (row) => (
      <Link
        to="/problems/$slug"
        params={{ slug: row.slug }}
        className="text-accent hover:underline"
      >
        {row.title}
      </Link>
    ),
    sortValue: (row) => row.title,
  },
  {
    id: "topics",
    header: "Topics",
    cell: (row) => row.topics.map(labelOf).join(", "),
    width: "32%",
  },
  {
    id: "difficulty",
    header: "Difficulty",
    cell: (row) => labelOf(row.difficulty),
    sortValue: (row) => difficultyRank(row.difficulty),
    width: "8rem",
  },
  {
    id: "status",
    header: "Status",
    cell: (row) => labelOf(row.status),
    sortValue: (row) => row.status,
    width: "8rem",
  },
];

const ALL = "all";
const options = (label: string, values: readonly string[]) => [
  { value: ALL, label },
  ...values.map((value) => ({ value, label: labelOf(value) })),
];
const DIFFICULTIES = options("Any difficulty", ["easy", "medium", "hard"]);
const STATUSES = options("Any status", ["not_started", "attempted", "solved"]);
const BANKS = options("Both banks", ["core", "community"]);

function parseSort(sort = "title"): Sort {
  return sort.startsWith("-")
    ? { column: sort.slice(1), direction: "descending" }
    : { column: sort, direction: "ascending" };
}

/** The problem list. Filters and sorting live in the URL. */
export default function Problems() {
  const route = getRouteApi("/problems");
  const search = route.useSearch();
  const navigate = route.useNavigate();
  const problems = useQuery({
    queryKey: ["problems"],
    queryFn: ({ signal }) => unwrap(api.GET("/problems", { signal })),
  });

  const topics = useMemo(
    () =>
      options(
        "Any topic",
        [...new Set(problems.data?.flatMap((problem) => problem.topics))].sort((a, b) =>
          a.localeCompare(b),
        ),
      ),
    [problems.data],
  );
  const rows = useMemo(() => {
    const words = search.q?.toLowerCase() ?? "";
    return (problems.data ?? []).filter(
      (row) =>
        row.title.toLowerCase().includes(words) &&
        (!search.topic || row.topics.includes(search.topic)) &&
        (!search.difficulty || row.difficulty === search.difficulty) &&
        (!search.status || row.status === search.status) &&
        (!search.bank || row.bank === search.bank),
    );
  }, [problems.data, search]);

  const set = (key: keyof ProblemSearch, value: string) => {
    void navigate({
      search: (previous) => ({
        ...previous,
        [key]: value === ALL || value === "" ? undefined : value,
      }),
      replace: true,
    });
  };

  return (
    <Page title="Problems" layout="fill">
      <QueryView query={problems} loading="Loading problems" error="Can't load the problems">
        {(all) => (
          <>
            <div className="grid shrink-0 grid-cols-2 gap-2 @4xl:grid-cols-[minmax(12rem,1fr)_repeat(4,10rem)]">
              <TextField
                label="Title"
                type="search"
                value={search.q ?? ""}
                onValueChange={(value) => {
                  set("q", value);
                }}
              />
              {(
                [
                  ["topic", "Topic", topics],
                  ["difficulty", "Difficulty", DIFFICULTIES],
                  ["status", "Status", STATUSES],
                  ["bank", "Bank", BANKS],
                ] as const
              ).map(([key, label, choices]) => (
                <Select
                  key={key}
                  label={label}
                  options={choices}
                  value={search[key] ?? ALL}
                  onValueChange={(value) => {
                    set(key, value);
                  }}
                />
              ))}
            </div>
            <p role="status" className="text-text-secondary">
              {rows.length} of {all.length} problems
            </p>
            <div className="min-h-0 flex-1">
              <Table
                label="Problems"
                virtual
                columns={COLUMNS}
                rows={rows}
                rowKey={(row) => row.slug}
                sort={parseSort(search.sort)}
                onSortChange={({ column, direction }) => {
                  set("sort", direction === "descending" ? `-${column}` : column);
                }}
                empty={
                  <EmptyState
                    title="No problems match these filters."
                    action={
                      <Button
                        onClick={() => {
                          void navigate({ search: {}, replace: true });
                        }}
                      >
                        Clear filters
                      </Button>
                    }
                  />
                }
              />
            </div>
          </>
        )}
      </QueryView>
    </Page>
  );
}
