import { useQuery } from "@tanstack/react-query";

import { api, type Schemas } from "../../../api/client";
import { EmptyState } from "../../../design/States";
import { Table, type Column } from "../../../design/Table";
import { unwrap } from "../../../shell/api";
import { labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import { topicName } from "../../coding/topics";

type Row = Schemas["ProgressRow"];

const columns = (name: string, label: (value: string) => string): Column<Row>[] => [
  { id: "name", header: name, cell: (row) => label(row.name), sortValue: (row) => label(row.name) },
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
const TOPIC_COLUMNS = columns("Topic", topicName);
const DIFFICULTY_COLUMNS = columns("Difficulty", labelOf).map(
  ({ id, header, cell, align = "left", width = "auto" }) => ({ id, header, cell, align, width }),
);

const BANKS = [
  ["core", "Core"],
  ["community", "Community bank"],
] as const;

/** Progress by topic and difficulty, for each bank that has problems. */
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
            {BANKS.map(([bank, name]) => {
              const inBank = (row: Row) => row.bank === bank;
              const levels = data.by_difficulty.filter(inBank);
              if (levels.length === 0) return null;
              return (
                <section key={bank} aria-label={name} className="flex flex-col gap-4">
                  <h2 className="mt-2 text-lg font-semibold">{name}</h2>
                  <Table
                    label={`${name} progress by difficulty`}
                    columns={DIFFICULTY_COLUMNS}
                    rows={levels}
                    rowKey={(row) => row.name}
                  />
                  <Table
                    label={`${name} progress by topic`}
                    columns={TOPIC_COLUMNS}
                    rows={data.by_topic.filter(inBank)}
                    rowKey={(row) => row.name}
                    defaultSort={{ column: "name", direction: "ascending" }}
                  />
                </section>
              );
            })}
            {data.by_difficulty.length === 0 && <EmptyState title="There are no problems yet." />}
          </>
        )}
      </QueryView>
    </Page>
  );
}
