// The commands every menu of a folder has for its subfolders and for
// importing (boards 54, 55 and 90): "Import a folder here, with tags…"
// (Ctrl+I), only on a folder of the library that is not left out, then
// "Copy files from subfolders here…", greyed on a folder without
// subfolders; then "Describe this folder…" on a library folder while a
// description model is in use (board 97); "Write metadata files…" on any
// folder (board 118); "Look for sequences here" on a library folder not
// left out (board 126).

import type { DirNode } from "../api";
import * as cu from "../copyup";
import * as ask from "../describeask";
import * as fi from "../folderimport";
import * as meta from "../metafiles";
import * as seq from "../sequences";
import { t } from "../i18n";
import type { MenuEntry } from "../ui";

export type FolderCommand = "copyUp" | "importHere" | "describeDir" | "metadataDir" | "lookSequences";

const commands: readonly string[] = ["copyUp", "importHere", "describeDir", "metadataDir", "lookSequences"];

export const isFolderCommand = (command: string): command is FolderCommand => commands.includes(command);

/** "Describe this folder…" on a library folder not left out, while a description model is in use. */
function describeItems(dir: DirNode): MenuEntry<FolderCommand>[] {
  if (!dir.library || dir.excluded || !ask.inUse()) return [];
  return [{ value: "describeDir", label: t("describeAsk.menu.dir") }];
}

/** "Write metadata files…" on any folder but a drive and one Windows refuses (board 118). */
const metadataItems = (dir: DirNode): MenuEntry<FolderCommand>[] =>
  dir.parent === 0 || dir.denied ? [] : [{ value: "metadataDir", label: t("metafiles.menu") }];

/** "Look for sequences here" on a library folder not left out (board 126). */
const lookItems = (dir: DirNode): MenuEntry<FolderCommand>[] =>
  !dir.library || dir.excluded ? [] : [{ value: "lookSequences", label: t("sequences.look.menu") }];

/** The items for a folder. */
export function folderCommandItems(dir: DirNode): MenuEntry<FolderCommand>[] {
  const copyUp: MenuEntry<FolderCommand> = { value: "copyUp", label: t("copyUp.menu"), disabled: !dir.hasChildren };
  const rest = [...describeItems(dir), ...lookItems(dir), ...metadataItems(dir)];
  if (!fi.takesImport(dir)) return [copyUp, ...rest];
  return [{ value: "importHere", label: t("folderImport.menu"), hint: t("key.importHere") }, copyUp, ...rest];
}

/** Runs one of them on the folder. */
export function runFolderCommand(command: FolderCommand, dir: DirNode): void {
  if (command === "copyUp") void cu.begin({ id: dir.id, name: dir.name });
  else if (command === "describeDir") ask.askFolder(dir.id);
  else if (command === "metadataDir") meta.openFolder(dir.id);
  else if (command === "lookSequences") void seq.lookHere(dir.id);
  else void fi.begin(dir.path, t("folderImport.pickFrom"));
}
