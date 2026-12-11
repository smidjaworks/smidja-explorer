// The details view (design boards 12 and 26): one row per entry with its
// name, pixels (board 114), size, kind, tags and when it changed. A click on a column header sorts by
// it alone; Shift and a click adds it as the next key (ADR 0035). While words
// are searched, two columns say where each file matched (board 37); while a
// sentence is, its best estimate, each source's, and the description's
// sentence that fits it (board 86); while a person is found by face, how
// each file was found and the face's score (board 159).

import type { JSX } from "preact";
import { renameNext } from "../actions";
import type { DirNode, FileRow, FitSource, SortKey } from "../api";
import { compareText, formatDateTime, formatList, formatPercent, formatSize, t, type MessageKey } from "../i18n";
import * as ord from "../order";
import { bothSources, excerptLine, fieldName, fittingOf, matchKnown, matchOf } from "../searching";
import * as person from "../personsearch";
import * as s from "../state";
import * as rows from "../rows";
import * as sorting from "../sorting";
import * as tagging from "../tagging";
import { densityOf, ListRow, Marked, type GridSection, type ListCell } from "../ui";
import { shownSize } from "../sizes";
import { kindText } from "./kind";
import { NameField } from "./NameField";
import { CUT_NOTE, isCutItem, twoSections, type CellProps, type Files, type Item } from "./sections";
import { shownTagName } from "../shipped";

/** Name, pixels, size, kind, tags, changed. The header and every row share them. */
const PLAIN = "minmax(0, 2fr) 132px 90px 150px minmax(0, 1fr) 170px";
/** The same, then where a search matched: the field, and the excerpt. */
const SEARCHED = "minmax(0, 2fr) 132px 90px 150px minmax(0, 1fr) 170px 100px minmax(0, 2fr)";
/** The same, then a sentence's estimates: the best, by the picture, by the description, and the description's sentence that fits (board 86). */
const BY_SENTENCE = "minmax(0, 2fr) 132px 90px 150px minmax(0, 1fr) 170px 96px 112px 136px minmax(0, 2.4fr)";

/** The same, then how a person was found: Found by, and the face's score (board 159). */
const BY_PERSON = "minmax(0, 2fr) 132px 90px 150px minmax(0, 1fr) 170px 120px 72px";

/** Words are searched: the two columns of where each file matched are shown. */
const whereShown = (): boolean => s.searched.value.search.words;
/** A sentence is searched by both sources without words: the columns of its estimates are shown. */
const fitShown = (): boolean => !whereShown() && bothSources(s.searched.value.search);
/** A person is found by face, without words or a sentence's sources: the columns of how each file was found are shown. */
const personShown = (): boolean =>
  !whereShown() && !fitShown() && person.facePerson(s.searched.value.search) !== undefined;
function columns(): string {
  if (whereShown()) return SEARCHED;
  if (fitShown()) return BY_SENTENCE;
  return personShown() ? BY_PERSON : PLAIN;
}
/** A row: the `row` token in the density shown (board 154) and the space under it. */
const rowOf = (): number => densityOf("row") + 2;

type HeadKey = Extract<MessageKey, `details.${string}`>;

export function detailsSections(dirs: readonly DirNode[], files: Files): GridSection<Item>[] {
  return twoSections(dirs, files, { cellWidth: Infinity, rowHeight: rowOf() }, true);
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
  const onClick = (event: MouseEvent): void => (event.shiftKey ? sorting.thenSort(key) : sorting.setSort(key));
  const order = sorting.order.value;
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
    headCell("details.pixels", "pixels"),
    headCell("details.size", "size"),
    headCell("details.kind", "kind"),
    headCell("details.tags"),
    headCell("details.changed", "modified"),
    ...(whereShown() ? [{ text: t("search.column.foundIn") }, { text: t("search.column.where") }] : []),
    ...(fitShown() ? fitHeads() : []),
    ...(personShown() ? [{ text: t("person.column.foundBy") }, { text: t("person.column.score") }] : []),
  ];
  return (
    <div class="details-head" role="rowgroup">
      <ListRow header columns={columns()} cells={cells} />
    </div>
  );
}

const time = (ms: number): string => (ms > 0 ? formatDateTime(ms) : "");

function fileCells(r: FileRow): ListCell[] {
  return [
    { text: r.name },
    { text: pixelsText(r), mono: true },
    { text: formatSize(r.size), mono: true },
    { text: kindText(r) },
    { text: tagNames(r) },
    { text: time(r.modifiedMs) },
    ...whereCells(r.id),
    ...fitCells(r.id),
    ...personCells(r.id),
  ];
}

