// What the three views of a folder share: what an item is, what a view is
// given to draw one, and the two sections every view has.

import type { DirNode } from "../api";
import type { GridSection } from "../ui";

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
}

/** How a view measures its cells: the same for folders and files unless it says otherwise. */
export type Measure = Pick<GridSection<Item>, "cellWidth" | "rowHeight">;

export const FOLDERS = "folders";
export const FILES = "files";

/** The subfolders, then the files: two sections with the same measures and no headings. */
export function twoSections(dirs: readonly DirNode[], files: readonly number[], measure: Measure): GridSection<Item>[] {
  return [
    { key: FOLDERS, items: dirs, ...measure },
    { key: FILES, items: files, ...measure },
  ];
}
