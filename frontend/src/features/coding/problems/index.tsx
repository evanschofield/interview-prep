import { useQuery } from "@tanstack/react-query";
import { getRouteApi, Link } from "@tanstack/react-router";
import { useMemo, useState } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { CheckIcon } from "../../../design/icons";
import { Select } from "../../../design/Select";
import { EmptyState } from "../../../design/States";
import { Table, type Column, type Sort } from "../../../design/Table";
import { TextField } from "../../../design/TextField";
import { unwrap } from "../../../shell/api";
import { difficultyRank, labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import type { ProblemSearch } from "../../../shell/routes";
import { TOPIC_IDS, topicName } from "../topics";
import { filterProblems, inBank, statusRank } from "./filter";

type Row = Schemas["ProblemSummary"];

const COLUMNS: Column<Row>[] = [
  {
    id: "title",
    header: "Title",
    cell: (row) => (
      <span className="flex items-baseline gap-2">
        <Link
          to="/problems/$slug"
          params={{ slug: row.slug }}
          className="truncate text-accent -outline-offset-2 hover:underline"
        >
          {row.title}
        </Link>
        {row.bank === "community" && (
          <span className="shrink-0 text-sm text-text-secondary">Community bank</span>
        )}
      </span>
    ),
    sortValue: (row) => row.title,
  },
  {
    id: "topics",
    header: "Topics",
    cell: (row) => row.topics.map(topicName).join(", "),
    // Gives way to the title when the tutor is open in a small window.
    width: "clamp(7rem, 40cqi - 10rem, 24rem)",
  },
  {
    id: "difficulty",
    header: "Difficulty",
    cell: (row) => labelOf(row.difficulty),
    sortValue: (row) => difficultyRank(row.difficulty),
    width: "6.5rem",
  },
  {
    id: "status",
    header: "Status",
    cell: (row) => (
      <span className="flex items-center gap-1">
        {row.status === "solved" && <CheckIcon className="size-3.5 text-success" />}
        <span className={row.status === "not_started" ? "text-text-secondary" : undefined}>
          {labelOf(row.status)}
        </span>
        {row.solutions_viewed && (
          <span className="ml-1 truncate text-sm text-text-secondary">Solutions viewed</span>
        )}
      </span>
    ),
    sortValue: statusRank,
    width: "13rem",
  },
];

const ALL = "all";
const options = (label: string, values: readonly string[], name = labelOf) => [
  { value: ALL, label },
  ...values.map((value) => ({ value, label: name(value) })),
];
const TOPICS = options("Any topic", TOPIC_IDS, topicName);
const DIFFICULTIES = options("Any difficulty", ["easy", "medium", "hard"]);
const STATUSES = options("Any status", ["not_started", "attempted", "solved"]);
const BANKS = [
  { value: "core", label: "Core" },
  { value: "community", label: "Community bank" },
  { value: ALL, label: "Both banks" },
];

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
  // The URL follows a moment after each key, so the field holds its own text while the user types.
  const [typed, setTyped] = useState<string>();
  const problems = useQuery({
    queryKey: ["problems"],
    queryFn: ({ signal }) => unwrap(api.GET("/problems", { signal })),
  });

  const { bank, topic, difficulty, status, q } = search;
  const available = useMemo(() => inBank(problems.data ?? [], bank), [problems.data, bank]);
  const rows = useMemo(
    () =>
      filterProblems(available, {
        ...(q && { q }),
        ...(topic && { topic }),
        ...(difficulty && { difficulty }),
        ...(status && { status }),
      }),
    [available, q, topic, difficulty, status],
  );
  const sort = useMemo(() => parseSort(search.sort), [search.sort]);

  const set = (key: keyof ProblemSearch, value: string | undefined) => {
    void navigate({
      search: (previous) => ({ ...previous, [key]: value === "" ? undefined : value }),
      replace: true,
    });
  };
  const topicOptions =
    topic && !TOPIC_IDS.includes(topic) ? [...TOPICS, { value: topic, label: topic }] : TOPICS;

  return (
    <Page title="Problems" layout="fill">
      <QueryView query={problems} loading="Loading problems" error="Can't load the problems">
        {() => (
          <>
            <div className="grid shrink-0 grid-cols-2 gap-2 @xl:grid-cols-4 @4xl:grid-cols-[minmax(12rem,1fr)_13rem_repeat(3,9.5rem)]">
              <div className="col-span-2 @xl:col-span-4 @4xl:col-span-1">
                <TextField
                  label="Title"
                  type="search"
                  value={typed ?? q ?? ""}
                  onFocus={() => {
                    setTyped(q ?? "");
                  }}
                  onBlur={() => {
                    setTyped(undefined);
                  }}
                  onValueChange={(value) => {
                    setTyped(value);
                    set("q", value);
                  }}
                />
              </div>
              {(
                [
                  ["topic", "Topic", topicOptions],
                  ["difficulty", "Difficulty", DIFFICULTIES],
                  ["status", "Status", STATUSES],
                ] as const
              ).map(([key, label, choices]) => (
                <Select
                  key={key}
                  label={label}
                  options={choices}
                  value={search[key] ?? ALL}
                  onValueChange={(value) => {
                    set(key, value === ALL ? undefined : value);
                  }}
                />
              ))}
              <Select
                label="Bank"
                options={BANKS}
                value={bank ?? "core"}
                onValueChange={(value) => {
                  set("bank", value === "core" ? undefined : value);
                }}
              />
            </div>
            <p role="status" className="shrink-0 text-text-secondary">
              {rows.length} of {available.length} problems
            </p>
            <div className="min-h-0 flex-1">
              <Table
                label="Problems"
                virtual
                columns={COLUMNS}
                rows={rows}
                rowKey={(row) => row.slug}
                sort={sort}
                onSortChange={({ column, direction }) => {
                  set("sort", direction === "descending" ? `-${column}` : column);
                }}
                empty={
                  <EmptyState
                    title={
                      available.length
                        ? "No problems match these filters."
                        : "This bank has no problems."
                    }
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
