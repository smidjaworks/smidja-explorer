// Dragging onto a folder (design board 23). The selection, dragged inside
// the app onto a folder entry or a folder in the tree, moves; Ctrl copies.
// Files dragged in from Explorer, onto the open folder, a folder entry, a
// folder in the tree or a tab, are copied; Shift moves. One folder from
// outside the library dropped on a library folder opens the import with
// tags instead (board 90), which Go decides once it has the paths. Those
// reach Go by the window's drop, with the attributes of the place they land
// on: this module keeps data-drop-move on it in step with Shift. A tag or
// a medium takes the files too, tagging them (board 104, tagdrop.ts); the
// label by the pointer (Hint) says what any of these drops would do. A
// picture dragged from a web browser has no path: only a folder or a
// folder's tab takes it, and Go saves it there as a new file (board 136).

import { signal } from "@preact/signals";
import * as transfers from "./transfers";
import { pointOf } from "./ui/place";

/** Where the dragged items would go, for the label by the pointer. */
export interface Hint {
  x: number;
  y: number;
  op: "copy" | "move";
  count: number;
  dest: string;
  /** Files from Explorer, where Shift moves; else the app's own items, where Ctrl copies. */
  outside: boolean;
  /** The open folder itself: it is drawn over the folder, not by the pointer. */
  whole: boolean;
  /** One thing from Explorer that may be a folder, over a library folder: it would be imported with tags (board 90). */
  import?: boolean;
  /** Over the search field or the button after it (board 72): the files are searched with, not copied; or why not. */
  search?: SearchDrop;
  /** Over a tag or a medium (board 104): the files are tagged, not copied; or why not. */
  tag?: TagHint;
  /** A picture from a web browser (board 136): saved into the folder as a new file, under this name when the browser gives one. */
  web?: { name: string };
}

/** What a drop on a tag or a medium would do (board 104), or why it would not. */
export interface TagHint {
  /** The tag's name, or the medium's as the sidebar shows it. */
  name: string;
  /** A medium: it takes the place of the files' medium. */
  medium: boolean;
  /** A tag only suggested on the files of the view: the drop confirms it. */
  suggested: boolean;
  /** The files that would get it. */
  count: number;
  /** Of the app's files, those that have it already, once counted. */
  already: number;
  /** Of Explorer's files, those the library does not have: they are left as they are. */
  left: number;
  /** Over a medium, the videos among them, which take none and are left as they are (board 253). */
  videos?: number;
  /** Why it is not taken: no file of Explorer's in the library, every file has it already, a medium group of several kinds, Video, or videos alone over another medium. */
  refused?: "notInLibrary" | "allHave" | "group" | "forVideo" | "isVideo";
}

/** What a drop on the search field would do: search with an image, or several; or why it would not. */
export type SearchDrop = "image" | "images" | "notImage" | "notSearched" | "noModel" | "noCard";

/** A folder the items can be dropped on: by its ID, or for a tab by its path, which only Explorer's files take. */
export interface Target {
  id?: number;
  name: string;
  /** The open folder, whose hint covers it. */
  whole?: boolean;
  /** A folder of the library that takes an import: a folder dropped on it is imported with tags (board 90). */
  library?: boolean;
}

export const hint = signal<Hint | null>(null);

/** The type the items travel under, so other drags are not taken for them. */
export const TYPE = "application/x-reflib-items";

let carried: transfers.Items | null = null;

/** The drag from outside is a picture from a web browser, and the name it would be saved under (board 136); null for files from Explorer. */
let web: { name: string } | null = null;

/** Whether an image dragged from Explorer is outside the library and of a format not searched with, as Go says on entering (ADR 0056). */
let unsearched = false;

/** Says whether the drag from Explorer that starts holds an image that cannot be searched with: the search field's hint refuses it (board 72). */
export function fromExplorer(notSearched: boolean): void {
  unsearched = notSearched;
}

