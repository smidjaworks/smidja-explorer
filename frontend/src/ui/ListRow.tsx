import type { JSX } from "preact";
import { cx } from "./cx";
import { useDrop, type DropProps } from "./drop";
import { Icon } from "./Icon";

export interface ListCell {
  /** What the cell shows; a Marked marks the words a search matched. */
  text: string | number | JSX.Element;
  /** Set a number in count type. */
  mono?: boolean;
  /** "end" sets a number at the right edge of its column, its header too. */
  align?: "start" | "end";
  /**
   * In the header: the column sorts the table, and its cell is a button. The event tells whether Shift was held. In a
   * body row: the cell's words are a press of their own, such as a count that opens Review on that tag; its clicks
   * and keys stay in it.
   */
  onClick?: (event: MouseEvent) => void;
  /** In a body row with onClick: names the press, as its accessible name and tooltip. */
  pressLabel?: string;
  /** In the header: the table is in this column's order, this way round: the strong weight and an arrow. */
  sort?: "ascending" | "descending";
  /** Its words in the tone's colour: a state said in a word, such as Done or Failed. */
  tone?: "ok" | "warn" | "danger";
  /** In a row of two lines: the words run onto the second line, cut with … after it (a description), in the row's colour. */
  lines?: 2;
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
  /** Cells whose words are sentences wrap onto more lines and the row grows, its cells set at the top. Not on the header. */
  wrap?: boolean;
  /**
   * 2: a row of two lines, the `row-tall` token high: a cell with `lines: 2` runs onto the second line, a picture two
   * `thumb-xs` tall fits beside the name, the other cells keep one line; the chosen row keeps the name's weight. Not on
   * the header.
   */
  lines?: 1 | 2;
  /** In a virtual Table: the row's place among all the rows and the header, from 1 (aria-rowindex). */
  rowIndex?: number;
  /** In a Table that chooses rows: whether this row is the one chosen, said as aria-selected. Default: `selected` when set. */
  "aria-selected"?: boolean;
  /** The id of what describes the row's state to a screen reader, such as cut. */
  "aria-describedby"?: string | undefined;
  /** In a Table that is a grid (it chooses or opens rows): the cells are grid cells. */
  grid?: boolean;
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
  /** Makes a body row a drop target, edge inside: the tag manager's rows take files dropped on a tag (board 104). */
  drop?: DropProps;
}

export interface HeaderCellProps {
  cell: ListCell;
}

export interface BodyCellProps {
  cell: ListCell;
  /** The row is in a grid: the cell is a `gridcell`. */
  grid: boolean;
  /** The row is two lines tall: a cell with `lines: 2` runs onto the second. */
  two: boolean;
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

/** One column header: a button when the column sorts the table; its whole text the tooltip, for a header cut short. */
function HeaderCell({ cell }: HeaderCellProps): JSX.Element {
  const label = headLabel(cell);
  return (
    <span
      role="columnheader"
      aria-sort={cell.sort}
      class={cx(cell.mono && "ap-mono", cell.align === "end" && "is-end") || undefined}
      title={typeof cell.text === "string" && cell.text !== "" ? cell.text : undefined}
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

/** Stops an event at a cell's press, so the row under it is not chosen or opened. */
const keep = (event: Event): void => event.stopPropagation();

/** Enter and Space on a cell's press press it and go no further. */
const keepPress = (event: KeyboardEvent): void => {
  if (event.key === "Enter" || event.key === " ") event.stopPropagation();
};

export interface CellPressProps {
  cell: ListCell;
  onClick: (event: MouseEvent) => void;
}

/** A cell's words as a press of their own. */
function CellPress({ cell, onClick }: CellPressProps): JSX.Element {
  return (
    <button
      type="button"
      class="ap-lrow__press"
      aria-label={cell.pressLabel}
      title={cell.pressLabel}
      onClick={(e) => {
        keep(e);
        onClick(e);
      }}
      onDblClick={keep}
      onKeyDown={keepPress}
    >
      {cell.text}
    </button>
  );
}

/** One cell of a row that is not the header. */
function BodyCell({ cell, grid, two }: BodyCellProps): JSX.Element {
  const classes = cx(
    cell.mono && "ap-mono",
    cell.tone && `ap-lrow__cell--${cell.tone}`,
    two && cell.lines === 2 && "ap-lrow__cell--two",
    cell.align === "end" && "is-end",
  );
  return (
    <span role={grid ? "gridcell" : "cell"} class={classes || undefined}>
      {cell.onClick ? <CellPress cell={cell} onClick={cell.onClick} /> : cell.text}
    </span>
  );
}

/** What a row's look follows. */
interface RowLook {
  header: boolean;
  selected: boolean;
  muted: boolean;
  tone: ListRowProps["tone"] | undefined;
  wrap: boolean;
  two: boolean;
}

/** The classes of a row's look: the header, chosen, muted, its tone's bar, its cells that wrap, two lines tall. */
const rowClasses = ({ header, selected, muted, tone, wrap, two }: RowLook): string =>
  cx(
    "ap-lrow",
    header && "is-header",
    selected && "is-selected",
    muted && "is-muted",
    !header && tone && `ap-lrow--${tone}`,
    !header && wrap && "ap-lrow--wrap",
    !header && two && "ap-lrow--two",
  );

/** One row of a table. Rows with columns go in a Table; a ListRow alone is for one row in a panel. */
export function ListRow({
  cells,
  columns = COLUMNS,
  header = false,
  selected = false,
  muted = false,
  tone,
  wrap = false,
  lines = 1,
  rowIndex,
  "aria-selected": ariaSelected = selected ? true : undefined,
  "aria-describedby": describedBy,
  grid = false,
  place,
  tabIndex,
  onClick,
  onDblClick,
  onContextMenu,
  drop,
}: ListRowProps): JSX.Element {
  const dropping = useDrop<HTMLDivElement>(header ? undefined : drop);
  const two = lines === 2 && !header;
  const classes = cx(rowClasses({ header, selected, muted, tone, wrap, two }), dropping.classes);
  return (
    <div
      {...dropping.attributes}
      {...dropping.handlers}
      ref={dropping.ref}
      class={classes}
      style={{ gridTemplateColumns: columns }}
      role="row"
      aria-selected={ariaSelected}
      aria-describedby={describedBy}
      aria-rowindex={rowIndex}
      data-row={place}
      tabIndex={tabIndex}
      onClick={onClick}
      onDblClick={onDblClick}
      onContextMenu={onContextMenu}
    >
      {cells
        .map(asCell)
        .map((cell, i) =>
          header ? <HeaderCell key={i} cell={cell} /> : <BodyCell key={i} cell={cell} grid={grid} two={two} />,
        )}
    </div>
  );
}
