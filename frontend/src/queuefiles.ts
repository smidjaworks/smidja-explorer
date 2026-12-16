// What the Queue does with the files picked in its lists (board 108): Show
// in the browser, Open, and Try again. Files no longer there are left out
// of Show and Open, which say how many; Try again takes them all, and the
// scan finds a gone file gone. Nothing here changes a file or a tag, so
// nothing here is a step of undo.

import * as api from "./api";
import { t } from "./i18n";
import { lookInSimilar } from "./looks";
import { say } from "./notice";
import * as sel from "./selection";
import * as shellcalls from "./shellcalls";
import * as s from "./state";
import * as problem from "./problem";
import { lastPart } from "./folderpath";
import * as tabs from "./tabs";

/** A file of a Queue list: its ID and its folder's path. */
export interface QueueFile {
  readonly file: number;
  readonly dirPath: string;
}

/** The rows of the files still there, once read; the toast says how many are not. Null when the read failed. */
async function stillThere(files: readonly QueueFile[]): Promise<api.FileRow[] | null> {
  const ids = [...new Set(files.map((f) => f.file))];
  let rows: api.FileRow[] = [];
  if (!(await problem.attempt(async () => (rows = await api.rows(ids))))) return null;
  const there = rows.filter((r) => !r.missing);
  if (there.length < ids.length) say({ kind: "notThere", count: ids.length - there.length });
  return there;
}

/** The selection of these positions in a folder's list, the first chosen and in view. */
export function selectionOf(places: readonly number[]): sel.Selection {
  const sorted = [...places].filter((p) => p >= 0).sort((a, b) => a - b);
  const first = sorted[0];
  if (first === undefined) return sel.none;
  const picked = sorted.reduce((acc, p) => (sel.has(acc, p) ? acc : sel.toggle(acc, p)), sel.only(first));
  return { ...picked, anchor: first, cursor: first };
}

/** Opens a folder in a new tab with these files selected, the first in view. */
export async function showInFolder(dirPath: string, files: readonly number[]): Promise<void> {
  await tabs.openFolder(dirPath, lastPart(dirPath));
  s.selection.value = selectionOf(files.map((id) => s.ids.value.indexOf(id)));
}

/** The tab of a few files across folders, named by their count. */
function listTab(rows: readonly api.FileRow[]): void {
  tabs.openGroupView(rows, {
    title: t("queue.picked.title", { count: rows.length }),
    body: t("queue.picked.body"),
  });
}

/** Show in the browser: one folder opens with the files selected; files of several folders open one tab listing just them (D3). */
export async function showPicked(files: readonly QueueFile[]): Promise<void> {
  const rows = await stillThere(files);
  if (!rows || rows.length === 0) return;
  const there = new Set(rows.map((r) => r.id));
  const kept = files.filter((f) => there.has(f.file));
  const dirs = new Set(kept.map((f) => f.dirPath));
  const [dir] = dirs;
  if (dirs.size === 1 && dir !== undefined) await showInFolder(dir, [...there]);
  else listTab(rows);
}

/** Open: the viewer in a new tab on the first file picked, stepping through the picked only (D4). */
export async function openPicked(files: readonly QueueFile[]): Promise<void> {
  const rows = await stillThere(files);
  const first = rows?.[0];
  if (!rows || !first) return;
  listTab(rows);
  lookInSimilar(tabs.active.value, first.id);
}

/** Copy paths: the paths of the files picked on the clipboard, and a toast that says how many. */
export async function copyPaths(files: readonly QueueFile[]): Promise<void> {
  const ids = files.map((f) => f.file);
  if (await shellcalls.copyPaths(ids, [])) say({ kind: "copied", count: ids.length });
}

/** Try these again in Could not be processed: the failures go first in their lines, their tries from none (D8: nothing asked, no undo). */
export async function retryFailures(files: readonly api.JobFailure[]): Promise<boolean> {
  if (files.length === 0) return false;
  const ok = await problem.attempt(() => api.retryFiles(files.map((f) => ({ file: f.file, kind: f.kind }))));
  if (ok) say({ kind: "retried", count: files.length });
  return ok;
}

/** Try the failed again in Processed files: only the rows that failed count. */
export async function retryDone(rows: readonly api.WorkDone[]): Promise<boolean> {
  const failed = rows.filter((r) => r.result === "failed");
  if (failed.length === 0) return false;
  const ok = await problem.attempt(() =>
    api.retryWork(failed.map((r) => ({ file: r.file, kind: r.kind, model: r.model }))),
  );
  if (ok) say({ kind: "retried", count: failed.length });
  return ok;
}
