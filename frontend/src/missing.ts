// The missing files (ADR 0024, design board 18): files a listing no longer
// found on disk, kept with what the library knows about them until the owner
// removes them. They are a filter over the open folder's tab: opening another
// folder leaves it.

import { comparePaths, driveOf as driveOfPath } from "./folderpath";
import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import * as identity from "./identity";
import { say } from "./notice";
import { toggled } from "./sets";
import * as s from "./state";
import * as problem from "./problem";
import * as rows from "./rows";
import { live } from "./live";

/** How many files are missing, for the sidebar. */
export const count = signal(0);
/** The list, last seen first; null while it is read. */
export const list = signal<readonly api.MissingFile[] | null>(null);
const reading = failure();
/** Why the list could not be read; null once it was. A list on screen stays there, and the window's problem says why. */
export const failed = reading.error;
/** The files chosen in the list. */
export const chosen = signal<ReadonlySet<number>>(new Set());
/** The question before the chosen files are removed is open (board 42: it can't be undone). */
export const asked = signal(false);
/** "Look again" is walking the library folders. */
export const looking = signal(false);

/** The list the filter was opened over: its folder, and the number of the list (state.generation). */
interface Over {
  dir: number;
  generation: number;
}

/** What the filter was opened over; it shows while that list stays, read again after a change on disk or not. */
const over = signal<Over | null>(null);

/** Whether the list of missing files is shown in place of the open folder. Opening a folder, the same one too, leaves it. */
export const shown = computed(
  () =>
    over.value !== null &&
    over.value.dir === s.location.value?.dir.id &&
    over.value.generation === rows.generation.value,
);

let listening = false;
/** The library folders whose walk is queued or running, by path, as library.scan tells. */
const walking = new Set<string>();
/** Folders whose walk ended since "Look again" was pressed: an answer that still calls them queued is old. */
const endedSince = new Set<string>();
/** "Look again" is waiting for its call: until it answers, no end of a walk ends the look. */
let asking = false;

const underWay = (state: string): boolean => state === "scanning" || state === "waiting";

/** Reads the count now, and again when a walk ends or a watched folder changes. */
export function listen(): void {
  void refreshCount();
  if (listening) return;
  listening = true;
  api.onDirsChanged(() => void refresh());
  api.onLibraryScan(scanned);
}

/** A walk of a library folder started, or ended: the count is read again at its end, and the look ends with the last walk. */
function scanned(status: api.ScanStatus): void {
  if (underWay(status.state)) {
    walking.add(status.path);
    return;
  }
  walking.delete(status.path);
  endedSince.add(status.path);
  if (!settle()) void refresh();
}

/** "Look again" ends, the count read again, once its call has answered and no walk is under way. Says whether it ended. */
function settle(): boolean {
  if (!looking.value || asking || walking.size > 0) return false;
  void refresh().then(() => (looking.value = false));
  return true;
}

/** Reads the count again, and the list when it is shown. */
export async function refresh(): Promise<void> {
  await refreshCount();
  if (shown.value) await reload();
}

async function refreshCount(): Promise<void> {
  try {
    count.value = await api.missingCount();
  } catch (err) {
    problem.complain(err);
  }
}

/** Reads the list, and the files that came back matching several of it; chosen files that are no longer in it are let go. */
export async function reload(): Promise<void> {
  void identity.load();
  try {
    const next = await api.missing();
    const ids = new Set(next.map((f) => f.id));
    list.value = next;
    reading.dismiss();
    count.value = next.length;
    chosen.value = new Set([...chosen.value].filter((id) => ids.has(id)));
  } catch (err) {
    if (list.value === null) reading.fail(err);
    else problem.complain(err);
  }
}

/** Shows the missing files over the open folder. */
export function show(): void {
  const dir = s.location.value?.dir.id;
  over.value = dir === undefined ? null : { dir, generation: rows.generation.value };
  list.value = null;
  reading.dismiss();
  chosen.value = new Set();
  void reload();
}

/** Back to the open folder. */
export function hide(): void {
  over.value = null;
  chosen.value = new Set();
}

