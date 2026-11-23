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
export function ListRow(p: ListRowProps) {
  const classes = cx("ap-lrow", p.header && "is-header", p.selected && "is-selected", p.muted && "is-muted");
  return (
    <div
      class={classes}
      style={{ gridTemplateColumns: p.columns ?? COLUMNS }}
      role="row"
      aria-selected={p.selected ? true : undefined}
    >
      {p.cells.map(asCell).map((cell, i) => (
        <span key={i} role={p.header ? "columnheader" : "cell"} class={cell.mono ? "ap-mono" : undefined}>
          {cell.text}
        </span>
      ))}
    </div>
  );
}
