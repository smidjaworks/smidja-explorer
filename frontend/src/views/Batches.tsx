// The Batches tab (design board 52): every batch of the library folders,
// with a find, Site and When, sortable headings, and month groups while
// sorted by date. A virtual Table (board 100): only the rows on screen are
// drawn, and their pages are read from Go as they come; a row not read yet
// keeps its place, empty. A click chooses a batch; a double click or Enter
// opens it in the tab the list was opened from, Ctrl Enter in a new tab; F2
// renames its label. Each row ends with the batch's first four pictures; a
// double-click on one opens the look-only viewer over the batch's files
// (board 57).

import type { JSX } from "preact";
import type { Batch, BatchSort } from "../api";
import * as bl from "../batchlist";
import { handle, run } from "../commands";
import { formatMonthYear, formatNumber, formatShortDateTime, t } from "../i18n";
import { commandFor } from "../keymap";
import * as src from "../sources";
import { lookInBatch } from "../looks";
import { pictureProps } from "../picture";
import { batchesShown, closeBatches, openListedBatch } from "../tabs";
import {
  GridTile,
  KeyHints as Hints,
  Status,
  Table,
  type TableColumn,
  type TableGroup,
  type TableRow,
  type TableSort,
} from "../ui";
import { BatchesEmpty, BatchesTop } from "./BatchesTop";
import { BatchMenuAt, type BatchCommand } from "./BatchMenu";
import { Problem } from "./Problem";
import { ToolFailed, ToolTab } from "./ToolTab";
import { toolKeys } from "./takesKeys";

type Column = BatchSort | "pictures";

/** Date, site, files at the right, the label or where from, as board 52 draws them, each sorting; then the first pictures. */
const columns = (): TableColumn<Column>[] => [
  { key: "date", label: t("batches.col.date"), width: "150px", mono: true, sortable: true },
  { key: "site", label: t("batches.col.site"), width: "110px", sortable: true },
  { key: "files", label: t("batches.col.files"), width: "64px", align: "end", mono: true, sortable: true },
  { key: "name", label: t("batches.col.name"), width: "minmax(0, 1fr)", sortable: true },
  { key: "pictures", label: "", width: "calc(4 * var(--thumb-xs) + 3 * var(--space-1))" },
];
const PICTURE = 28; // the height of a row's small picture (board 57)

/** Opens the chosen batch: here, in a new tab, or to rename its label. */
function openChosen(how: "here" | "newTab" | "rename"): void {
  const b = bl.chosen();
  if (b) void openListedBatch(b, how);
}

/** What each key of the tab does; Enter opens in this tab (with Ctrl in a new one, which the key handler reads from the press). */
handle("batches", {
  find: () => bl.findFocus.value++,
  previous: () => bl.choose(bl.cursor.value - 1),
  next: () => bl.choose(bl.cursor.value + 1),
  open: () => openChosen("here"),
  rename: () => openChosen("rename"),
});

/** A key of the tab: Ctrl K finds, even in the find field; Up and Down choose, Enter opens, Ctrl Enter in a new tab, F2 renames. */
const onKey = toolKeys({
  close: closeBatches,
  inField: (event) => commandFor("batches", event) === "find",
  act: (event) => {
    const command = commandFor("batches", event);
    if (command === undefined) return;
    event.preventDefault();
    // Ctrl is the press's, and a command takes none: Ctrl Enter is opened here.
    if (command === "open" && event.ctrlKey) openChosen("newTab");
    else run("batches", command);
  },
});

