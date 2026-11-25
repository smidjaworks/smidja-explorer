// The context menu of a folder in the tree (design board 26, "Menu on a
// folder in the tree"): a new tab, Explorer, the path, a pin (board 34),
// leaving it out of the library or taking a library folder off the list, and
// looking for changes.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { DirNode } from "./api";
import * as lib from "./library";
import * as pins from "./pins";
import type { Point } from "./popup";
import * as s from "./state";
import * as tabs from "./tabs";
import * as tree from "./treeState";

export type TreeCommand = "newTab" | "reveal" | "copyPath" | "pin" | "exclude" | "remove" | "lookAgain";

/** The open menu: where, and on which folder. */
export interface OpenTreeMenu {
  at: Point;
  node: DirNode;
}

export const menu = signal<OpenTreeMenu | null>(null);

export function open(node: DirNode, at: Point): void {
  menu.value = { at, node };
}

export function close(): void {
  menu.value = null;
}

/** True for a folder with a pin: the menu offers Unpin. */
export const isPinned = (node: DirNode): boolean =>
  pins.pinFor(pins.list.value, { kind: "dir", id: node.id }) !== undefined;

/** True for a folder on the list of library folders. */
export const isLibraryRoot = (node: DirNode): boolean =>
  lib.folders.value.some((f) => f.path.toLowerCase() === node.path.toLowerCase());

/** True for a folder inside a library folder, not one of the list, not left out yet: it can be left out. */
export const canExclude = (node: DirNode): boolean => node.library && !node.excluded && !isLibraryRoot(node);

/** Runs a command on the folder of the menu and closes it. A refusal shows as the window's problem. */
export async function run(command: TreeCommand): Promise<void> {
  const node = menu.value?.node;
  close();
  if (!node) return;
  try {
    await commands[command](node);
  } catch (err) {
    s.complain(err);
  }
}

/** Reads the folder again: the library is scanned when it is in it, the tree's list of its folders, and the folder when it is open. */
async function lookAgain(node: DirNode): Promise<void> {
  if (node.library) await api.rescan();
  if (tree.children.value.has(node.id)) tree.load(node.id);
  if (s.location.value?.dir.id === node.id) s.refresh();
}

/** Leaves the folder out and reads again what shows it. */
async function exclude(node: DirNode): Promise<void> {
  await api.excludeDir(node.path);
  await lib.load();
  if (node.parent !== 0 && tree.children.value.has(node.parent)) tree.load(node.parent);
}

const commands: Readonly<Record<TreeCommand, (node: DirNode) => Promise<void>>> = {
  newTab: (node) => tabs.openFolder(node.path, node.name),
  reveal: (node) => api.revealDir(node.id),
  copyPath: (node) => api.copyPaths([], [node.id]),
  pin: (node) => pins.togglePinned([{ kind: "dir", id: node.id }]),
  exclude,
  remove: (node) => lib.remove(node.path),
  lookAgain,
};
