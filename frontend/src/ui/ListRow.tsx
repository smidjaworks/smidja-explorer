import type { JSX } from "preact";
import { cx } from "./cx";
import { Icon } from "./Icon";

export interface ListCell {
  /** What the cell shows; a Marked marks the words a search matched. */
  text: string | number | JSX.Element;
  /** Set a number in count type. */
  mono?: boolean;
  /** "end" sets a number at the right edge of its column, its header too. */
  align?: "start" | "end";
  /** In the header: the column sorts the table, and its cell is a button. The event tells whether Shift was held. */
  onClick?: (event: MouseEvent) => void;
  /** In the header: the table is in this column's order, this way round: the strong weight and an arrow. */
  sort?: "ascending" | "descending";
  /** Its words in the tone's colour: a state said in a word, such as Done or Failed. */
  tone?: "ok" | "warn" | "danger";
}

export interface ListRowProps {
  /** The first cell is the name. */
  cells: readonly (string | number | ListCell)[];
  /** CSS grid columns shared by every row of the table. Default: a wide name and two narrow columns. */
  columns?: string;
  /** The header row. */
  header?: boolean;
  selected?: boolean;
  /** For files the library does not manage. */
  muted?: boolean;
  /** A bar at the start of a row that must stand out: warn, or danger for a failure. Not on the header. */
  tone?: "warn" | "danger";
  /** In a Table that chooses rows: whether this row is the one chosen, said as aria-selected. Default: `selected` when set. */
  "aria-selected"?: boolean;
  /** In a Table: the row's place among the rows, for the table to move the focus to it. */
  place?: number;
  /** In a Table: 0 for the one row in the tab order, -1 for the others. */
  tabIndex?: number;
  /** In a Table: a press on the row; the event tells whether Ctrl was held. */
  onClick?: (event: MouseEvent) => void;
  /** In a Table: a double click on the row. */
  onDblClick?: () => void;
  /** In a Table: a right click on the row, for its menu. */
  onContextMenu?: (event: MouseEvent) => void;
}

export interface HeaderCellProps {
  cell: ListCell;
}

export interface BodyCellProps {
  cell: ListCell;
}

const COLUMNS = "minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr)";

const asCell = (cell: string | number | ListCell): ListCell => (typeof cell === "object" ? cell : { text: cell });

/** The header cell's words and the sort's arrow: before the words in a column set at the end, after them otherwise. */
function headLabel(cell: ListCell): JSX.Element {
  const dir = cell.sort ? (
    <Icon name="arrow-up" size={12} class={cx("ap-lrow__dir", cell.sort === "descending" && "is-down")} />
  ) : null;
  return cell.align === "end" ? (
    <>
      {dir}
      {cell.text}
    </>
  ) : (
    <>
      {cell.text}
      {dir}
    </>
  );
}

/** One column header: a button when the column sorts the table. */
function HeaderCell({ cell }: HeaderCellProps): JSX.Element {
  const label = headLabel(cell);
  return (
    <span
      role="columnheader"
      aria-sort={cell.sort}
      class={cx(cell.mono && "ap-mono", cell.align === "end" && "is-end") || undefined}
    >
      {cell.onClick ? (
        <button type="button" class="ap-lrow__sort" onClick={cell.onClick}>
          {label}
        </button>
      ) : (
        label
      )}
    </span>
  );
}

/** One cell of a row that is not the header. */
function BodyCell({ cell }: BodyCellProps): JSX.Element {
  const classes = cx(
    cell.mono && "ap-mono",
    cell.tone && `ap-lrow__cell--${cell.tone}`,
    cell.align === "end" && "is-end",
  );
  return (
    <span role="cell" class={classes || undefined}>
      {cell.text}
    </span>
  );
}

/** One row of a table. Rows with columns go in a Table; a ListRow alone is for one row in a panel. */
export function ListRow({
  cells,
  columns = COLUMNS,
  header = false,
  selected = false,
  muted = false,
  tone,
  "aria-selected": ariaSelected = selected ? true : undefined,
  place,
  tabIndex,
  onClick,
  onDblClick,
  onContextMenu,
}: ListRowProps): JSX.Element {
  const classes = cx(
    "ap-lrow",
    header && "is-header",
    selected && "is-selected",
    muted && "is-muted",
    !header && tone && `ap-lrow--${tone}`,
  );
  return (
    <div
      class={classes}
      style={{ gridTemplateColumns: columns }}
      role="row"
      aria-selected={ariaSelected}
      data-row={place}
      tabIndex={tabIndex}
      onClick={onClick}
      onDblClick={onDblClick}
      onContextMenu={onContextMenu}
    >
      {cells
        .map(asCell)
        .map((cell, i) => (header ? <HeaderCell key={i} cell={cell} /> : <BodyCell key={i} cell={cell} />))}
    </div>
  );
}
