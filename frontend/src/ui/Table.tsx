import type { JSX, RefObject } from "preact";
import { useEffect, useMemo, useRef, useState } from "preact/hooks";
import { useControlled } from "./controlled";
import { cx } from "./cx";
import type { DropProps } from "./drop";
import { EmptyState } from "./EmptyState";
import { Heading } from "./Heading";
import { ListRow, type ListCell, type ListRowProps } from "./ListRow";
import { asksMenu } from "./keys";
import { centreOf, pointOf, type Point } from "./place";
import { nextSort, stepTo, tableTracks, type SortDir, type TableSort } from "./tableSort";
import type { LayoutRun } from "./tableWindow";
import { rowHeightNow, useKeysKept, useTableWindow, type TableWindow } from "./useTableWindow";
import { takeFocus } from "./focus";

/** One column of a Table. */
export interface TableColumn<K extends string> {
  readonly key: K;
  /** The header's words. */
  readonly label: string;
  /** A CSS grid track (`120px`, `minmax(0, 2fr)`); default: the first column `minmax(0, 2fr)`, the others `minmax(0, 1fr)`. */
  readonly width?: string;
  /** "end" with `mono` for a number: at the right, in count type, its header at the right too. */
  readonly align?: "start" | "end";
  readonly mono?: boolean;
  /** The header is a button that sorts the rows. */
  readonly sortable?: boolean;
  /** The way a first press sorts: ascending for names and dates (the default), descending for counts and sizes. */
  readonly first?: SortDir;
}

/** How a Table draws one row. */
export interface TableRow {
  /** Names the row for `chosen`. */
  readonly key: string | number;
  /** One per column, as ListRow takes them. */
  readonly cells: readonly (string | number | ListCell)[];
  /** Picked beside the row chosen, as with Ctrl and a click: drawn chosen, with aria-selected. */
  readonly selected?: boolean;
  readonly muted?: boolean;
  readonly tone?: "warn" | "danger";
  /** Makes the row a drop target, as ListRow's `drop`. */
  readonly drop?: DropProps;
  /** The group the row is under: a heading before the first row of each run of rows with one group. */
  readonly group?: TableGroup;
}

/** A heading over a run of rows: a level 4 Heading with its count or its note that stays on top while its rows scroll. */
export interface TableGroup {
  readonly key: string;
  readonly title: string;
  readonly count?: string;
  /** A few words at the right of the heading, as Heading's `note`. */
  readonly note?: string;
}

/** What a Table says with no rows: a plain EmptyState under the header. */
export interface TableEmpty {
  readonly title: string;
  readonly body?: string;
  /** For a find that matched nothing: the button that clears it. */
  readonly action?: string;
}

/** How a row was chosen: by a press (a click), or by a key (Space, the arrow keys, Page Up and Down, Home, End). */
export type ChooseHow = "press" | "key";

