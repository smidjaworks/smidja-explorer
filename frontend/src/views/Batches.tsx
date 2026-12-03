// The Batches tab (design board 52): every batch of the library folders,
// with a find, Site and When, sortable headings, and month groups while
// sorted by date. Only the rows on screen are drawn, and their pages are
// read from Go as they come; a row not read yet keeps its place, empty. A
// click or Enter opens a batch in the tab the list was opened from, Ctrl
// with either in a new tab; F2 renames its label. Each row ends with the
// batch's first four pictures; a double-click on one opens the look-only
// viewer over the batch's files (board 57). The header and the rows are the
// Table's (board 68); the window of rows stays this list's own.

import type { JSX } from "preact";
import type { Batch, BatchSort } from "../api";
import * as bl from "../batchlist";
import { formatMonthYear, formatNumber, formatShortDateTime, t } from "../i18n";
import { batchesCommandFor, type BatchesCommand } from "../keymap";
import * as src from "../sources";
import { lookInBatch } from "../looks";
import { pictureProps } from "../picture";
import { batchesShown, closeBatches, openListedBatch } from "../tabs";
import {
  Badge,
  GridTile,
  pointOf,
  Heading,
  ListRow,
  Status,
  TableHead,
  VirtualGrid,
  tableCells,
  tableTracks,
  type DrawnRange,
  type GridSection,
  type TableColumn,
  type TableRow,
  type TableSort,
} from "../ui";
import { cx } from "../ui/cx";
import { BatchesEmpty, BatchesTop } from "./BatchesTop";
import { BatchMenuAt, type BatchCommand } from "./BatchMenu";
import { GROUP_HEADING } from "./DateHeader";
import { Problem } from "./Problem";
import { ToolFailed, ToolTab } from "./ToolTab";
import { toolKeys } from "./takesKeys";

/** Date, site, files at the right, and the label or where from, as board 52 draws them; each sorts. */
const columns = (): TableColumn<BatchSort>[] => [
  { key: "date", label: t("batches.col.date"), width: "150px", mono: true, sortable: true },
  { key: "site", label: t("batches.col.site"), width: "110px", sortable: true },
  { key: "files", label: t("batches.col.files"), width: "64px", align: "end", mono: true, sortable: true },
  { key: "name", label: t("batches.col.name"), width: "minmax(0, 1fr)", sortable: true },
];
const ROW = 32 + 2; // the `row` token and the space under it
const PICTURE = 28; // the height of a row's small picture (board 57)

/** Opens the chosen batch: here, in a new tab, or to rename its label. */
function openChosen(how: "here" | "newTab" | "rename"): void {
  const b = bl.chosen();
  if (b) void openListedBatch(b, how);
}

/** What each key of the tab does; Enter with Ctrl opens in a new tab. */
const commands: Readonly<Record<BatchesCommand, (event: KeyboardEvent) => void>> = {
  find: () => bl.findFocus.value++,
  previous: () => bl.choose(bl.cursor.value - 1),
  next: () => bl.choose(bl.cursor.value + 1),
  open: (event) => openChosen(event.ctrlKey ? "newTab" : "here"),
  rename: () => openChosen("rename"),
};

