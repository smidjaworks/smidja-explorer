// The context menu of a folder in the tree (design board 26), with the
// photo tagger's rule on a library folder (board 48).

import type { JSX } from "preact";
import { t } from "../i18n";
import * as tm from "../treemenu";
import { Menu, type MenuEntry } from "../ui";
import { isPhotoPick, photoSubmenu, runPhotoPick, type PhotoPick } from "./menuParts";
import { folderCommandItems, isFolderCommand, runFolderCommand, type FolderCommand } from "./folderCommands";
import { Popover } from "./Popover";

/** The menu's entries; leaving out and taking off the list are greyed where they do not apply. */
function items(node: tm.OpenTreeMenu["node"]): MenuEntry<tm.TreeCommand | PhotoPick | FolderCommand>[] {
  const photo: MenuEntry<tm.TreeCommand | PhotoPick | FolderCommand>[] =
    node.library && !node.excluded ? ["-", photoSubmenu<tm.TreeCommand>([node.path])] : [];
  return [
    { value: "newTab", label: t("tree.newTab"), active: true },
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyPath") },
    { value: "pin", label: t(tm.isPinned(node) ? "pins.menu.unpinSelected" : "pins.menu.pin") },
    ...folderCommandItems(node),
    "-",
    { value: "exclude", label: t("tree.exclude"), disabled: !tm.canExclude(node) },
    { value: "remove", label: t("tree.remove"), disabled: !tm.isLibraryRoot(node) },
    "-",
    { value: "lookAgain", label: t("tree.lookAgain") },
    ...photo,
  ];
}

/** Runs a command of the menu; a photo rule is set on the folder. */
function choose(command: tm.TreeCommand | PhotoPick | FolderCommand, node: tm.OpenTreeMenu["node"]): void {
  if (isFolderCommand(command)) {
    tm.close();
    runFolderCommand(command, node);
    return;
  }
  if (!isPhotoPick(command)) {
    void tm.run(command);
    return;
  }
  tm.close();
  runPhotoPick(command, [node]);
}

/** The open menu of a folder of the tree, or nothing. */
export function TreeMenu(): JSX.Element | null {
  const open = tm.menu.value;
  if (!open) return null;
  return (
    <Popover at={open.at} onClose={tm.close}>
      <Menu
        autoFocus
        aria-label={t("tree.menu.label", { name: open.node.name })}
        items={items(open.node)}
        onSelect={(command) => choose(command, open.node)}
        onClose={tm.close}
      />
    </Popover>
  );
}