/** The Batches tab over the browser while it is shown, or nothing. */
export function Batches(): JSX.Element | null {
  return batchesShown() ? <OpenBatches /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenBatches(): JSX.Element {
  return (
    <ToolTab name="batches" onKey={onKey}>
      <Problem />
      <LoadFailed />
      <BatchesTop />
      <section class="panel batches__panel" aria-label={t("batches.list")}>
        <BatchesBody />
        <KeyHints />
      </section>
      <ListMenu />
    </ToolTab>
  );
}

/** A read of the list that failed, with Try again (board 75). */
function LoadFailed(): JSX.Element | null {
  const failed = bl.loadFailed.error.value;
  if (!failed) return null;
  return <ToolFailed title={t("batches.failed")} error={failed} onRetry={() => void bl.load()} />;
}

/** The list, or what stands in for it: reading, no batches, nothing matching; nothing while a first read failed. */
function BatchesBody(): JSX.Element | null {
  const sum = bl.summary.value;
  if (sum === null) return bl.loadFailed.error.value ? null : <Status>{t("batches.reading")}</Status>;
  if (sum.total === 0) return <BatchesEmpty none={sum.all === 0} />;
  return <BatchTable />;
}

/** The order of the list as the header shows it; a press sorts by the column, a second turns it (batchlist.ts). */
function sortOf(): TableSort<BatchSort> {
  const q = bl.query.value;
  return { key: q.sort, dir: q.ascending ? "ascending" : "descending" };
}

/** The month heading of each place while sorted by date; none in the flat list. */
function groupsOf(runs: readonly bl.Run[]): (TableGroup | undefined)[] {
  return runs.flatMap((run) => {
    const group =
      run.startMs === undefined
        ? undefined
        : { key: run.key, title: formatMonthYear(run.startMs), count: formatNumber(run.places.length) };
    return run.places.map(() => group);
  });
}

/** The cells of a batch: its start, site, files, and its label or folder. */
const cellsOf = (b: Batch): TableRow["cells"] => [
  formatShortDateTime(b.startMs),
  src.siteName({ site: b.site, name: b.siteName }),
  formatNumber(b.files),
  b.label !== "" ? b.label : b.place,
];

/** One batch as a row, empty until its page is read. */
function drawBatch(place: number, batch: Batch | undefined, group: TableGroup | undefined): TableRow {
  const cells = batch ? [...cellsOf(batch), { text: <BatchPictures batch={batch} /> }] : ["", "", "", "", ""];
  return { key: place, cells, ...(group ? { group } : {}) };
}

/** A right click or the menu key on a row: it is chosen and its menu opens. */
function rowMenu(place: number, at: { x: number; y: number }): void {
  bl.choose(place);
  const batch = bl.rows.value.get(place);
  if (batch) bl.openMenu({ batch }, at);
}

/** Opens the batch at a place, once read. */
function openAt(place: number): void {
  const batch = bl.rows.value.get(place);
  if (batch) void openListedBatch(batch, "here");
}

/** The table of batches, a screen of rows at a time; a new query starts it again at the top. */
function BatchTable(): JSX.Element {
  const total = bl.summary.value?.total ?? 0;
  const places = Array.from({ length: total }, (_, i) => i);
  const groups = groupsOf(bl.runs.value);
  const rows = bl.rows.value;
  return (
    <Table
      key={JSON.stringify(bl.query.value)}
      aria-label={t("batches.list")}
      virtual
      columns={columns()}
      rows={places}
      draw={(place) => drawBatch(place, rows.get(place), groups[place])}
      sort={sortOf()}
      onSort={(k) => {
        if (k !== "pictures") void bl.sortBy(k);
      }}
      chosen={bl.cursor.value}
      onChoose={(place) => bl.choose(place)}
      onOpen={openAt}
      onContextMenu={(place, at) => rowMenu(place, at)}
      onRange={(first, last) => bl.want(first, last)}
    />
  );
}

export interface BatchPicturesProps {
  batch: Batch;
}

/** The batch's first pictures, 28 pixels tall. A click chooses the row; a double-click opens the look-only viewer over the batch, not the batch. */
function BatchPictures({ batch }: BatchPicturesProps): JSX.Element {
  return (
    <span class="batches__pictures" onDblClick={(e) => e.stopPropagation()}>
      {(batch.pictures ?? []).map((id) => (
        <BatchPicture key={id} id={id} onOpen={() => void lookInBatch(batch, id, src.batchName(batch))} />
      ))}
    </span>
  );
}

export interface BatchPictureProps {
  id: number;
  onOpen: () => void;
}

/** One small picture, loading until its row is read. */
function BatchPicture({ id, onOpen }: BatchPictureProps): JSX.Element {
  const row = bl.pictures.value.get(id);
  const picture = pictureProps(row);
  return (
    <GridTile
      height={PICTURE}
      state={row ? "default" : "loading"}
      title={row?.name ?? ""}
      alt={row?.name ?? ""}
      onDblClick={onOpen}
      {...picture}
    />
  );
}

/** What the keys do, under the list. */
function KeyHints(): JSX.Element {
  const items = [
    { keys: [t("key.name.up"), t("key.name.down")], text: t("batches.keys.choose") },
    { keys: [t("key.name.enter")], text: t("batches.keys.open") },
    { keys: [t("key.name.ctrl"), t("key.name.enter")], text: t("batches.keys.openTab") },
    { keys: [t("key.rename")], text: t("batches.keys.rename") },
    { keys: [t("key.name.ctrl"), t("key.name.k")], text: t("batches.keys.find") },
  ];
  return <Hints items={items} aria-label={t("batches.keys.label")} />;
}

/** What a command of a row's menu does: as the sidebar's, from this tab. */
function choose(b: Batch, command: BatchCommand): void {
  if (command === "open") void openListedBatch(b, "here");
  else if (command === "openTab") void openListedBatch(b, "newTab");
  else if (command === "rename") void openListedBatch(b, "rename");
  else void src.clearLabel(b);
}

/** The open menu of a row, or nothing. */
function ListMenu(): JSX.Element | null {
  const open = bl.menu.value;
  if (!open) return null;
  return <BatchMenuAt batch={open.batch} at={open.at} onChoose={(c) => choose(open.batch, c)} onClose={bl.closeMenu} />;
}
