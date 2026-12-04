// The context menu: on a file or a folder, and on the empty part of the
// folder; on a file in a collection, its own (board 41). Undo, Redo and
// Show history come first (board 42). It floats over everything; a press
// anywhere else closes it.

import type { JSX } from "preact";
import * as act from "../actions";
import { canPaste } from "../clipboard";
import * as describing from "../describing";
import * as meta from "../metafiles";
import * as seq from "../sequences";
import * as suggesting from "../suggesting";
import { listsCollection } from "../filter";
import { t } from "../i18n";
import { allowDelete } from "../settings";
import type { MenuEntry } from "../ui";
import { MenuAt } from "./MenuAt";
import * as s from "../state";
import {
  collectionSubmenu,
  isUndoCommand,
  pickedId,
  runUndo,
  undoItems,
  type CollectionPick,
  type UndoCommand,
  isPhotoPick,
  photoSubmenu,
  runPhotoPick,
  type PhotoPick,
} from "./menuParts";
import { folderCommandItems, isFolderCommand, runFolderCommand, type FolderCommand } from "./folderCommands";
import { pictureItems } from "./pictureLines";

type MenuCommand =
  | "open"
  | "reveal"
  | "copyPath"
  | "refresh"
  | "delete"
  | "tags"
  | "rename"
  | "newFolder"
  | "cut"
  | "copy"
  | "paste"
  | "pasteInto"
  | "togglePin"
  | "favourite"
  | "showInFolder"
  | "toStart"
  | "toEnd"
  | "removeFromCollection"
  | "recycle"
  | "similar"
  | "palette"
  | "describe"
  | "suggest"
  | "makeSequence"
  | "addToSequence"
  | "explainSequence"
  | "metadataFiles"
  | FolderCommand
  | UndoCommand
  | CollectionPick
  | PhotoPick;

/** Cut and Copy, and Paste into a folder while something waits to be pasted. */
function moveItems(): MenuEntry<MenuCommand>[] {
  const into: MenuEntry<MenuCommand>[] = act.canPasteInto()
    ? [{ value: "pasteInto", label: t("action.pasteInto"), hint: t("key.paste") }]
    : [];
  const dir = act.oneDir();
  return [
    { value: "cut", label: t("action.cut"), hint: t("key.cut") },
    { value: "copy", label: t("action.copy"), hint: t("key.copy") },
    ...(dir ? folderCommandItems(dir) : []),
    ...into,
  ];
}

/** Last in the menu while a file is selected; greyed, with the reason, while deleting is switched off (board 129). */
function deleteItems(): MenuEntry<MenuCommand>[] {
  if (act.selectedFiles().length === 0) return [];
  return ["-", recycleItem("delete", t("key.delete"))];
}

/** "Move to the recycle bin": with its key, or greyed with "Switched off in Settings" (board 129), as Duplicates' bin. */
function recycleItem(value: "delete" | "recycle", key?: string): MenuEntry<MenuCommand> {
  if (!allowDelete()) return { value, label: t("action.recycle"), hint: t("dupes.copy.binOff"), disabled: true };
  return { value, label: t("action.recycle"), danger: true, ...(key ? { hint: key } : {}) };
}

/** "Add to favourites" (S), or "Take out of favourites" when every selected file is in. */
function favouriteItem(): MenuEntry<MenuCommand> {
  const label = act.allFavourite() ? t("action.unfavourite") : t("action.favourite");
  return { value: "favourite", label, hint: t("key.favourite") };
}

/** The first lines of the menu of the files selected (board 71), then the screen's own; a file whose row is not read yet counts as an image. */
function pictureMenu(own: readonly MenuEntry<MenuCommand>[]): MenuEntry<MenuCommand>[] {
  const asked = act.similarAsked(act.selectedFiles());
  return pictureItems<MenuCommand>(asked.rows, own, asked.files);
}

/** "Make a sequence" and "Why isn't this a sequence?" while two or more files are picked (boards 117, 127), "Add to a sequence…" from one (board 128). */
function sequenceItems(): MenuEntry<MenuCommand>[] {
  const add: MenuEntry<MenuCommand> = { value: "addToSequence", label: t("sequences.addTo.menu") };
  if (!act.canMakeSequence()) return [add];
  const count = act.selectedFiles().length;
  return [
    { value: "makeSequence", label: t("action.makeSequenceOf", { count }) },
    add,
    { value: "explainSequence", label: t("sequences.explain.menu") },
  ];
}

/** "Describe now", while a description model is in use (board 83). */
const describeItems = (): MenuEntry<MenuCommand>[] =>
  describing.inUse() ? [{ value: "describe", label: t("action.describeNow") }] : [];

/** "Suggest tags", while an image similarity model is in use (boards 27, 91). */
const suggestItems = (): MenuEntry<MenuCommand>[] =>
  suggesting.offered() ? [{ value: "suggest", label: t("action.suggestTags") }] : [];

/** Tags, Add to favourites and Add to a collection ›, Suggest tags, Describe now and Write metadata files…, while a file is selected (boards 41, 83, 91, 118). */
function tagItems(): MenuEntry<MenuCommand>[] {
  if (act.selectedFiles().length === 0) return [];
  return [
    "-",
    { value: "tags", label: t("tags.title"), hint: t("key.tag") },
    favouriteItem(),
    collectionSubmenu(false),
    ...sequenceItems(),
    ...suggestItems(),
    ...describeItems(),
    { value: "metadataFiles", label: t("metafiles.menu") },
  ];
}

