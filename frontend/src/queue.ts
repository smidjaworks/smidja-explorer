// The queue screen (design boards 61, 94 and 110): what the background work is doing,
// the worker, and the files it could not process. Phase 1a has one kind of
// work, the thumbnails. It is a tab of its own (tabs.ts).

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import * as jobs from "./jobs";
import { listState, sortRows, type Columns, type ListState } from "./listview";
import * as picks from "./queuepicks";
import { showInFolder } from "./queuefiles";
import * as problem from "./problem";
import * as boot from "./boot";

/** How many failed files the screen lists at most. */
export const LIST_LIMIT = 200;

/** The failed files, the latest first; null until they are read. */
export const failures = signal<readonly api.JobFailure[] | null>(null);
/** Whose failures the list shows: "all", a kind, or "describe:<model>" (board 6, rule 9). */
export const failKind = signal<string>(api.ALL_KINDS);
/** How many failed files of every kind are set aside by "Don't try these again" (UX I2). */
export const asideCount = signal(0);

/** The columns the failed files sort by (board 68). */
export type FailSort = "file" | "folder" | "step" | "tries";

/** The failed files' sort, kept as the list "queue.failures" in the settings: the most tries first at the start. */
export const failList: ListState<FailSort, never> = listState(
  "queue.failures",
  ["file", "folder", "step", "tries"],
  { key: "tries", dir: "descending" },
  {},
);

/** A failed file's tries: a file failed at once counts as one. */
export const triesOf = (f: api.JobFailure): number => Math.max(f.attempts, 1);

/** The failed files in the list's order; `step` names a step as the table shows it. */
export function sortedFailures(step: (kind: string) => string): readonly api.JobFailure[] {
  const columns: Columns<api.JobFailure, FailSort> = {
    file: (f) => f.name,
    folder: (f) => f.dirPath,
    step: (f) => step(f.kind),
    tries: triesOf,
  };
  return sortRows(failures.value ?? [], failList.sort.value, columns, (f) => f.name);
}

/**
 * What the heading says (board 29): the work runs, the owner paused it, the
 * app holds it, something stops it, or there is nothing to do.
 */
export type Heading =
  | { kind: "running" }
  | { kind: "paused" }
  | { kind: "pausedUntil"; untilMs: number }
  | { kind: "held"; reason: jobs.HoldReason }
  | { kind: "heavyHeld"; hold: jobs.HeavyHold; program: string }
  | { kind: "runNow"; untilMs: number }
  | { kind: "override"; untilMs: number }
  | { kind: "stopped"; stop: jobs.Stop }
  | { kind: "modelsWait"; count: number }
  | { kind: "idle" };

/** The heading, from the pill's own reading of the work (board 6: the pill says one reason, the queue the same with more words). */
export function heading(): Heading {
  const pill = jobs.pill(boot.worker.value?.state);
  // The failures have their own panel; the kinds paused one by one their own fact in the strip.
  if (!pill || pill.kind === "failed" || pill.kind === "kindsPaused") return { kind: "idle" };
  if (pill.kind === "progress" || pill.kind === "models") return { kind: "running" };
  return pill;
}

/** Why the last read of the failed files failed, drawn in place of their table with Try again (board 75); null once one works. */
export const loadFailed = failure();

/** Reads the failed files again, and how many are set aside. A failed read leaves the list as it was. */
export async function load(): Promise<void> {
  await loadFailed.read(failures, () => api.failuresOf(failKind.value, LIST_LIMIT));
  await problem.attempt(async () => (asideCount.value = await api.setAsideCount()));
}

/** Whether some failures listed fail the same way however often they are tried: "Don't try these again" is offered. */
export const canSetAside = (): boolean => (failures.value ?? []).some((f) => api.PERMANENT_FAILURES.includes(f.code));

/** "Don't try these again": the failures shown that cannot work leave the list and the pill's count, then the list is read again. */
export async function setAside(): Promise<void> {
  await problem.attempt(() => api.setAsideFailed(failKind.value));
  await load();
}

/** Puts every failure set aside back in the queue, then reads the list again. */
export async function retrySetAside(): Promise<void> {
  await problem.attempt(() => api.retrySetAside());
  await load();
}

/** Puts every failed file back in the queue, then reads the list again. */
export async function retryAll(): Promise<void> {
  try {
    await api.retryFailedOf(failKind.value);
  } catch (err: unknown) {
    problem.complain(err);
  }
  await load();
}

/** Shows the failures of one line, or all ("N failed" on a line, or the choice above the list). */
export async function showFailures(kind: string): Promise<void> {
  failKind.value = kind;
  picks.reset("failed");
  await load();
}

/** Shows the log in the file manager. */
export async function showLog(): Promise<void> {
  try {
    await api.showLog();
  } catch (err: unknown) {
    problem.complain(err);
  }
}

/** The key of a failed file's row: a file can fail in two steps. */
export const failKey = (f: api.JobFailure): string => `${f.kind}:${f.file}`;

/** Sorts the failed files by a column; the picks go (rule 1). */
export function sortFailures(key: FailSort, dir: "ascending" | "descending"): void {
  failList.press(key, dir);
  picks.reset("failed");
}

/** Opens the file's folder in a new tab with the file selected: the row's Show in its folder. */
export function showFile(f: api.JobFailure): Promise<void> {
  return showInFolder(f.dirPath, [f.file]);
}