/** Says whether the drag from outside that starts is a picture from a web browser, and its name ("" when the browser gives none). */
export function fromBrowser(name: string | null): void {
  web = name === null ? null : { name };
}

/** What of a drag's DataTransfer is read and set here. */
export interface DragData {
  readonly types: readonly string[];
  readonly items: { readonly length: number; readonly [index: number]: DragItem | undefined };
  dropEffect: DataTransfer["dropEffect"];
  effectAllowed: DataTransfer["effectAllowed"];
  setData: (format: string, data: string) => void;
}

/** One thing dragged: a file or a string, and its type, such as image/png; empty when the system does not say. */
export interface DragItem {
  readonly kind: string;
  readonly type: string;
}

/** What a drag event reads: the keys held, where the pointer is, and the transfer data. */
export interface DragPress {
  ctrlKey: boolean;
  shiftKey: boolean;
  clientX: number;
  clientY: number;
  dataTransfer: DragData | null;
  /** The place the handler is on; Explorer's drop reads its attributes. */
  currentTarget: EventTarget | null;
  defaultPrevented: boolean;
  preventDefault: () => void;
}

/** What a leave reads: the place left, and where the pointer went. */
export interface DragExit {
  currentTarget: EventTarget | null;
  relatedTarget: EventTarget | null;
}

/** The items of the app being dragged, or null: for a drop on the pins, which pins them (board 34). */
export const carriedItems = (): transfers.Items | null => carried;

/** A drag of these items starts. */
export function begin(event: DragPress, items: transfers.Items): void {
  if (items.files.length + items.dirs.length === 0) return;
  carried = items;
  event.dataTransfer?.setData(TYPE, String(items.files.length + items.dirs.length));
  if (event.dataTransfer) event.dataTransfer.effectAllowed = "copyMove";
}

/** Whether the items may go into a folder: not into one of them, nor where they are. */
const takes = (dest: Target): dest is Target & { id: number } =>
  carried !== null && dest.id !== undefined && !carried.dirs.includes(dest.id) && carried.from !== dest.id;

/** Whether files are dragged in from Explorer, not items of the app. */
export const fromOutside = (event: DragPress): boolean =>
  carried === null && (event.dataTransfer?.types.includes("Files") ?? false);

/** Whether what is dragged in is a picture from a web browser (board 136): only a folder takes it. */
export const fromWeb = (event: DragPress): boolean => fromOutside(event) && web !== null;

/** The pointer is over a folder: allow the drop there and say what it would do. An inner folder answers first. */
export function over(event: DragPress, dest: Target): void {
  if (event.defaultPrevented) return;
  if (fromOutside(event)) {
    overFromOutside(event, dest);
    return;
  }
  if (!carried || !takes(dest)) return;
  event.preventDefault();
  const op = event.ctrlKey ? "copy" : "move";
  if (event.dataTransfer) event.dataTransfer.dropEffect = op;
  const count = carried.files.length + carried.dirs.length;
  hint.value = { ...where(event, dest), op, count, outside: false };
}

/** Files from Explorer over a folder: copied, or moved while Shift is held. A browser's picture: saved there (board 136). */
function overFromOutside(event: DragPress, dest: Target): void {
  event.preventDefault();
  if (web !== null) {
    if (event.dataTransfer) event.dataTransfer.dropEffect = "copy";
    hint.value = { ...where(event, dest), op: "copy", count: 1, outside: true, web };
    return;
  }
  const op = event.shiftKey ? "move" : "copy";
  if (event.dataTransfer) event.dataTransfer.dropEffect = op;
  if (event.currentTarget instanceof Element)
    event.currentTarget.setAttribute("data-drop-move", op === "move" ? "1" : "0");
  const count = event.dataTransfer?.items.length ?? 0;
  const folder =
    op === "copy" && dest.library === true && event.dataTransfer !== null && mayBeFolder(event.dataTransfer);
  hint.value = { ...where(event, dest), op, count, outside: true, ...(folder ? { import: true } : {}) };
}

