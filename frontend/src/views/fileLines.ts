// The lines of a picture's menu that act on the files picked (board 112):
// Tags (T), Add to favourites or Take out of favourites (S), and "Add to a
// collection ›", after the picture's first lines and a rule, in the words
// and order of the browse grid's menu. Find similar's, Palette like's and a
// look-alike group's menus use them.

import { t } from "../i18n";
import * as picked from "../pickedfiles";
import type { MenuEntry } from "../ui";
import { collectionSubmenu, pickedId, type CollectionPick } from "./menuParts";
import * as coll from "../collections";

/** What the lines run. */
export type FileLine = "tags" | "favourite" | CollectionPick;

/** Whether a menu's choice is one of these lines. */
export const isFileLine = (value: string): value is FileLine =>
  value === "tags" || value === "favourite" || value.startsWith("collection.");

/** Tags, the heart's line and the collections' submenu, on the files; none for no file. */
export function fileLines(files: readonly number[]): MenuEntry<FileLine>[] {
  if (files.length === 0) return [];
  const label = picked.allFavourite(files) ? t("action.unfavourite") : t("action.favourite");
  return [
    { value: "tags", label: t("tags.title"), hint: t("key.tag") },
    { value: "favourite", label, hint: t("key.favourite") },
    collectionSubmenu(false),
  ];
}

/** Runs one of the lines on the files. */
export function runFileLine(command: FileLine, files: readonly number[]): void {
  if (command === "tags") picked.editTags(files);
  else if (command === "favourite") picked.toggleFavourite(files);
  else {
    const id = pickedId(command);
    if (id !== undefined) void coll.addTo(id, files);
    else coll.askNew(files);
  }
}
