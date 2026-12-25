// The window of a virtual Table (board 100): the rows that show in its box,
// the room the others keep, the rows one Page Up moves, and the scroll that
// brings a row the keys moved to into view before it takes the focus.

import type { CSSProperties, RefObject } from "preact";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "preact/hooks";
import { useLatest } from "./latest";
import {
  rowRange,
  scrollToShow,
  tableLayout,
  windowPage,
  type LayoutRun,
  type RowRange,
  type TableLayout,
} from "./tableWindow";
import { focusLost, takeFocus } from "./focus";
import { ROW, ROW_TALL } from "./gridTokens";
import { watchSize } from "./watchSize";

/** The `row` token, or `row-tall` for rows of two lines: a row's height unless the table says another; the grids' spacing leaves it alone. */
export const rowHeightNow = (lines: 1 | 2 = 1): number => (lines === 2 ? ROW_TALL : ROW);

/** A group's level 4 heading until one is measured. */
const HEADING_HEIGHT = 36;

/** The box's height until it is measured: as the design system's. */
const FIRST_HEIGHT = 320;

/** What a Table needs of its window. */
export interface TableWindow {
  /** The table is virtual: only `range` is drawn. */
  on: boolean;
  range: RowRange;
  layout: TableLayout;
  headingHeight: number;
  /** The rows one Page Up or Page Down moves; undefined when the table is not virtual. */
  page: number | undefined;
  /** The body's room and the space above the rows drawn. */
  room: CSSProperties | undefined;
  onScroll: ((event: Event) => void) | undefined;
  /** Scrolls the row at `place` into view, as little as it can. */
  show: (place: number) => void;
  /** Scrolls the row at `place` into view and focuses it once it is drawn. */
  reach: (place: number) => void;
}

/** What the window is worked out from. */
export interface WindowInput {
  on: boolean;
  /** The same array while the list is the same: the layout is worked out once for it. */
  runs: readonly LayoutRun[];
  rowHeight: number;
  maxHeight: number | undefined;
  box: RefObject<HTMLDivElement | null>;
  onRange: ((first: number, last: number) => void) | undefined;
}

/** The box's height, measured whenever it changes. */
function useBoxHeight(on: boolean, box: RefObject<HTMLDivElement | null>, first: number): number {
  const [height, setHeight] = useState(first);
  useEffect(() => {
    const el = box.current;
    if (!on || !el) return undefined;
    const measure = (): void => {
      if (el.clientHeight > 0) setHeight(el.clientHeight);
    };
    return watchSize(el, measure);
  }, [on, box]);
  return height;
}

/** A group heading's height as drawn, once one is. */
function useHeadingHeight(on: boolean, box: RefObject<HTMLDivElement | null>): number {
  const [height, setHeight] = useState(HEADING_HEIGHT);
  useLayoutEffect(() => {
    const drawn = on ? box.current?.querySelector<HTMLElement>(".ap-table__group > .ap-heading")?.offsetHeight : 0;
    if (drawn && drawn !== height) setHeight(drawn);
  });
  return height;
}

/** The row asked for by the keys gets the focus once it is drawn. */
function useFocusLater(box: RefObject<HTMLDivElement | null>): RefObject<number> {
  const want = useRef(-1);
  useEffect(() => {
    if (want.current < 0) return;
    const el = box.current?.querySelector<HTMLElement>(`.ap-table__body [data-row="${want.current}"]`);
    want.current = -1;
    takeFocus(el, { preventScroll: true });
  });
  return want;
}

/** What the table's box takes to keep the keys: it can hold the focus, never as a stop of Tab. */
export interface KeysKept {
  tabIndex?: number;
  onFocusIn?: (event: FocusEvent) => void;
  onFocusOut?: () => void;
}

/**
 * Keeps the keys in a virtual table while it scrolls: when the row with the
 * focus leaves the page, the box takes the focus, and gives it to the row at
 * `cur` once that is drawn again. The focus moved elsewhere is let go.
 */
export function useKeysKept(on: boolean, box: RefObject<HTMLDivElement | null>, cur: number): KeysKept {
  const had = useRef<Element | null>(null); // what in the table has the focus
  useLayoutEffect(() => {
    const el = box.current;
    if (!on || !el) return;
    if (had.current && !had.current.isConnected) {
      had.current = null;
      if (focusLost()) takeFocus(el, { preventScroll: true });
    }
    if (document.activeElement !== el) return;
    takeFocus(el.querySelector<HTMLElement>(`.ap-table__body [data-row="${cur}"]`), { preventScroll: true });
  });
  if (!on) return {};
  return {
    tabIndex: -1,
    onFocusIn: (event) => {
      had.current = event.target instanceof Element ? event.target : null;
    },
    // The focus also goes out of a row as it is taken off the page, which is not the owner leaving: told apart once that is done.
    onFocusOut: () => {
      const left = had.current;
      queueMicrotask(() => {
        if (had.current === left && left?.isConnected && document.activeElement !== left) had.current = null;
      });
    },
  };
}

/** The rows drawn are told to the screen when they change. */
function useTellRange(on: boolean, range: RowRange, onRange: WindowInput["onRange"]): void {
  // The screen's handler is often new on every draw; only a new range is told.
  const tell = useLatest(onRange);
  useEffect(() => {
    if (on) tell.current?.(range.first, range.last);
  }, [on, range.first, range.last]);
}

/** The height of the header over the box's top. */
const headerOf = (box: HTMLElement): number =>
  box.querySelector<HTMLElement>(":scope > .ap-lrow.is-header")?.offsetHeight ?? rowHeightNow();

/** The window of a virtual table; a table that is not virtual draws every row. */
export function useTableWindow({ on, runs, rowHeight, maxHeight, box, onRange }: WindowInput): TableWindow {
  const [top, setTop] = useState(0);
  const height = useBoxHeight(on, box, maxHeight ?? FIRST_HEIGHT);
  const headingHeight = useHeadingHeight(on, box);
  const want = useFocusLater(box);
  const layout = useMemo(() => tableLayout(runs, rowHeight, headingHeight), [runs, rowHeight, headingHeight]);
  const count = layout.rowTop.length;
  const range = on ? rowRange(layout, rowHeight, top, height) : { first: 0, last: count };
  useTellRange(on, range, onRange);
  const grouped = runs.some((run) => run.heading);
  const show = (place: number): void => {
    const el = box.current;
    if (!on || !el) return;
    const view = { top: el.scrollTop, height: el.clientHeight || height, header: headerOf(el) };
    const to = scrollToShow(layout, rowHeight, place, { ...view, inset: grouped ? headingHeight : 0 });
    if (to === undefined) return;
    el.scrollTop = to;
    setTop(to);
  };
  const reach = (place: number): void => {
    show(place);
    if (on && (place < range.first || place >= range.last)) want.current = place;
  };
  if (!on)
    return { on, range, layout, headingHeight, page: undefined, room: undefined, onScroll: undefined, show, reach };
  const carried = runs.find((run) => run.start <= range.first && range.first < run.start + run.length);
  const above = (layout.rowTop[range.first] ?? 0) - (carried?.heading ? headingHeight : 0);
  return {
    on,
    range,
    layout,
    headingHeight,
    page: windowPage(height, rowHeight),
    room: { height: `${layout.total}px`, paddingTop: `${Math.max(0, above)}px` },
    onScroll: (event) => {
      if (event.currentTarget instanceof HTMLElement) setTop(event.currentTarget.scrollTop);
    },
    show,
    reach,
  };
}
