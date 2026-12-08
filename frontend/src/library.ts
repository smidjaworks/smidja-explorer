// The library folders: the folders whose files are walked in the background
// (ADR 0025). The settings list them; the Go side decides what may be one.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { live } from "./live";
import * as s from "./state";
import * as problem from "./problem";
import { say } from "./notice";
import * as boot from "./boot";
import * as sources from "./sources";
import * as undo from "./undo";

/** The library folders, by path. Empty until the settings have asked for them. */
export const folders = signal<readonly api.LibraryDir[]>([]);

const refusal = failure();
/** Why the last folder could not be added or removed; null when nothing went wrong. */
export const refused = refusal.error;
/** Closes the note on a refused folder. */
export const dismiss = refusal.dismiss;

const same = (a: string, b: string): boolean => a.toLowerCase() === b.toLowerCase();

/** A walk that has ended, well or not. */
const ended = (state: string): boolean => state !== "waiting" && state !== "scanning";

/** The library folders that overlap the data or the models folder, made before Go refused it (board 160); said until gone. */
export const overlaps = signal<readonly api.FolderOverlap[]>([]);

/** Reads the list again, and the overlaps with the app's folders. */
export async function load(): Promise<void> {
  await api.failInto(refused, async () => {
    const [dirs, overlapping] = await Promise.all([api.libraryDirs(), api.folderOverlaps()]);
    folders.value = dirs;
    overlaps.value = overlapping;
  });
}

/** The list changed: the settings and the tree both show it, and the sites and batches count its files only. */
async function changed(): Promise<void> {
  await Promise.all([load(), boot.reloadRoots(), sources.load()]);
}

/** Asks for a folder with the dialog of the system and adds it. A cancelled dialog changes nothing. */
export async function add(title: string): Promise<void> {
  await api.failInto(refused, async () => {
    const path = await api.pickFolder(title);
    if (!path) return;
    refused.value = null;
    await api.addLibraryDir(path);
    await changed();
    say({ kind: "libraryAdded" });
  });
}

/** Adds the open folder to the library, from the banner over it (board 2); a toast leads to the Queue. A refusal shows as the window's problem. */
export async function addOpenFolder(): Promise<void> {
  const path = s.location.value?.dir.path;
  if (!path) return;
  await problem.attempt(async () => {
    await api.addLibraryDir(path);
    await changed();
    s.refresh();
    say({ kind: "libraryAdded" });
  });
}

/** Looks again for library folders that could not be reached (board 8): they are walked, and the tree and the open folder read again. */
export async function lookAgain(): Promise<void> {
  await problem.attempt(async () => {
    await api.rescan();
    await boot.reloadRoots();
    s.refresh();
  });
}

/** Takes a folder out of the library, asked first (leaving.ts); the step's toast offers Undo. Nothing stored for its files is removed now. */
export async function remove(path: string): Promise<void> {
  await refusal.run(async () => {
    await api.removeLibraryDir(path);
    await changed();
  });
}

/** A walk moved on: its row shows it, and a walk that ended has new counts to read. */
export function onScan(status: api.ScanStatus): void {
  const known = folders.value.some((f) => same(f.path, status.path));
  folders.value = folders.value.map((f) =>
    same(f.path, status.path) ? { ...f, state: status.state, scanned: status.files } : f,
  );
  if (!known || ended(status.state)) void load();
}

/** Starts listening to the walks, and to the changes on disk they find. */
export function start(): void {
  api.onLibraryScan(onScan);
  api.onDirsChanged(s.changedOnDisk);
  api.onFilesReset(s.reloadAfterDisk);
  // An undo or a redo may put a library folder back or take one out again (board 170).
  undo.onWalked(() => void changed());
}

// Kept up to date with Go (live.ts).
live("library", { early: start }); // the library's walks, followed from before Boot
