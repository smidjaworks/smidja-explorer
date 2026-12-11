// What the three views of a folder share: what an item is, what a view is
// given to draw one, and the sections every view has: the folders, then the
// files, in one section or in one per date group (board 30).

import type { DirNode } from "../api";
import { isCutDir, isCutFile } from "../clipboard";
import type { FileGroup } from "../grouping";
import type { GridSection } from "../ui";
import { groupSections } from "./DateHeader";

/** A subfolder, or a file by its ID. */
export type Item = DirNode | number;

/** What a view is given to draw one entry. */
export interface CellProps {
  item: Item;
  selected: boolean;
  /** Its name is being changed: the view draws the name field in place of the name. */
  editing: boolean;
  /** It was cut and waits to be pasted: dimmed. */
  cut?: boolean;
  /** Its library folder cannot be reached: a file is drawn gone, without words, for the banner says it once. */
  gone?: boolean;
  /** The cursor is on it: an animated file's tile plays without the pointer (board 150). */
  cursor?: boolean;
}

/** How a view measures its cells: the same for folders and files unless it says otherwise. */
export type Measure = Pick<GridSection<Item>, "cellWidth" | "fixed" | "gap" | "rowHeight">;

/** Whether an entry was cut, waiting to be moved where it is pasted. */
export const isCutItem = (item: Item): boolean => (typeof item === "number" ? isCutFile(item) : isCutDir(item.id));

/** The id of the hidden words "Cut" that describe a cut entry to a screen reader; the open folder draws them once. */
export const CUT_NOTE = "files-cut-note";

export const FOLDERS = "folders";
export const FILES = "files";

/** The files a view is given: the whole list, and its date groups when they are shown. */
export interface Files {
  ids: readonly number[];
  groups: readonly FileGroup[] | null;
}

/**
 * The subfolders, then the files, with the same measures: the files in one
 * section without a heading, or one per date group under its header.
 */
export function twoSections(
  dirs: readonly DirNode[],
  files: Files,
  measure: Measure,
  table = false,
): GridSection<Item>[] {
  const folders: GridSection<Item> = { key: FOLDERS, items: dirs, ...measure };
  if (files.groups) return [folders, ...groupSections(files.groups, measure, table)];
  return [folders, { key: FILES, items: files.ids, ...measure }];
}