export interface TableProps<T, K extends string> {
  columns: readonly TableColumn<K>[];
  /** The rows in the order to draw: the screen sorts, the table never does. */
  rows: readonly T[];
  /** How each row is drawn. */
  draw: (row: T) => TableRow;
  /**
   * The key of a row, as `draw` gives it, known without drawing it. With it a `virtual` table draws only the rows
   * that show, and goes through the list again only for new `rows`, `rowKey` or `groupOf`, so neither may read a
   * signal; without it every row is drawn on every scroll.
   */
  rowKey?: (row: T) => string | number;
  /** With `rowKey`: the group of a row, as `draw` gives it; leave out for a table without groups. */
  groupOf?: (row: T) => TableGroup | undefined;
  /** The column the rows are in the order of: its header in the strong weight with an arrow, and aria-sort. */
  sort?: TableSort<K>;
  /** A press on a sortable header, with the way it asks for. */
  onSort?: (key: K, dir: SortDir) => void;
  /** The key of the row chosen; leave out for a table that keeps its own. */
  chosen?: string | number;
  /**
   * A click on a row, Space, or Up, Down, Page Up, Page Down, Home and End in
   * the rows (without Ctrl). `extend` for Ctrl and a click or Ctrl+Space: the
   * screen picks the row beside the others, or unpicks it when it was picked;
   * a table that picks only one chooses it as without. `how` says whether it
   * was chosen by a press (a click) or by a key, so a screen that opens a row
   * on a press does not open each row the arrow keys pass.
   */
  onChoose?: (row: T, extend: boolean, how: ChooseHow) => void;
  /**
   * A table that picks several: Shift and a click or Shift and the keys hand
   * over the rows from the one chosen to that one, Ctrl+A every row. The
   * screen picks them in place of the others; the choice stays.
   */
  onPick?: (rows: readonly T[]) => void;
  /**
   * Escape in the rows of a table that picks several: the screen unpicks
   * every row, the choice staying, and says whether anything was picked; when
   * it was, the key goes no further (a tab is not closed by it).
   */
  onClear?: () => boolean;
  /** A double click or Enter on a row. */
  onOpen?: (row: T) => void;
  /** A right click on a row, or the menu key or Shift+F10 on the focused row: its menu at `at`, the pointer or the row's middle. */
  onContextMenu?: (row: T, at: Point, event: MouseEvent | KeyboardEvent) => void;
  empty?: TableEmpty;
  onEmptyAction?: () => void;
  /**
   * The rows on their way, for a first read slower than the wait-slow token: with no rows, that many flat bars (at
   * most ten) stand in their places in place of the empty state, and the table is aria-busy. 0 draws nothing and still
   * holds back the empty state. Leave out once the rows are read (board 110).
   */
  loading?: number;
  /** The header stays on top while the rows scroll. */
  sticky?: boolean;
  /** Height in px past which the table scrolls in its own box. */
  maxHeight?: number;
  /**
   * A long list (Batches, the file log, Missing, the details view): only the rows that show are drawn, the rest
   * stand as room, with the same rows, keys, roles and sorting. The table fills its box (or `maxHeight`) and scrolls
   * in itself, its header on top; aria-rowcount and aria-rowindex say where a row is. A group's heading stays on top
   * of its rows under the header.
   */
  virtual?: boolean;
  /** With `virtual`: the height of every row, default the `row` token (32px), `row-tall` with `lines: 2`. Rows that wrap are not virtual. */
  rowHeight?: number;
  /** With `virtual`: the rows drawn now changed, from `first` up to, not with, `last`; the screen reads what they need. */
  onRange?: (first: number, last: number) => void;
  /** Rows as ListRow `wrap`: cells that are sentences wrap and the row grows. Not with `virtual`. */
  wrap?: boolean;
  /** Rows as ListRow `lines`: 2 draws every row two lines tall (`row-tall`), the header one line. */
  lines?: 1 | 2;
  /** Names the table. */
  "aria-label": string;
}

/** The header's cells: a sortable column's a button, the column in use with its way. */
function headCells<K extends string>(
  columns: readonly TableColumn<K>[],
  sort: TableSort<K> | undefined,
  onSort: ((key: K, dir: SortDir) => void) | undefined,
): ListCell[] {
  return columns.map((c): ListCell => {
    const cell: ListCell = { text: c.label, ...(c.align ? { align: c.align } : {}) };
    if (sort?.key === c.key) cell.sort = sort.dir;
    if (c.sortable) cell.onClick = () => onSort?.(c.key, nextSort(c, sort));
    return cell;
  });
}

/** A row's cells with its column's alignment and type where the cell does not set them. */
export function tableCells<K extends string>(cells: TableRow["cells"], columns: readonly TableColumn<K>[]): ListCell[] {
  return cells.map((value, i): ListCell => {
    const cell: ListCell = typeof value === "object" ? { ...value } : { text: value };
    const column = columns[i];
    if (cell.align === undefined && column?.align) cell.align = column.align;
    if (cell.mono === undefined && column?.mono) cell.mono = true;
    return cell;
  });
}

/**
 * The rows as drawn and what can be done to them by place. The focus and the
 * choice are two things, as in Windows Explorer: `at` is the row chosen,
 * `cur` the row with the focus, which is the chosen one until Ctrl or Shift
 * moves the focus away.
 */
