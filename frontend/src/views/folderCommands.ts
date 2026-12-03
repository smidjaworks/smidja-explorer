// The commands every menu of a folder has for its subfolders and for
// importing (boards 54, 55 and 90): "Import a folder here, with tags…"
// (Ctrl+I), only on a folder of the library that is not left out, then
// "Copy files from subfolders here…", greyed on a folder without
// subfolders.

import type { DirNode } from "../api";
import * as cu from "../copyup";
import * as fi from "../folderimport";
import { t } from "../i18n";
import type { MenuEntry } from "../ui";

export type FolderCommand = "copyUp" | "importHere";

export const isFolderCommand = (command: string): command is FolderCommand =>
  command === "copyUp" || command === "importHere";

/** The two items for a folder. */
export function folderCommandItems(dir: DirNode): MenuEntry<FolderCommand>[] {
  const copyUp: MenuEntry<FolderCommand> = { value: "copyUp", label: t("copyUp.menu"), disabled: !dir.hasChildren };
  if (!fi.takesImport(dir)) return [copyUp];
  return [{ value: "importHere", label: t("folderImport.menu"), hint: t("key.importHere") }, copyUp];
}

/** Runs one of them on the folder. */
export function runFolderCommand(command: FolderCommand, dir: DirNode): void {
  if (command === "copyUp") void cu.begin({ id: dir.id, name: dir.name });
  else void fi.begin(dir.path, t("folderImport.pickFrom"));
}
