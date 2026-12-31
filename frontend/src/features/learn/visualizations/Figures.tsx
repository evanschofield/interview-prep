import { useId } from "react";

import { cx } from "../../../design/cx";
import { Scrollable } from "../../../design/Scrollable";
import type { Cell, Figure, FigureEdge, FigureNode, Tone } from "./model";

const BOX: Record<Tone | "plain", string> = {
  plain: "border-control bg-background",
  active: "border-accent bg-accent font-semibold text-background",
  chosen: "border-accent bg-selected",
  muted: "border-dashed border-control bg-background text-text-secondary",
};
const NODE: Record<Tone | "plain", string> = {
  plain: "fill-background stroke-control",
  active: "fill-accent stroke-accent",
  chosen: "fill-selected stroke-accent",
  muted: "fill-background stroke-control [stroke-dasharray:3_3]",
};
const EDGE: Record<Tone | "plain", string> = {
  plain: "stroke-control",
  active: "stroke-accent",
  chosen: "stroke-accent [stroke-width:2.5]",
  muted: "stroke-border",
};
const RADIUS = 17;

/** A sample of a tone, for the legend. */
export function ToneSample({ tone }: { tone: Tone }) {
  return <span className={cx("inline-block size-3 rounded-sm border", BOX[tone])} />;
}

const nameOf = (cell: Cell) =>
  [cell.value || "empty", cell.mark && `(${cell.mark})`].filter(Boolean).join(" ");

/** Says what a figure shows, for people who can't see it. */
export function describe(figure: Figure): string {
  const list = (items: readonly string[]) => (items.length ? items.join(", ") : "empty");
  switch (figure.kind) {
    case "cells":
      return `${figure.label}: ${list(figure.cells.map(nameOf))}`;
    case "rows":
    case "table":
      return `${figure.label}. ${figure.rows
        .map((row) => `${row.name}: ${list(row.cells.map(nameOf))}`)
        .join(". ")}`;
    case "graph":
      return `${figure.label}. Nodes: ${list(
        figure.nodes.map(({ id, note }) => (note ? `${id} (${note})` : id)),
      )}. Edges: ${list(
        figure.edges.map(
          ({ from, to, directed, weight }) =>
            `${from} to ${to}${directed ? "" : " and back"}${weight === undefined ? "" : `, weight ${String(weight)}`}`,
        ),
      )}`;
  }
}

function Box({ cell, small = false }: { cell: Cell; small?: boolean }) {
  return (
    <span
      className={cx(
        "flex h-8 items-center justify-center rounded-sm border px-1 font-mono text-base",
        small ? "min-w-8" : "min-w-9",
        BOX[cell.tone ?? "plain"],
      )}
    >
      {cell.value}
    </span>
  );
}

const linesOf = (cell: Cell) => cell.mark?.split(", ") ?? [];

/** The most marks that one value has. The player keeps room for them, so that the controls don't move between steps. */
export function markLines(figure: Figure): number {
  return figure.kind === "cells"
    ? Math.max(0, ...figure.cells.map((cell) => linesOf(cell).length))
    : 0;
}

function CellRow({ figure, marks }: { figure: Extract<Figure, { kind: "cells" }>; marks: number }) {
  return (
    <div className="flex w-fit gap-1">
      {figure.cells.length === 0 && (
        <span className="flex h-8 items-center text-text-secondary">(empty)</span>
      )}
      {figure.cells.map((cell, index) => (
        <span key={index} className="flex flex-col items-stretch gap-0.5 text-center">
          {figure.indexes && <span className="font-mono text-xs text-text-secondary">{index}</span>}
          <Box cell={cell} />
          {marks > 0 && (
            <span className="flex flex-col text-xs" style={{ minHeight: `${String(marks)}rem` }}>
              {linesOf(cell).map((mark) => (
                <span key={mark}>{mark}</span>
              ))}
            </span>
          )}
        </span>
      ))}
    </div>
  );
}

