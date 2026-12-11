// Where everything in a VirtualGrid is: pure arithmetic over the measures of
// its sections. A section is a run of equal cells under an optional heading;
// the sections lie one under the other and an item's index counts through
// all of them. Nothing here touches the DOM or holds the items themselves.

import { clampStep } from "./keys";

/** What a section's place is worked out from. */
export interface SectionMeasure {
  count: number;
  /** The narrowest a cell may be, in px. Wider than the box gives one column. */
  cellWidth: number;
  /** Height of a row in px, with the space under it. */
  rowHeight: number;
  /** Height of the heading above the rows in px; 0 without one. An empty section has no heading. */
  headingHeight: number;
  /** The heading stays at the top of the box while its rows are scrolled. */
  sticky?: boolean;
}

/** Where a section lies. */
export interface SectionBox {
  /** The index of its first item, counting through every section. */
  start: number;
  count: number;
  cols: number;
  rows: number;
  rowHeight: number;
  /** Top of the heading, from the top of the grid. */
  top: number;
  /** Top of the first row. */
  bodyTop: number;
  /** Heading and rows together. */
  height: number;
  /** The heading stays at the top while the rows are scrolled, covering what is under it. */
  sticky: boolean;
}

export interface GridLayout {
  sections: readonly SectionBox[];
  /** Every item of every section. */
  count: number;
  height: number;
}

/** Rows `first` up to, not including, `last`. */
export interface RowWindow {
  first: number;
  last: number;
}

/** An item's place: its section (a position in `sections`), and its row and column there. */
export interface Cell {
  section: number;
  row: number;
  col: number;
}

export type MoveKey = "ArrowLeft" | "ArrowRight" | "ArrowUp" | "ArrowDown" | "Home" | "End" | "PageUp" | "PageDown";

const MOVE_KEYS: readonly string[] = [
  "ArrowLeft",
  "ArrowRight",
  "ArrowUp",
  "ArrowDown",
  "Home",
  "End",
  "PageUp",
  "PageDown",
];

export const isMoveKey = (key: string): key is MoveKey => MOVE_KEYS.includes(key);

/** Lays the sections out one under the other in a box of this width. */
export function layoutGrid(measures: readonly SectionMeasure[], width: number): GridLayout {
  const sections: SectionBox[] = [];
  let start = 0;
  let top = 0;
  for (const { count, cellWidth, rowHeight, headingHeight, sticky = false } of measures) {
    const cols = Math.max(1, Math.floor(width / cellWidth));
    const rows = Math.ceil(count / cols);
    const heading = count > 0 ? headingHeight : 0;
    const height = heading + rows * rowHeight;
    sections.push({
      start,
      count,
      cols,
      rows,
      rowHeight,
      top,
      bodyTop: top + heading,
      height,
      sticky: sticky && heading > 0,
    });
    start += count;
    top += height;
  }
  return { sections, count: start, height: top };
}

/**
 * The CSS columns of a section's rows, `cols` of them as the layout found room
 * for. Fixed cells are `cellWidth` less the column gap (`gap` px, or `space-2`) wide, never
 * wider than the box: the rows centre them and leave the space over around
 * them. Other columns share the width.
 */
export function columnsOf(cols: number, cellWidth: number, fixed: boolean, gap?: number): string {
  if (!fixed) return `repeat(${cols}, minmax(0, 1fr))`;
  if (gap !== undefined) return `repeat(${cols}, min(100%, ${cellWidth - gap}px))`;
  return `repeat(${cols}, min(100%, calc(${cellWidth}px - var(--space-2))))`;
}

/** Which rows of a section are on screen, with the overscan, for a scroll position. */
export function rowsInView(box: SectionBox, top: number, viewHeight: number, overscan: number): RowWindow {
  const from = top - box.bodyTop;
  const last = Math.max(0, Math.min(box.rows, Math.ceil((from + viewHeight) / box.rowHeight) + overscan));
  // Never past the end: the box can widen while it is scrolled to the bottom.
  const first = Math.min(last, Math.max(0, Math.floor(from / box.rowHeight) - overscan));
  return { first, last };
}

/** The place of an item, or undefined for an index the grid does not have. */
export function locate(layout: GridLayout, index: number): Cell | undefined {
  if (index < 0 || index >= layout.count) return undefined;
  const section = layout.sections.findIndex((s) => index < s.start + s.count);
  const box = layout.sections[section];
  if (box === undefined) return undefined;
  const within = index - box.start;
  return { section, row: Math.floor(within / box.cols), col: within % box.cols };
}

/** The nearest section with items, going `by` (-1 up, 1 down) from a section; undefined at the edge. */
function neighbour(layout: GridLayout, from: number, by: number): SectionBox | undefined {
  for (let i = from + by; i >= 0 && i < layout.sections.length; i += by) {
    const box = layout.sections[i];
    if (box !== undefined && box.count > 0) return box;
  }
  return undefined;
}

/** One row up or down, keeping the column as far as the row reached has one. */
function vertical(layout: GridLayout, index: number, by: -1 | 1): number {
  const cell = locate(layout, index);
  const box = cell && layout.sections[cell.section];
  if (!cell || !box) return index;
  const last = box.start + box.count - 1;
  if (by === 1 && cell.row < box.rows - 1) return Math.min(index + box.cols, last);
  if (by === -1 && cell.row > 0) return index - box.cols;
  const next = neighbour(layout, cell.section, by);
  if (!next) return index;
  const col = Math.min(cell.col, next.cols - 1);
  const row = by === 1 ? 0 : next.rows - 1;
  return next.start + Math.min(row * next.cols + col, next.count - 1);
}

/** As many rows up or down as fit on screen, at least one. */
function page(layout: GridLayout, index: number, by: -1 | 1, viewHeight: number): number {
  const cell = locate(layout, index);
  const rowHeight = (cell && layout.sections[cell.section]?.rowHeight) ?? viewHeight;
  let at = index;
  for (let rows = Math.max(1, Math.floor(viewHeight / rowHeight)); rows > 0; rows--) at = vertical(layout, at, by);
  return at;
}

/**
 * Where a movement key takes the cursor. Without a cursor yet (-1) every key
 * goes to the first item, End to the last. Undefined for an empty grid.
 */
export function moveIndex(layout: GridLayout, index: number, key: MoveKey, viewHeight: number): number | undefined {
  if (layout.count === 0) return undefined;
  const end = layout.count - 1;
  if (key === "Home") return 0;
  if (key === "End") return end;
  if (index < 0 || index > end) return 0;
  if (key === "ArrowLeft" || key === "ArrowRight") return clampStep(index, key === "ArrowLeft" ? -1 : 1, layout.count);
  if (key === "ArrowUp" || key === "ArrowDown") return vertical(layout, index, key === "ArrowUp" ? -1 : 1);
  return page(layout, index, key === "PageUp" ? -1 : 1, viewHeight);
}

/**
 * The scroll position that shows an item whole, moving as little as possible
 * from `top`. An item in the first row of its section brings the heading
 * along; under a sticky heading every row keeps clear of it.
 */
export function scrollToShow(layout: GridLayout, index: number, top: number, viewHeight: number): number {
  const cell = locate(layout, index);
  const box = cell && layout.sections[cell.section];
  if (!cell || !box) return top;
  const rowTop = box.bodyTop + cell.row * box.rowHeight;
  const from = cell.row === 0 ? box.top : box.sticky ? rowTop - (box.bodyTop - box.top) : rowTop;
  const to = rowTop + box.rowHeight;
  if (from < top) return from;
  if (to > top + viewHeight) return Math.min(from, to - viewHeight);
  return top;
}
