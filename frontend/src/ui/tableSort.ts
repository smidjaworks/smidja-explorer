// The Table's pure parts: the sort a header press asks for, the grid tracks
// of its columns, and the row a key moves the choice to.

import { clampStep } from "./keys";

/** The way a column sorts. */
export type SortDir = "ascending" | "descending";

/** The column the rows are in the order of, and which way; key "" is the rows' own order. */
export interface TableSort<K extends string> {
  readonly key: K | "";
  readonly dir: SortDir;
}

/** What the sort and the widths need of a column. */
export interface SortColumn<K extends string> {
  readonly key: K;
  readonly width?: string;
  /** The way a first press sorts: ascending for names and dates, descending for counts and sizes. */
  readonly first?: SortDir;
}

/** The sort a press on a column's header asks for: its first way, or the other way when the rows are in its order. */
export function nextSort<K extends string>(column: SortColumn<K>, sort: TableSort<K> | undefined): SortDir {
  if (sort?.key === column.key) return sort.dir === "descending" ? "ascending" : "descending";
  return column.first ?? "ascending";
}

/** The CSS grid tracks of the columns: each its own width, else the first twice as wide as the others. */
export function tableTracks<K extends string>(columns: readonly SortColumn<K>[]): string {
  return columns.map((c, i) => c.width ?? (i === 0 ? "minmax(0, 2fr)" : "minmax(0, 1fr)")).join(" ");
}

/** How far each key moves, in rows or in pages. */
const ROW_STEPS: Readonly<Record<string, number>> = { ArrowDown: 1, ArrowUp: -1 };
const PAGE_STEPS: Readonly<Record<string, number>> = { PageDown: 1, PageUp: -1 };

/**
 * The row a key moves the choice to among `count` rows from `at` (-1: none
 * chosen, and any key but End goes to the first): Up and Down one row, Page
 * Up and Page Down `page` rows, Home and End, held at the ends. Undefined for
 * another key.
 */
export function stepTo(key: string, at: number, count: number, page = 1): number | undefined {
  if (count === 0) return undefined;
  if (key === "Home") return 0;
  if (key === "End") return count - 1;
  const rows = Object.hasOwn(ROW_STEPS, key) ? ROW_STEPS[key] : undefined;
  const pages = Object.hasOwn(PAGE_STEPS, key) ? PAGE_STEPS[key] : undefined;
  const by = rows ?? (pages === undefined ? undefined : pages * Math.max(1, page));
  if (by === undefined) return undefined;
  return at < 0 ? 0 : clampStep(at, by, count);
}
