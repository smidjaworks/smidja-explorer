// The File log tab (design board 62, ADR 0050 §11): every change the app
// made to the owner's files, newest first, read back from the log a page
// at a time for a day or a range of days, with filters, the days'
// summary, and the chosen entry at the right. Only the rows on screen are
// drawn: the header and the rows are the Table's (board 68), the window
// stays this list's own. Up and Down choose a row; Escape goes back. The
// only markup written here is layout.

import type { JSX } from "preact";
import type { FileLogEntry } from "../api";
import * as fv from "../filelogview";
import { t } from "../i18n";
import { fileLogCommandFor } from "../keymap";
import { closeFileLog, fileLogShown } from "../tabs";
import {
  Button,
  EmptyState,
  ListRow,
  Progress,
  TableHead,
  VirtualGrid,
  tableCells,
  tableTracks,
  type GridSection,
  type TableColumn,
} from "../ui";
import { FileLogChosen } from "./FileLogChosen";
import { FileLogTop } from "./FileLogTop";
import { cellsOf, toneOf } from "./fileLogText";
import { Problem } from "./Problem";
import { ToolFailed, ToolTab } from "./ToolTab";
import { toolKeys } from "./takesKeys";

type Column = "time" | "what" | "file" | "by" | "result" | "took";

/**
 * Time, what was done, file, by, result, took at the right: as board 62 draws
 * them; nothing sorts, newest first. The time column is sized in the type's
 * own units, so a 12-hour time with seconds ("10:03:07 AM") fits.
 */
const columns = (): TableColumn<Column>[] => [
  { key: "time", label: t("filelog.col.time"), width: "12ch", mono: true },
  { key: "what", label: t("filelog.col.what"), width: "150px" },
  { key: "file", label: t("filelog.col.file"), width: "minmax(0, 2.2fr)" },
  { key: "by", label: t("filelog.col.by"), width: "minmax(0, 1fr)" },
  { key: "result", label: t("filelog.col.result"), width: "minmax(0, 1.4fr)" },
  { key: "took", label: t("filelog.col.took"), width: "64px", align: "end", mono: true },
];
const ROW = 32 + 2; // the `row` token and the space under it

/** A key of the tab: Up and Down choose an entry, Escape goes back. */
const onKey = toolKeys({
  close: closeFileLog,
  act: (event) => {
    const command = fileLogCommandFor(event);
    if (command === undefined) return;
    event.preventDefault();
    fv.choose(fv.cursor.value + (command === "next" ? 1 : -1));
  },
});

/** The file log over the browser while its tab is shown, or nothing. */
export function FileLog(): JSX.Element | null {
  return fileLogShown() ? <OpenFileLog /> : null;
}

/** The open tab. It takes the keyboard while it is open and gives it back after. */
function OpenFileLog(): JSX.Element {
  return (
    <ToolTab name="filelog" onKey={onKey}>
      <Problem />
      <LoadFailed />
      <div class="tool__body">
        <section class="panel filelog__panel" aria-label={t("filelog.title")}>
          <FileLogTop />
          <Reading />
          <Entries />
          <PageFoot />
        </section>
        <FileLogChosen />
      </div>
    </ToolTab>
  );
}

/** A read of the log that failed, with Try again (board 75). */
function LoadFailed(): JSX.Element | null {
  const failed = fv.loadFailed.error.value;
  if (!failed) return null;
  return <ToolFailed title={t("filelog.loadFailed")} error={failed} onRetry={() => void fv.load()} />;
}

/** The bar of a read that takes longer than half a second: how many of the log files are read. */
function Reading(): JSX.Element | null {
  if (!fv.slow.value) return null;
  const p = fv.progress.value;
  const label = p ? t("filelog.reading", { read: p.read, of: p.of }) : undefined;
  return (
    <Progress value={p?.read ?? 0} max={p?.of ?? 1} {...(label ? { label } : {})} aria-label={t("filelog.title")} />
  );
}

/** The table, or what stands in for it when nothing matches. */
function Entries(): JSX.Element | null {
  if (!fv.read.value) return null;
  const list = fv.entries.value;
  if (list.length === 0) return <Nothing />;
  return <EntryTable entries={list} />;
}

/** Nothing on the days matches: the filters may leave it all out. */
function Nothing(): JSX.Element {
  const narrowed = fv.filtered(fv.filters.value) || fv.step.value !== 0;
  const one = fv.days.value.preset === "day";
  return (
    <EmptyState
      plain
      icon="file"
      title={t(one ? "filelog.empty.day" : "filelog.empty.days")}
      {...(narrowed ? { action: t("filelog.clear") } : {})}
      onAction={() => void fv.clearFilters()}
    >
      {narrowed ? t("filelog.empty.body", { count: fv.totalOf(fv.summary.value) }) : t("filelog.empty.none")}
    </EmptyState>
  );
}

export interface EntryTableProps {
  entries: readonly FileLogEntry[];
}

/** The table of entries, a screen of rows at a time. */
function EntryTable({ entries }: EntryTableProps): JSX.Element {
  const cols = columns();
  const sections: GridSection<FileLogEntry>[] = [
    { key: "entries", items: entries, cellWidth: Infinity, rowHeight: ROW },
  ];
  const chosen = fv.chosen.value;
  return (
    <div class="files grid-fill files--details filelog__table" role="table" aria-label={t("filelog.label")}>
      <div class="details-head" role="rowgroup">
        <TableHead columns={cols} />
      </div>
      <VirtualGrid
        sections={sections}
        listKey={JSON.stringify([fv.days.value, fv.filters.value, fv.step.value])}
        itemKey={(e) => e.seq}
        renderItem={(e) => <EntryLine entry={e} chosen={e.seq === chosen} columns={cols} />}
        cursor={fv.cursor.value}
        onMove={(index) => fv.choose(index)}
        role="rowgroup"
        aria-label={t("filelog.label")}
      />
    </div>
  );
}

export interface EntryLineProps {
  entry: FileLogEntry;
  chosen: boolean;
  columns: readonly TableColumn<Column>[];
}

/** One entry: a click chooses it. A failure or refusal carries a danger bar, stopped and unfinished a warn bar; a read is muted. */
function EntryLine({ entry, chosen, columns: cols }: EntryLineProps): JSX.Element {
  return (
    <div role="none" class="filelog__row" onClick={() => (fv.chosen.value = entry.seq)}>
      <ListRow
        columns={tableTracks(cols)}
        cells={tableCells(cellsOf(entry), cols)}
        {...toneOf(entry)}
        selected={chosen}
        muted={entry.kind === "read"}
      />
    </div>
  );
}

/** Under the table: how many are shown of how many, and the next older page. */
function PageFoot(): JSX.Element | null {
  const shown = fv.entries.value.length;
  if (!fv.read.value || shown === 0) return null;
  return (
    <div class="filelog__foot">
      <span class="filelog__mute">{pageText(shown)}</span>
      {fv.next.value !== 0 ? (
        <Button size="sm" disabled={fv.reading.value} onClick={() => void fv.more()}>
          {t("filelog.page.more", { count: fv.PAGE })}
        </Button>
      ) : null}
    </div>
  );
}

/** How many are shown: all there are, or the newest of the days' total, or the newest that match. */
function pageText(shown: number): string {
  if (fv.next.value === 0) return t("filelog.page.all", { count: shown });
  if (fv.filtered(fv.filters.value) || fv.step.value !== 0) return t("filelog.page.newest", { count: shown });
  const total = fv.totalOf(fv.summary.value);
  return t(fv.days.value.preset === "day" ? "filelog.page.day" : "filelog.page.days", { shown, total });
}
