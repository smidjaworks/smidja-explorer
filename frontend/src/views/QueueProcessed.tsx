// Processed files (board 95): the last 200 files of each model and of the
// thumbnails in this run, newest first, with what came of each and how long
// it took; the Work picker, starting on All model work, and Only what
// failed. A virtual Table: a double click or Enter opens the file in the
// viewer in a new tab on its folder; a right click gives the row's menu.
// The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as act from "../actions";
import * as api from "../api";
import { formatClock, formatTime, t } from "../i18n";
import { thumbUrl } from "../picture";
import * as s from "../state";
import {
  Checkbox,
  GridTile,
  Heading,
  MenuButton,
  Table,
  type MenuEntry,
  type Point,
  type TableColumn,
  type TableRow,
  useWaited,
} from "../ui";
import * as work from "../worknow";
import { MenuAt } from "./MenuAt";
import { resultText, tookText, workText } from "./nowText";
import { roleWork } from "./workText";

type Column = "pic" | "file" | "work" | "result" | api.WorkSort;

/** The picture, the file, the work, the result, then how long it took and when it ended, which sort (board 68); the folder is dropped in the Queue's side column. */
const columns = (): readonly TableColumn<Column>[] => [
  { key: "pic", label: "", width: "var(--thumb-xs)" },
  { key: "file", label: t("done.file"), width: "minmax(0, 1.3fr)" },
  { key: "work", label: t("done.work"), width: "minmax(0, 1fr)" },
  { key: "result", label: t("done.result"), width: "minmax(0, 1.4fr)" },
  { key: "took", label: t("done.took"), width: "96px", align: "end", mono: true, sortable: true, first: "descending" },
  {
    key: "ended",
    label: t("done.ended"),
    width: "80px",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
];

/** The height of a row's small picture, as Batches' (board 57). */
const PICTURE = 28;

/** One file processed as a row: failures in danger with the reason. */
const drawRow = (row: api.WorkDone): TableRow => {
  const failed = row.result === "failed";
  return {
    key: row.id,
    cells: [
      { text: <GridTile height={PICTURE} src={thumbUrl(row.file, "")} alt={row.name} title={row.name} /> },
      row.name,
      workText(row),
      failed ? { text: resultText(row), tone: "danger" } : resultText(row),
      { text: tookText(row), mono: true, align: "end" },
      { text: formatClock(row.endMs), mono: true, align: "end" },
    ],
    ...(failed ? { tone: "danger" as const } : {}),
  };
};

/** A choice of the Work picker in words. */
function choiceText(c: work.WorkChoice): string {
  if (c === "all") return t("done.all");
  if (c === "thumbnail") return t("lines.name.thumbnail");
  if (c === "match" || c === "resolve") return t(`lines.name.${c}`);
  return roleWork(c);
}

/** The Work picker's items: All model work, each model's work, the thumbnails apart (D5). */
function pickerItems(): MenuEntry<work.WorkChoice>[] {
  const item = (c: work.WorkChoice): MenuEntry<work.WorkChoice> => ({
    value: c,
    label: choiceText(c),
    checked: work.choice.value === c,
  });
  return [item("all"), "-", ...work.MODEL_CHOICES.map(item), "-", item("thumbnail")];
}

/** How many files, since when, and how many failed, of the work chosen. */
function countText(page: api.WorkPage | null): string {
  if (!page || page.files === 0) return "";
  const values = { count: page.files, time: formatTime(page.sinceMs), failed: page.failed };
  return page.failed > 0 ? t("done.countFailed", values) : t("done.count", values);
}

/** The files the lanes finished in this run. */
export function QueueProcessed(): JSX.Element {
  const page = work.page.value;
  return (
    <section class="panel queue__activity" aria-label={t("done.title")} data-section="processed">
      <Heading title={t("done.title")} meta={t("done.meta")}>
        {t("done.body")}
      </Heading>
      <div class="queue__done-bar">
        <MenuButton
          label={t("done.work")}
          value={choiceText(work.choice.value)}
          items={pickerItems()}
          onSelect={work.choose}
        />
        <Checkbox label={t("done.onlyFailed")} checked={work.failedOnly.value} onChange={work.onlyFailed} />
        <span class="queue__mute queue__done-count">{countText(page)}</span>
      </div>
      <ProcessedTable rows={page?.rows ?? []} reading={page === null} />
    </section>
  );
}

export interface ProcessedTableProps {
  rows: readonly api.WorkDone[];
  /** Before the first read: past the wait, the rows' places (board 110). */
  reading: boolean;
}

/** The rows' places while the first read comes. */
const PLACES = 3;

/** The rows, virtual, in Go's order; the menu of a row at the pointer. */
function ProcessedTable({ rows, reading }: ProcessedTableProps): JSX.Element {
  const waited = useWaited(reading);
  const [menu, setMenu] = useState<{ row: api.WorkDone; at: Point } | null>(null);
  const sort = work.sort.value;
  return (
    <>
      <Table
        aria-label={t("done.title")}
        virtual
        maxHeight={TABLE_HEIGHT}
        columns={columns()}
        rows={rows}
        draw={drawRow}
        sort={sort}
        onSort={(key, dir) => {
          if (key === "took" || key === "ended") work.sortBy(key, dir);
        }}
        onOpen={(row) => void work.openFile(row)}
        onContextMenu={(row, at) => setMenu({ row, at })}
        empty={{ title: t("done.none") }}
        {...(reading ? { loading: waited ? PLACES : 0 } : {})}
      />
      {menu ? (
        <MenuAt
          at={menu.at}
          label={menu.row.name}
          items={rowMenu(menu.row)}
          onSelect={(c) => void runRow(c, menu.row)}
          onClose={() => setMenu(null)}
        />
      ) : null}
    </>
  );
}

/** The height past which the rows scroll under their header. */
const TABLE_HEIGHT = 380;

type RowCommand = "open" | "folder" | "copy" | "again" | "retry";

/** A row's menu: Open, Show in its folder, Copy path as every list of files; Describe again on a description, Try again on a failure. */
function rowMenu(row: api.WorkDone): MenuEntry<RowCommand>[] {
  const out: MenuEntry<RowCommand>[] = [
    { value: "open", label: t("action.open"), hint: t("key.name.enter"), active: true },
    { value: "folder", label: t("action.showInFolder") },
    { value: "copy", label: t("action.copyPath") },
  ];
  const description = row.kind === "describe" && row.role === "captioner:image";
  if (row.result === "failed") out.push("-", { value: "retry", label: t("done.tryAgain") });
  else if (description) out.push("-", { value: "again", label: t("description.menu.again") });
  return out;
}

/** Runs a command of a row's menu. */
async function runRow(c: RowCommand, row: api.WorkDone): Promise<void> {
  if (c === "open") return work.openFile(row);
  if (c === "folder") return act.showFileInFolder(row.file);
  if (c === "copy") {
    await s.attempt(() => api.copyPaths([row.file], []));
    return;
  }
  return work.tryAgain(row);
}
