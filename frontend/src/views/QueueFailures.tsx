// The table of Could not be processed (boards 6, 68 and 108): a row per
// failed file, sorted by a press on a header. A click chooses a row; Ctrl or
// Shift and a click, the keys with them and Ctrl+A pick several; Escape
// picks none. Enter or a double click opens the file in the viewer, or the
// picked files; a right click gives the row's menu, or the picked rows'.
// From two rows picked, the bar under the table. The only markup written
// here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { JobFailure } from "../api";
import { handle, run, type CommandId } from "../commands";
import { t, textFor } from "../i18n";
import { say } from "../notice";
import * as queue from "../queue";
import * as qf from "../queuefiles";
import * as picks from "../queuepicks";
import * as shellcalls from "../shellcalls";
import { Table, type MenuEntry, type Point, type TableColumn, type TableRow, useWaited } from "../ui";
import * as work from "../worknow";
import { commandItem, type LineLook } from "./commandLines";
import { stepText } from "./linesText";
import { MenuAt } from "./MenuAt";
import { pickedMenu, QueuePickedBar, rowMenu, type RetryLabel } from "./QueuePicked";

/** The failed files' columns (board 68): the file, its folder, the step, why, and the tries at the right. */
const failColumns = (): readonly TableColumn<queue.FailSort | "reason">[] => [
  { key: "file", label: t("queue.failed.file"), sortable: true },
  { key: "folder", label: t("queue.failed.folder"), sortable: true },
  { key: "step", label: t("queue.failed.step"), width: "var(--column-word)", sortable: true },
  { key: "reason", label: t("queue.failed.reason"), width: "minmax(0, 1.6fr)" },
  {
    key: "tries",
    label: t("queue.failed.tries"),
    width: "var(--column-count)",
    align: "end",
    mono: true,
    sortable: true,
    first: "descending",
  },
];

/** One failed file as a row: its reason in words; picked rows drawn chosen. */
const failRow = (f: JobFailure): TableRow => {
  const key = queue.failKey(f);
  return {
    key,
    cells: [
      f.name,
      f.dirPath,
      stepText(f.kind),
      textFor(`queue.reason.${f.code}`) ?? t("queue.reason.other"),
      queue.triesOf(f),
    ],
    ...(picks.isPicked("failed", key) ? { selected: true } : {}),
  };
};

/** The height past which the failed files scroll under their header (board 68). */
const FAIL_HEIGHT = 296;

/** Try these N again: every picked row failed, so it never greys. */
const retryOf = (count: number): RetryLabel => ({
  text: count > 1 ? t("queue.picked.tryThese", { count }) : t("done.tryAgain"),
  why: "",
});

/** Puts the picked failures back, then reads the list again; the picks go with the rows. */
async function retry(rows: readonly JobFailure[]): Promise<void> {
  if (await qf.retryFailures(rows)) picks.reset("failed");
  await queue.load();
}

/** Copies the paths of the files. */
async function copy(files: readonly number[]): Promise<void> {
  if (await shellcalls.copyPaths([...files], [])) say({ kind: "copied", count: files.length });
}

/** What the menu runs: the commands of the failed files (commands.ts). */
type FailedCommand = CommandId<"queueFailed">;

/** A command on the rows picked (or the one row), the first of them named; nothing while none is. */
const onRows =
  (act: (rows: readonly JobFailure[], first: JobFailure) => unknown) =>
  (rows: readonly JobFailure[]): void => {
    const [first] = rows;
    if (first) void act(rows, first);
  };

handle("queueFailed", {
  open: onRows((rows, first) => (rows.length > 1 ? qf.openPicked(rows) : work.openFile(first))),
  folder: onRows((_, first) => queue.showFile(first)),
  show: onRows((rows) => qf.showPicked(rows)),
  copy: onRows((rows) => copy(rows.map((r) => r.file))),
  retry: onRows(retry),
});

/** A line of the menu of the failed files picked. */
const lineOn =
  (rows: readonly JobFailure[]) =>
  (id: FailedCommand, look?: LineLook): MenuEntry<FailedCommand> =>
    commandItem("queueFailed", id, look, rows);

/** Enter or a double click: the picked files when the row is one of several picked, else the file alone. */
function open(f: JobFailure, rows: readonly JobFailure[]): void {
  const picked = picks.pickedOf("failed", rows, queue.failKey);
  if (picked.length > 1 && picks.isPicked("failed", queue.failKey(f))) void qf.openPicked(picked);
  else void work.openFile(f);
}

export interface FailureTableProps {
  /** How many failed, as the lines say, for the rows' places before the first read. */
  count: number;
}

/** The failed files, picked, opened and sorted as the Table does; the menu at the pointer; the bar from two picked; before the first read, past the wait, their places (board 110). */
export function FailureTable({ count }: FailureTableProps): JSX.Element {
  const reading = queue.failures.value === null;
  const waited = useWaited(reading);
  const [menu, setMenu] = useState<Point | null>(null);
  const rows = queue.sortedFailures(stepText);
  const picked = picks.pickedOf("failed", rows, queue.failKey);
  return (
    <>
      <Table
        aria-label={t("queue.failed")}
        columns={failColumns()}
        rows={rows}
        draw={failRow}
        sort={queue.failList.sort.value}
        onSort={(key, dir) => {
          if (key !== "reason") queue.sortFailures(key, dir);
        }}
        chosen={picks.chosenIn("failed")}
        onChoose={(f, extend) => picks.choose("failed", queue.failKey(f), extend)}
        onPick={(run) => picks.pickRun("failed", run.map(queue.failKey))}
        onClear={() => picks.clear("failed")}
        onOpen={(f) => open(f, rows)}
        onContextMenu={(f, at) => {
          picks.forMenu("failed", queue.failKey(f));
          setMenu(at);
        }}
        empty={{ title: t("queue.failed.none") }}
        {...(reading ? { loading: waited ? count : 0 } : {})}
        sticky
        maxHeight={FAIL_HEIGHT}
      />
      <QueuePickedBar
        list="failed"
        count={picked.length}
        total={rows.length}
        retry={retryOf(picked.length)}
        onRetry={() => void retry(picked)}
        onShow={() => void qf.showPicked(picked)}
        onOpen={() => void qf.openPicked(picked)}
      />
      {menu && picked.length > 0 ? (
        <MenuAt
          at={menu}
          label={picked.length > 1 ? t("queue.picked.failedLabel") : (picked[0]?.name ?? "")}
          items={
            picked.length > 1
              ? pickedMenu(lineOn(picked), picked.length, retryOf(picked.length))
              : rowMenu(lineOn(picked), true)
          }
          onSelect={(c) => run("queueFailed", c, picked)}
          onClose={() => setMenu(null)}
        />
      ) : null}
    </>
  );
}
