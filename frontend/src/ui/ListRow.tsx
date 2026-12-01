import type { JSX } from "preact";
import { cx } from "./cx";

export interface ListCell {
  /** What the cell shows; a Marked marks the words a search matched. */
  text: string | number | JSX.Element;
  /** Set a number in count type. */
  mono?: boolean;
  /** In the header: the column sorts the table, and its cell is a button. The event tells whether Shift was held. */
  onClick?: (event: MouseEvent) => void;
  /** In the header: the table is in this column's order, this way round. */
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
}

export interface HeaderCellProps {
  cell: ListCell;
}

const COLUMNS = "minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr)";

const asCell = (cell: string | number | ListCell): ListCell => (typeof cell === "object" ? cell : { text: cell });

/** One column header: a button when the column sorts the table. */
function HeaderCell({ cell }: HeaderCellProps): JSX.Element {
  return (
    <span role="columnheader" aria-sort={cell.sort} class={cell.mono ? "ap-mono" : undefined}>
      {cell.onClick ? (
        <button type="button" class="ap-lrow__sort" onClick={cell.onClick}>
          {cell.text}
        </button>
      ) : (
        cell.text
      )}
    </span>
  );
}

/** One row of a table. Put the rows in an element with role="table". */
export function ListRow({
  cells,
  columns = COLUMNS,
  header = false,
  selected = false,
  muted = false,
  tone,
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
      aria-selected={selected ? true : undefined}
    >
      {cells.map(asCell).map((cell, i) =>
        header ? (
          <HeaderCell key={i} cell={cell} />
        ) : (
          <span
            key={i}
            role="cell"
            class={cx(cell.mono && "ap-mono", cell.tone && `ap-lrow__cell--${cell.tone}`) || undefined}
          >
            {cell.text}
          </span>
        ),
      )}
    </div>
  );
}
