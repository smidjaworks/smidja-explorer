import type { JSX, RefObject } from "preact";
import { useRef, useState } from "preact/hooks";
import { cx } from "./cx";
import { EmptyState } from "./EmptyState";
import { Heading } from "./Heading";
import { ListRow, type ListCell, type ListRowProps } from "./ListRow";
import { nextSort, stepTo, tableTracks, type SortDir, type TableSort } from "./tableSort";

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

export interface TableProps<T, K extends string> {
  columns: readonly TableColumn<K>[];
  /** The rows in the order to draw: the screen sorts, the table never does. */
  rows: readonly T[];
  /** How each row is drawn. */
  draw: (row: T) => TableRow;
  /** The column the rows are in the order of: its header in the strong weight with an arrow, and aria-sort. */
  sort?: TableSort<K>;
  /** A press on a sortable header, with the way it asks for. */
  onSort?: (key: K, dir: SortDir) => void;
  /** The key of the row chosen; leave out for a table that keeps its own. */
  chosen?: string | number;
  /** A click on a row, Space, or Up, Down, Home and End in the rows; `extend` when Ctrl was held on the click or the Space, to pick the row beside the others. */
  onChoose?: (row: T, extend: boolean) => void;
  /** A double click or Enter on a row. */
  onOpen?: (row: T) => void;
  /** A right click on a row: its menu at the pointer. */
  onMenu?: (row: T, event: MouseEvent) => void;
  empty?: TableEmpty;
  onEmptyAction?: () => void;
  /** The header stays on top while the rows scroll. */
  sticky?: boolean;
  /** Height in px past which the table scrolls in its own box. */
  maxHeight?: number;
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

/** The rows as drawn, the place of the one chosen, and the ways to choose, open and ask for the menu of one. */
interface Chosen {
  drawn: TableRow[];
  at: number;
  choose: (place: number, extend: boolean) => void;
  open: (place: number) => void;
  menu: ((place: number, event: MouseEvent) => void) | undefined;
}

/** What the rows do, as the parent says. */
interface RowHandlers<T> {
  onChoose: ((row: T, extend: boolean) => void) | undefined;
  onOpen: ((row: T) => void) | undefined;
  onMenu: ((row: T, event: MouseEvent) => void) | undefined;
}

/** The row chosen: the parent's when it says, else the table's own. */
function useChosen<T>(
  rows: readonly T[],
  draw: (row: T) => TableRow,
  chosen: string | number | undefined,
  on: RowHandlers<T>,
): Chosen {
  const [own, setOwn] = useState<string | number | undefined>(undefined);
  const drawn = rows.map(draw);
  const current = chosen ?? own;
  const at = drawn.findIndex((r) => r.key === current);
  const choose = (place: number, extend: boolean): void => {
    const row = rows[place];
    const view = drawn[place];
    if (row === undefined || view === undefined) return;
    if (!extend) setOwn(view.key);
    on.onChoose?.(row, extend);
  };
  const open = (place: number): void => {
    const row = rows[place];
    if (row !== undefined) on.onOpen?.(row);
  };
  const onMenu = on.onMenu;
  const menu = onMenu
    ? (place: number, event: MouseEvent): void => {
        const row = rows[place];
        if (row !== undefined) onMenu(row, event);
      }
    : undefined;
  return { drawn, at, choose, open, menu };
}

/** The keys of the rows: Up, Down, Home and End move the choice and the focus, Space chooses (with Ctrl, picks), Enter opens. */
function rowKeys(c: Chosen, body: RefObject<HTMLDivElement | null>, opens: boolean): (e: KeyboardEvent) => void {
  return (e: KeyboardEvent): void => {
    const on = rowPlace(e); // the keys of a control in a cell stay its own
    if (on === undefined || e.altKey || e.metaKey) return;
    if (e.key === " ") {
      e.preventDefault();
      c.choose(on, e.ctrlKey);
      return;
    }
    if (e.ctrlKey) return;
    if (e.key === "Enter") {
      if (!opens) return;
      e.preventDefault();
      c.open(on);
      return;
    }
    const to = stepTo(e.key, c.at, c.drawn.length);
    if (to === undefined) return;
    e.preventDefault();
    c.choose(to, false);
    body.current?.querySelector<HTMLElement>(`[data-row="${to}"]`)?.focus();
  };
}

/** What every row of one table shares. */
interface RowContext<K extends string> {
  columns: readonly TableColumn<K>[];
  tracks: string;
  grid: boolean;
  opens: boolean;
  c: Chosen;
}

/** The ListRow of one row: in a grid chosen by a click (with Ctrl, picked) and in the tab order when chosen; opened by a double click. */
function rowProps<K extends string>(view: TableRow, place: number, x: RowContext<K>): ListRowProps {
  const props: ListRowProps = { columns: x.tracks, cells: tableCells(view.cells, x.columns), place };
  if (view.muted) props.muted = true;
  if (view.tone) props.tone = view.tone;
  if (x.grid) {
    const chosen = place === x.c.at || view.selected === true;
    props.selected = chosen;
    props["aria-selected"] = chosen;
    props.tabIndex = tabStop(place, x.c.at);
    props.onClick = (e: MouseEvent) => x.c.choose(place, e.ctrlKey);
  }
  if (x.opens) props.onDblClick = () => x.c.open(place);
  const menu = x.c.menu;
  if (menu) props.onContextMenu = (e: MouseEvent) => menu(place, e);
  return props;
}

/** The one row in the tab order: the one chosen, else the first. */
const tabStop = (place: number, at: number): number => ((at < 0 ? place === 0 : place === at) ? 0 : -1);

/** A run of rows under one group, with the place of its first row among all the rows. */
export interface TableRun {
  group: TableGroup | undefined;
  start: number;
  rows: TableRow[];
}

/** The rows in runs: a new run where the group changes. */
export function tableRuns(drawn: readonly TableRow[]): TableRun[] {
  const out: TableRun[] = [];
  drawn.forEach((row, place) => {
    const last = out[out.length - 1];
    if (last && last.group?.key === row.group?.key) last.rows.push(row);
    else out.push({ group: row.group, start: place, rows: [row] });
  });
  return out;
}

export interface TableRowsProps<K extends string> {
  x: RowContext<K>;
}

/** The rows; with groups, each run under its heading. */
function TableRows<K extends string>({ x }: TableRowsProps<K>): JSX.Element {
  const line = (view: TableRow, place: number): JSX.Element => <ListRow key={view.key} {...rowProps(view, place, x)} />;
  if (!x.c.drawn.some((r) => r.group !== undefined)) return <>{x.c.drawn.map(line)}</>;
  return (
    <>
      {tableRuns(x.c.drawn).map((run) => (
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
          {run.rows.map((view, i) => line(view, run.start + i))}
        </div>
      ))}
    </>
  );
}

export interface TableHeadProps<K extends string> {
  columns: readonly TableColumn<K>[];
  sort?: TableSort<K> | undefined;
  onSort?: ((key: K, dir: SortDir) => void) | undefined;
}

/**
 * A Table's header alone, for rows a screen draws a window at a time (rule
 * 6): the same cells, widths, sort buttons and arrows. Its rows are ListRows
 * with `tableTracks(columns)` and `tableCells`.
 */
export function TableHead<K extends string>({ columns, sort, onSort }: TableHeadProps<K>): JSX.Element {
  return <ListRow header columns={tableTracks(columns)} cells={headCells(columns, sort, onSort)} />;
}

export interface TableEmptyStateProps {
  empty: TableEmpty;
  onAction: (() => void) | undefined;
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
 * the keyboard, numbers at the right, an empty state, a header that stays on
 * top, rows under group headings. With rows to choose or open it is a grid;
 * without, a plain table.
 */
export function Table<T, K extends string>({
  columns,
  rows,
  draw,
  sort,
  onSort,
  chosen,
  onChoose,
  onOpen,
  onMenu,
  empty,
  onEmptyAction,
  sticky = false,
  maxHeight,
  "aria-label": ariaLabel,
}: TableProps<T, K>): JSX.Element {
  const body = useRef<HTMLDivElement>(null);
  const c = useChosen(rows, draw, chosen, { onChoose, onOpen, onMenu });
  const grid = chosen !== undefined || onChoose !== undefined || onOpen !== undefined;
  const tracks = tableTracks(columns);
  const grouped = c.drawn.some((r) => r.group !== undefined);
  return (
    <div
      class={cx("ap-table", sticky && "ap-table--sticky", maxHeight !== undefined && "ap-table--scroll")}
      role={grid ? "grid" : "table"}
      aria-label={ariaLabel}
      style={maxHeight !== undefined ? { maxHeight: `${maxHeight}px` } : undefined}
    >
      <TableHead columns={columns} sort={sort} onSort={onSort} />
      <div
        ref={body}
        class="ap-table__body"
        role={grouped ? undefined : "rowgroup"}
        onKeyDown={grid ? rowKeys(c, body, onOpen !== undefined) : undefined}
      >
        {c.drawn.length === 0 && empty ? <TableEmptyState empty={empty} onAction={onEmptyAction} /> : null}
        <TableRows x={{ columns, tracks, grid, opens: onOpen !== undefined, c }} />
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
