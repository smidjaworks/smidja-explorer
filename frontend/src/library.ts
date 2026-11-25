// The library folders: the folders whose files are walked in the background
// (ADR 0025). The settings list them; the Go side decides what may be one.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as s from "./state";

/** The library folders, by path. Empty until the settings have asked for them. */
export const folders = signal<readonly api.LibraryDir[]>([]);

/** Why the last folder could not be added or removed; null when nothing went wrong. */
export const refused = signal<api.ApiError | null>(null);

const same = (a: string, b: string): boolean => a.toLowerCase() === b.toLowerCase();

/** A walk that has ended, well or not. */
const ended = (state: string): boolean => state !== "waiting" && state !== "scanning";

/** Reads the list again. */
export async function load(): Promise<void> {
  try {
    folders.value = await api.libraryDirs();
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** The list changed: the settings and the tree both show it. */
async function changed(): Promise<void> {
  await Promise.all([load(), s.reloadRoots()]);
}

/** Asks for a folder with the dialog of the system and adds it. A cancelled dialog changes nothing. */
export async function add(title: string): Promise<void> {
  try {
    const path = await api.pickFolder(title);
    if (!path) return;
    refused.value = null;
    await api.addLibraryDir(path);
    await changed();
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

/** Adds the open folder to the library, from the banner over it (board 2). A refusal shows as the window's problem. */
export async function addOpenFolder(): Promise<void> {
  const path = s.location.value?.dir.path;
  if (!path) return;
  try {
    await api.addLibraryDir(path);
    await changed();
    s.refresh();
  } catch (err) {
    s.problem.value = api.toApiError(err);
  }
}

/** Looks again for library folders that could not be reached (board 8): they are walked, and the tree and the open folder read again. */
export async function lookAgain(): Promise<void> {
  try {
    await api.rescan();
    await s.reloadRoots();
    s.refresh();
  } catch (err) {
    s.problem.value = api.toApiError(err);
  }
}

/** Takes a folder out of the library. Nothing on disk and nothing stored for its files is removed. */
export async function remove(path: string): Promise<void> {
  try {
    refused.value = null;
    await api.removeLibraryDir(path);
    await changed();
  } catch (err) {
    refused.value = api.toApiError(err);
  }
}

export function dismiss(): void {
  refused.value = null;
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
}
