// The commands every menu of a folder has for its subfolders and for
// importing (boards 54, 55 and 90): "Import a folder here, with tags…"
// (Ctrl+I), only on a folder of the library that is not left out, then
// "Copy files from subfolders here…", greyed on a folder without
// subfolders; then "Describe this folder…" on a library folder while a
// description model is in use (board 97); "Look for sequences here" on a
// library folder not left out (board 126); "Write metadata files…" on any
// folder (board 118).

import type { DirNode } from "../api";
import { handle, isCommand, run, type CommandId } from "../commands";
import { hintOf } from "../commandtext";
import * as cu from "../copyup";
import * as ask from "../describeask";
import * as fi from "../folderimport";
import * as meta from "../metafiles";
import * as seq from "../sequences";
import { t } from "../i18n";
import type { MenuEntry } from "../ui";
import { commandItem } from "./commandLines";

/** What the lines run: the commands of a folder (commands.ts). */
export type FolderCommand = CommandId<"folder">;

export const isFolderCommand = (command: string): command is FolderCommand => isCommand("folder", command);

handle("folder", {
  importHere: (dir) => void fi.begin(dir.path, t("folderImport.pickFrom")),
  copyUp: { run: (dir) => void cu.begin({ id: dir.id, name: dir.name }), enabled: (dir) => dir.hasChildren },
  describeDir: (dir) => ask.askFolder(dir.id),
  metadataDir: (dir) => meta.openFolder(dir.id),
  lookSequences: (dir) => void seq.lookHere(dir.id),
});

/** "Describe this folder…" on a library folder not left out, while a description model is in use. */
function describeItems(dir: DirNode): MenuEntry<FolderCommand>[] {
  if (!dir.library || dir.excluded || !ask.inUse()) return [];
  return [commandItem("folder", "describeDir", {}, dir)];
}

/** "Look for sequences here" on a library folder not left out (board 126). */
const lookItems = (dir: DirNode): MenuEntry<FolderCommand>[] =>
  !dir.library || dir.excluded ? [] : [commandItem("folder", "lookSequences", {}, dir)];

/** "Write metadata files…" on any folder but a drive and one Windows refuses (board 118). */
const metadataItems = (dir: DirNode): MenuEntry<FolderCommand>[] =>
  dir.parent === 0 || dir.denied ? [] : [commandItem("folder", "metadataDir", {}, dir)];

/**
 * The items for a folder. `keyed` where the folder is the one Ctrl+I
 * imports into (the one selected alone, or the open one with nothing
 * selected): there the import's line has the key; on any other folder (the
 * tree's) the key would import somewhere else, and none is written.
 */
export function folderCommandItems(dir: DirNode, keyed = false): MenuEntry<FolderCommand>[] {
  const copyUp = commandItem("folder", "copyUp", {}, dir);
  if (!fi.takesImport(dir)) return [copyUp, ...describeItems(dir), ...lookItems(dir), ...metadataItems(dir)];
  const key = keyed ? hintOf("browser", "importHere") : undefined;
  return [
    commandItem("folder", "importHere", key === undefined ? {} : { hint: key }, dir),
    copyUp,
    ...describeItems(dir),
    ...lookItems(dir),
    ...metadataItems(dir),
  ];
}

/** Runs one of them on the folder. */
export function runFolderCommand(command: FolderCommand, dir: DirNode): void {
  run("folder", command, dir);
}
