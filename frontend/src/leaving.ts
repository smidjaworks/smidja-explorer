// Leaving the library (board 170): a library folder removed, or a folder
// inside one excluded, is asked first with how many files it holds and
// what is kept; the change is one step of undo, whose toast offers Undo.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as lib from "./library";
import * as problem from "./problem";

/** What leaving the library is asked about: a library folder removed, or a folder inside one excluded. */
export type LeavingKind = "remove" | "exclude";

/** The question open now: which folder, its name, and how many files of the library it holds. */
export interface Leaving {
  kind: LeavingKind;
  path: string;
  name: string;
  files: number;
}

/** The question open now; null while none is. */
export const asking = signal<Leaving | null>(null);

/** The last part of a path, the folder's name as the question says it. */
export function nameOf(path: string): string {
  const parts = path.split(/[\\/]/).filter((p) => p !== "");
  return parts[parts.length - 1] ?? path;
}

/** The folder's name as the question of excluding it says it: from its library folder down, as Reference\WIP. */
export function nameWithin(path: string): string {
  const root = lib.folders.value.find((f) => path.toLowerCase().startsWith(f.path.toLowerCase() + "\\"));
  return root ? `${nameOf(root.path)}\\${path.slice(root.path.length + 1)}` : nameOf(path);
}

/** Asks before a library folder leaves the library. */
export async function askRemove(path: string): Promise<void> {
  await problem.attempt(async () => {
    const files = await api.libraryFileCount(path);
    asking.value = { kind: "remove", path, name: nameOf(path), files };
  });
}

/** Asks before a folder inside a library folder is excluded; a folder with no files is excluded at once. */
export async function askExclude(path: string, after: () => void): Promise<void> {
  await problem.attempt(async () => {
    const files = await api.libraryFileCount(path);
    if (files === 0) {
      await exclude(path, after);
      return;
    }
    excludedAfter = after;
    asking.value = { kind: "exclude", path, name: nameWithin(path), files };
  });
}

let excludedAfter: () => void = () => undefined;

/** Excludes the folder and reads again what shows it. */
async function exclude(path: string, after: () => void): Promise<void> {
  await api.excludeDir(path);
  await lib.load();
  after();
}

/** The answer Remove from library or Exclude: the change is made, and its step's toast offers Undo. */
export async function confirm(): Promise<void> {
  const now = asking.value;
  asking.value = null;
  if (!now) return;
  if (now.kind === "remove") await lib.remove(now.path);
  else await problem.attempt(() => exclude(now.path, excludedAfter));
}

/** The answer Cancel: nothing changes. */
export function cancel(): void {
  asking.value = null;
}
