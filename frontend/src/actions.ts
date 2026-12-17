// What the user does with the entries of the open folder: selecting, moving
// the cursor, opening, showing in Explorer, copying paths, and the context
// menu. Views and the key map call these; the state is in state.ts
// and the modules beside it (rows.ts, shellcalls.ts, selection.ts).

import { baseName, folderPath } from "./folderpath";
import * as compare from "./compare";
import * as api from "./api";
import * as clip from "./clipboard";
import { handle, run as runCommand, type CommandId } from "./commands";
import * as coll from "./collections";
import type { DirNode } from "./api";
import { entryAt, pick, type Entry, type Picked } from "./entries";
import * as del from "./deleting";
import * as describing from "./describing";
import * as fi from "./folderimport";
import { groups, stepGroup } from "./grouping";
import { findSimilarOfFiles } from "./findsimilar";
import { likePaletteOf } from "./palettelike";
import { t } from "./i18n";
import { canGoBack, canGoForward } from "./history";
import * as meta from "./metafiles";
import { say } from "./notice";
import * as nsfw from "./nsfw";
import * as outside from "./outside";
import * as pins from "./pins";
import { menuState } from "./menus";
import type { Point } from "./ui";
import * as rn from "./renaming";
import * as sel from "./selection";
import * as filegroups from "./filegroups";
import * as sequences from "./sequences";
import { allowDelete } from "./settings";
import type { Asked } from "./similar";
import * as views from "./savedviews";
import * as s from "./state";
import * as panes from "./panes";
import * as problem from "./problem";
import * as rows from "./rows";
import * as viewmode from "./viewmode";
import * as filtering from "./filtering";
import * as shellcalls from "./shellcalls";
import * as suggesting from "./suggesting";
import * as tagging from "./tagging";
import * as tagpicture from "./tagpictureedit";
import type { Items } from "./transfers";
import * as tabs from "./tabs";
import * as tiles from "./tilesize";
import * as viewer from "./viewer";

/** What a click reads of its event. */
export interface Held {
  ctrlKey: boolean;
  shiftKey: boolean;
}

const entryMenu = menuState<{ on: "entry" | "empty" }>();
/** The context menu that is open: where, and whether on an entry or on the empty part. */
export const { menu, close: closeMenu } = entryMenu;
/** Where the context menu last opened: what a line of it opens floats there. */
let menuAt: Point = { x: 0, y: 0 };
export { notice, type Notice } from "./notice";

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

/**
 * A movement key in the grid took the cursor to `index`: with Shift the
 * selection stretches; Ctrl moves as the key alone (board 113, D3), but
 * Ctrl+Up and Ctrl+Down step the date groups while they show.
 */
export function moveByKey(index: number, key: Pick<KeyboardEvent, "key" | "ctrlKey" | "shiftKey">): void {
  const vertical = key.key === "ArrowUp" || key.key === "ArrowDown";
  if (key.ctrlKey && vertical && groups.value) stepGroup(key.key === "ArrowUp" ? -1 : 1);
  else move(index, key.shiftKey);
}

/** Space and Ctrl+Space: the entry under the cursor joins or leaves the selection. */
export function toggleCursor(): void {
  const at = s.selection.value.cursor;
  if (at >= 0 && at < count()) s.selection.value = sel.toggle(s.selection.value, at);
}

export function selectAll(): void {
  s.selection.value = sel.all(s.selection.value, count());
}

