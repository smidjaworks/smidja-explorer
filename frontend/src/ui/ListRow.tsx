import type { JSX } from "preact";
import { cx } from "./cx";

export interface ListCell {
  text: string | number;
  /** Set a number in count type. */
  mono?: boolean;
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
}

const COLUMNS = "minmax(0, 3fr) minmax(0, 1fr) minmax(0, 1fr)";

const asCell = (cell: string | number | ListCell): ListCell => (typeof cell === "object" ? cell : { text: cell });

/** One row of a table. Put the rows in an element with role="table". */
export function ListRow({
  cells,
  columns = COLUMNS,
  header = false,
  selected = false,
  muted = false,
}: ListRowProps): JSX.Element {
  const classes = cx("ap-lrow", header && "is-header", selected && "is-selected", muted && "is-muted");
  return (
    <div
      class={classes}
      style={{ gridTemplateColumns: columns }}
      role="row"
      aria-selected={selected ? true : undefined}
    >
      {cells.map(asCell).map((cell, i) => (
        <span key={i} role={header ? "columnheader" : "cell"} class={cell.mono ? "ap-mono" : undefined}>
          {cell.text}
        </span>
      ))}
    </div>
  );
}
