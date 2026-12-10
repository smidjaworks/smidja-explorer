// A table block's rows in order: the app sorts, the tool is not called
// (components §7). Pure, so the order is tested apart from the drawing.

import type { SortDir, TableSort } from "../tableSort";
import type { TableBlock, TableCellValue, TableColumnSpec, TableRowSpec } from "./types";

/** A column's kind, text when not given. */
export const kindOf = (column: TableColumnSpec): NonNullable<TableColumnSpec["kind"]> => column.kind ?? "text";

/** The way a first press sorts a column: counts and dates from the largest, the rest from A. */
export const firstWay = (column: TableColumnSpec): SortDir =>
  kindOf(column) === "number" || kindOf(column) === "date" ? "descending" : "ascending";

/** The table's starting sort: sortBy when it names a column, else the first sortable column its first way; none sortable, the tool's order (no key). */
export function startSort(block: TableBlock): TableSort<string> {
  const by = block.sortBy;
  if (by && block.columns.some((c) => c.id === by.column)) {
    return { key: by.column, dir: by.descending === true ? "descending" : "ascending" };
  }
  const first = block.columns.find((c) => c.sort !== false);
  return first ? { key: first.id, dir: firstWay(first) } : { key: "", dir: "ascending" };
}

/** The sort kept across a patch while its column is still there; else the table's starting sort. */
export const keptSort = (block: TableBlock, sort: TableSort<string>): TableSort<string> =>
  block.columns.some((c) => c.id === sort.key) ? sort : startSort(block);

/** What a cell is sorted by: a number for numbers, dates and refs' names aside, else its words. */
export function sortValue(cell: TableCellValue): string | number {
  if (cell === undefined) return "";
  if (typeof cell === "string") return cell;
  if (typeof cell === "number") return cell;
  if (Array.isArray(cell)) return cell.join(", ");
  if ("value" in cell) return cell.value;
  return cell.text;
}

/** Two sort values compared: numbers by size, words as the language orders them; numbers before words. */
export function compareValues(
  a: string | number,
  b: string | number,
  compareText: (a: string, b: string) => number,
): number {
  if (typeof a === "number" && typeof b === "number") return a - b;
  if (typeof a === "number") return -1;
  if (typeof b === "number") return 1;
  return compareText(a, b);
}

/** The rows in the sort's order; a ref column by the files' names; rows that tie keep the tool's order. */
export function sortRows(
  block: TableBlock,
  sort: TableSort<string>,
  nameOf: (ref: number) => string,
  compareText: (a: string, b: string) => number,
): TableRowSpec[] {
  const column = block.columns.find((c) => c.id === sort.key);
  if (!column) return [...block.rows];
  const isRef = kindOf(column) === "ref";
  const value = (row: TableRowSpec): string | number => {
    const cell = row.cells[column.id];
    return isRef && typeof cell === "number" ? nameOf(cell) : sortValue(cell);
  };
  const way = sort.dir === "descending" ? -1 : 1;
  return [...block.rows].sort((a, b) => way * compareValues(value(a), value(b), compareText));
}
