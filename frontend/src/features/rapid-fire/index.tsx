import { useQuery } from "@tanstack/react-query";

import { api } from "../../api/client";
import { EmptyState } from "../../design/States";
import { Table, type Column } from "../../design/Table";
import { unwrap } from "../../shell/api";
import { labelOf } from "../../shell/format";
import { Page } from "../../shell/Page";
import { QueryView } from "../../shell/QueryView";

interface Topic {
  topic: string;
  total: number;
  due: number;
}

const COLUMNS: Column<Topic>[] = [
  {
    id: "topic",
    header: "Topic",
    cell: (row) => labelOf(row.topic),
    sortValue: (row) => row.topic,
  },
  {
    id: "due",
    header: "Due for review",
    cell: (row) => row.due,
    sortValue: (row) => row.due,
    align: "right",
    width: "10rem",
  },
  {
    id: "total",
    header: "Questions",
    cell: (row) => row.total,
    sortValue: (row) => row.total,
    align: "right",
    width: "8rem",
  },
];

/** Rapid fire topics with the number of questions and reviews. */
export default function RapidFire() {
  const topics = useQuery({
    queryKey: ["rapid-fire-topics"],
    queryFn: ({ signal }) => unwrap(api.GET("/rapid-fire/topics", { signal })),
  });
  return (
    <Page title="Rapid fire">
      <QueryView query={topics} loading="Loading topics" error="Can't load the topics">
        {(rows) => (
          <Table
            label="Rapid fire topics"
            columns={COLUMNS}
            rows={rows}
            rowKey={(row) => row.topic}
            defaultSort={{ column: "due", direction: "descending" }}
            empty={<EmptyState title="No rapid fire questions are installed." />}
          />
        )}
      </QueryView>
    </Page>
  );
}
