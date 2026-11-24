// What the user does with the entries of the open folder: selecting, moving
// the cursor, opening, showing in Explorer, copying paths, and the context
// menu. Views and the key map call these; the state is in state.ts.

import { signal } from "@preact/signals";
import type { DirNode } from "./api";
import { entryAt, pick, type Entry, type Picked } from "./entries";
import * as del from "./deleting";
import type { Command } from "./keymap";
import { say } from "./notice";
import type { Point } from "./popup";
import * as sel from "./selection";
import * as s from "./state";
import * as tagging from "./tagging";
import * as tabs from "./tabs";
import * as viewer from "./viewer";

/** The context menu that is open: where, and whether on an entry or on the empty part. */
export interface OpenMenu {
  at: Point;
  on: "entry" | "empty";
}

/** What a click reads of its event. */
export interface Held {
  ctrlKey: boolean;
  shiftKey: boolean;
}

export const menu = signal<OpenMenu | null>(null);
export { notice, NOTICE_MS, type Notice } from "./notice";

/** Folders and files of the open folder together. */
export const count = (): number => s.dirs().length + s.ids.value.length;

const entry = (index: number): Entry<DirNode> | undefined => entryAt(s.dirs(), s.ids.value, index);

// ---- selection and cursor ----

/** A click: alone, with Ctrl to add or take out, with Shift to stretch from the last one. */
export function click(index: number, held: Held): void {
  const now = s.selection.value;
  if (held.shiftKey) s.selection.value = sel.extendTo(now, index);
  else s.selection.value = held.ctrlKey ? sel.toggle(now, index) : sel.only(index);
}

/** A movement key took the cursor to `index`; with Shift the selection stretches to it. */
export function move(index: number, extend: boolean): void {
  s.selection.value = extend ? sel.extendTo(s.selection.value, index) : sel.moveTo(s.selection.value, index);
}

/** Space: the entry under the cursor joins or leaves the selection. */
export function toggleCursor(): void {
  const at = s.selection.value.cursor;
  if (at >= 0 && at < count()) s.selection.value = sel.toggle(s.selection.value, at);
}

export function selectAll(): void {
  s.selection.value = sel.all(s.selection.value, count());
}

export function clearSelection(): void {
  s.selection.value = sel.clear(s.selection.value);
}

// ---- what is done with entries ----

/** The IDs of what is selected. */
function picked(): Picked {
  const dirIds = s.dirs().map((d) => d.id);
  return pick(dirIds, s.ids.value, s.selection.value.ranges);
}

/** The one entry a single-item action means: the one under the cursor if it is selected, else the first selected. */
function target(): Entry<DirNode> | undefined {
  const now = s.selection.value;
  if (now.cursor >= 0 && sel.has(now, now.cursor)) return entry(now.cursor);
  const first = now.ranges[0];
  return first ? entry(first.from) : undefined;
}

/** A folder opens here, an image in the viewer, any other file with its program. */
function openEntry(e: Entry<DirNode> | undefined): void {
  if (e?.kind === "dir") void s.openDir(e.dir.id);
  else if (e && s.row(e.id)?.kind === "image") viewer.open(e.id);
  else if (e) void s.openFile(e.id);
}

/** Enter or a double click. */
export function open(index: number): void {
  openEntry(entry(index));
}

/** A middle click: a folder opens in a new tab; anything else is left alone. */
export function openInNewTab(index: number): void {
  const e = entry(index);
  if (e?.kind === "dir") void tabs.openFolder(e.dir.path, e.dir.name);
}

/** Opens the target: the menu's Open. */
export function openTarget(): void {
  openEntry(target());
}

/** Shows the target in Explorer, or the open folder when nothing is selected. */
export function reveal(): void {
  const e = target();
  const here = s.location.value?.dir.id;
  if (e?.kind === "dir") void s.revealDir(e.dir.id);
  else if (e) void s.revealFile(e.id);
  else if (here !== undefined) void s.revealDir(here);
}

/** Copies the paths of everything selected, or of the open folder when nothing is. */
export async function copyPath(): Promise<void> {
  const chosen = picked();
  const here = s.location.value?.dir.id;
  if (chosen.files.length + chosen.dirs.length === 0 && here !== undefined) chosen.dirs.push(here);
  const paths = chosen.files.length + chosen.dirs.length;
  if (paths > 0 && (await s.copyPaths(chosen.files, chosen.dirs))) say({ kind: "copied", count: paths });
}

/** Copies the path of one file: the viewer's button. */
export async function copyFile(id: number): Promise<void> {
  if (await s.copyPaths([id], [])) say({ kind: "copied", count: 1 });
}

/** The files among what is selected. Folders cannot be deleted. */
export const selectedFiles = (): number[] => picked().files;

/** Asks whether the selected files may go to the recycle bin. */
export function askDelete(): void {
  del.ask(selectedFiles());
}

// ---- the context menu ----

/**
 * A right click. On an entry that is not selected it selects that entry
 * alone, as Explorer does; on a selected one the selection stays and the
 * cursor goes there. `index` is -1 on the empty part, which clears the
 * selection.
 */
/** The tag editor on the selected files; nothing while no file is selected. */
export function editTags(): void {
  tagging.openEditor(selectedFiles());
}

export function openMenu(index: number, at: Point): void {
  if (index < 0) clearSelection();
  else if (sel.has(s.selection.value, index)) move(index, false);
  else s.selection.value = sel.only(index);
  menu.value = { at, on: index < 0 ? "empty" : "entry" };
}

export function closeMenu(): void {
  menu.value = null;
}

// ---- commands: what the key map and the menus name ----

const commands: Readonly<Record<Command, () => void>> = {
  back: s.goBack,
  forward: s.goForward,
  up: s.goUp,
  refresh: s.refresh,
  selectAll,
  clearSelection,
  copyPath: () => void copyPath(),
  reveal,
  delete: askDelete,
  tags: editTags,
  filter: s.focusFilter,
  "view.grid": () => s.setView("grid"),
  "view.list": () => s.setView("list"),
  "view.details": () => s.setView("details"),
};

export function run(command: Command): void {
  commands[command]();
}