export interface Rows {
  count: number;
  /** The row at a place, as drawn. */
  view: (place: number) => TableRow | undefined;
  at: number;
  cur: number;
  /** Without extend: choose the row alone, the focus with it. With: pick or unpick it beside the others, the focus on it. */
  choose: (place: number, extend: boolean, how: ChooseHow) => void;
  /** The focus to a row, nothing chosen. */
  focus: (place: number) => void;
  /** With onPick: the rows from the chosen one to this one, the focus on it; false without onPick. */
  range: (place: number) => boolean;
  /** With onPick: every row; false without. */
  all: () => boolean;
  /** With onClear: nothing picked; false when nothing was, or without onClear. */
  clear: () => boolean;
  open: (place: number) => void;
  menu: ((place: number, at: Point, event: MouseEvent | KeyboardEvent) => void) | undefined;
}

/** What the rows do, as the parent says. */
interface RowHandlers<T> {
  onChoose: ((row: T, extend: boolean, how: ChooseHow) => void) | undefined;
  onPick: ((rows: readonly T[]) => void) | undefined;
  onClear: (() => boolean) | undefined;
  onOpen: ((row: T) => void) | undefined;
  onContextMenu: ((row: T, at: Point, event: MouseEvent | KeyboardEvent) => void) | undefined;
}

/** The rows from place `a` to place `b`, both in, in their order. */
const between = <T,>(rows: readonly T[], a: number, b: number): readonly T[] =>
  rows.slice(Math.min(a, b), Math.max(a, b) + 1);

/** What is known of a row without its cells. */
interface Keyed {
  readonly key: string | number;
  readonly group?: TableGroup | undefined;
}

/** The list gone through once: each row's key, the place of each key and the runs of the groups. */
interface ListIndex {
  keys: readonly (string | number)[];
  places: ReadonlyMap<string | number, number>;
  runs: readonly TableRun[];
}

/** The index of these rows; of two with one key, the first has it. */
function indexOf(rows: readonly Keyed[]): ListIndex {
  const places = new Map<string | number, number>();
  rows.forEach(({ key }, place) => {
    if (!places.has(key)) places.set(key, place);
  });
  return { keys: rows.map((r) => r.key), places, runs: tableRuns(rows) };
}

/** What says which rows a table has, and how one is drawn. */
type ListProps<T> = Pick<TableProps<T, string>, "rows" | "draw" | "rowKey" | "groupOf">;

/** The list's index, kept while the list is the same where `rowKey` tells the keys, and what draws a row; without `rowKey` every row is drawn for its key. */
function useList<T>({ rows, draw, rowKey, groupOf }: ListProps<T>): ListIndex & Pick<Rows, "view"> {
  const known = useMemo(
    () => (rowKey ? indexOf(rows.map((row) => ({ key: rowKey(row), group: groupOf?.(row) }))) : undefined),
    [rows, rowKey, groupOf],
  );
  if (known) {
    const view = (place: number): TableRow | undefined => {
      const row = rows[place];
      return row === undefined ? undefined : draw(row);
    };
    return { ...known, view };
  }
  const drawn = rows.map(draw);
  return { ...indexOf(drawn), view: (place) => drawn[place] };
}

/** The row chosen (the parent's when it says, else the table's own) and the row the focus was moved to. */
function useRows<T>(
  rows: readonly T[],
  { keys, places, view }: Omit<ReturnType<typeof useList>, "runs">,
  chosen: string | number | undefined,
  on: RowHandlers<T>,
): Rows {
  const [current, setChosen] = useControlled<string | number | undefined>(chosen, undefined);
  const [held, setHeld] = useState<string | number | null>(null);
  const at = current === undefined ? -1 : (places.get(current) ?? -1);
  const heldAt = held === null ? -1 : (places.get(held) ?? -1);
  const keyAt = (place: number): string | number | null => keys[place] ?? null;
  const choose = (place: number, extend: boolean, how: ChooseHow): void => {
    const row = rows[place];
    if (row === undefined) return;
    if (extend) setHeld(keyAt(place));
    else {
      setChosen(keyAt(place) ?? undefined);
      setHeld(null);
    }
    on.onChoose?.(row, extend, how);
  };
  const pick = (picked: readonly T[], place: number): boolean => {
    if (!on.onPick) return false;
    setHeld(keyAt(place));
    on.onPick(picked);
    return true;
  };
  const onMenu = on.onContextMenu;
  return {
    count: rows.length,
    view,
    at,
    cur: heldAt >= 0 ? heldAt : at,
    choose,
    focus: (place) => setHeld(keyAt(place)),
    range: (place) => pick(between(rows, at < 0 ? place : at, place), place),
    all: () => pick(rows, heldAt >= 0 ? heldAt : Math.max(at, 0)),
    clear: () => on.onClear?.() ?? false,
    open: (place) => {
      const row = rows[place];
      if (row !== undefined) on.onOpen?.(row);
    },
    menu: onMenu
      ? (place, point, event) => {
          const row = rows[place];
          if (row !== undefined) onMenu(row, point, event);
        }
      : undefined,
  };
}

