// The context menu: on a file or a folder, and on the empty part of the
// folder; on a file in a collection, its own (board 41). Undo, Redo and
// Show history come first (board 42). Its lines are commands of the
// registry (commands.ts): the browser's, a folder's, undo's; the label, the
// key and whether a line is greyed come from there. It floats over
// everything; a press anywhere else closes it.

import * as groups from "../filegroups";
import type { JSX } from "preact";
import * as act from "../actions";
import * as cmp from "../compare";
import { enabled, isCommand, type CommandId } from "../commands";
import { listsCollection } from "../filter";
import { t } from "../i18n";
import type { MenuEntry } from "../ui";
import { MenuAt } from "./MenuAt";
import { row } from "../rows";
import * as s from "../state";
import * as sorting from "../sorting";
import * as filtering from "../filtering";
import { commandItem, type LineLook } from "./commandLines";
import {
  collectionSubmenu,
  isUndoCommand,
  pickedId,
  runUndo,
  undoLast,
  type CollectionPick,
  type UndoCommand,
  isPhotoPick,
  photoSubmenu,
  runPhotoPick,
  type PhotoPick,
} from "./menuParts";
import { folderCommandItems, isFolderCommand, runFolderCommand, type FolderCommand } from "./folderCommands";
import { dirsLook, filesLook } from "./nsfwLines";
import { similarOffer } from "./pictureLines";
import * as fs from "../findsimilar";
import { canGive } from "../tagpictureedit";
import { extensionsSubmenu, isExtensionPick, useCommandsOnOpen, type ExtensionPick } from "../extensioncommands";
import { runPick } from "../extensionruns";

/** A command of the browser. */
type Browse = CommandId<"browser">;

/** What a line of the menu is: a command of the browser, of a folder or of undo, or a pick of a submenu. */
type MenuCommand = Browse | FolderCommand | UndoCommand | CollectionPick | PhotoPick | ExtensionPick;

/** A command of the browser as a line. */
const line = (id: Browse, look?: LineLook): MenuEntry<MenuCommand> => commandItem("browser", id, look);

/** The lines of those commands that are offered now. */
const offered = (...ids: Browse[]): MenuEntry<MenuCommand>[] =>
  ids.filter((id) => enabled("browser", id)).map((id) => line(id));

/** Cut and Copy, what the folder selected alone has, and Paste into it while something waits to be pasted. */
function moveItems(): MenuEntry<MenuCommand>[] {
  const dir = act.oneDir();
  return [line("cut"), line("copy"), ...(dir ? folderCommandItems(dir, true) : []), ...offered("pasteInto")];
}

/** "Move to the recycle bin": with its key, or greyed with "Switched off in Settings" (board 129), as Duplicates' bin. */
const recycleItem = (id: "delete" | "recycle"): MenuEntry<MenuCommand> =>
  line(id, enabled("browser", id) ? { danger: true } : { reason: t("dupes.copy.binOff") });

/** Last in the menu while a file is selected; greyed, with the reason, while deleting is switched off (board 129). */
const deleteItems = (): MenuEntry<MenuCommand>[] =>
  act.selectedFiles().length === 0 ? [] : ["-", recycleItem("delete")];

/** "Extensions ›" on the files selected (board 195, 1), or on the one folder selected (11), before the recycle bin. */
function extensionItems(): MenuEntry<MenuCommand>[] {
  const files = act.selectedFiles();
  if (files.length > 0) return extensionsSubmenu<MenuCommand>("files", files.length);
  const dir = act.oneDir();
  return dir?.library ? extensionsSubmenu<MenuCommand>("folder", 0) : [];
}

/** Runs a line of "Extensions ›" on the files selected, else on the folder selected. */
function runExtension(pick: ExtensionPick): void {
  const files = act.selectedFiles();
  void runPick(pick, files.length > 0 ? { files } : { folder: act.oneDir()?.id ?? 0 });
}

/** Find similar ("Find images like these" on several), on Layout while the image model cannot run (board 221); none for files that are not images. */
function similarItems(asked: ReturnType<typeof act.similarAsked>): MenuEntry<MenuCommand>[] {
  const offer = similarOffer(asked.files, asked.rows);
  if (!offer) return [];
  return [line("similar", { label: offer.label })];
}

/** "Like this palette" on one image that is there (board 80). */
function paletteItems(asked: ReturnType<typeof act.similarAsked>): MenuEntry<MenuCommand>[] {
  const row = asked.files.length === 1 ? asked.rows.find((r) => r.id === asked.files[0]) : undefined;
  return row && fs.offered(row) ? [line("palette")] : [];
}

/** The first lines of the menu of the files selected (board 71), then the screen's own; a file whose row is not read yet counts as an image. */
function pictureMenu(own: readonly MenuEntry<MenuCommand>[]): MenuEntry<MenuCommand>[] {
  const asked = act.similarAsked(act.selectedFiles());
  return [
    line("open"),
    ...offered("openExternal"),
    ...similarItems(asked),
    ...paletteItems(asked),
    line("reveal", { hint: false }),
    "-",
    ...own,
  ];
}

/** Tags, Add to favourites, Add to a collection ›, NSFW (board 232), Make a sequence, Suggest tags, Describe now and Write metadata files…, while a file is selected (boards 41, 83, 91, 117, 118). */
function tagItems(): MenuEntry<MenuCommand>[] {
  if (act.selectedFiles().length === 0) return [];
  return [
    "-",
    line("tags"),
    compareItem(),
    line("favourite"),
    collectionSubmenu(false),
    nsfwItem(),
    ...tagPictureItems(),
    ...offered("makeSequence", "addToSequence", "explainSequence"),
    ...groupItems(),
    ...offered("suggest", "describe"),
    line("metadataFiles"),
  ];
}

