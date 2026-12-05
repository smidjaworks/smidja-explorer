// The menu of a tab in the window's strip (design board 148): pin or unpin
// it, close it, close the other tabs, or those left or right of it. A
// command with nothing to do is greyed; no command closes a pinned tab.

import { enabled, handle, run as runCommand, type CommandId } from "./commands";
import { menuState } from "./menus";
import * as tabs from "./tabs";

/** What the menu runs: the commands of a tab of the strip (commands.ts). */
export type TabCommand = CommandId<"tab">;

/** The open menu: where, and on which tab. */
export const { menu, open, close } = menuState<{ id: number }>();

/** A command of the menu, and whether it has nothing to do now. */
export interface TabMenuEntry {
  command: TabCommand;
  disabled: boolean;
}

/** The menu's commands for a tab, in order: the pin first, then the closes. */
export function entries(id: number): readonly TabMenuEntry[] {
  const order: readonly TabCommand[] = [
    tabs.isPinned(id) ? "unpin" : "pin",
    "close",
    "closeOthers",
    "closeLeft",
    "closeRight",
  ];
  return order.map((command) => ({ command, disabled: !enabled("tab", command, id) }));
}

handle("tab", {
  pin: (id) => tabs.setPinned(id, true),
  unpin: (id) => tabs.setPinned(id, false),
  close: { run: (id) => tabs.close(id), enabled: (id) => !tabs.isPinned(id) },
  closeOthers: { run: (id) => tabs.closeSide(id, "others"), enabled: (id) => tabs.closesAny(id, "others") },
  closeLeft: { run: (id) => tabs.closeSide(id, "left"), enabled: (id) => tabs.closesAny(id, "left") },
  closeRight: { run: (id) => tabs.closeSide(id, "right"), enabled: (id) => tabs.closesAny(id, "right") },
});

/** Runs a command on the tab its menu was opened on. */
export const run = (command: TabCommand, id: number): void => runCommand("tab", command, id);