function GraphEdge({
  edge,
  nodes,
  arrow,
}: {
  edge: FigureEdge;
  nodes: FigureNode[];
  arrow: string;
}) {
  const from = nodes.find(({ id }) => id === edge.from);
  const to = nodes.find(({ id }) => id === edge.to);
  if (!from || !to) return null;
  const length = Math.hypot(to.x - from.x, to.y - from.y);
  const [dx, dy] = [(to.x - from.x) / length, (to.y - from.y) / length];
  const end = RADIUS + (edge.directed ? 7 : 0);
  const middle = [(from.x + to.x) / 2, (from.y + to.y) / 2] as const;
  return (
    <g>
      <line
        x1={from.x + dx * RADIUS}
        y1={from.y + dy * RADIUS}
        x2={to.x - dx * end}
        y2={to.y - dy * end}
        className={cx("[stroke-width:1.5]", EDGE[edge.tone ?? "plain"])}
        markerEnd={edge.directed ? `url(#${arrow}-${edge.tone ? "marked" : "plain"})` : undefined}
      />
      {edge.weight !== undefined && (
        <>
          <rect
            x={middle[0] - 9}
            y={middle[1] - 9}
            width="18"
            height="18"
            className="fill-surface"
          />
          <text
            x={middle[0]}
            y={middle[1]}
            textAnchor="middle"
            dominantBaseline="central"
            className="fill-text font-mono text-sm"
          >
            {edge.weight}
          </text>
        </>
      )}
    </g>
  );
}

function Graph({ figure }: { figure: Extract<Figure, { kind: "graph" }> }) {
  const arrow = useId();
  return (
    <svg
      viewBox={`0 0 ${String(figure.width)} ${String(figure.height)}`}
      width={figure.width}
      height={figure.height}
      className="h-auto max-w-full"
    >
      <defs>
        {(["plain", "marked"] as const).map((kind) => (
          <marker
            key={kind}
            id={`${arrow}-${kind}`}
            viewBox="0 0 8 8"
            refX="1"
            refY="4"
            markerWidth="8"
            markerHeight="8"
            markerUnits="userSpaceOnUse"
            orient="auto"
          >
            <path d="M0 0 8 4 0 8z" className={kind === "plain" ? "fill-control" : "fill-accent"} />
          </marker>
        ))}
      </defs>
      {figure.edges.map((edge) => (
        <GraphEdge key={`${edge.from}-${edge.to}`} edge={edge} nodes={figure.nodes} arrow={arrow} />
      ))}
      {figure.nodes.map((node) => (
        <g key={node.id}>
          <circle
            cx={node.x}
            cy={node.y}
            r={RADIUS}
            className={cx("[stroke-width:1.5]", NODE[node.tone ?? "plain"])}
          />
          <text
            x={node.x}
            y={node.y}
            textAnchor="middle"
            dominantBaseline="central"
            className={cx(
              "font-mono text-base",
              node.tone === "active" ? "fill-background font-semibold" : "fill-text",
            )}
          >
            {node.id}
          </text>
          {node.note && (
            <text
              x={node.x}
              y={node.y + RADIUS + 13}
              textAnchor="middle"
              className="fill-text stroke-surface text-xs [paint-order:stroke] [stroke-width:5]"
            >
              {node.note}
            </text>
          )}
        </g>
      ))}
    </svg>
  );
}

function Rows({ figure }: { figure: Extract<Figure, { kind: "rows" }> }) {
  return (
    <div className="flex flex-col gap-1">
      {figure.rows.map((row) => (
        <div key={row.name} className="flex h-8 items-center gap-2">
          <span className="w-4 font-mono text-sm text-text-secondary">{row.name}</span>
          {row.cells.map((cell, index) => (
            <span key={index} className="flex items-center gap-2">
              {index > 0 && <span className="text-text-secondary">→</span>}
              <Box cell={cell} />
            </span>
          ))}
        </div>
      ))}
    </div>
  );
}

function Grid({ figure }: { figure: Extract<Figure, { kind: "table" }> }) {
  return (
    <div
      className="grid w-fit gap-1"
      style={{ gridTemplateColumns: `repeat(${String(figure.columns.length + 1)}, auto)` }}
    >
      <span />
      {figure.columns.map((column, index) => (
        <span key={index} className="text-center font-mono text-sm text-text-secondary">
          {column}
        </span>
      ))}
      {figure.rows.map((row, index) => (
        <span key={index} className="contents">
          <span className="self-center pr-1 text-right font-mono text-sm text-text-secondary">
            {row.name}
          </span>
          {row.cells.map((cell, column) => (
            <Box key={column} cell={cell} small />
          ))}
        </span>
      ))}
    </div>
  );
}

/** Draws one figure under its name. */
export function FigureView({ figure, marks }: { figure: Figure; marks: number }) {
  return (
    <div className="flex min-w-0 flex-col gap-1">
      <p className="text-sm text-text-secondary">{figure.label}</p>
      <Scrollable label={figure.label}>
        <div role="img" aria-label={describe(figure)} className="w-fit max-w-full">
          {figure.kind === "cells" && <CellRow figure={figure} marks={marks} />}
          {figure.kind === "rows" && <Rows figure={figure} />}
          {figure.kind === "graph" && <Graph figure={figure} />}
          {figure.kind === "table" && <Grid figure={figure} />}
        </div>
      </Scrollable>
    </div>
  );
}
