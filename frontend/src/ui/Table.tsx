import type { JSX, RefObject } from "preact";
import { useRef, useState } from "preact/hooks";
import { cx } from "./cx";
import { EmptyState } from "./EmptyState";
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
  readonly muted?: boolean;
  readonly tone?: "warn" | "danger";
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
  /** A click on a row, or Up, Down, Home and End in the rows. */
  onChoose?: (row: T) => void;
  /** A double click or Enter on a row. */
  onOpen?: (row: T) => void;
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
function rowCells<K extends string>(row: TableRow, columns: readonly TableColumn<K>[]): ListCell[] {
  return row.cells.map((value, i): ListCell => {
    const cell: ListCell = typeof value === "object" ? { ...value } : { text: value };
    const column = columns[i];
    if (cell.align === undefined && column?.align) cell.align = column.align;
    if (cell.mono === undefined && column?.mono) cell.mono = true;
    return cell;
  });
}

/** The rows as drawn, the place of the one chosen, and the way to choose one. */
interface Chosen {
  drawn: TableRow[];
  at: number;
  choose: (place: number) => void;
  open: (place: number) => void;
}

/** The row chosen: the parent's when it says, else the table's own. */
function useChosen<T>(
  rows: readonly T[],
  draw: (row: T) => TableRow,
  chosen: string | number | undefined,
  onChoose: ((row: T) => void) | undefined,
  onOpen: ((row: T) => void) | undefined,
): Chosen {
  const [own, setOwn] = useState<string | number | undefined>(undefined);
  const drawn = rows.map(draw);
  const current = chosen ?? own;
  const at = drawn.findIndex((r) => r.key === current);
  const choose = (place: number): void => {
    const row = rows[place];
    const view = drawn[place];
    if (row === undefined || view === undefined) return;
    setOwn(view.key);
    onChoose?.(row);
  };
  const open = (place: number): void => {
    const row = rows[place];
    if (row !== undefined) onOpen?.(row);
  };
  return { drawn, at, choose, open };
}

/** The keys of the rows: Up, Down, Home and End move the choice and the focus, Enter opens. */
function rowKeys(c: Chosen, body: RefObject<HTMLDivElement | null>, opens: boolean): (e: KeyboardEvent) => void {
  return (e: KeyboardEvent): void => {
    const on = rowPlace(e); // the keys of a control in a cell stay its own
    if (on === undefined || e.ctrlKey || e.altKey || e.metaKey) return;
    if (e.key === "Enter") {
      if (!opens) return;
      e.preventDefault();
      c.open(on);
      return;
    }
    const to = stepTo(e.key, c.at, c.drawn.length);
    if (to === undefined) return;
    e.preventDefault();
    c.choose(to);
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

/** The ListRow of one row: in a grid chosen by a click and in the tab order when chosen; opened by a double click. */
function rowProps<K extends string>(view: TableRow, place: number, x: RowContext<K>): ListRowProps {
  const props: ListRowProps = { columns: x.tracks, cells: rowCells(view, x.columns), place };
  if (view.muted) props.muted = true;
  if (view.tone) props.tone = view.tone;
  if (x.grid) {
    const chosen = place === x.c.at;
    props.selected = chosen;
    props["aria-selected"] = chosen;
    props.tabIndex = tabStop(place, x.c.at);
    props.onClick = () => x.c.choose(place);
  }
  if (x.opens) props.onDblClick = () => x.c.open(place);
  return props;
}

/** The one row in the tab order: the one chosen, else the first. */
const tabStop = (place: number, at: number): number => ((at < 0 ? place === 0 : place === at) ? 0 : -1);

/**
 * One table: a header whose columns sort, rows to choose and open from the
 * keyboard, numbers at the right, an empty state, a header that stays on top.
 * With rows to choose or open it is a grid; without, a plain table.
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
  empty,
  onEmptyAction,
  sticky = false,
  maxHeight,
  "aria-label": ariaLabel,
}: TableProps<T, K>): JSX.Element {
  const body = useRef<HTMLDivElement>(null);
  const c = useChosen(rows, draw, chosen, onChoose, onOpen);
  const grid = chosen !== undefined || onChoose !== undefined || onOpen !== undefined;
  const tracks = tableTracks(columns);
  return (
    <div
      class={cx("ap-table", sticky && "ap-table--sticky", maxHeight !== undefined && "ap-table--scroll")}
      role={grid ? "grid" : "table"}
      aria-label={ariaLabel}
      style={maxHeight !== undefined ? { maxHeight: `${maxHeight}px` } : undefined}
    >
      <ListRow header columns={tracks} cells={headCells(columns, sort, onSort)} />
      <div
        ref={body}
        class="ap-table__body"
        role="rowgroup"
        onKeyDown={grid ? rowKeys(c, body, onOpen !== undefined) : undefined}
      >
        {c.drawn.length === 0 && empty ? (
          <EmptyState
            plain
            title={empty.title}
            {...(empty.action ? { action: empty.action } : {})}
            {...(onEmptyAction ? { onAction: onEmptyAction } : {})}
          >
            {empty.body}
          </EmptyState>
        ) : null}
        {c.drawn.map((view, i) => (
          <ListRow key={view.key} {...rowProps(view, i, { columns, tracks, grid, opens: onOpen !== undefined, c })} />
        ))}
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
