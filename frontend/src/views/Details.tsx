// The details view (design board 12): one row per entry with its name, size,
// kind and when it changed. A click on a column header sorts by it.

import type { JSX } from "preact";
import type { DirNode, FileRow, SortKey } from "../api";
import { formatDateTime, formatSize, t, type MessageKey } from "../i18n";
import * as s from "../state";
import { ListRow, type GridSection, type ListCell } from "../ui";
import { kindText } from "./kind";
import { twoSections, type CellProps, type Item } from "./sections";

/** Name, size, kind, changed. The header and every row share them. */
const COLUMNS = "minmax(0, 1fr) 90px 150px 170px";
const ROW = 32 + 2; // the `row` token and the space under it

type HeadKey = Extract<MessageKey, `details.${string}`>;

export function detailsSections(dirs: readonly DirNode[], files: readonly number[]): GridSection<Item>[] {
  return twoSections(dirs, files, { cellWidth: Infinity, rowHeight: ROW });
}

/** A header cell. With a sort key it is a button, and it shows the direction while the list is in its order. */
function headCell(label: HeadKey, key?: SortKey): ListCell {
  const name = t(label);
  if (key === undefined) return { text: name };
  const onClick = (): void => s.setSort(key);
  if (key !== s.sort.value) return { text: name, onClick };
  const up = s.ascending.value;
  return {
    text: t(up ? "sort.ascending" : "sort.descending", { name }),
    sort: up ? "ascending" : "descending",
    onClick,
  };
}

/** The header of the table. Name, size and changed sort; kind has no order to sort by. */
export function DetailsHead(): JSX.Element {
  const cells = [
    headCell("details.name", "name"),
    headCell("details.size", "size"),
    headCell("details.kind"),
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
    { text: time(r.modifiedMs) },
  ];
}

function folderCells(d: DirNode): ListCell[] {
  return [{ text: d.name }, { text: "" }, { text: t("kind.folder") }, { text: time(d.modifiedMs) }];
}

/** One entry as a row of the table. A file whose row has not arrived yet is an empty row. */
export function DetailsRow({ item, selected }: CellProps): JSX.Element {
  if (typeof item !== "number") return <ListRow columns={COLUMNS} selected={selected} cells={folderCells(item)} />;
  const r = s.row(item);
  if (!r) return <ListRow columns={COLUMNS} selected={selected} muted cells={["", "", "", ""]} />;
  return <ListRow columns={COLUMNS} selected={selected} cells={fileCells(r)} />;
}
