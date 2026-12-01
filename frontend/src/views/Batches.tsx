// The Batches tab (design board 52): every batch of the library folders,
// with a find, Site and When, sortable headings, and month groups while
// sorted by date. Only the rows on screen are drawn, and their pages are
// read from Go as they come; a row not read yet keeps its place, empty. A
// click or Enter opens a batch in the tab the list was opened from, Ctrl
// with either in a new tab; F2 renames its label.

import type { JSX } from "preact";
import type { Batch, BatchSort } from "../api";
import * as bl from "../batchlist";
import { formatMonthYear, formatNumber, formatShortDateTime, t } from "../i18n";
import { isTyping } from "../keymap";
import * as src from "../sources";
import { batchesShown, closeBatches, openListedBatch } from "../tabs";
import {
  Badge,
  GroupHeader,
  ListRow,
  Status,
  VirtualGrid,
  type DrawnRange,
  type GridSection,
  type ListCell,
} from "../ui";
import { BatchesEmpty, BatchesTop } from "./BatchesTop";
import { BatchMenuAt, type BatchCommand } from "./BatchMenu";
import { GROUP_HEADING } from "./DateHeader";
import { Problem } from "./Problem";
import { escapeCloses, useTakesKeys } from "./takesKeys";

/** Date, site, files, and the label or where from, as board 52 draws them. */
const COLUMNS = "150px 110px 64px minmax(0, 1fr)";
const ROW = 32 + 2; // the `row` token and the space under it

/** Escape goes back. */
const escape = escapeCloses(closeBatches);

/** Opens the chosen batch: here, in a new tab, or to rename its label. */
function openChosen(how: "here" | "newTab" | "rename"): void {
  const b = bl.chosen();
  if (b) void openListedBatch(b, how);
}

/** A key of the tab: Ctrl K finds, Up and Down choose, Enter opens, Ctrl Enter in a new tab, F2 renames. */
function onKey(event: KeyboardEvent): void {
  escape(event);
  if (event.defaultPrevented) return;
  if (event.ctrlKey && event.key.toLowerCase() === "k") bl.findFocus.value++;
  else if (isTyping(event.target)) return;
  else if (event.key === "ArrowDown" || event.key === "ArrowUp")
    bl.choose(bl.cursor.value + (event.key === "ArrowDown" ? 1 : -1));
  else if (event.key === "Enter") openChosen(event.ctrlKey ? "newTab" : "here");
  else if (event.key === "F2") openChosen("rename");
  else return;
  event.preventDefault();
}

/** The Batches tab over the browser while it is shown, or nothing. */
export function Batches(): JSX.Element | null {
  return batchesShown() ? <OpenBatches /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenBatches(): JSX.Element {
  const root = useTakesKeys(onKey);
  return (
    <div class="tagman batches" ref={root} tabIndex={-1}>
      <Problem />
      <BatchesTop />
      <section class="panel batches__panel" aria-label={t("batches.list")}>
        <BatchesBody />
        <KeyHints />
      </section>
      <ListMenu />
    </div>
  );
}

/** The list, or what stands in for it: reading, no batches, nothing matching. */
function BatchesBody(): JSX.Element {
  const sum = bl.summary.value;
  if (sum === null) return <Status>{t("batches.reading")}</Status>;
  if (sum.total === 0) return <BatchesEmpty none={sum.all === 0} />;
  return <BatchTable />;
}

/** The headings: a press sorts by the column, a second turns the order. */
function headCells(): ListCell[] {
  const q = bl.query.value;
  const head = (sort: BatchSort, text: string): ListCell => {
    const cell: ListCell = { text, mono: sort === "files", onClick: () => void bl.sortBy(sort) };
    return q.sort === sort ? { ...cell, sort: q.ascending ? "ascending" : "descending" } : cell;
  };
  return [
    head("date", t("batches.col.date")),
    head("site", t("batches.col.site")),
    head("files", t("batches.col.files")),
    head("name", t("batches.col.name")),
  ];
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
        <GroupHeader name={formatMonthYear(run.startMs)} count={formatNumber(run.places.length)} sticky />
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
  return (
    <div class="files files--details batches__table" role="table" aria-label={t("batches.list")}>
      <div class="details-head" role="rowgroup">
        <ListRow header columns={COLUMNS} cells={headCells()} />
      </div>
      <VirtualGrid
        sections={sections}
        listKey={JSON.stringify(bl.query.value)}
        itemKey={(place) => place}
        renderItem={(place) => <BatchLine place={place} batch={rows.get(place)} chosen={place === cursor} />}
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
}

/** The cells of a batch: its start, site, files, and its label or folder. */
const cellsOf = (b: Batch): ListCell[] => [
  { text: formatShortDateTime(b.startMs), mono: true },
  { text: src.siteName({ site: b.site, name: b.siteName }) },
  { text: formatNumber(b.files), mono: true },
  { text: b.label !== "" ? b.label : b.place },
];

/** One row: a click opens the batch, Ctrl with it in a new tab; a right click opens its menu. Empty until read. */
function BatchLine({ place, batch, chosen }: BatchLineProps): JSX.Element {
  if (!batch) return <ListRow columns={COLUMNS} cells={["", "", "", ""]} />;
  const onClick = (e: MouseEvent): void => {
    bl.choose(place);
    void openListedBatch(batch, e.ctrlKey ? "newTab" : "here");
  };
  const onContextMenu = (e: MouseEvent): void => {
    e.preventDefault();
    bl.choose(place);
    bl.openMenu(batch, { x: e.clientX, y: e.clientY });
  };
  return (
    <div
      class="batches__row"
      title={src.batchTitle(batch)}
      aria-label={src.batchName(batch)}
      onClick={onClick}
      onContextMenu={onContextMenu}
    >
      <ListRow columns={COLUMNS} cells={cellsOf(batch)} selected={chosen} muted={batch.site === ""} />
    </div>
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
