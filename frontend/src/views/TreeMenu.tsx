// The context menu of a folder in the tree (design board 26).

import type { JSX } from "preact";
import { t } from "../i18n";
import * as tm from "../treemenu";
import { Menu, type MenuEntry } from "../ui";
import { Popover } from "./Popover";

/** The menu's entries; leaving out and taking off the list are greyed where they do not apply. */
function items(node: tm.OpenTreeMenu["node"]): MenuEntry<tm.TreeCommand>[] {
  return [
    { value: "newTab", label: t("tree.newTab"), active: true },
    { value: "reveal", label: t("action.reveal") },
    { value: "copyPath", label: t("action.copyPath") },
    { value: "pin", label: t(tm.isPinned(node) ? "pins.menu.unpinSelected" : "pins.menu.pin") },
    "-",
    { value: "exclude", label: t("tree.exclude"), disabled: !tm.canExclude(node) },
    { value: "remove", label: t("tree.remove"), disabled: !tm.isLibraryRoot(node) },
    "-",
    { value: "lookAgain", label: t("tree.lookAgain") },
  ];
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
        onSelect={(command) => void tm.run(command)}
        onClose={tm.close}
      />
    </Popover>
  );
}
