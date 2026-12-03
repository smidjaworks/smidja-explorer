// The window of a virtual Table (board 100): where each row and each group's
// heading stands, which of them show in the box that scrolls, and the scroll
// that brings a row into view. Pure; the hook that measures the box is
// useTableWindow in Table.tsx.

/** The rows drawn beyond each edge of the box, so a quick scroll does not show blanks. */
export const OVERSCAN = 4;

/** Where the rows stand, top to bottom, under the table's header. */
export interface TableLayout {
  /** The top of each row, by its place. */
  rowTop: readonly number[];
  /** The top of each run's heading, by the run's start; only runs with a group have one. */
  headingTop: ReadonlyMap<number, number>;
  /** The height of every row and every heading together. */
  total: number;
}

/** The sizes the layout is made of: the start of each run and whether it has a heading. */
export interface LayoutRun {
  start: number;
  length: number;
  heading: boolean;
}

/** Where each row and heading stands: each row `rowHeight` tall, each group's heading `headingHeight`. */
export function tableLayout(runs: readonly LayoutRun[], rowHeight: number, headingHeight: number): TableLayout {
  const rowTop: number[] = [];
  const headingTop = new Map<number, number>();
  let y = 0;
  for (const run of runs) {
    if (run.heading) {
      headingTop.set(run.start, y);
      y += headingHeight;
    }
    for (let i = 0; i < run.length; i++) {
      rowTop.push(y);
      y += rowHeight;
    }
  }
  return { rowTop, headingTop, total: y };
}

/** The first place whose row ends below `y`: a binary search over the tops. */
function rowAt(rowTop: readonly number[], rowHeight: number, y: number): number {
  let lo = 0;
  let hi = rowTop.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if ((rowTop[mid] ?? 0) + rowHeight <= y) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

/** The rows drawn: from `first` up to, not with, `last`. */
export interface RowRange {
  first: number;
  last: number;
}

/** The rows that show in a box `height` tall scrolled to `top`, and `OVERSCAN` more each way. */
export function rowRange(layout: TableLayout, rowHeight: number, top: number, height: number): RowRange {
  const count = layout.rowTop.length;
  const first = Math.max(0, rowAt(layout.rowTop, rowHeight, top) - OVERSCAN);
  const last = Math.min(count, rowAt(layout.rowTop, rowHeight, top + height) + 1 + OVERSCAN);
  return { first, last: Math.max(first, last) };
}

/** The rows one Page Up or Page Down moves in a box `height` tall: as many as show, less two, at least one. */
export const windowPage = (height: number, rowHeight: number): number =>
  Math.max(1, Math.floor(height / rowHeight) - 2);

/** The box that scrolls, in the body's own measure: its scroll, its height, and what covers its top. */
export interface TableView {
  /** The box's scrollTop: the body starts under the header, so this is also the body's first line seen. */
  top: number;
  height: number;
  /** The header's height, over the top of the box. */
  header: number;
  /** A group's sticky heading under the header, over the rows; 0 without groups. */
  inset: number;
}

/**
 * The scroll that shows the row at `place` whole under the header and a
 * sticky heading, moving as little as it can; undefined when it shows
 * already.
 */
export function scrollToShow(
  layout: TableLayout,
  rowHeight: number,
  place: number,
  view: TableView,
): number | undefined {
  const y = layout.rowTop[place];
  if (y === undefined) return undefined;
  if (y < view.top + view.inset) return Math.max(0, y - view.inset);
  const seen = view.height - view.header;
  if (y + rowHeight > view.top + seen) return y + rowHeight - seen;
  return undefined;
}
