// The lines of a picture's menu that act on the files picked (board 112):
// Tags (T), Add to favourites or Take out of favourites (S), and "Add to a
// collection ›", after the picture's first lines and a rule, in the words
// and order of the browse grid's menu. Find similar's, Palette like's and a
// look-alike group's menus use them. Tags and the heart's line are the
// screen's own commands (commands.ts), on the files its keys T and S act
// on: the files the menu is on.

import { run } from "../commands";
import { t } from "../i18n";
import * as picked from "../pickedfiles";
import type { MenuEntry } from "../ui";
import { tableItem } from "./commandLines";
import { collectionSubmenu, pickedId, type CollectionPick } from "./menuParts";
import * as coll from "../collections";

/** The screens with these lines: each has the commands `tags` and `favourite` with their keys. */
export type FileScope = "similar" | "lookalikes";

/** What the lines run. */
export type FileLine = "tags" | "favourite" | CollectionPick;

/** Whether a menu's choice is one of these lines. */
export const isFileLine = (value: string): value is FileLine =>
  value === "tags" || value === "favourite" || value.startsWith("collection.");

/** Tags, the heart's line and the collections' submenu, on the files a screen's commands act on; none for no file. */
export function fileLines(scope: FileScope, files: readonly number[]): MenuEntry<FileLine>[] {
  if (files.length === 0) return [];
  const label = picked.allFavourite(files) ? t("action.unfavourite") : t("action.favourite");
  return [
    { ...tableItem(scope, "tags"), value: "tags" },
    { ...tableItem(scope, "favourite", { label }), value: "favourite" },
    collectionSubmenu(false),
  ];
}

/** Runs one of the lines: the screen's command on its files, or the files into a collection. */
export function runFileLine(scope: FileScope, command: FileLine, files: readonly number[]): void {
  if (command === "tags" || command === "favourite") run(scope, command);
  else {
    const id = pickedId(command);
    if (id !== undefined) void coll.addTo(id, files);
    else coll.askNew(files);
  }
}
