import { useQuery } from "@tanstack/react-query";

import { api, type Schemas } from "../../../api/client";
import { EmptyState } from "../../../design/States";
import { Table, type Column } from "../../../design/Table";
import { unwrap } from "../../../shell/api";
import { labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";

type Row = Schemas["ProgressRow"];

const columns = (name: string): Column<Row>[] => [
  { id: "name", header: name, cell: (row) => labelOf(row.name), sortValue: (row) => row.name },
  ...(
    [
      ["solved", "Solved"],
      ["attempted", "Attempted"],
      ["solutions_viewed", "Solutions viewed"],
      ["total", "Total"],
    ] as const
  ).map(([id, header]): Column<Row> => ({
    id,
    header,
    cell: (row) => row[id],
    sortValue: (row) => row[id],
    align: "right",
    width: "9rem",
  })),
];
const TOPIC_COLUMNS = columns("Topic");
const DIFFICULTY_COLUMNS = columns("Difficulty").map(
  ({ id, header, cell, align = "left", width = "auto" }) => ({ id, header, cell, align, width }),
);

/** Progress by topic and difficulty. */
export default function Progress() {
  const progress = useQuery({
    queryKey: ["progress"],
    queryFn: ({ signal }) => unwrap(api.GET("/progress", { signal })),
  });
  return (
    <Page title="Progress">
      <QueryView query={progress} loading="Loading progress" error="Can't load your progress">
        {(data) => (
          <>
            <p className="text-text-secondary">
              {data.lessons_completed} of {data.lessons_total} lessons read
            </p>
            <h2 className="mt-2 text-lg font-semibold">By difficulty</h2>
            <Table
              label="Progress by difficulty"
              columns={DIFFICULTY_COLUMNS}
              rows={data.by_difficulty}
              rowKey={(row) => row.name}
              empty={<EmptyState title="There are no problems yet." />}
            />
            <h2 className="mt-2 text-lg font-semibold">By topic</h2>
            <Table
              label="Progress by topic"
              columns={TOPIC_COLUMNS}
              rows={data.by_topic}
              rowKey={(row) => row.name}
              defaultSort={{ column: "name", direction: "ascending" }}
              empty={<EmptyState title="There are no topics yet." />}
            />
          </>
        )}
      </QueryView>
    </Page>
  );
}
