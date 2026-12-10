// The context menu of a folder in the tree (design board 26), with the
// photo tagger's rule on a library folder (board 48) and the extensions'
// commands of a folder (board 195, 11).

import type { JSX } from "preact";
import { t } from "../i18n";
import { commandItem, type LineLook } from "./commandLines";
import * as tm from "../treemenu";
import type { DirNode } from "../api";
import type { MenuEntry } from "../ui";
import { isPhotoPick, photoSubmenu, runPhotoPick, type PhotoPick } from "./menuParts";
import { folderCommandItems, isFolderCommand, runFolderCommand, type FolderCommand } from "./folderCommands";
import { MenuAt } from "./MenuAt";
import {
  extensionsSubmenu,
  isExtensionPick,
  load as loadExtensionCommands,
  type ExtensionPick,
} from "../extensioncommands";
import { useEffect } from "preact/hooks";
import { runPick } from "../extensionruns";

/** What a line of the menu is. */
type TreePick = tm.TreeCommand | PhotoPick | FolderCommand | ExtensionPick;

/** The menu's entries; leaving out and taking off the list are greyed where they do not apply. */
function items(node: DirNode): MenuEntry<TreePick>[] {
  const photo: MenuEntry<TreePick>[] =
    node.library && !node.excluded ? ["-", photoSubmenu<tm.TreeCommand>([node.path])] : [];
  const line = (id: tm.TreeCommand, look?: LineLook): MenuEntry<tm.TreeCommand> => commandItem("tree", id, look, node);
  return [
    line("newTab", { active: true }),
    line("reveal"),
    line("copyPath"),
    line("pin"),
    ...folderCommandItems(node),
    "-",
    line("exclude"),
    line("remove"),
    "-",
    line("lookAgain"),
    ...photo,
    ...(node.library && !node.excluded ? extensionsSubmenu<TreePick>("folder", 0) : []), // board 195, 11
  ];
}

/** Runs a command of the menu; a photo rule is set on the folder. */
function choose(command: TreePick, node: DirNode): void {
  if (isExtensionPick(command)) void runPick(command, { folder: node.id });
  else if (isFolderCommand(command)) runFolderCommand(command, node);
  else if (isPhotoPick(command)) runPhotoPick(command, [node]);
  else tm.run(command, node);
}

/** The open menu of a folder of the tree, or nothing. */
export function TreeMenu(): JSX.Element | null {
  const open = tm.menu.value;
  // the extensions' commands read again as a menu opens: one switched on since shows in it
  useEffect(() => {
    if (open) void loadExtensionCommands();
  }, [open]);
  if (!open) return null;
  return (
    <MenuAt
      at={open.at}
      label={t("tree.menu.label", { name: open.node.name })}
      items={items(open.node)}
      onSelect={(command) => choose(command, open.node)}
      onClose={tm.close}
    />
  );
}