/** "Photo tagger ›" while library folders are selected (board 48). */
function photoItems(): MenuEntry<MenuCommand>[] {
  const dirs = act.selectedLibraryDirs();
  return dirs.length === 0 ? [] : ["-", photoSubmenu<MenuCommand>(dirs.map((d) => d.path))];
}

/** Pin to sidebar, or Unpin when every selected entry has a pin (board 34). */
function pinItem(): MenuEntry<MenuCommand> {
  const label = act.pinnedAlready() ? t("pins.menu.unpinSelected") : t("pins.menu.pin");
  return { value: "togglePin", label, hint: t("key.pin") };
}

/** On a file in a collection (board 41): the picture's first lines, then Remove from this collection, which is what Delete does; the recycle bin is apart. */
function inCollectionItems(): MenuEntry<MenuCommand>[] {
  const order: MenuEntry<MenuCommand>[] = s.yourOrder()
    ? [{ value: "toStart", label: t("action.toStart") }, { value: "toEnd", label: t("action.toEnd") }, "-"]
    : [];
  return pictureMenu([
    ...undoItems(),
    { value: "showInFolder", label: t("action.showInFolder") },
    "-",
    favouriteItem(),
    collectionSubmenu(false),
    "-",
    ...order,
    { value: "removeFromCollection", label: t("action.removeFromCollection"), hint: t("key.delete"), active: true },
    recycleItem("recycle"),
  ]);
}

/** What the selection bar offers on files and folders: copying the path, the pin, moving, renaming, tags, the photo tagger and the bin. */
function ownItems(): MenuEntry<MenuCommand>[] {
  return [
    { value: "copyPath", label: t("action.copyPath"), hint: t("key.copyPath") },
    pinItem(),
    "-",
    ...moveItems(),
    { value: "rename", label: t("action.rename"), hint: t("key.rename") },
    ...tagItems(),
    ...photoItems(),
    ...deleteItems(),
  ];
}

/** On a file: the picture's first lines (board 71), then undo and the rest; on folders alone, undo, Open and Show in Explorer first. */
function entryItems(): MenuEntry<MenuCommand>[] {
  if (listsCollection(s.filter.value)) return inCollectionItems();
  if (act.selectedFiles().length > 0) return pictureMenu([...undoItems(), ...ownItems()]);
  return [
    ...undoItems(),
    { value: "open", label: t("action.open"), hint: t("key.open"), active: true },
    { value: "reveal", label: t("action.reveal") },
    ...ownItems(),
  ];
}

/** On the empty part: Paste, greyed while nothing waits, then the open folder itself. */
function folderItems(): MenuEntry<MenuCommand>[] {
  return [
    ...undoItems(),
    { value: "paste", label: t("action.paste"), hint: t("key.paste"), disabled: !canPaste() },
    "-",
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyFolderPath"), hint: t("key.copyPath") },
    { value: "newFolder", label: t("action.newFolder"), hint: t("key.newFolder") },
    ...openFolderItems(),
    "-",
    { value: "refresh", label: t("action.refresh"), hint: t("key.refresh") },
  ];
}

/** The open folder's own: copying from its subfolders and importing into it. */
function openFolderItems(): MenuEntry<MenuCommand>[] {
  const here = s.location.value?.dir;
  if (!here) return [];
  return folderCommandItems({ ...here, hasChildren: here.hasChildren || s.dirs().length > 0 });
}

/** The commands of collections (board 41), which the key map does not name. */
type Collected = CollectionPick | "showInFolder" | "toStart" | "toEnd" | "removeFromCollection" | "recycle";

const collected: ReadonlySet<string> = new Set(["showInFolder", "toStart", "toEnd", "removeFromCollection", "recycle"]);

const isCollected = (command: MenuCommand): command is Collected =>
  collected.has(command) || command.startsWith("collection.");

/** What the commands of a collection do: the submenu, the order, removing, the bin, and the file's folder. */
function chooseCollected(command: Collected): void {
  const id = pickedId(command);
  if (id !== undefined) act.addToCollection(id);
  else if (command === "collection.new") act.newCollection();
  else if (command === "toStart" || command === "toEnd") act.moveInCollection(command === "toStart" ? "start" : "end");
  else if (command === "removeFromCollection") act.askDelete();
  else if (command === "recycle") act.askRecycle();
  else if (command === "showInFolder") void act.showInFolder();
}

function choose(command: MenuCommand, onEntry: boolean): void {
  if (isFolderCommand(command)) {
    const dir = onEntry ? act.oneDir() : s.location.value?.dir;
    if (dir) runFolderCommand(command, dir);
  } else if (isUndoCommand(command)) runUndo(command);
  else if (isPhotoPick(command)) runPhotoPick(command, act.selectedLibraryDirs());
  else if (isCollected(command)) chooseCollected(command);
  else if (command === "open") act.openTarget();
  else if (command === "describe") void describing.describeNow(act.selectedFiles());
  else if (command === "suggest") void suggesting.suggestTags(act.selectedFiles());
  else if (command === "makeSequence") act.makeSequence();
  else if (command === "addToSequence") seq.askAdd(act.selectedFiles());
  else if (command === "explainSequence") seq.explain(act.selectedFiles());
  else if (command === "metadataFiles") meta.openFiles(act.selectedFiles());
  else act.run(command);
}

/** The open context menu, or nothing. */
export function ContextMenu(): JSX.Element | null {
  const open = act.menu.value;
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