/** The rows one Page Up or Page Down moves: as many as the box that scrolls shows, less one, at least one. */
export function pageRows(table: HTMLElement | null): number {
  const row = table?.querySelector<HTMLElement>(".ap-table__body .ap-lrow");
  if (!table || !row || row.offsetHeight === 0) return 1;
  let box: HTMLElement | null = table;
  while (box && box.scrollHeight <= box.clientHeight) box = box.parentElement;
  const seen = box ? box.clientHeight : window.innerHeight;
  return Math.max(1, Math.floor(seen / row.offsetHeight) - 1);
}

/** Whether the key is Ctrl+A. */
const isAll = (e: KeyboardEvent): boolean => e.ctrlKey && !e.shiftKey && (e.key === "a" || e.key === "A");

/** What the table needs to move the focus among its rows. */
interface Boxes {
  table: RefObject<HTMLDivElement | null>;
  body: RefObject<HTMLDivElement | null>;
  win: TableWindow;
}

/** Moves the keyboard focus to the row at `place`; in a virtual table it is scrolled into view, and drawn first. */
function focusRow(b: Boxes, place: number): void {
  b.win.reach(place);
  takeFocus(b.body.current?.querySelector<HTMLElement>(`[data-row="${place}"]`));
}

/** The menu key or Shift+F10 on the row at `on`: its menu, where the table has one. */
function rowMenu(e: KeyboardEvent, on: number, r: Rows): boolean {
  if (!r.menu || !(e.target instanceof Element)) return false;
  r.menu(on, centreOf(e.target), e);
  return true;
}

/** Ctrl+A: every row, where the table picks several; the key kept from the window then. */
function rowAll(e: KeyboardEvent, r: Rows): boolean {
  if (!r.all()) return false;
  e.stopPropagation();
  return true;
}

/** Space, Enter, the menu key, Ctrl+A and Escape on the row at `on`; true when the key was one of them. */
function rowCommand(e: KeyboardEvent, on: number, r: Rows, opens: boolean): boolean {
  if (asksMenu(e)) return rowMenu(e, on, r);
  if (isAll(e)) return rowAll(e, r);
  if (e.key === " ") {
    if (!(e.shiftKey && r.range(on))) r.choose(on, e.ctrlKey, "key");
    return true;
  }
  if (e.key === "Enter" && !e.ctrlKey) {
    if (opens) r.open(on);
    return opens;
  }
  return e.key === "Escape" && !e.ctrlKey && !e.shiftKey && r.clear();
}

/** Up, Down, Page Up, Page Down, Home and End from the row at `from`: the choice and the focus; with Ctrl the focus only; with Shift a range. */
function rowMove(e: KeyboardEvent, from: number, r: Rows, b: Boxes): boolean {
  const to = stepTo(e.key, from, r.count, b.win.page ?? pageRows(b.table.current));
  if (to === undefined) return false;
  if (e.ctrlKey) r.focus(to);
  else if (!(e.shiftKey && r.range(to))) r.choose(to, false, "key");
  focusRow(b, to);
  return true;
}