/** A key of the tab: Ctrl K finds, even in the find field; Up and Down choose, Enter opens, Ctrl Enter in a new tab, F2 renames. */
const onKey = toolKeys({
  close: closeBatches,
  inField: (event) => batchesCommandFor(event) === "find",
  act: (event) => {
    const command = batchesCommandFor(event);
    if (command === undefined) return;
    event.preventDefault();
    commands[command](event);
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

/** The sections of the grid: a month each under its heading, or one flat run. */
function sectionsOf(runs: readonly bl.Run[]): GridSection<number>[] {
  return runs.map((run) => ({
    key: run.key,
    items: run.places,
    cellWidth: Infinity,
    rowHeight: ROW,
    heading:
      run.startMs === undefined ? undefined : (
        <Heading level={4} title={formatMonthYear(run.startMs)} count={formatNumber(run.places.length)} sticky />
      ),
    headingHeight: GROUP_HEADING,
    sticky: true,
  }));
}

/** The pages of the rows drawn are read when they were not. */
function wantDrawn(sections: readonly GridSection<number>[], drawn: readonly DrawnRange[]): void {
  for (const d of drawn) {
    const items = sections.find((s) => s.key === d.section)?.items;
    const first = items?.[d.start];
    const last = items?.[d.end - 1];
    if (first !== undefined && last !== undefined) bl.want(first, last + 1);
  }
}

/** The table of batches, a screen of rows at a time. */
function BatchTable(): JSX.Element {
  const sections = sectionsOf(bl.runs.value);
  const rows = bl.rows.value;
  const cursor = bl.cursor.value;
  const cols = columns();
  return (
    <div class="files grid-fill files--details batches__table" role="table" aria-label={t("batches.list")}>
      <div class="details-head" role="rowgroup">
        <TableHead columns={cols} sort={sortOf()} onSort={(k) => void bl.sortBy(k)} />
      </div>
      <VirtualGrid
        sections={sections}
        listKey={JSON.stringify(bl.query.value)}
        itemKey={(place) => place}
        renderItem={(place) => (
          <BatchLine place={place} batch={rows.get(place)} chosen={place === cursor} columns={cols} />
        )}
        cursor={cursor}
        onMove={(index) => bl.choose(index)}
        onRange={(drawn) => wantDrawn(sections, drawn)}
        role="rowgroup"
      />
    </div>
  );
}

export interface BatchLineProps {
  place: number;
  /** Undefined until its page is read. */
  batch: Batch | undefined;
  chosen: boolean;
  columns: readonly TableColumn<BatchSort>[];
}

/** The cells of a batch: its start, site, files, and its label or folder. */
const cellsOf = (b: Batch): TableRow["cells"] => [
  formatShortDateTime(b.startMs),
  src.siteName({ site: b.site, name: b.siteName }),
  formatNumber(b.files),
  b.label !== "" ? b.label : b.place,
];

/** One row: a click opens the batch, Ctrl with it in a new tab; a right click opens its menu; its small pictures at the end. Empty until read. */
function BatchLine({ place, batch, chosen, columns: cols }: BatchLineProps): JSX.Element {
  const tracks = tableTracks(cols);
  if (!batch) return <ListRow columns={tracks} cells={["", "", "", ""]} />;
  const onClick = (e: MouseEvent): void => {
    bl.choose(place);
    void openListedBatch(batch, e.ctrlKey ? "newTab" : "here");
  };
  const onContextMenu = (e: MouseEvent): void => {
    e.preventDefault();
    bl.choose(place);
    bl.openMenu({ batch }, pointOf(e));
  };
  return (
    <div
      class={cx("batches__row", chosen && "is-chosen")}
      title={src.batchTitle(batch)}
      aria-label={src.batchName(batch)}
      onClick={onClick}
      onContextMenu={onContextMenu}
    >
      <span class="batches__cells">
        <ListRow columns={tracks} cells={tableCells(cellsOf(batch), cols)} selected={chosen} />
      </span>
      <BatchPictures place={place} batch={batch} />
    </div>
  );
}

export interface BatchPicturesProps {
  place: number;
  batch: Batch;
}

/** The batch's first pictures, 28 pixels tall. A click chooses the row and stays; a double-click opens the look-only viewer over the batch. */
function BatchPictures({ place, batch }: BatchPicturesProps): JSX.Element {
  const onClick = (e: MouseEvent): void => {
    e.stopPropagation();
    bl.choose(place);
  };
  return (
    <span class="batches__pictures" onClick={onClick}>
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
  return (
    <div class="batches__keys">
      <span>
        <Badge variant="key">{t("batches.key.up")}</Badge> <Badge variant="key">{t("batches.key.down")}</Badge>{" "}
        {t("batches.keys.choose")}
      </span>
      <span>
        <Badge variant="key">{t("key.open")}</Badge> {t("batches.keys.open")}
      </span>
      <span>
        <Badge variant="key">{t("batches.key.openTab")}</Badge> {t("batches.keys.openTab")}
      </span>
      <span>
        <Badge variant="key">{t("key.rename")}</Badge> {t("batches.keys.rename")}
      </span>
      <span>
        <Badge variant="key">{t("key.filter")}</Badge> {t("batches.keys.find")}
      </span>
    </div>
  );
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
