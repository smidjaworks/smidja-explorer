// The Table's pure parts: the sort a header press asks for, the grid tracks
// of its columns, and the row a key moves the choice to.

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

/** The row a key moves the choice to among `count` rows from `at` (-1: none chosen); undefined for another key. */
export function stepTo(key: string, at: number, count: number): number | undefined {
  if (count === 0) return undefined;
  const last = count - 1;
  if (key === "Home") return 0;
  if (key === "End") return last;
  if (key === "ArrowDown") return at < 0 ? 0 : Math.min(last, at + 1);
  if (key === "ArrowUp") return at < 0 ? 0 : Math.max(0, at - 1);
  return undefined;
}