/** The row the keys move from, pressed on the row at `on`: the one with the focus; in a virtual table scrolled away from it, the row Tab reached. */
function moveFrom(on: number, r: Rows, win: TableWindow): number {
  const away = win.on && (r.cur < win.range.first || r.cur >= win.range.last);
  return away && on > 0 ? on : r.cur;
}

/** The keys of the rows, as Windows Explorer has them; the keys of a control in a cell stay its own. On the box itself, which has the focus while its row is scrolled away, they are that row's. */
function rowKeys(r: Rows, b: Boxes, opens: boolean): (e: KeyboardEvent) => void {
  return (e: KeyboardEvent): void => {
    const box = e.target === b.table.current;
    const on = box ? r.cur : rowPlace(e);
    if (on === undefined || e.altKey || e.metaKey) return;
    const from = box ? r.cur : moveFrom(on, r, b.win);
    if ((on >= 0 && rowCommand(e, on, r, opens)) || rowMove(e, from, r, b)) e.preventDefault();
  };
}

/** A click on a row: with Ctrl it picks, with Shift a range (where the table picks several), else it chooses. */
function rowClick(r: Rows, place: number): (e: MouseEvent) => void {
  return (e: MouseEvent): void => {
    if (e.shiftKey && !e.ctrlKey && r.range(place)) return;
    r.choose(place, e.ctrlKey, "press");
  };
}

/** What every row of one table shares. */
interface RowContext<K extends string> {
  columns: readonly TableColumn<K>[];
  tracks: string;
  grid: boolean;
  opens: boolean;
  /** Rows as ListRow wrap. */
  wrap: boolean;
  /** Rows as ListRow lines. */
  lines: 1 | 2;
  r: Rows;
  win: TableWindow;
}

/** The ListRow of one row: in a grid chosen by a click (with Ctrl, picked) and in the tab order when focused; opened by a double click. */
function rowProps<K extends string>(view: TableRow, place: number, x: RowContext<K>): ListRowProps {
  const props: ListRowProps = { columns: x.tracks, cells: tableCells(view.cells, x.columns), place };
  if (x.wrap) props.wrap = true;
  if (x.lines === 2) props.lines = 2;
  if (x.win.on) props.rowIndex = place + 2;
  if (view.muted) props.muted = true;
  if (view.tone) props.tone = view.tone;
  if (view.drop) props.drop = view.drop;
  if (x.grid) {
    props.grid = true;
    const chosen = place === x.r.at || view.selected === true;
    props.selected = chosen;
    props["aria-selected"] = chosen;
    props.tabIndex = place === tabStop(x.r.cur, x.win.range) ? 0 : -1;
    props.onClick = rowClick(x.r, place);
  }
  if (x.opens) props.onDblClick = () => x.r.open(place);
  const menu = x.r.menu;
  if (menu) props.onContextMenu = (e: MouseEvent) => menu(place, pointOf(e), e);
  return props;
}

/** The place of the one row in the tab order: the one with the focus, else the first; the nearest row drawn when a virtual table is scrolled away from it. */
const tabStop = (cur: number, { first, last }: TableWindow["range"]): number =>
  Math.max(first, Math.min(Math.max(cur, 0), last - 1));

/** A run of rows under one group, with the place of its first row among all the rows. */
export interface TableRun {
  group: TableGroup | undefined;
  start: number;
  length: number;
}

/** The runs as the window lays them out: where each starts, how long it is, whether it has a heading. */
export const layoutRuns = (runs: readonly TableRun[]): LayoutRun[] =>
  runs.map((run) => ({ start: run.start, length: run.length, heading: run.group !== undefined }));

/** The part of each run the window draws; runs outside it go. */
function windowRuns(runs: readonly TableRun[], win: TableWindow): TableRun[] {
  if (!win.on) return [...runs];
  const { first, last } = win.range;
  return runs
    .filter((run) => run.start < last && run.start + run.length > first)
    .map((run) => {
      const from = Math.max(first, run.start);
      return { ...run, start: from, length: Math.min(last, run.start + run.length) - from };
    });
}

