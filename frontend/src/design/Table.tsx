import { useMemo, useRef, useState, type ReactNode } from "react";

import { cx } from "./cx";
import { SortAscendingIcon, SortDescendingIcon } from "./icons";
import { useResize, useScrollFocus } from "./useResize";

export interface Column<Row> {
  id: string;
  header: string;
  cell: (row: Row) => ReactNode;
  /** Makes the column sortable. Rows without a value come last in both directions. */
  sortValue?: (row: Row) => string | number | undefined;
  align?: "left" | "right";
  /** Any CSS width. Set one on every column but one when `virtual` is on, so columns don't move while scrolling. */
  width?: string;
}

export interface Sort {
  column: string;
  direction: "ascending" | "descending";
}

export interface TableProps<Row> {
  /** Accessible name. */
  label: string;
  columns: readonly Column<Row>[];
  rows: readonly Row[];
  rowKey: (row: Row) => string | number;
  defaultSort?: Sort;
  /** Pass both to control sorting, for example from the URL. */
  sort?: Sort | undefined;
  onSortChange?: (sort: Sort) => void;
  /**
   * Draws only visible rows, for long lists. Rows are then exactly 36px high, and the parent must have a fixed height.
   */
  virtual?: boolean;
  /** Shown instead of the table when there are no rows. */
  empty?: ReactNode;
}

const ROW_HEIGHT = 36;
const OVERSCAN = 8;
const collator = new Intl.Collator("en", { numeric: true, sensitivity: "base" });

/** Sorts a copy of the rows by one column. */
export function sortRows<Row>(
  rows: readonly Row[],
  columns: readonly Column<Row>[],
  sort: Sort | undefined,
): readonly Row[] {
  const value = columns.find((column) => column.id === sort?.column)?.sortValue;
  if (!value) return rows;
  const sign = sort?.direction === "descending" ? -1 : 1;
  return rows
    .map((row) => ({ row, key: value(row) }))
    .sort((a, b) => {
      if (a.key === undefined || b.key === undefined)
        return Number(a.key === undefined) - Number(b.key === undefined);
      const order =
        typeof a.key === "number" && typeof b.key === "number"
          ? a.key - b.key
          : collator.compare(String(a.key), String(b.key));
      return order * sign;
    })
    .map(({ row }) => row);
}

/** A dense table with sortable headers. Put a link in the first column to open a row. */
export function Table<Row>({
  label,
  columns,
  rows,
  rowKey,
  defaultSort,
  sort: controlledSort,
  onSortChange,
  virtual = false,
  empty,
}: TableProps<Row>) {
  const [ownSort, setOwnSort] = useState(defaultSort);
  const sort = controlledSort ?? ownSort;
  const sorted = useMemo(() => sortRows(rows, columns, sort), [rows, columns, sort]);

  const scroller = useRef<HTMLDivElement>(null);
  const [top, setTop] = useState(0);
  const [height, setHeight] = useState(900);
  const start = virtual
    ? Math.max(0, Math.min(Math.floor(top / ROW_HEIGHT), sorted.length - 1) - OVERSCAN)
    : 0;
  const end = virtual
    ? Math.min(sorted.length, Math.ceil((top + height) / ROW_HEIGHT) + OVERSCAN)
    : sorted.length;

  const measure = () => {
    if (!scroller.current) return;
    setTop(scroller.current.scrollTop);
    if (scroller.current.clientHeight > 0) setHeight(scroller.current.clientHeight);
  };

  useResize(scroller, (element) => {
    if (virtual && element.clientHeight > 0) setHeight(element.clientHeight);
  });

  const focus = useScrollFocus(scroller, label);

  const sortBy = (column: string) => {
    const next: Sort = {
      column,
      direction:
        sort?.column === column && sort.direction === "ascending" ? "descending" : "ascending",
    };
    setOwnSort(next);
    onSortChange?.(next);
    if (virtual) scroller.current?.scrollTo({ top: 0 });
  };

  if (rows.length === 0 && empty) return empty;

  const cellClass = (column: Column<Row>) =>
    cx(
      "px-3 first:pl-2 last:pr-2",
      column.align === "right" ? "text-right tabular-nums" : "text-left",
    );

  return (
    <div
      ref={scroller}
      {...focus}
      onScroll={virtual ? measure : undefined}
      className={cx("w-full overflow-auto", virtual && "h-full")}
    >
      <table
        aria-label={label}
        aria-rowcount={virtual ? sorted.length + 1 : undefined}
        className={cx(
          "w-full border-separate border-spacing-0",
          columns.some((column) => column.width) && "table-fixed",
        )}
      >
        <thead>
          <tr aria-rowindex={virtual ? 1 : undefined}>
            {columns.map((column) => {
              const direction = sort?.column === column.id ? sort.direction : undefined;
              return (
                <th
                  key={column.id}
                  scope="col"
                  aria-sort={direction}
                  style={{ width: column.width }}
                  className={cx(
                    cellClass(column),
                    "sticky top-0 z-10 h-9 border-b border-border bg-background font-normal whitespace-nowrap text-text-secondary",
                  )}
                >
                  {column.sortValue ? (
                    <button
                      type="button"
                      onClick={() => {
                        sortBy(column.id);
                      }}
                      className={cx(
                        "-mx-1 inline-flex h-7 items-center gap-1 rounded-sm px-1 hover:text-text",
                        direction && "text-text",
                        column.align === "right" && "flex-row-reverse",
                      )}
                    >
                      {column.header}
                      <span className="size-3">
                        {direction === "ascending" && <SortAscendingIcon className="size-3" />}
                        {direction === "descending" && <SortDescendingIcon className="size-3" />}
                      </span>
                    </button>
                  ) : (
                    column.header
                  )}
                </th>
              );
            })}
          </tr>
        </thead>
        <tbody>
          {start > 0 && <Spacer height={start * ROW_HEIGHT} columns={columns.length} />}
          {sorted.slice(start, end).map((row, index) => (
            <tr
              key={rowKey(row)}
              aria-rowindex={virtual ? start + index + 2 : undefined}
              className="hover:bg-surface"
            >
              {columns.map((column) => (
                <td
                  key={column.id}
                  className={cx(
                    cellClass(column),
                    "h-9 border-b border-border",
                    virtual ? "truncate" : "py-1.5",
                  )}
                >
                  {column.cell(row)}
                </td>
              ))}
            </tr>
          ))}
          {end < sorted.length && (
            <Spacer height={(sorted.length - end) * ROW_HEIGHT} columns={columns.length} />
          )}
        </tbody>
      </table>
    </div>
  );
}

function Spacer({ height, columns }: { height: number; columns: number }) {
  return (
    <tr aria-hidden="true">
      <td colSpan={columns} style={{ height }} />
    </tr>
  );
}
