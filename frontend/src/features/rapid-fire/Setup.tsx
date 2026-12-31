import { useQuery } from "@tanstack/react-query";
import { useLocation } from "@tanstack/react-router";
import { useState } from "react";

import { api, type Schemas } from "../../api/client";
import { Button } from "../../design/Button";
import { Select } from "../../design/Select";
import { EmptyState } from "../../design/States";
import { Table, type Column } from "../../design/Table";
import { Checkbox } from "../../design/Toggles";
import { unwrap } from "../../shell/api";
import { labelOf } from "../../shell/format";
import { QueryView } from "../../shell/QueryView";
import type { Filters } from "./session";
import { topicLabel } from "./topics";

interface Topic {
  topic: string;
  total: number;
  due: number;
}

const DIFFICULTIES: Schemas["Difficulty"][] = ["easy", "medium", "hard"];
const LENGTHS = [
  { value: "0", label: "Endless" },
  { value: "5", label: "5 minutes" },
  { value: "10", label: "10 minutes" },
  { value: "15", label: "15 minutes" },
];
const toggle = <Value,>(list: Value[], value: Value, on: boolean) =>
  on ? [...list, value] : list.filter((item) => item !== value);

function Form({ topics, onStart }: { topics: Topic[]; onStart: (filters: Filters) => void }) {
  // A lesson links to its topic with `#topic`, and Home to the reviews with `#due`.
  const { hash } = useLocation();
  const [filters, setFilters] = useState<Filters>(() => ({
    topics: topics.some(({ topic }) => topic === hash) ? [hash] : [],
    difficulties: [],
    dueOnly: hash === "due" && topics.some(({ due }) => due > 0),
    minutes: 0,
  }));
  const change = (next: Partial<Filters>) => {
    setFilters({ ...filters, ...next });
  };
  const chosen = topics.filter(
    ({ topic }) => filters.topics.length === 0 || filters.topics.includes(topic),
  );
  const due = chosen.reduce((sum, topic) => sum + topic.due, 0);

  const columns: Column<Topic>[] = [
    {
      id: "topic",
      header: "Topic",
      cell: ({ topic }) => (
        <Checkbox
          label={topicLabel(topic)}
          checked={filters.topics.includes(topic)}
          onCheckedChange={(on) => {
            change({ topics: toggle(filters.topics, topic, on) });
          }}
        />
      ),
      sortValue: ({ topic }) => topicLabel(topic),
    },
    {
      id: "due",
      header: "Due for review",
      cell: (row) => row.due,
      sortValue: (row) => row.due,
      align: "right",
      width: "9rem",
    },
    {
      id: "total",
      header: "Questions",
      cell: (row) => row.total,
      sortValue: (row) => row.total,
      align: "right",
      width: "7rem",
    },
  ];
  if (topics.length === 0) return <EmptyState title="No rapid fire questions are installed." />;
  return (
    <form
      className="flex flex-col gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        onStart(filters);
      }}
    >
      <div className="flex flex-wrap items-end gap-x-8 gap-y-4">
        <div className="w-36">
          <Select
            label="Length"
            options={LENGTHS}
            value={String(filters.minutes)}
            onValueChange={(minutes) => {
              change({ minutes: Number(minutes) });
            }}
          />
        </div>
        <fieldset>
          <legend className="text-sm text-text-secondary">Difficulty</legend>
          <div className="mt-1 flex h-8 items-center gap-4">
            {DIFFICULTIES.map((difficulty) => (
              <Checkbox
                key={difficulty}
                label={labelOf(difficulty)}
                checked={filters.difficulties.includes(difficulty)}
                onCheckedChange={(on) => {
                  change({ difficulties: toggle(filters.difficulties, difficulty, on) });
                }}
              />
            ))}
          </div>
        </fieldset>
        <div className="flex h-8 items-center">
          <Checkbox
            label={`Only reviews (${String(due)} due)`}
            checked={filters.dueOnly}
            onCheckedChange={(dueOnly) => {
              change({ dueOnly });
            }}
          />
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <Button type="submit" variant="primary" disabled={filters.dueOnly && due === 0}>
          Start
        </Button>
        <p className="text-text-secondary">
          {filters.dueOnly && due === 0
            ? "Nothing is due in these topics."
            : filters.topics.length === 0
              ? "All topics. Choose some below to practice only those."
              : `${String(filters.topics.length)} of ${String(topics.length)} topics.`}
        </p>
        {filters.topics.length > 0 && (
          <Button
            variant="quiet"
            onClick={() => {
              change({ topics: [] });
            }}
          >
            Use all topics
          </Button>
        )}
      </div>
      <Table
        label="Rapid fire topics"
        columns={columns}
        rows={topics}
        rowKey={(row) => row.topic}
        defaultSort={{ column: "due", direction: "descending" }}
      />
    </form>
  );
}

/** Chooses topics, difficulty and length. */
export function Setup({ onStart }: { onStart: (filters: Filters) => void }) {
  const topics = useQuery({
    queryKey: ["rapid-fire-topics"],
    queryFn: ({ signal }) => unwrap(api.GET("/rapid-fire/topics", { signal })),
  });
  return (
    <QueryView query={topics} loading="Loading topics" error="Can't load the topics">
      {(rows) => <Form topics={rows} onStart={onStart} />}
    </QueryView>
  );
}