/**
 * Whether what is dragged may be one folder: one thing whose type the system
 * does not give. While dragging the page cannot tell a folder from a file of a
 * type it does not know; Go tells them apart on the drop.
 */
export function mayBeFolder(data: DragData): boolean {
  const item = data.items[0];
  return data.items.length === 1 && item?.kind === "file" && item.type === "";
}

const where = (event: DragPress, dest: Target): Pick<Hint, "x" | "y" | "dest" | "whole"> => ({
  ...pointOf(event),
  dest: dest.name,
  whole: dest.whole ?? false,
});

/** Whether the pointer left a place for a place inside it: then it did not leave. */
export function leftForInside(event: DragExit): boolean {
  const { currentTarget: place, relatedTarget: to } = event;
  return place instanceof Node && to instanceof Node && place.contains(to);
}

/** The pointer left a folder, not for a place inside it. */
export function leave(event: DragExit): void {
  if (!leftForInside(event)) hint.value = null;
}

/** A place of its own takes what is dragged over it (a collection, the pins): the drop is allowed there with `effect`, and no folder's hint shows. */
export function takeOver(event: DragPress, effect: "copy" | "move"): void {
  event.preventDefault();
  hint.value = null;
  if (event.dataTransfer) event.dataTransfer.dropEffect = effect;
}

/** The items are dropped on a folder. Explorer's files go to Go by the window's drop. */
export function drop(event: DragPress, dest: Target): void {
  if (event.defaultPrevented) return;
  const items = carried;
  if (!items || !takes(dest)) {
    hint.value = null;
    return;
  }
  event.preventDefault();
  const op = event.ctrlKey ? "copy" : "move";
  end();
  void transfers.start(op, items, dest.id);
}

/** The attributes that make a place take files from Explorer; the window's drop hands them to Go. */
export function dropTarget(dest: { id: number } | { path: string }): Record<string, string> {
  const at = "id" in dest ? { "data-drop-dir": String(dest.id) } : { "data-drop-path": dest.path };
  return { "data-file-drop-target": "", ...at };
}

// ---- the search field and the button after it (board 72) ----

/** The attributes that make the search field and its button take files from Explorer to search with; Go reads data-drop-similar. */
export const searchDropTarget: Readonly<Record<string, string>> = {
  "data-file-drop-target": "",
  "data-drop-similar": "1",
};

/** Whether every file dragged is an image, as far as the system says: a type it does not give is let through, and Go checks. */
function allImages(data: DragData): boolean {
  for (let i = 0; i < data.items.length; i++) {
    const item = data.items[i];
    if (item && item.kind === "file" && item.type !== "" && !item.type.startsWith("image/")) return false;
  }
  return true;
}

/** What a drop on the search field would do: search with the images, unless there is no card or no model (`blocked`), a file is not an image, or one is of a format not searched with. */
export function searchDropOf(data: DragData, blocked?: "noCard" | "noModel"): SearchDrop {
  if (blocked) return blocked;
  if (!allImages(data)) return "notImage";
  if (unsearched) return "notSearched";
  return data.items.length > 1 ? "images" : "image";
}

/** Files from Explorer over the search field or its button: they are searched with (board 72); the app's own items are not taken. */
export function overSearch(event: DragPress, blocked?: "noCard" | "noModel"): void {
  if (event.defaultPrevented || !fromOutside(event) || fromWeb(event) || !event.dataTransfer) return;
  event.preventDefault();
  event.dataTransfer.dropEffect = "copy";
  const search = searchDropOf(event.dataTransfer, blocked);
  const count = event.dataTransfer.items.length;
  hint.value = { ...pointOf(event), op: "copy", count, dest: "", outside: true, whole: false, search };
}

/** The drag ended, dropped or not. */
export function end(): void {
  carried = null;
  web = null;
  unsearched = false;
  hint.value = null;
}
