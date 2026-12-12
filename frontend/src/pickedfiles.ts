// What every screen of files does with the files picked (board 112): Tags
// opens the tag editor of board 24 on them, the heart puts them in
// favourites or takes them out, "Add to a collection" puts them at its end,
// Describe now asks the description model, Copy path copies their paths.
// The browse grid's bar and menu, and those of Find similar, Palette like
// and a look-alike group, call these with their own files.

import * as coll from "./collections";
import * as describing from "./describing";
import { say } from "./notice";
import * as nsfw from "./nsfw";
import * as shellcalls from "./shellcalls";
import * as tagging from "./tagging";

/** T, the bar's Tags and the menu's: the tag editor on the files; nothing for none. */
export const editTags = (files: readonly number[]): void => tagging.openEditor(files);

/** S, the bar's heart and the menu's: the files go into favourites, or out when all are in. */
export const toggleFavourite = (files: readonly number[]): void => void coll.toggleFavourite(files);

/** NSFW and Shift N (board 232): the files are marked, or with every one marked the marks go. */
export const toggleNsfw = (files: readonly number[]): void => void nsfw.toggleFiles(files);

/** Whether every one of the files is in favourites: the heart offers to take them out. */
export const allFavourite = (files: readonly number[]): boolean => coll.allFavourite(files, coll.favourites.value);

/** Describe now, on the files (board 83). */
export const describeNow = (files: readonly number[]): void => void describing.describeNow(files);

/** Copy path: the paths of the files, one a line; the toast says how many. */
export async function copyPaths(files: readonly number[]): Promise<void> {
  if (files.length > 0 && (await shellcalls.copyPaths([...files], []))) say({ kind: "copied", count: files.length });
}
