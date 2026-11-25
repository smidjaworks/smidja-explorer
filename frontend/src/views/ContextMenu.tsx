// The context menu: on a file or a folder, and on the empty part of the
// folder. It floats over everything; a press anywhere else closes it.

import type { JSX } from "preact";
import * as act from "../actions";
import { canPaste } from "../clipboard";
import { t } from "../i18n";
import { allowDelete } from "../settings";
import { Menu, type MenuEntry } from "../ui";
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
  | "togglePin";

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

/** Tags, while a file is selected. */
function tagItems(): MenuEntry<MenuCommand>[] {
  if (act.selectedFiles().length === 0) return [];
  return ["-", { value: "tags", label: t("tags.title"), hint: t("key.tag") }];
}

/** Pin to sidebar, or Unpin when every selected entry has a pin (board 34). */
function pinItem(): MenuEntry<MenuCommand> {
  const label = act.pinnedAlready() ? t("pins.menu.unpinSelected") : t("pins.menu.pin");
  return { value: "togglePin", label, hint: t("key.pin") };
}

/** On a file or a folder: what the selection bar offers, and Open. */
function entryItems(): MenuEntry<MenuCommand>[] {
  return [
    { value: "open", label: t("action.open"), hint: t("key.open"), active: true },
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyPath"), hint: t("key.copyPath") },
    pinItem(),
    "-",
    ...moveItems(),
    { value: "rename", label: t("action.rename"), hint: t("key.rename") },
    ...tagItems(),
    ...deleteItems(),
  ];
}

/** On the empty part: Paste, greyed while nothing waits, then the open folder itself. */
function folderItems(): MenuEntry<MenuCommand>[] {
  return [
    { value: "paste", label: t("action.paste"), hint: t("key.paste"), disabled: !canPaste() },
    "-",
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyFolderPath"), hint: t("key.copyPath") },
    { value: "newFolder", label: t("action.newFolder"), hint: t("key.newFolder") },
    "-",
    { value: "refresh", label: t("action.refresh"), hint: t("key.refresh") },
  ];
}

function choose(command: MenuCommand): void {
  act.closeMenu();
  if (command === "open") act.openTarget();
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