/** Shows the list, or hides it when it is shown. */
export const toggle = (): void => (shown.value ? hide() : show());

/** A file whose drive or library folder cannot be reached now: not missing, only away, and never chosen (board 170). */
export const isAway = (f: api.MissingFile): boolean => f.away !== "";

/** The files that can be chosen: those not away. */
const choosable = (): ReadonlySet<number> => new Set((list.value ?? []).filter((f) => !isAway(f)).map((f) => f.id));

/** The list by folder, as the table groups it: the folders away first, then by path; last seen first within a folder. */
export function byFolder(files: readonly api.MissingFile[]): api.MissingFile[] {
  return [...files].sort((a, b) => Number(isAway(b)) - Number(isAway(a)) || comparePaths(a.dirPath, b.dirPath));
}

/** The drive of a path, as E:, or the path itself when it has none. */
export const driveOf = (path: string): string => driveOfPath(path) || path;

/** The places away, each with how many of its files the list holds: a drive not connected by its drive, a library folder not found by the file's folder. */
export function awayPlaces(files: readonly api.MissingFile[]): { why: string; where: string; count: number }[] {
  const out = new Map<string, { why: string; where: string; count: number }>();
  for (const f of files.filter(isAway)) {
    const where = f.away === "drive" ? driveOf(f.dirPath) : f.dirPath;
    const place = out.get(f.away + where) ?? { why: f.away, where, count: 0 };
    place.count++;
    out.set(f.away + where, place);
  }
  return [...out.values()];
}

/** The folders of the chosen files, by path: what the question names. */
export function chosenFolders(): string[] {
  const ids = chosen.value;
  return [...new Set((list.value ?? []).filter((f) => ids.has(f.id)).map((f) => f.dirPath))].sort();
}

/** A file of the list chosen, or let go; a file away is never chosen. */
export function flip(id: number): void {
  if (choosable().has(id)) chosen.value = toggled(chosen.value, id);
}

/** One file of the list chosen alone; a file away is never chosen. */
export function only(id: number): void {
  chosen.value = choosable().has(id) ? new Set([id]) : new Set();
}

/** These files of the list chosen in place of the others (Shift and a click, Ctrl+A); those away are left out. */
export function pick(ids: readonly number[]): void {
  const can = choosable();
  chosen.value = new Set(ids.filter((id) => can.has(id)));
}

/** Every file that is missing chosen; those away are left out. */
export function chooseAll(): void {
  chosen.value = new Set(choosable());
}

export function clear(): void {
  chosen.value = new Set();
}

/** Escape in the rows: nothing chosen; false when nothing was. */
export function unchoose(): boolean {
  if (chosen.value.size === 0) return false;
  clear();
  return true;
}

/** Walks the library folders again: a file found at its path is no longer missing. */
export async function lookAgain(): Promise<void> {
  looking.value = true;
  asking = true;
  endedSince.clear();
  try {
    await api.rescan();
    for (const dir of await api.libraryDirs()) {
      if (underWay(dir.state) && !endedSince.has(dir.path)) walking.add(dir.path);
    }
  } catch (err) {
    looking.value = false;
    problem.complain(err);
  } finally {
    asking = false;
  }
  settle();
}

/** "Remove from the library": asks first, as it can't be undone. */
export function askRemove(): void {
  if (chosen.value.size > 0) asked.value = true;
}

/** The question was turned down: nothing is removed. */
export function cancelRemove(): void {
  asked.value = false;
}

/** Removes the chosen files from the library once asked. A file on disk again is kept, and the toast gives both counts. */
export async function remove(): Promise<void> {
  asked.value = false;
  const ids = [...chosen.value];
  if (ids.length === 0) return;
  try {
    const done = await api.removeMissing(ids);
    if (done.back > 0 && done.removed.length > 0)
      say({ kind: "missingKept", removed: done.removed.length, back: done.back });
    else if (done.back > 0) say({ kind: "back", count: done.back });
    else say({ kind: "removed", count: done.removed.length });
  } catch (err) {
    problem.complain(err);
  }
  await reload();
}

// Kept up to date with Go (live.ts).
live("missing", { listen, readAgain: () => void refresh() });
