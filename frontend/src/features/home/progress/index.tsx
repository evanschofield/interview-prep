import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { api, type Schemas } from "../../../api/client";
import { EmptyState } from "../../../design/States";
import { Table, type Column } from "../../../design/Table";
import { unwrap } from "../../../shell/api";
import { labelOf } from "../../../shell/format";
import { Page } from "../../../shell/Page";
import { QueryView } from "../../../shell/QueryView";
import { topicName } from "../../coding/topics";

type Row = Schemas["ProgressRow"];

/** A number with a bar. The bar repeats what the text says. */
function Share({ part, total }: { part: number; total: number }) {
  return (
    <span className="flex items-center gap-3">
      <span className="min-w-20 whitespace-nowrap tabular-nums">
        {part} of {total}
      </span>
      <span aria-hidden="true" className="hidden h-2 flex-1 rounded-sm bg-raised @2xl:block">
        <span
          className="block h-full rounded-sm bg-accent"
          style={{ width: `${String(total > 0 ? (part / total) * 100 : 0)}%` }}
        />
      </span>
    </span>
  );
}

const columns = (header: string, name: (row: Row) => ReactNode): Column<Row>[] => [
  { id: "name", header, cell: name, width: "14rem" },
  {
    id: "solved",
    header: "Solved",
    cell: (row) => <Share part={row.solved} total={row.total} />,
  },
  {
    id: "attempted",
    header: "Attempted",
    cell: (row) => row.attempted,
    align: "right",
    width: "7rem",
  },
  {
    id: "solutions_viewed",
    header: "Solutions viewed",
    cell: (row) => row.solutions_viewed,
    align: "right",
    width: "9rem",
  },
];

const link = "text-accent hover:underline";
const DIFFICULTY_COLUMNS = columns("Difficulty", ({ bank, name }) => (
  <Link
    to="/problems"
    search={{ bank, difficulty: name as Schemas["Difficulty"] }}
    className={link}
  >
    {labelOf(name)}
  </Link>
));
const TOPIC_COLUMNS = columns("Topic", ({ bank, name }) => (
  <Link to="/problems" search={{ bank, topic: name }} className={link}>
    {topicName(name)}
  </Link>
)).map((column): Column<Row> => {
  const sortValues: Partial<Record<string, (row: Row) => string | number>> = {
    name: (row) => topicName(row.name),
    solved: (row) => row.solved / Math.max(row.total, 1),
    attempted: (row) => row.attempted,
    solutions_viewed: (row) => row.solutions_viewed,
  };
  const sortValue = sortValues[column.id];
  return sortValue ? { ...column, sortValue } : column;
});

const BANKS = [
  ["core", "Core problems"],
  ["community", "Community bank"],
] as const;

/** Progress in lessons, and in problems by difficulty and topic for each bank. */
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
            {data.lessons_total > 0 && (
              <section aria-labelledby="lessons">
                <h2 id="lessons" className="text-lg font-semibold">
                  Lessons
                </h2>
                <div className="mt-2 flex items-center gap-6">
                  <Link to="/learn" className={link}>
                    Lessons read
                  </Link>
                  <div className="max-w-sm flex-1">
                    <Share part={data.lessons_completed} total={data.lessons_total} />
                  </div>
                </div>
              </section>
            )}
            {BANKS.map(([bank, name]) => {
              const inBank = (row: Row) => row.bank === bank;
              const levels = data.by_difficulty.filter(inBank);
              if (levels.length === 0) return null;
              return (
                <section key={bank} aria-labelledby={bank} className="flex flex-col gap-4">
                  <h2 id={bank} className="mt-2 text-lg font-semibold">
                    {name}
                  </h2>
                  <Table
                    label={`${name} by difficulty`}
                    columns={DIFFICULTY_COLUMNS}
                    rows={levels}
                    rowKey={(row) => row.name}
                  />
                  <Table
                    label={`${name} by topic`}
                    columns={TOPIC_COLUMNS}
                    rows={data.by_topic.filter(inBank)}
                    rowKey={(row) => row.name}
                    defaultSort={{ column: "name", direction: "ascending" }}
                  />
                </section>
              );
            })}
            {data.by_difficulty.length === 0 && <EmptyState title="No problems are installed." />}
          </>
        )}
      </QueryView>
    </Page>
  );
}