/** The rows in runs: a new run where the group changes. */
export function tableRuns(rows: readonly Pick<Keyed, "group">[]): TableRun[] {
  const out: TableRun[] = [];
  rows.forEach(({ group }, place) => {
    const last = out[out.length - 1];
    if (last && last.group?.key === group?.key) last.length++;
    else out.push({ group, start: place, length: 1 });
  });
  return out;
}

export interface TableRowsProps<K extends string> {
  x: RowContext<K>;
  runs: readonly TableRun[];
}

/** The rows drawn; with groups, each run under its heading (in a virtual table the heading of the run cut at the top too). */
function TableRows<K extends string>({ x, runs }: TableRowsProps<K>): JSX.Element {
  const lines = ({ start, length }: TableRun): (JSX.Element | null)[] =>
    Array.from({ length }, (_, i) => {
      const view = x.r.view(start + i);
      return view ? <ListRow key={view.key} {...rowProps(view, start + i, x)} /> : null;
    });
  const shown = windowRuns(runs, x.win);
  if (!runs.some((run) => run.group !== undefined)) {
    return <>{shown.flatMap(lines)}</>;
  }
  return (
    <>
      {shown.map((run) => (
        <div
          key={`${run.group?.key ?? ""}:${run.start}`}
          class="ap-table__group"
          role="rowgroup"
          aria-label={run.group?.title}
        >
          {run.group ? (
            <Heading
              level={4}
              sticky
              title={run.group.title}
              {...(run.group.count !== undefined ? { count: run.group.count } : {})}
              {...(run.group.note !== undefined ? { note: run.group.note } : {})}
            />
          ) : null}
          {lines(run)}
        </div>
      ))}
    </>
  );
}

export interface TableHeadProps<K extends string> {
  columns: readonly TableColumn<K>[];
  sort?: TableSort<K> | undefined;
  onSort?: ((key: K, dir: SortDir) => void) | undefined;
  /** In a virtual table: 1, the header's place among the rows. */
  rowIndex?: number;
}

/** A Table's header: the same cells, widths, sort buttons and arrows; in a virtual table the first of its rows. Internal to the table. */
export function TableHead<K extends string>({ columns, sort, onSort, rowIndex }: TableHeadProps<K>): JSX.Element {
  return (
    <ListRow
      header
      columns={tableTracks(columns)}
      cells={headCells(columns, sort, onSort)}
      {...(rowIndex !== undefined ? { rowIndex } : {})}
    />
  );
}

export interface TableEmptyStateProps {
  empty: TableEmpty;
  onAction: (() => void) | undefined;
}

/** The most bars a table on its way draws. */
const MOST_GHOSTS = 10;

export interface TableLoadingProps {
  count: number;
}

/** The rows' places while they are on their way: flat bars, hidden from a screen reader (the table is aria-busy). */
function TableLoading({ count }: TableLoadingProps): JSX.Element {
  const bars = Array.from({ length: Math.max(0, Math.min(count, MOST_GHOSTS)) }, (_, i) => i);
  return (
    <div class="ap-table__loading" aria-hidden="true">
      {bars.map((i) => (
        <div key={i} class="ap-table__ghost" />
      ))}
    </div>
  );
}

export interface TableNoRowsProps {
  loading: number | undefined;
  empty: TableEmpty | undefined;
  onAction: (() => void) | undefined;
}

/** What the table shows with no rows: their places while they come, else what it says. */
function TableNoRows({ loading, empty, onAction }: TableNoRowsProps): JSX.Element | null {
  if (loading !== undefined) return <TableLoading count={loading} />;
  return empty ? <TableEmptyState empty={empty} onAction={onAction} /> : null;
}

/** What the table says with no rows. */
function TableEmptyState({ empty, onAction }: TableEmptyStateProps): JSX.Element {
  return (
    <EmptyState
      plain
      title={empty.title}
      {...(empty.action ? { action: empty.action } : {})}
      {...(onAction ? { onAction } : {})}
    >
      {empty.body}
    </EmptyState>
  );
}

/**
 * One table: a header whose columns sort, rows to choose, pick and open from
 * the keyboard as in Windows Explorer, numbers at the right, an empty state,
 * a header that stays on top, rows under group headings. With rows to choose
 * or open it is a grid; without, a plain table.
 */
