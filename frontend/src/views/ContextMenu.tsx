// The context menu: on a file or a folder, and on the empty part of the
// folder; on a file in a collection, its own (board 41). Undo, Redo and
// Show history come first (board 42). It floats over everything; a press
// anywhere else closes it.

import type { JSX } from "preact";
import * as act from "../actions";
import { canPaste } from "../clipboard";
import { listsCollection } from "../filter";
import { t } from "../i18n";
import { allowDelete } from "../settings";
import { Menu, type MenuEntry } from "../ui";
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
import { Popover } from "./Popover";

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
  | UndoCommand
  | CollectionPick
  | PhotoPick;

/** Cut and Copy, and Paste into a folder while something waits to be pasted. */
function moveItems(): MenuEntry<MenuCommand>[] {
  const into: MenuEntry<MenuCommand>[] = act.canPasteInto()
    ? [{ value: "pasteInto", label: t("action.pasteInto"), hint: t("key.paste") }]
    : [];
  return [
    { value: "cut", label: t("action.cut"), hint: t("key.cut") },
    { value: "copy", label: t("action.copy"), hint: t("key.copy") },
    ...into,
  ];
}

/** Last in the menu, and only while deleting is switched on and a file is selected. */
function deleteItems(): MenuEntry<MenuCommand>[] {
  if (!allowDelete() || act.selectedFiles().length === 0) return [];
  return ["-", { value: "delete", label: t("action.recycle"), hint: t("key.delete"), danger: true }];
}

/** "Add to favourites" (S), or "Take out of favourites" when every selected file is in. */
function favouriteItem(): MenuEntry<MenuCommand> {
  const label = act.allFavourite() ? t("action.unfavourite") : t("action.favourite");
  return { value: "favourite", label, hint: t("key.favourite") };
}

/** "Find similar" on a file, "Find images like these" on several (board 25). */
function similarItem(): MenuEntry<MenuCommand> {
  const label = act.selectedFiles().length > 1 ? t("action.findLikeThese") : t("action.findSimilar");
  return { value: "similar", label, hint: t("key.similar") };
}

/** Tags, Add to favourites and Add to a collection ›, while a file is selected (board 41); Find similar before them (board 25). */
function tagItems(): MenuEntry<MenuCommand>[] {
  if (act.selectedFiles().length === 0) return [];
  return [
    "-",
    similarItem(),
    { value: "tags", label: t("tags.title"), hint: t("key.tag") },
    favouriteItem(),
    collectionSubmenu(false),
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

/** On a file in a collection (board 41): Remove from this collection is what Delete does; the recycle bin is apart. */
function inCollectionItems(): MenuEntry<MenuCommand>[] {
  const recycle: MenuEntry<MenuCommand>[] = allowDelete()
    ? [{ value: "recycle", label: t("action.recycle"), danger: true }]
    : [];
  const order: MenuEntry<MenuCommand>[] = s.yourOrder()
    ? [{ value: "toStart", label: t("action.toStart") }, { value: "toEnd", label: t("action.toEnd") }, "-"]
    : [];
  return [
    ...undoItems(),
    { value: "open", label: t("action.open"), hint: t("key.open") },
    { value: "showInFolder", label: t("action.showInFolder") },
    similarItem(),
    "-",
    favouriteItem(),
    collectionSubmenu(false),
    "-",
    ...order,
    { value: "removeFromCollection", label: t("action.removeFromCollection"), hint: t("key.delete"), active: true },
    ...recycle,
  ];
}

/** On a file or a folder: what the selection bar offers, and Open. */
function entryItems(): MenuEntry<MenuCommand>[] {
  if (listsCollection(s.filter.value)) return inCollectionItems();
  return [
    ...undoItems(),
    { value: "open", label: t("action.open"), hint: t("key.open"), active: true },
    { value: "reveal", label: t("action.reveal") },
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

/** On the empty part: Paste, greyed while nothing waits, then the open folder itself. */
function folderItems(): MenuEntry<MenuCommand>[] {
  return [
    ...undoItems(),
    { value: "paste", label: t("action.paste"), hint: t("key.paste"), disabled: !canPaste() },
    "-",
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyFolderPath"), hint: t("key.copyPath") },
    { value: "newFolder", label: t("action.newFolder"), hint: t("key.newFolder") },
    "-",
    { value: "refresh", label: t("action.refresh"), hint: t("key.refresh") },
  ];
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

function choose(command: MenuCommand): void {
  act.closeMenu();
  if (isUndoCommand(command)) runUndo(command);
  else if (isPhotoPick(command)) runPhotoPick(command, act.selectedLibraryDirs());
  else if (isCollected(command)) chooseCollected(command);
  else if (command === "open") act.openTarget();
  else act.run(command);
}

/** The open context menu, or nothing. */
export function ContextMenu(): JSX.Element | null {
  const open = act.menu.value;
  if (!open) return null;
  const onEntry = open.on === "entry";
  return (
    <Popover at={open.at} onClose={act.closeMenu}>
      <Menu
        autoFocus
        aria-label={t(onEntry ? "menu.entry.label" : "menu.folder.label")}
        items={onEntry ? entryItems() : folderItems()}
        onSelect={choose}
        onClose={act.closeMenu}
      />
    </Popover>
  );
}
