// The queue screen (design board 29): what the background work is doing,
// the worker, and the files it could not process. Phase 1a has one kind of
// work, the thumbnails. It is a tab of its own (tabs.ts).

import { signal } from "@preact/signals";
import * as api from "./api";
import * as jobs from "./jobs";
import * as sel from "./selection";
import * as s from "./state";
import * as tabs from "./tabs";

/** How many failed files the screen lists at most. */
export const LIST_LIMIT = 200;

/** The failed files, the latest first; null until they are read. */
export const failures = signal<readonly api.JobFailure[] | null>(null);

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
  | { kind: "stopped"; stop: jobs.Stop }
  | { kind: "idle" };

/** The heading, from the pill's own reading of the work (board 6: the pill says one reason, the queue the same with more words). */
export function heading(): Heading {
  const pill = jobs.pill(s.worker.value?.state);
  if (!pill || pill.kind === "failed") return { kind: "idle" }; // the failures have their own panel
  if (pill.kind === "progress" || pill.kind === "models") return { kind: "running" };
  return pill;
}

/** What a line of the backlog says of its work now. */
export type LineState = "done" | "running" | "held" | "paused";

/** The state of the thumbnails' line. */
export function thumbnailState(): LineState {
  const { done, total } = progress();
  const h = heading();
  if (done >= total) return "done";
  if (h.kind === "paused" || h.kind === "pausedUntil" || h.kind === "stopped") return "paused";
  return h.kind === "held" ? "held" : "running";
}

/** The state of a model's line: done when nothing is left, else held while the models are, else running. */
export function modelState(left: number): LineState {
  if (left === 0) return "done";
  const h = heading();
  if (h.kind === "paused" || h.kind === "pausedUntil" || h.kind === "stopped") return "paused";
  const bg = jobs.background.value;
  return jobs.heavyHold(bg?.heavyReason) ? "held" : "running";
}

/** How far the thumbnails are: made since the queue was last empty, of all there are to make. */
export function progress(): { done: number; total: number } {
  const t = jobs.thumbnails.value;
  const left = t ? t.pending + t.running : 0;
  const done = t?.done ?? 0;
  return { done, total: done + left };
}

/** Reads the failed files again. A failed read leaves the list as it was. */
export async function load(): Promise<void> {
  try {
    failures.value = await api.failures(LIST_LIMIT);
  } catch (err: unknown) {
    s.report(err);
  }
}

/** Puts every failed file back in the queue, then reads the list again. */
export async function retryAll(): Promise<void> {
  try {
    await api.retryFailed();
  } catch (err: unknown) {
    s.report(err);
  }
  await load();
}

/** Shows the log in the file manager. */
export async function showLog(): Promise<void> {
  try {
    await api.showLog();
  } catch (err: unknown) {
    s.report(err);
  }
}

/** The last part of a folder's path, for the tab's name until the folder is open. */
function lastPart(path: string): string {
  const parts = path.split(/[\\/]/).filter((p) => p !== "");
  return parts[parts.length - 1] ?? path;
}

/** Opens the file's folder in a new tab with the file selected. */
export async function showFile(f: api.JobFailure): Promise<void> {
  await tabs.openFolder(f.dir, lastPart(f.dir));
  const at = s.ids.value.indexOf(f.file);
  if (at >= 0) s.selection.value = sel.only(at);
}
