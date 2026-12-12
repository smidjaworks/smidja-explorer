// The lines of a picture's menu that act on the files picked (board 112):
// Tags (T), Add to favourites or Take out of favourites (S), "Add to a
// collection ›" and NSFW (board 232), after the picture's first lines and a rule, in the words
// and order of the browse grid's menu. Find similar's, Palette like's and a
// look-alike group's menus use them. Tags and the heart's line are the
// screen's own commands (commands.ts), on the files its keys T and S act
// on: the files the menu is on.

import type { FileRow } from "../api";
import { run } from "../commands";
import { t } from "../i18n";
import * as picked from "../pickedfiles";
import type { MenuEntry } from "../ui";
import { tableItem } from "./commandLines";
import { collectionSubmenu, pickedId, type CollectionPick } from "./menuParts";
import { filesLook } from "./nsfwLines";
import * as coll from "../collections";

/** The screens with these lines: each has the commands `tags`, `favourite` and `nsfw` with their keys. */
export type FileScope = "similar" | "lookalikes";

/** What the lines run. */
export type FileLine = "tags" | "favourite" | "nsfw" | CollectionPick;

/** Whether a menu's choice is one of these lines. */
export const isFileLine = (value: string): value is FileLine =>
  value === "tags" || value === "favourite" || value === "nsfw" || value.startsWith("collection.");

/** Tags, the heart's line and the collections' submenu, on the files a screen's commands act on; none for no file. */
export function fileLines(scope: FileScope, rows: readonly FileRow[]): MenuEntry<FileLine>[] {
  if (rows.length === 0) return [];
  const files = rows.map((r) => r.id);
  const label = picked.allFavourite(files) ? t("action.unfavourite") : t("action.favourite");
  return [
    { ...tableItem(scope, "tags"), value: "tags" },
    { ...tableItem(scope, "favourite", { label }), value: "favourite" },
    collectionSubmenu(false),
    { ...tableItem(scope, "nsfw", filesLook(rows)), value: "nsfw" },
  ];
}

/** Runs one of the lines: the screen's command on its files, or the files into a collection. */
export function runFileLine(scope: FileScope, command: FileLine, files: readonly number[]): void {
  if (command === "tags" || command === "favourite" || command === "nsfw") run(scope, command);
  else {
    const id = pickedId(command);
    if (id !== undefined) void coll.addTo(id, files);
    else coll.askNew(files);
  }
}
