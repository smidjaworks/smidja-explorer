// The context menu of a folder in the tree (design board 26, "Menu on a
// folder in the tree"): a new tab, Explorer, the path, a pin (board 34),
// leaving it out of the library or taking a library folder off the list, and
// looking for changes.

import { samePath } from "./folderpath";
import * as api from "./api";
import type { DirNode } from "./api";
import { handle, run as runCommand, type CommandId } from "./commands";
import { t } from "./i18n";
import * as leaving from "./leaving";
import * as lib from "./library";
import * as pins from "./pins";
import { menuState } from "./menus";
import * as nsfw from "./nsfw";
import * as s from "./state";
import * as problem from "./problem";
import * as tabs from "./tabs";
import * as tree from "./treeState";

/** What the menu runs: the commands of a folder of the tree (commands.ts). */
export type TreeCommand = CommandId<"tree">;

/** The open menu: where, and on which folder. */
export const { menu, open, close } = menuState<{ node: DirNode }>();

/** True for a folder with a pin: the menu offers Unpin. */
export const isPinned = (node: DirNode): boolean =>
  pins.pinFor(pins.list.value, { kind: "dir", id: node.id }) !== undefined;

/** True for a folder on the list of library folders. */
export const isLibraryRoot = (node: DirNode): boolean => lib.folders.value.some((f) => samePath(f.path, node.path));

/** True for a folder inside a library folder, not one of the list, not left out yet: it can be left out. */
export const canExclude = (node: DirNode): boolean => node.library && !node.excluded && !isLibraryRoot(node);

/** True for a folder that can be marked NSFW: not a drive, and not one inside a marked folder. */
export const canMark = (node: DirNode): boolean => node.parent !== 0 && nsfw.above(node) === null;

/** Runs a command on the folder its menu was opened on. A refusal shows as the window's problem. */
export function run(command: TreeCommand, node: DirNode): void {
  runCommand("tree", command, node);
}

/** A command of the tree's menu: what it does to the folder, a refusal shown as the window's problem. */
const attempt =
  (act: (node: DirNode) => Promise<unknown>) =>
  (node: DirNode): void =>
    void problem.attempt(async () => {
      await act(node);
    });

/** Reads the folder again: the library is scanned when it is in it, the tree's list of its folders, and the folder when it is open. */
async function lookAgain(node: DirNode): Promise<void> {
  if (node.library) await api.rescan();
  if (tree.children.value.has(node.id)) tree.load(node.id);
  if (s.location.value?.dir.id === node.id) s.refresh();
}

/** Asks before the folder is left out (board 170), then reads again what shows it. */
async function exclude(node: DirNode): Promise<void> {
  await leaving.askExclude(node.path, () => {
    if (node.parent !== 0 && tree.children.value.has(node.parent)) tree.load(node.parent);
  });
}

handle("tree", {
  newTab: attempt((node) => tabs.openFolder(node.path, node.name)),
  reveal: attempt((node) => api.revealDir(node.id)),
  copyPath: attempt((node) => api.copyPaths([], [node.id])),
  pin: {
    run: attempt((node) => pins.togglePinned([{ kind: "dir", id: node.id }])),
    label: (node) => t(isPinned(node) ? "pins.menu.unpinSelected" : "pins.menu.pin"),
  },
  nsfw: { run: (node) => void nsfw.toggleDirs([node]), enabled: canMark },
  exclude: { run: attempt(exclude), enabled: canExclude },
  remove: { run: attempt((node) => leaving.askRemove(node.path)), enabled: isLibraryRoot },
  lookAgain: attempt(lookAgain),
});
