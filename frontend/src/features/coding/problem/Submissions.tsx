import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState, type ReactNode } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { CodeBlock } from "../../../design/CodeBlock";
import { CheckIcon } from "../../../design/icons";
import { EmptyState } from "../../../design/States";
import { Table, type Column } from "../../../design/Table";
import { unwrap } from "../../../shell/api";
import { formatDateTime, formatShortDateTime } from "../../../shell/format";
import { QueryView } from "../../../shell/QueryView";
import { LANGUAGE_NAMES } from "../languages";
import { VERDICTS } from "./verdicts";

type Submission = Schemas["Submission"];

const NoWrap = ({ children }: { children: ReactNode }) => (
  <span className="whitespace-nowrap">{children}</span>
);

const COLUMNS: Column<Submission>[] = [
  { id: "language", header: "Language", cell: (row) => LANGUAGE_NAMES[row.language] },
  {
    id: "passed",
    header: "Passed",
    cell: (row) => `${String(row.passed_count)}/${String(row.total_count)}`,
    align: "right",
  },
  {
    id: "runtime",
    header: "Time",
    cell: (row) =>
      row.runtime_ms === undefined ? "" : <NoWrap>{String(row.runtime_ms)} ms</NoWrap>,
    align: "right",
  },
  {
    id: "created",
    header: "Submitted",
    cell: (row) => <NoWrap>{formatShortDateTime(row.created_at)}</NoWrap>,
  },
];

function Detail({ submission, onBack }: { submission: Submission; onBack: () => void }) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, []);
  return (
    <div className="flex flex-col items-start gap-3">
      <Button onClick={onBack}>Back to submissions</Button>
      <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold outline-none">
        {VERDICTS[submission.verdict]}
      </h2>
      <p className="text-text-secondary">
        {LANGUAGE_NAMES[submission.language]}, {submission.passed_count} of {submission.total_count}{" "}
        tests passed, {formatDateTime(submission.created_at)}
      </p>
      <div className="w-full">
        <CodeBlock code={submission.code} language={submission.language} />
      </div>
    </div>
  );
}

/** Earlier submissions, newest first, with the code of each. */
export function Submissions({ slug }: { slug: string }) {
  const [openId, setOpenId] = useState<number>();
  const submissions = useQuery({
    queryKey: ["submissions", slug],
    queryFn: ({ signal }) =>
      unwrap(api.GET("/problems/{slug}/submissions", { params: { path: { slug } }, signal })),
  });
  const columns: Column<Submission>[] = [
    {
      id: "result",
      header: "Result",
      cell: (row) => (
        <button
          type="button"
          className="link inline-flex items-center gap-1 text-left"
          onClick={() => {
            setOpenId(row.id);
          }}
        >
          {row.verdict === "accepted" && <CheckIcon className="size-3.5 text-success" />}
          {VERDICTS[row.verdict]}
        </button>
      ),
    },
    ...COLUMNS,
  ];
  return (
    <div className="px-5 py-3">
      <QueryView
        query={submissions}
        loading="Loading submissions"
        error="Can't load the submissions"
      >
        {(all) => {
          const open = all.find(({ id }) => id === openId);
          if (open)
            return (
              <Detail
                submission={open}
                onBack={() => {
                  setOpenId(undefined);
                }}
              />
            );
          return (
            <Table
              label="Submissions"
              columns={columns}
              rows={all}
              rowKey={(row) => row.id}
              empty={
                <EmptyState title="You haven't submitted a solution yet.">
                  Submit runs all tests and records the result here.
                </EmptyState>
              }
            />
          );
        }}
      </QueryView>
    </div>
  );
}