/** How the person searched found a file, and the face's score; none while no person is found by face. */
function personCells(id: number): ListCell[] {
  if (!personShown()) return [];
  const match = person.personMatchOf(id);
  if (!match) return [{ text: "" }, { text: "" }];
  return [{ text: person.foundByText(match) }, { text: person.scoreText(match), mono: true, align: "end" }];
}

/** The heads of a sentence's columns (board 86). */
const fitHeads = (): ListCell[] => [
  { text: t("search.column.best") },
  { text: t("search.by.image") },
  { text: t("search.by.caption") },
  { text: t("search.column.fromDescription") },
];

/** A source's estimate of a file, or a dash when it did not find it among its best. */
function byCell(id: number, source: FitSource): ListCell {
  const fit = s.searched.value.fitBy.get(id)?.find((f) => f.source === source);
  return { text: fit ? formatPercent(fit.estimate) : t("search.fit.none"), mono: true };
}

/** The description's sentence that fits the sentence searched, its words marked; "Not described yet" for a file with none. */
function fittingCell(id: number): ListCell {
  const match = fittingOf(id);
  if (match) {
    const line = excerptLine(match);
    return { text: <Marked text={line.text} marks={line.marks} /> };
  }
  return { text: matchKnown(id) ? t("search.fit.notDescribed") : "" };
}

/** A sentence's estimates of a file and the fitting sentence of its description; none while no sentence is searched. */
function fitCells(id: number): ListCell[] {
  if (!fitShown()) return [];
  const best = s.searched.value.fit.get(id);
  return [
    { text: best === undefined ? "" : formatPercent(best), mono: true },
    byCell(id, "image"),
    byCell(id, "caption"),
    fittingCell(id),
  ];
}

/** Where a file matched the words searched: the field and the excerpt, its words marked; none while not searched. */
function whereCells(id: number): ListCell[] {
  if (!whereShown()) return [];
  const match = matchOf(id);
  if (!match) return [{ text: "" }, { text: "" }];
  const line = excerptLine(match);
  return [{ text: fieldName(match.field) }, { text: <Marked text={line.text} marks={line.marks} /> }];
}

/** The empty cells of the columns a row has nothing for. */
const blanks = (): ListCell[] => {
  const count = whereShown() || personShown() ? 2 : fitShown() ? 4 : 0;
  return Array.from({ length: count }, () => ({ text: "" }));
};

/** The names of the owner's tags on a file as the app shows them (a shipped medium in the app's language), A to Z. */
export function tagNames(r: FileRow): string {
  const names = (r.tags ?? [])
    .map((id) => {
      const tag = tagging.tagById(id);
      return tag ? shownTagName(tag) : "";
    })
    .filter((n) => n !== "");
  return t("tags.list", { names: formatList(names.sort(compareText)) });
}

/** A file's size in pixels as shown, width first; empty while not known (board 114). */
function pixelsText(r: FileRow): string {
  const shown = shownSize(r);
  return shown ? t("size.tile", { width: shown.width, height: shown.height }) : "";
}

function folderCells(d: DirNode): ListCell[] {
  return [
    { text: d.name },
    { text: "" },
    { text: "" },
    { text: t("kind.folder") },
    { text: "" },
    { text: time(d.modifiedMs) },
    ...blanks(),
  ];
}

/**
 * One entry as a row of the table. A file whose row has not arrived yet is
 * an empty row. While it is renamed the name field stands in its first cell,
 * as board 15 draws it.
 */
export function DetailsRow({ item, selected, editing, cut = false, gone = false }: CellProps): JSX.Element {
  const r = typeof item === "number" ? rows.row(item) : undefined;
  if (typeof item === "number" && !r) {
    return (
      <ListRow
        grid
        columns={columns()}
        selected={selected}
        aria-selected={selected}
        muted
        cells={["", "", "", "", "", "", ...blanks()]}
      />
    );
  }
  const cells = r ? fileCells(r) : typeof item === "number" ? [] : folderCells(item);
  if (editing) return <ListRow grid columns={columns()} selected cells={renamingCells(cells)} />;
  return (
    <ListRow
      grid
      columns={columns()}
      selected={selected}
      aria-selected={selected}
      aria-describedby={isCutItem(item) ? CUT_NOTE : undefined}
      muted={cut || gone}
      cells={cells}
    />
  );
}

/** The cells of the row being renamed: the name field in its name cell (board 15), the rest as they are. */
function renamingCells(cells: readonly ListCell[]): ListCell[] {
  return [{ text: <NameField ground="panel" onTab={renameNext} /> }, ...cells.slice(1)];
}
