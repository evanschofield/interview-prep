import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { api, type Schemas } from "../../api/client";
import { EmptyState } from "../../design/States";
import { Table, type Column } from "../../design/Table";
import { unwrap } from "../../shell/api";
import { difficultyRank, labelOf } from "../../shell/format";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";

const STATUS_ORDER = ["not_started", "in_progress", "reviewed"];

const COLUMNS: Column<Schemas["DesignSummary"]>[] = [
  {
    id: "title",
    header: "Title",
    cell: (row) => (
      <Link
        to="/system-design/$slug"
        params={{ slug: row.slug }}
        className="text-accent hover:underline"
      >
        {row.title}
      </Link>
    ),
    sortValue: (row) => row.title,
  },
  {
    id: "categories",
    header: "Categories",
    cell: (row) => row.categories.map(labelOf).join(", "),
  },
  {
    id: "difficulty",
    header: "Difficulty",
    cell: (row) => labelOf(row.difficulty),
    sortValue: (row) => difficultyRank(row.difficulty),
  },
  {
    id: "status",
    header: "Status",
    cell: (row) => labelOf(row.status),
    sortValue: (row) => STATUS_ORDER.indexOf(row.status),
  },
];

/** The list of system design prompts. */
export default function SystemDesign() {
  const prompts = useQuery({
    queryKey: ["design-prompts"],
    queryFn: ({ signal }) => unwrap(api.GET("/design-prompts", { signal })),
  });
  return (
    <Page title="System design">
      <p className="max-w-prose text-text-secondary">
        Work through a prompt in seven stages, with notes and a canvas. Then compare your design
        with a rubric and a sample answer.
      </p>
      <QueryView query={prompts} loading="Loading prompts" error="Can't load the prompts">
        {(rows) => (
          <Table
            label="System design prompts"
            columns={COLUMNS}
            rows={rows}
            rowKey={(row) => row.slug}
            defaultSort={{ column: "title", direction: "ascending" }}
            empty={<EmptyState title="No system design prompts are installed." />}
          />
        )}
      </QueryView>
    </Page>
  );
}
