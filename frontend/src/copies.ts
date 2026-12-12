// The copies of the library and the restore of one, as Settings › Data and
// thumbnails, the status bar and the Queue show them (board 122). Go makes
// the copies on its schedule and says when one starts and ends; a restore
// is only written for the next start, where the start-up window does it.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure as refusal } from "./apiError";
import * as problem from "./problem";
import { live } from "./live";

/** The copies; null until they are known. */
export const copies = signal<api.LibraryCopies | null>(null);
/** The copies the restore dialog lists, newest first; null while it is closed. */
export const choosing = signal<readonly api.LibraryCopy[] | null>(null);
/** The copy chosen in the restore dialog: its path. */
export const chosen = signal("");

/** How often the library is copied (D2); every day until the owner changes it. */
export const intervals = ["day", "week", "month", "off"] as const;
export type Interval = (typeof intervals)[number];
/** How many scheduled copies are kept (D3); 7 until the owner changes it. */
export const keeps = [1, 3, 7, 14, 30] as const;

let rev = -1;

/** Takes a status that is not older than the one shown. */
function take(next: api.LibraryCopies): void {
  if (next.rev < rev) return;
  rev = next.rev;
  copies.value = next;
}

/** Reads the copies and follows them. Returns the function that stops following. */
export function watch(): () => void {
  rev = -1;
  const off = api.onLibraryCopies(take);
  api.libraryCopies().then(take, problem.complain);
  return off;
}

/** Reads the copies again after a missed event; an older answer than the one shown is dropped. */
export function reread(): void {
  api.libraryCopies().then(take, problem.complain);
}

/** The interval as the setting offers it. */
export const interval = (c: api.LibraryCopies | null): Interval => intervals.find((i) => i === c?.every) ?? "day";

/** The count kept as the setting offers it. */
export const keep = (c: api.LibraryCopies | null): number => keeps.find((k) => k === c?.keep) ?? 7;

/** Stores the interval and the count; Go refuses what the setting does not offer. */
export async function setCopies(every: Interval, count: number): Promise<void> {
  await problem.attempt(() => api.setLibraryCopies({ every, keep: count }));
}

const folderRefusal = refusal();
/** Why the folder chosen cannot take the copies; null when it can. */
export const folderRefused = folderRefusal.error;
/** Closes the note on a refused folder. */
export const dismissFolder = folderRefusal.dismiss;

/** Asks for the folder of the copies with the system's dialog; Go refuses one they cannot go to. */
export async function chooseFolder(title: string): Promise<void> {
  let to = "";
  if (!(await folderRefusal.run(async () => (to = await api.pickFolder(title)))) || to === "") return;
  await folderRefusal.run(() => api.setCopiesFolder(to));
}

/** Has the copies go beside the library again. */
export async function folderBeside(): Promise<void> {
  await folderRefusal.run(() => api.setCopiesFolder(""));
}

/** Makes a copy now; the row waits for Go to say it runs. */
export async function copyNow(): Promise<void> {
  await problem.attempt(() => api.copyLibraryNow());
}

/** Opens the restore dialog with every copy, the newest chosen. */
export async function openRestore(): Promise<void> {
  await problem.attempt(async () => {
    const all = await api.copyList();
    chosen.value = all[0]?.path ?? "";
    choosing.value = all;
  });
}

/** Closes the restore dialog. */
export function closeRestore(): void {
  choosing.value = null;
}

/** Writes the chosen copy's restore; with restart the app starts again now. */
export async function restore(restart: boolean): Promise<void> {
  const path = chosen.value;
  if (path === "") return;
  if (await problem.attempt(() => api.restoreAtNextStart(path, restart))) closeRestore();
}

/** Clears the restore that waits. */
export async function cancelRestore(): Promise<void> {
  await problem.attempt(() => api.cancelRestore());
}

/** Writes the restore that waits again, now with a restart. */
export async function restartNow(): Promise<void> {
  const path = copies.value?.pending.path ?? "";
  if (path !== "") await problem.attempt(() => api.restoreAtNextStart(path, true));
}

/** The chosen copy, when it is in the list. */
export const chosenCopy = (): api.LibraryCopy | undefined => choosing.value?.find((c) => c.path === chosen.value);

/** The restore that waits for the next start; null when none does. */
export const pending = (c: api.LibraryCopies | null = copies.value): api.LibraryCopy | null =>
  c && c.pending.path !== "" ? c.pending : null;

/** What the row under the settings says. */
export type CopyLine =
  | { kind: "copying"; done: number; total: number }
  | { kind: "paused" }
  | { kind: "off" }
  | { kind: "never" }
  | { kind: "last"; at: number; bytes: number; count: number; total: number; chosen: boolean };

/** The row's state (board 122, 3): copying, paused, off, none yet, or the last copy. */
export function line(c: api.LibraryCopies | null): CopyLine {
  if (c?.running) return { kind: "copying", done: c.done, total: c.total };
  if (c?.paused) return { kind: "paused" };
  if (c?.every === "off") return { kind: "off" };
  if (!c || c.last.path === "") return { kind: "never" };
  return {
    kind: "last",
    at: c.last.madeMs,
    bytes: c.last.bytes,
    count: c.count,
    total: c.bytes,
    chosen: c.folder !== "",
  };
}

/** Why the last copy was not made, when it failed after the last one made. */
export function failure(c: api.LibraryCopies | null): api.CopyFailed | null {
  const f = c?.failed;
  return f === "check_failed" || f === "disk_full" || f === "folder_away" || f === "write_failed" ? f : null;
}

// Kept up to date with Go (live.ts).
live("copies", { readAgain: reread });
