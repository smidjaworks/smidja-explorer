// Processed files (board 95): the last 200 files of each model and of the
// thumbnails in this run, newest first, with what came of each and how long
// it took; the Work picker, starting on All model work, and Only what
// failed. A virtual Table: a double click or Enter opens the file in the
// viewer in a new tab on its folder; a right click gives the row's menu.
// Ctrl or Shift and a click pick several, with the bar under the table
// from two picked (board 108).
// The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as act from "../actions";
import type * as api from "../api";
import { handle, run, type CommandId } from "../commands";
import { formatClock, formatTime, t } from "../i18n";
import { thumbUrl } from "../picture";
import * as shellcalls from "../shellcalls";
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
import { say } from "../notice";
import * as qf from "../queuefiles";
import * as picks from "../queuepicks";
import { commandItem, type LineLook } from "./commandLines";
import { MenuAt } from "./MenuAt";
import { pickedMenu, QueuePickedBar, rowMenu, type RetryLabel } from "./QueuePicked";
import { resultText, tookText, workText } from "./nowText";
import { roleWork } from "./workText";

type Column = "pic" | "file" | "work" | "result" | api.WorkSort;

/** The picture, the file, the work, the result, then how long it took and when it ended, which sort (board 68); the folder is dropped in the Queue's side column. */
const columns = (): readonly TableColumn<Column>[] => [
  { key: "pic", label: "", width: "var(--thumb-xs)" },
  { key: "file", label: t("done.file"), width: "minmax(0, 1.3fr)" },
  { key: "work", label: t("done.work"), width: "minmax(0, 1fr)" },
  { key: "result", label: t("done.result"), width: "minmax(0, 1.4fr)" },
  {
    key: "took",
    label: t("done.took"),
    width: "var(--column-short)",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
  {
    key: "ended",
    label: t("done.ended"),
    width: "var(--column-short)",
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
    ...(picks.isPicked("done", row.id) ? { selected: true } : {}),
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

/** The key of a row. */
const keyOf = (row: api.WorkDone): number => row.id;

/** Try the N failed again: only the rows that failed count; with none it is greyed, saying why. */
function retryOf(rows: readonly api.WorkDone[]): RetryLabel {
  const count = rows.filter((r) => r.result === "failed").length;
  if (count === 0) return { text: t("done.tryAgain"), why: t("queue.picked.noneFailed") };
  return { text: rows.length > 1 ? t("queue.picked.tryFailed", { count }) : t("done.tryAgain"), why: "" };
}

/** Enter or a double click: the picked files when the row is one of several picked, else the file alone. */
function open(row: api.WorkDone, rows: readonly api.WorkDone[]): void {
  const picked = picks.pickedOf("done", rows, keyOf);
  if (picked.length > 1 && picks.isPicked("done", row.id)) void qf.openPicked(picked);
  else void work.openFile(row);
}

/** The rows, virtual, in Go's order, picked as the Table does; the menu at the pointer; the bar from two picked. */
function ProcessedTable({ rows, reading }: ProcessedTableProps): JSX.Element {
  const waited = useWaited(reading);
  const [menu, setMenu] = useState<Point | null>(null);
  const sort = work.sort.value;
  const picked = picks.pickedOf("done", rows, keyOf);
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
        chosen={picks.chosenIn("done")}
        onChoose={(row, extend) => picks.choose("done", row.id, extend)}
        onPick={(run) => picks.pickRun("done", run.map(keyOf))}
        onClear={() => picks.clear("done")}
        onOpen={(row) => open(row, rows)}
        onContextMenu={(row, at) => {
          picks.forMenu("done", row.id);
          setMenu(at);
        }}
        empty={{ title: t("done.none") }}
        {...(reading ? { loading: waited ? PLACES : 0 } : {})}
      />
      <QueuePickedBar
        list="done"
        count={picked.length}
        total={rows.length}
        retry={retryOf(picked)}
        onRetry={() => void retry(picked)}
        onShow={() => void qf.showPicked(picked)}
        onOpen={() => void qf.openPicked(picked)}
      />
      {menu && picked.length > 0 ? (
        <MenuAt
          at={menu}
          label={picked.length > 1 ? t("queue.picked.doneLabel") : (picked[0]?.name ?? "")}
          items={picked.length > 1 ? pickedMenu(lineOn(picked), picked.length, retryOf(picked)) : oneMenu(picked[0])}
          onSelect={(c) => run("queueDone", c, picked)}
          onClose={() => setMenu(null)}
        />
      ) : null}
    </>
  );
}

/** The height past which the rows scroll under their header. */
const TABLE_HEIGHT = 380;

/** What the menu runs: the commands of the processed files (commands.ts). */
type DoneCommand = CommandId<"queueDone">;

/** A line of the menu of the processed files picked. */
const lineOn =
  (rows: readonly api.WorkDone[]) =>
  (id: DoneCommand, look?: LineLook): MenuEntry<DoneCommand> =>
    commandItem("queueDone", id, look, rows);

/** A row's menu: Open, Show in its folder, Copy path as every list of files; Try again on a failure, Describe again on a description. */
function oneMenu(row: api.WorkDone | undefined): MenuEntry<DoneCommand>[] {
  if (!row) return [];
  const line = lineOn([row]);
  const failed = row.result === "failed";
  const out = rowMenu(line, failed);
  const description = row.kind === "describe" && row.role === "captioner:image";
  if (!failed && description) out.push("-", line("again"));
  return out;
}

/** Puts the failed rows back first in their lines; the picks go. */
async function retry(rows: readonly api.WorkDone[]): Promise<void> {
  if (await qf.retryDone(rows)) picks.reset("done");
}

/** Copies the paths of the rows' files. */
async function copy(rows: readonly api.WorkDone[]): Promise<void> {
  const files = rows.map((r) => r.file);
  if (await shellcalls.copyPaths(files, [])) say({ kind: "copied", count: rows.length });
}

/** A command on the rows picked (or the one row), the first of them named; nothing while none is. */
const onRows =
  (run: (rows: readonly api.WorkDone[], first: api.WorkDone) => unknown) =>
  (rows: readonly api.WorkDone[]): void => {
    const [first] = rows;
    if (first) void run(rows, first);
  };

handle("queueDone", {
  open: onRows((rows, first) => (rows.length > 1 ? qf.openPicked(rows) : work.openFile(first))),
  folder: onRows((_, first) => act.showFileInFolder(first.file)),
  show: onRows((rows) => qf.showPicked(rows)),
  copy: onRows(copy),
  retry: onRows(retry),
  again: onRows((_, first) => work.tryAgain(first)),
});