export function Table<T, K extends string>(props: TableProps<T, K>): JSX.Element {
  const { columns, rows, chosen, onChoose, onPick, onClear, onOpen, onContextMenu, virtual = false } = props;
  const table = useRef<HTMLDivElement>(null);
  const { runs, ...list } = useList(props);
  const r = useRows(rows, list, chosen, { onChoose, onPick, onClear, onOpen, onContextMenu });
  const win = useTableWindow({
    on: virtual && rows.length > 0,
    runs: useMemo(() => layoutRuns(runs), [runs]),
    rowHeight: props.rowHeight ?? rowHeightNow(props.lines),
    maxHeight: props.maxHeight,
    box: table,
    onRange: props.onRange,
  });
  useShowChosen(win, r.at);
  const boxes: Boxes = { table, body: useRef<HTMLDivElement>(null), win };
  const grid = chosen !== undefined || onChoose !== undefined || onPick !== undefined || onOpen !== undefined;
  const x: RowContext<K> = {
    columns,
    tracks: tableTracks(columns),
    grid,
    opens: onOpen !== undefined,
    wrap: props.wrap === true && !virtual,
    lines: props.lines ?? 1,
    r,
    win,
  };
  return <TableBox props={props} boxes={boxes} x={x} runs={runs} />;
}

/** In a virtual table, the row chosen from outside (the screen's keys) is scrolled into view when it changes. */
function useShowChosen(win: TableWindow, at: number): void {
  const show = useRef(win.show);
  show.current = win.show;
  useEffect(() => {
    if (win.on && at >= 0) show.current(at);
  }, [win.on, at]);
}

export interface TableBoxProps<T, K extends string> {
  props: TableProps<T, K>;
  boxes: Boxes;
  x: RowContext<K>;
  runs: readonly TableRun[];
}

/** The table's classes: sticky header, its own scroll, virtual rows. */
const tableClass = (sticky: boolean, scrolls: boolean, virtual: boolean): string =>
  cx("ap-table", sticky && "ap-table--sticky", scrolls && "ap-table--scroll", virtual && "ap-table--virtual");

/** The table's box: the header, then the rows or what it says without them. */
function TableBox<T, K extends string>({ props, boxes, x, runs }: TableBoxProps<T, K>): JSX.Element {
  const { columns, sort, onSort, empty, onEmptyAction, sticky = false, maxHeight, "aria-label": ariaLabel } = props;
  const { r, win } = x;
  const grouped = runs.some((run) => run.group !== undefined);
  const scrolls = maxHeight !== undefined;
  const kept = useKeysKept(win.on && x.grid, boxes.table, r.cur);
  return (
    <div
      ref={boxes.table}
      class={tableClass(sticky, scrolls, props.virtual === true)}
      role={x.grid ? "grid" : "table"}
      aria-label={ariaLabel}
      aria-busy={r.count === 0 && props.loading !== undefined ? true : undefined}
      aria-rowcount={props.virtual ? r.count + 1 : undefined}
      style={scrolls ? { maxHeight: `${maxHeight}px` } : undefined}
      onScroll={win.onScroll}
      onKeyDown={x.grid || r.menu ? rowKeys(r, boxes, x.opens) : undefined}
      {...kept}
    >
      <TableHead columns={columns} sort={sort} onSort={onSort} {...(props.virtual ? { rowIndex: 1 } : {})} />
      <div
        ref={boxes.body}
        class={cx("ap-table__body", win.on && "ap-table__body--virtual")}
        role={grouped ? undefined : "rowgroup"}
        style={win.room}
      >
        {r.count === 0 ? <TableNoRows loading={props.loading} empty={empty} onAction={onEmptyAction} /> : null}
        <TableRows x={x} runs={runs} />
      </div>
    </div>
  );
}

/** The place of the row the key was pressed on; undefined when it was pressed on something in a row. */
function rowPlace(e: KeyboardEvent): number | undefined {
  const target = e.target;
  if (!(target instanceof HTMLElement)) return undefined;
  const place = target.dataset["row"];
  return place === undefined ? undefined : Number(place);
}
