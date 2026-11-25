// The details view (design boards 12 and 26): one row per entry with its
// name, size, kind, tags and when it changed. A click on a column header sorts by
// it alone; Shift and a click adds it as the next key (ADR 0035).

import type { JSX } from "preact";
import { renameNext } from "../actions";
import type { DirNode, FileRow, SortKey } from "../api";
import { formatDateTime, formatSize, t, type MessageKey } from "../i18n";
import * as ord from "../order";
import * as s from "../state";
import * as tagging from "../tagging";
import { ListRow, type GridSection, type ListCell } from "../ui";
import { kindText } from "./kind";
import { NameField } from "./NameField";
import { twoSections, type CellProps, type Files, type Item } from "./sections";

/** Name, size, kind, changed. The header and every row share them. */
const COLUMNS = "minmax(0, 2fr) 90px 150px minmax(0, 1fr) 170px";
const ROW = 32 + 2; // the `row` token and the space under it

type HeadKey = Extract<MessageKey, `details.${string}`>;

export function detailsSections(dirs: readonly DirNode[], files: Files): GridSection<Item>[] {
  return twoSections(dirs, files, { cellWidth: Infinity, rowHeight: ROW }, true);
}

/** What a header cell says: its name, with its place among several keys and its arrow while the list is in its order. */
function headText(name: string, at: number, up: boolean, several: boolean): string {
  if (several) return t(up ? "sort.ascendingAt" : "sort.descendingAt", { name, place: at });
  return t(up ? "sort.ascending" : "sort.descending", { name });
}

/** A header cell: a button that sorts by its column, showing where the column is in the order. */
function headCell(label: HeadKey, key?: SortKey): ListCell {
  const name = t(label);
  if (key === undefined) return { text: name };
  const onClick = (event: MouseEvent): void => (event.shiftKey ? s.thenSort(key) : s.setSort(key));
  const order = s.order.value;
  const at = ord.place(order, key);
  if (!at) return { text: name, onClick };
  return {
    text: headText(name, at.at, at.ascending, order.length > 1),
    sort: at.ascending ? "ascending" : "descending",
    onClick,
  };
}

/** The header of the table. Every column but the tags sorts. */
export function DetailsHead(): JSX.Element {
  const cells = [
    headCell("details.name", "name"),
    headCell("details.size", "size"),
    headCell("details.kind", "kind"),
    headCell("details.tags"),
    headCell("details.changed", "modified"),
  ];
  return (
    <div class="details-head" role="rowgroup">
      <ListRow header columns={COLUMNS} cells={cells} />
    </div>
  );
}

const time = (ms: number): string => (ms > 0 ? formatDateTime(ms) : "");

function fileCells(r: FileRow): ListCell[] {
  return [
    { text: r.name },
    { text: formatSize(r.size), mono: true },
    { text: kindText(r) },
    { text: tagNames(r) },
    { text: time(r.modifiedMs) },
  ];
}

/** The names of the owner's tags on a file, A to Z. */
function tagNames(r: FileRow): string {
  const names = (r.tags ?? []).map((id) => tagging.tagById(id)?.name ?? "").filter((n) => n !== "");
  return t("tags.list", { names: names.sort((a, b) => a.localeCompare(b)).join(", ") });
}

function folderCells(d: DirNode): ListCell[] {
  return [{ text: d.name }, { text: "" }, { text: t("kind.folder") }, { text: "" }, { text: time(d.modifiedMs) }];
}

/**
 * One entry as a row of the table. A file whose row has not arrived yet is
 * an empty row. While it is renamed the name field stands in its first cell,
 * as board 15 draws it.
 */
export function DetailsRow({ item, selected, editing, cut = false }: CellProps): JSX.Element {
  const r = typeof item === "number" ? s.row(item) : undefined;
  if (typeof item === "number" && !r) {
    return <ListRow columns={COLUMNS} selected={selected} muted cells={["", "", "", "", ""]} />;
  }
  const cells = r ? fileCells(r) : typeof item === "number" ? [] : folderCells(item);
  if (editing) return <RenamingRow cells={cells} />;
  return <ListRow columns={COLUMNS} selected={selected} muted={cut} cells={cells} />;
}

export interface RenamingRowProps {
  cells: readonly ListCell[];
}

/** A row with the name field in place of its name, laid out as the table's rows are. */
function RenamingRow({ cells }: RenamingRowProps): JSX.Element {
  return (
    <div class="ap-lrow is-selected details-renaming" style={{ gridTemplateColumns: COLUMNS }} role="row">
      <span role="cell">
        <NameField ground="panel" onTab={renameNext} />
      </span>
      {cells.slice(1).map((cell, i) => (
        <span key={i} role="cell" class={cell.mono ? "ap-mono" : undefined}>
          {cell.text}
        </span>
      ))}
    </div>
  );
}
