// The menu of a tab in the window's strip (design board 148): pin or unpin
// it, close it, close the other tabs, or those left or right of it. A
// command with nothing to do is greyed; no command closes a pinned tab.

import { menuState } from "./menus";
import * as tabs from "./tabs";

export type TabCommand = "pin" | "unpin" | "close" | "closeOthers" | "closeLeft" | "closeRight";

/** The open menu: where, and on which tab. */
export const { menu, open, close } = menuState<{ id: number }>();

/** A command of the menu, and whether it has nothing to do now. */
export interface TabMenuEntry {
  command: TabCommand;
  disabled: boolean;
}

/** The menu's commands for a tab, in order: the pin first, then the closes. */
export function entries(id: number): readonly TabMenuEntry[] {
  const pinned = tabs.isPinned(id);
  return [
    { command: pinned ? "unpin" : "pin", disabled: false },
    { command: "close", disabled: pinned },
    { command: "closeOthers", disabled: !tabs.closesAny(id, "others") },
    { command: "closeLeft", disabled: !tabs.closesAny(id, "left") },
    { command: "closeRight", disabled: !tabs.closesAny(id, "right") },
  ];
}

const commands: Readonly<Record<TabCommand, (id: number) => void>> = {
  pin: (id) => tabs.setPinned(id, true),
  unpin: (id) => tabs.setPinned(id, false),
  close: (id) => tabs.close(id),
  closeOthers: (id) => tabs.closeSide(id, "others"),
  closeLeft: (id) => tabs.closeSide(id, "left"),
  closeRight: (id) => tabs.closeSide(id, "right"),
};

/** Runs a command on the tab its menu was opened on. */
export const run = (command: TabCommand, id: number): void => commands[command](id);
