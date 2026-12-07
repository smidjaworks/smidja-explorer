// The context menu of a folder in the tree (design board 26), with the
// photo tagger's rule on a library folder (board 48).

import type { JSX } from "preact";
import { t } from "../i18n";
import { commandItem, type LineLook } from "./commandLines";
import * as tm from "../treemenu";
import type { DirNode } from "../api";
import type { MenuEntry } from "../ui";
import { isPhotoPick, photoSubmenu, runPhotoPick, type PhotoPick } from "./menuParts";
import { folderCommandItems, isFolderCommand, runFolderCommand, type FolderCommand } from "./folderCommands";
import { MenuAt } from "./MenuAt";

/** The menu's entries; leaving out and taking off the list are greyed where they do not apply. */
function items(node: DirNode): MenuEntry<tm.TreeCommand | PhotoPick | FolderCommand>[] {
  const photo: MenuEntry<tm.TreeCommand | PhotoPick | FolderCommand>[] =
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
  ];
}

/** Runs a command of the menu; a photo rule is set on the folder. */
function choose(command: tm.TreeCommand | PhotoPick | FolderCommand, node: DirNode): void {
  if (isFolderCommand(command)) runFolderCommand(command, node);
  else if (isPhotoPick(command)) runPhotoPick(command, [node]);
  else tm.run(command, node);
}

/** The open menu of a folder of the tree, or nothing. */
export function TreeMenu(): JSX.Element | null {
  const open = tm.menu.value;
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