/** Esc: a cut is called off first; then the selection is cleared. */
export function clearSelection(): void {
  if (clip.dropCut()) return;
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

/** The viewer shows this file: an image or a video (board 256). */
const opensHere = (r: api.FileRow | undefined): boolean => r?.kind === "image" || r?.kind === "video";

/** The one file selected, when it opens in the viewer. */
function shownHere(): number | undefined {
  const files = selectedFiles();
  const id = files.length === 1 ? files[0] : undefined;
  return id !== undefined && opensHere(rows.row(id)) ? id : undefined;
}

/** "Open with the default program" on a file the viewer opens. */
function openExternal(): void {
  const id = shownHere();
  if (id !== undefined) void shellcalls.openFile(id);
}

/** A folder opens here, an image or a video in the viewer, any other file with its program. */
function openEntry(e: Entry<DirNode> | undefined): void {
  if (e?.kind === "dir") void s.openDir(e.dir.id);
  else if (e && opensHere(rows.row(e.id))) viewer.open(e.id);
  else if (e) void shellcalls.openFile(e.id);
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
  if (e?.kind === "dir") void shellcalls.revealDir(e.dir.id);
  else if (e) void shellcalls.revealFile(e.id);
  else if (here !== undefined) void shellcalls.revealDir(here);
}

/** Copies the paths of everything selected, or of the open folder when nothing is. */
export async function copyPath(): Promise<void> {
  const chosen = picked();
  const here = s.location.value?.dir.id;
  if (chosen.files.length + chosen.dirs.length === 0 && here !== undefined) chosen.dirs.push(here);
  const paths = chosen.files.length + chosen.dirs.length;
  if (paths > 0 && (await shellcalls.copyPaths(chosen.files, chosen.dirs))) say({ kind: "copied", count: paths });
}

/** Copies the path of one file: the viewer's button. */
export async function copyFile(id: number): Promise<void> {
  if (await shellcalls.copyPaths([id], [])) say({ kind: "copied", count: 1 });
}

/** The library folders among what is selected, not left out: the photo tagger's rule is set on them (board 48). */
export function selectedLibraryDirs(): DirNode[] {
  const ids = new Set(picked().dirs);
  return s.dirs().filter((d) => ids.has(d.id) && d.library && !d.excluded);
}

/** The one folder selected, when one entry is selected and it is a folder: what "Copy files from subfolders here…" and "Import a folder here, with tags…" act on. */
export function oneDir(): DirNode | undefined {
  const p = picked();
  if (p.files.length !== 0 || p.dirs.length !== 1) return undefined;
  return s.dirs().find((d) => d.id === p.dirs[0]);
}

/** Where Ctrl+I imports into (board 90): the one folder selected when it takes an import, else the open folder when it does; undefined outside the library. */
export function importTarget(): DirNode | undefined {
  const one = oneDir();
  if (fi.takesImport(one)) return one;
  const here = s.location.value?.dir;
  return fi.takesImport(here) ? here : undefined;
}

/** Ctrl+I: the import with tags into the folder importTarget names; nothing outside the library (board 90, rule 3). */
export function importHere(): void {
  const into = importTarget();
  if (into) void fi.begin(into.path, t("folderImport.pickFrom"));
}

/** The files among what is selected. Folders cannot be deleted. */
export const selectedFiles = (): number[] => picked().files;

/** Whether "Make a sequence" is offered: two or more files picked (board 117). */
export const canMakeSequence = (): boolean => selectedFiles().length >= 2;

/** "Make a sequence" of the files picked, in the grid's order (board 117); its toast has Undo. */
export function makeSequence(): void {
  void sequences.make(selectedFiles());
}

/** Asks whether the selected files may go to the recycle bin; with only folders selected, a toast says folders stay. */
export function askDelete(): void {
  const { files, dirs } = picked();
  if (files.length === 0 && dirs.length > 0) {
    say({ kind: "hint", hint: "foldersKept" });
    return;
  }
  const from = filtering.filter.value.collection;
  if (from !== 0) void coll.removeFrom(from, files);
  else del.ask(files);
}

// ---- favourites and collections (board 41) ----

/** S, the heart of the selection bar and the menu: the selected files go into favourites, or out when all are in. */
export function toggleFavourite(): void {
  void coll.toggleFavourite(selectedFiles());
}

/** Whether every selected file is in favourites: the menu offers to take them out. */
export const allFavourite = (): boolean => coll.allFavourite(selectedFiles(), coll.favourites.value);

/** "Add to a collection ›": the selected files go to the end of that collection. */
export function addToCollection(id: number): void {
  void coll.addTo(id, selectedFiles());
}

/** "New collection…": asks its name, for the selected files. */
export function newCollection(): void {
  coll.askNew(selectedFiles());
}

/** "Move to the recycle bin" on a file in a collection: the question of board 8, with the switch of ADR 0033. */
export function askRecycle(): void {
  del.ask(selectedFiles());
}

/** "Show in its folder": a new tab on the file's folder, with the file selected. */
export async function showInFolder(): Promise<void> {
  const id = selectedFiles()[0];
  if (id !== undefined) await showFileInFolder(id);
}

/** Opens the folder a file is in, in a new tab, with the file selected. */
export async function showFileInFolder(id: number): Promise<void> {
  await problem.attempt(async () => {
    const dir = folderPath((await api.detail(id)).path);
    if (dir === "") return;
    await tabs.openFolder(dir, baseName(dir));
    const at = s.ids.value.indexOf(id);
    if (at >= 0) s.selection.value = sel.only(at);
  });
}

// ---- find similar (board 25) ----

/** What a find similar from the open folder asks: the files, the name of the one, and the folder for the scope. */
export function similarAsked(files: readonly number[]): Asked {
  const dir = s.location.value?.dir;
  const held = files.map(rows.row).filter((r): r is api.FileRow => r !== undefined);
  const name = files.length === 1 ? (held[0]?.name ?? "") : "";
  return { files, name, dir: dir?.id ?? 0, dirName: dir?.name ?? "", rows: held };
}

/**
 * Shift+S, the menu and the selection bar: "Find similar" on one file, "Find
 * images like these" on several, in a new tab, through the one command of
 * every screen (board 71); the folder open is the scope's, else the one the
 * first file is in.
 */
export function findSimilar(): void {
  const asked = similarAsked(selectedFiles());
  const dir = s.location.value?.dir;
  void findSimilarOfFiles(asked.files, asked.rows, dir ? { dir: dir.id, name: dir.name } : undefined);
}

/** "Use as the picture of a tag…" on the one image selected (board 231): asks which tag, where the menu was. */
export function useAsTagPicture(): void {
  const files = selectedFiles();
  const row = files.length === 1 ? rows.row(files[0] ?? 0) : undefined;
  if (row) tagpicture.ask(row, menuAt);
}

/** "Move to the start" and "Move to the end" in a collection in your order. */
export function moveInCollection(to: "start" | "end"): void {
  const id = filtering.filter.value.collection;
  if (id === 0) return;
  void coll.reorder(id, selectedFiles(), to === "start" ? 0 : s.ids.value.length);
}

// ---- renaming and new folders (board 15) ----

/** An entry of the open folder as something to rename; undefined while a file's row has not arrived. */
function renameTarget(e: Entry<DirNode> | undefined): rn.Target | undefined {
  const here = s.location.value?.dir.id;
  if (!e || here === undefined) return undefined;
  const at = { parent: here, where: "entries", place: "" } as const;
  if (e.kind === "dir") return { kind: "dir", id: e.dir.id, name: e.dir.name, ...at };
  const r = rows.row(e.id);
  return r ? { kind: "file", id: e.id, name: r.name, ...at } : undefined;
}

/** F2: the target's name becomes a field. */
export function rename(): void {
  const next = renameTarget(target());
  if (next) rn.start(next);
}

/** Where an entry renamed in the open folder now is in its list, or -1. */
function indexOf(from: rn.Target): number {
  const folders = s.dirs();
  if (from.kind === "dir") return folders.findIndex((d) => d.id === from.id);
  const at = s.ids.value.indexOf(from.id);
  return at < 0 ? -1 : folders.length + at;
}

/** Tab in the name field: the entry after the one just renamed is renamed next. */
export function renameNext(from: rn.Target): void {
  const at = indexOf(from);
  const next = at < 0 ? undefined : renameTarget(entry(at + 1));
  if (!next) return;
  s.selection.value = sel.only(at + 1);
  rn.start(next);
}

/** Ctrl+Shift+N: a folder named "New folder", or the first free "New folder (2)", whose name becomes a field. */
export async function newFolder(): Promise<void> {
  const here = s.location.value?.dir.id;
  if (here === undefined) return;
  let made: DirNode;
  try {
    made = await api.newFolder(here, t("rename.newFolder"));
  } catch (err) {
    problem.complain(err);
    return;
  }
  await s.readOpenAgain();
  const at = s.dirs().findIndex((d) => d.id === made.id);
  if (at < 0 || s.location.value?.dir.id !== here) return;
  s.selection.value = sel.only(at);
  rn.start({ kind: "dir", id: made.id, parent: here, name: made.name, where: "entries", place: "" });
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
  menuAt = at;
  if (index < 0) clearSelection();
  else if (sel.has(s.selection.value, index)) move(index, false);
  else s.selection.value = sel.only(index);
  entryMenu.open({ on: index < 0 ? "empty" : "entry" }, at);
}

// ---- cut, copy and paste (board 23) ----

/** What is selected, as a transfer takes it. */
export function selectedItems(): Items {
  const p = picked();
  return { files: p.files, dirs: p.dirs, from: s.location.value?.dir.id };
}

/** Ctrl+V: the files on the clipboard, copied here or in Explorer, into the open folder; with none, a picture on the clipboard is searched with (board 72); with neither, a toast says what pastes. */
async function paste(): Promise<void> {
  const dest = s.location.value?.dir.id;
  if (dest !== undefined && (await clip.paste(dest))) return;
  if (!(await outside.paste())) say({ kind: "hint", hint: "nothingToPaste" });
}

/** Paste on a folder: into that folder; a toast when the clipboard holds no files. */
async function pasteInto(): Promise<void> {
  const e = target();
  if (e?.kind === "dir" && !(await clip.paste(e.dir.id))) say({ kind: "hint", hint: "nothingToPaste" });
}

/** Whether the menu offers Paste into the folder under it. */
export const canPasteInto = (): boolean => clip.canPaste() && target()?.kind === "dir";

// ---- pins (board 34) ----

/** What Ctrl+D and the menu pin: the selected files and folders, or the open folder when nothing is selected. */
export function pinTargets(): pins.Target[] {
  const chosen = selectedItems();
  const here = s.location.value?.dir.id;
  if (chosen.files.length + chosen.dirs.length > 0) return pins.targetsOf(chosen);
  return here === undefined ? [] : [{ kind: "dir", id: here }];
}

/** Whether Ctrl+D would unpin what it is on: every one of them has a pin. */
export const pinnedAlready = (): boolean => pins.toggle(pins.list.value, pinTargets()).op === "unpin";

/** Shift+C and a picture's menu (board 80): Like this palette on the file under the cursor, or the first selected, in a new tab; the folder open is the scope's. */
export function likePalette(): void {
  const held = selectedFiles()
    .map(rows.row)
    .filter((r): r is api.FileRow => r !== undefined);
  const dir = s.location.value?.dir;
  void likePaletteOf(held, dir ? { dir: dir.id, name: dir.name } : undefined);
}

/** What Shift N marks: the files picked, and the folders picked as the list holds them. */
export const nsfwTargets = (): { files: number[]; dirs: DirNode[] } => {
  const p = picked();
  const chosen = new Set(p.dirs);
  return { files: p.files, dirs: s.dirs().filter((d) => chosen.has(d.id)) };
};

/** Shift N and the menu's NSFW (board 232): the files and the folders picked are marked; with every one marked, the marks go. */
async function toggleNsfw(): Promise<void> {
  const { files, dirs } = nsfwTargets();
  const filesOn = nsfw.allMarked(files.map(rows.row));
  const dirsOn = dirs.length > 0 && dirs.every((d) => d.nsfwBy !== null);
  const both = files.length > 0 && dirs.length > 0;
  if (files.length > 0 && !(both && filesOn && !dirsOn)) await nsfw.toggleFiles(files);
  if (dirs.length > 0 && !(both && dirsOn && !filesOn)) await nsfw.toggleDirs(dirs);
}

// ---- commands: what the key map, the menus and the toolbar name (commands.ts) ----

/** F6 or Shift+F6: the focus to the next part; landing on the files with no cursor, the cursor goes to the first, so its ring shows where the keys are. */
function toPane(step: 1 | -1): void {
  if (panes.cycle(step) !== "files" || s.selection.value.cursor >= 0 || count() === 0) return;
  s.selection.value = sel.moveTo(s.selection.value, 0);
}

/** Whether the files listed are a collection's: there Delete takes a file out of it (board 41). */
const inCollection = (): boolean => filtering.filter.value.collection !== 0;

handle("browser", {
  back: { run: s.goBack, enabled: () => canGoBack(s.history.value) },
  forward: { run: s.goForward, enabled: () => canGoForward(s.history.value) },
  up: { run: s.goUp, enabled: () => Boolean(s.location.value?.dir.parent) },
  refresh: () => {
    s.refresh();
    void pins.load(); // a pin whose folder went outside the app shows "Not found"
  },
  selectAll,
  clearSelection,
  copyPath: () => void copyPath(),
  reveal,
  delete: {
    run: askDelete,
    enabled: () => inCollection() || allowDelete(),
    label: () => t(inCollection() ? "action.removeFromCollection" : "action.recycle"),
  },
  rename,
  newFolder: () => void newFolder(),
  importHere,
  cut: () => void clip.cut(selectedItems()),
  copy: () => void clip.copy(selectedItems()),
  paste: { run: () => void paste(), enabled: clip.canPaste },
  pasteInto: { run: () => void pasteInto(), enabled: canPasteInto },
  tags: editTags,
  filter: filtering.focusFilter,
  address: s.focusAddress,
  "pane.next": () => toPane(1),
  "pane.previous": () => toPane(-1),
  bigger: () => tiles.step(1),
  smaller: () => tiles.step(-1),
  "view.grid": () => viewmode.setView("grid"),
  "view.list": () => viewmode.setView("list"),
  "view.details": () => viewmode.setView("details"),
  "view.cards": () => viewmode.setView("cards"),
  groupPrevious: () => stepGroup(-1),
  groupNext: () => stepGroup(1),
  togglePin: {
    run: () => void pins.togglePinned(pinTargets()),
    label: () => t(pinnedAlready() ? "pins.menu.unpinSelected" : "pins.menu.pin"),
  },
  favourite: { run: toggleFavourite, label: () => t(allFavourite() ? "action.unfavourite" : "action.favourite") },
  nsfw: { run: () => void toggleNsfw(), enabled: () => nsfwTargets().files.length + nsfwTargets().dirs.length > 0 },
  saveView: views.askSave,
  similar: findSimilar,
  palette: likePalette,
  compare: { run: () => compare.open(selectedFiles()), enabled: () => compare.takes(selectedFiles().length) },
  tagPicture: useAsTagPicture,
  open: openTarget,
  openExternal: { run: openExternal, enabled: () => shownHere() !== undefined },
  showInFolder: () => void showInFolder(),
  toStart: () => moveInCollection("start"),
  toEnd: () => moveInCollection("end"),
  recycle: { run: askRecycle, enabled: allowDelete },
  makeSequence: {
    run: makeSequence,
    enabled: canMakeSequence,
    label: () => t("action.makeSequenceOf", { count: selectedFiles().length }),
  },
  groupFiles: { run: () => filegroups.ask(selectedFiles()), enabled: () => selectedFiles().length > 1 },
  ungroupFiles: {
    run: () => void filegroups.ungroup(selectedFiles()),
    enabled: () => filegroups.canUngroup(selectedFiles()),
  },
  addToSequence: { run: () => sequences.askAdd(selectedFiles()), enabled: () => selectedFiles().length > 0 },
  explainSequence: { run: () => sequences.explain(selectedFiles()), enabled: canMakeSequence },
  suggest: { run: () => void suggesting.suggestTags(selectedFiles()), enabled: suggesting.offered },
  describe: { run: () => void describing.describeNow(selectedFiles()), enabled: describing.inUse },
  metadataFiles: () => meta.openFiles(selectedFiles()),
});

/** Runs a command of the browser, through the registry. */
export function run(command: CommandId<"browser">): void {
  runCommand("browser", command);
}