/** NSFW on the files picked (board 232): pressed in when every one is marked. */
const nsfwItem = (): MenuEntry<MenuCommand> => line("nsfw", filesLook(act.nsfwTargets().files.map(row)));

/** "NSFW, with everything in it" on the folders picked alone, between rules. */
function nsfwDirItems(): MenuEntry<MenuCommand>[] {
  const { files, dirs } = act.nsfwTargets();
  return files.length > 0 || dirs.length === 0 ? [] : ["-", line("nsfw", dirsLook(dirs))];
}

/** "Use as the picture of a tag…" (board 231): on one image; greyed with its reason on several, none on a file that is no picture the app can draw. */
function tagPictureItems(): MenuEntry<MenuCommand>[] {
  const asked = act.similarAsked(act.selectedFiles());
  if (!asked.rows.some(canGive)) return [];
  return [line("tagPicture", asked.files.length === 1 ? {} : { reason: t("tagpic.use.one"), disabled: true })];
}

/** "Compare the picked" (board 220): greyed with its reason outside 2 to 4 files picked. */
function compareItem(): MenuEntry<MenuCommand> {
  const off = cmp.offReason(act.selectedFiles().length);
  return line("compare", off === undefined ? {} : { reason: off, disabled: true });
}

/** Group as one file…, greyed with its reason, and Ungroup (board 257), each only when offered. */
function groupItems(): MenuEntry<MenuCommand>[] {
  const off = groups.offReason(act.selectedFiles());
  return offered("groupFiles", "ungroupFiles").map((item) =>
    off !== undefined && item !== "-" && "value" in item && item.value === "groupFiles"
      ? { ...item, reason: t(`group.off.${off}`), disabled: true }
      : item,
  );
}

/** "Photo tagger ›" while library folders are selected (board 48). */
function photoItems(): MenuEntry<MenuCommand>[] {
  const dirs = act.selectedLibraryDirs();
  return dirs.length === 0 ? [] : ["-", photoSubmenu<MenuCommand>(dirs.map((d) => d.path))];
}

/** On a file in a collection (board 41): the picture's first lines, then Remove from this collection, which is what Delete does; the recycle bin is apart. */
function inCollectionItems(): MenuEntry<MenuCommand>[] {
  const order: MenuEntry<MenuCommand>[] = sorting.yourOrder() ? [line("toStart"), line("toEnd"), "-"] : [];
  return pictureMenu([
    line("showInFolder"),
    "-",
    line("favourite"),
    collectionSubmenu(false),
    nsfwItem(),
    ...tagPictureItems(),
    "-",
    ...order,
    line("delete", { active: true }),
    recycleItem("recycle"),
  ]);
}

/** What the selection bar offers on files and folders: copying the path, the pin, moving, renaming, tags, the photo tagger and the bin. */
function ownItems(): MenuEntry<MenuCommand>[] {
  return [
    line("copyPath"),
    line("togglePin"),
    ...nsfwDirItems(),
    "-",
    ...moveItems(),
    line("rename"),
    ...tagItems(),
    ...photoItems(),
    ...extensionItems(),
    ...deleteItems(),
  ];
}

/** On a file: the picture's first lines (board 71), then undo and the rest; on folders alone, undo, Open and Show in Explorer first. */
function entryItems(): MenuEntry<MenuCommand>[] {
  if (listsCollection(filtering.filter.value)) return inCollectionItems();
  if (act.selectedFiles().length > 0) return pictureMenu(ownItems());
  return [line("open", { active: true }), line("reveal", { hint: false }), ...ownItems()];
}

/** On the empty part: Paste, greyed while nothing waits, then the open folder itself. */
function folderItems(): MenuEntry<MenuCommand>[] {
  return [
    line("paste"),
    "-",
    line("reveal", { hint: false }),
    line("copyPath", { label: t("action.copyFolderPath") }),
    line("newFolder"),
    ...openFolderItems(),
    "-",
    line("refresh"),
    ...undoLast(),
  ];
}

/** The open folder's own: copying from its subfolders and importing into it. */
function openFolderItems(): MenuEntry<MenuCommand>[] {
  const here = s.location.value?.dir;
  if (!here) return [];
  return folderCommandItems({ ...here, hasChildren: here.hasChildren || s.dirs().length > 0 }, true);
}

/** A pick of "Add to a collection ›": into that collection, or a new one. */
function chooseCollection(pick: string): void {
  const id = pickedId(pick);
  if (id !== undefined) act.addToCollection(id);
  else if (pick === "collection.new") act.newCollection();
}

/** Runs the line chosen: a folder's command on the folder the menu is on, undo's, a pick of a submenu, else the browser's command. */
function choose(command: MenuCommand, onEntry: boolean): void {
  if (isFolderCommand(command)) {
    const dir = onEntry ? act.oneDir() : s.location.value?.dir;
    if (dir) runFolderCommand(command, dir);
  } else if (isExtensionPick(command)) runExtension(command);
  else if (isUndoCommand(command)) runUndo(command);
  else if (isPhotoPick(command)) runPhotoPick(command, act.selectedLibraryDirs());
  else if (isCommand("browser", command)) act.run(command);
  else chooseCollection(command);
}

/** The open context menu, or nothing. */
export function ContextMenu(): JSX.Element | null {
  const open = act.menu.value;
  useCommandsOnOpen(open);
  if (!open) return null;
  const onEntry = open.on === "entry";
  return (
    <MenuAt
      at={open.at}
      label={t(onEntry ? "menu.entry.label" : "menu.folder.label")}
      items={onEntry ? entryItems() : folderItems()}
      onSelect={(command) => choose(command, onEntry)}
      onClose={act.closeMenu}
    />
  );
}
