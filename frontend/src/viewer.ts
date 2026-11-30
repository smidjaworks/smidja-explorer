// The viewer (design board 5): one file of the open folder at full size,
// with its facts, its note and its tags. It walks the files of the folder in the order
// the folder shows them, so it holds only a position among `state.ids`.
// Views and the viewer's keys call the actions here.

import { batch, effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import * as coll from "./collections";
import * as del from "./deleting";
import { viewerCommandFor, type KeyPress, type ViewerCommand } from "./keymap";
import * as models from "./filemodels";
import * as source from "./filesource";
import { latest } from "./latest";
import * as meta from "./metadata";
import * as sel from "./selection";
import * as s from "./state";
import * as sugg from "./suggestions";
import { openSimilar } from "./tabs";
import * as tagging from "./tagging";
import * as tf from "./transform";
import * as vz from "./viewzoom";
import type { Size } from "./zoom";

export type { ViewerCommand } from "./keymap";
export type { Size } from "./zoom";

/** The note of a file as the field shows it. */
export interface FileTags {
  file: number;
  tags: readonly api.TagOnFile[];
}

export interface Note {
  file: number;
  text: string;
}

/** A stretch of positions, both ends included. */
export interface Stretch {
  from: number;
  to: number;
}

/** The position of the file shown, among the files of the open folder; null while the viewer is closed. */
export const at = signal<number | null>(null);
/** Mirrored left to right, to check a drawing. Stays on from one file to the next. */
export const flipX = signal(false);
/** Mirrored top to bottom. Stays on from one file to the next. */
export const flipY = signal(false);
/** Without colour, to read the values. Stays on from one file to the next. */
export const grey = signal(false);
/** The note of the file shown; null until it has been read. */
export const note = signal<Note | null>(null);
/** The path of the file shown, from its detail: a batch or a site lists files of other folders than the open one. */
export const filePath = signal<{ file: number; path: string } | null>(null);
/** The tags the owner put on the file shown; null until they have been read. */
export const fileTags = signal<FileTags | null>(null);
/** The size of the picture shown, known once it has loaded. */
export const natural = signal<Size | null>(null);
/** The window is in full screen with only the picture (F11, Enter). */
export const fullScreen = signal(false);

/** A note is saved this long after the last key. */
export const NOTE_MS = 600;
/** How many files the strip shows on each side of the one in the stage. */
export const STRIP_SIDE = 8;

let saving: ReturnType<typeof setTimeout> | undefined;
let unsaved = false;
/** The file in the stage. When the list changes, the position follows it. */
let shown: number | undefined;

export const isOpen = (): boolean => at.value !== null;

/** The file shown. */
export function file(): number | undefined {
  const index = at.value;
  return index === null ? undefined : s.ids.value[index];
}

/** The positions the strip shows around `index` in a list of `count`. */
export function stripAround(index: number, count: number, side: number = STRIP_SIDE): Stretch {
  return { from: Math.max(0, index - side), to: Math.min(count - 1, index + side) };
}

function idsIn({ from, to }: Stretch): number[] {
  return s.ids.value.slice(from, to + 1);
}

const details = latest();

/**
 * Reads the note and the tags of the file now shown. What the user has
 * typed in the note meanwhile wins, and only the newest read is taken: a
 * read on an event and one after a tag can answer out of order.
 */
function readDetail(id: number): void {
  const take = (d: api.FileDetail): void => {
    if (file() !== id) return;
    fileTags.value = { file: id, tags: d.tags ?? [] };
    filePath.value = { file: id, path: d.path };
    if (note.value?.file !== id) note.value = { file: id, text: d.note };
  };
  const fail = (err: unknown): void => {
    if (file() === id) s.complain(err);
  };
  void details.read(() => api.detail(id), take, fail);
  void coll.readMembership(id);
}

// An answer to a suggestion in the panel changes the file's tags: they are read again.
sugg.whenAnswered((id) => {
  if (file() === id) readDetail(id);
});

/** Tags of these files changed elsewhere (tags.changed): the panel reads the shown file's tags again when it is one. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  const id = file();
  if (id !== undefined && (all || files.includes(id))) readDetail(id);
}

function show(index: number): void {
  const id = s.ids.value[index];
  if (id === undefined) return;
  saveNote();
  shown = id;
  batch(() => {
    at.value = index;
    vz.nextFile();
    note.value = null;
    fileTags.value = null;
    natural.value = null;
  });
  s.need(idsIn(stripAround(index, s.ids.value.length)));
  readDetail(id);
  meta.read(id);
  source.read(id);
  sugg.read(id, s.listsLibraryFiles());
  if (s.listsLibraryFiles()) void models.read(id);
  else models.forget();
}

/** Opens the viewer on a file of the open folder. */
export function open(id: number): void {
  show(s.ids.value.indexOf(id));
}

/** Shows the file at a position, when there is one there. */
export function goTo(index: number): void {
  if (isOpen() && index !== at.value) show(index);
}

/** One file back or on. The ends of the folder stop it. */
export function step(by: -1 | 1): void {
  if (at.value !== null) goTo(at.value + by);
}

/** Back to the folder, with the file that was shown selected in it. */
export function close(): void {
  const index = at.value;
  if (index === null) return;
  saveNote();
  shown = undefined;
  meta.forget();
  source.forget();
  sugg.forget();
  models.forget();
  setFullScreen(false);
  batch(() => {
    s.selection.value = sel.only(s.dirs().length + index);
    at.value = null;
    note.value = null;
    natural.value = null;
  });
}

/** Asks whether the file shown may go to the recycle bin. */
export function askDelete(): void {
  const id = file();
  const from = s.filter.value.collection;
  if (id !== undefined && from !== 0) void coll.removeFrom(from, [id]);
  else if (id !== undefined) del.ask([id]);
}

/** S and the heart in the bar: the file shown goes into favourites, or out (board 41). */
export function toggleFavourite(): void {
  const id = file();
  if (id !== undefined) void coll.toggleFavourite([id]);
}

/**
 * The list of the folder changed under the viewer, as after a delete: the
 * file now at its position is shown, the last one when it was at the end,
 * and with no file left the viewer closes.
 */
export function refill(): void {
  const index = at.value;
  if (index === null || s.ids.value[index] === shown) return;
  const last = s.ids.value.length - 1;
  if (last >= 0) return show(Math.min(index, last));
  saveNote();
  shown = undefined;
  meta.forget();
  source.forget();
  sugg.forget();
  models.forget();
  setFullScreen(false);
  batch(() => {
    at.value = null;
    note.value = null;
    natural.value = null;
  });
}

/**
 * The list of the folder changed under the viewer, as when a file arrives:
 * the position follows the file shown. When that file left the list, the
 * file now at its place is shown, as after a delete.
 */
function follow(list: readonly number[]): void {
  const index = at.value;
  if (index === null || shown === undefined || list[index] === shown) return;
  const moved = list.indexOf(shown);
  if (moved < 0) return refill();
  at.value = moved;
  s.need(idsIn(stripAround(moved, list.length)));
}

effect(() => {
  const list = s.ids.value;
  untracked(() => follow(list));
});

/** The picture has loaded: this is its size. */
export function measured(size: Size): void {
  natural.value = size;
}

// ---- the note ----

/** The text of the note changed. It is saved a moment after the last change. */
export function setNote(text: string): void {
  const id = file();
  if (id === undefined) return;
  if (note.value && note.value.file !== id) saveNote(); // what was typed for another file goes to that file
  note.value = { file: id, text };
  unsaved = true;
  clearTimeout(saving);
  saving = setTimeout(saveNote, NOTE_MS);
}

/** Saves the note now if it has changed: before another file is shown, and on the way out. */
export function saveNote(): void {
  clearTimeout(saving);
  const now = note.value;
  if (!unsaved || !now) return;
  unsaved = false;
  api.setNote(now.file, now.text).catch(s.complain);
}

// ---- keys and commands ----

/** The command a key asks of the viewer (keymap.ts). */
export const commandFor = (press: KeyPress): ViewerCommand | undefined => viewerCommandFor(press);

/** The picture's size as drawn, turned; null until it has loaded. */
export const picture = (): Size | null => (natural.value ? tf.turnedSize(natural.value, turn()) : null);

/** Runs a zoom action on the picture shown, once its size is known. */
function onPicture(action: (picture: Size) => void): () => void {
  return () => {
    const size = picture();
    if (size) action(size);
  };
}

const commands: Readonly<Record<ViewerCommand, () => void>> = {
  previous: () => step(-1),
  next: () => step(1),
  fit: () => vz.setMode("fit"),
  fill: () => vz.setMode("fill"),
  full: () => vz.setMode("full"),
  zoomIn: onPicture(vz.zoomIn),
  zoomOut: onPicture(vz.zoomOut),
  turnRight: () => turnBy(1),
  turnLeft: () => turnBy(-1),
  flipX: () => (flipX.value = !flipX.value),
  flipY: () => (flipY.value = !flipY.value),
  grey: () => (grey.value = !grey.value),
  navigator: () => meta.setNavigatorOff(!meta.panel.value.navigatorOff),
  fullScreen: () => setFullScreen(!fullScreen.value),
  back,
  delete: askDelete,
  tag: () => fieldWanted(),
  confirmAll: () => void sugg.confirmAll(),
  favourite: toggleFavourite,
  similar: findSimilar,
};

/** Shift+S and the bar's button (board 25): find similar for the file shown, in a new tab; the viewer closes. */
export function findSimilar(): void {
  const id = file();
  if (id === undefined) return;
  const dir = s.location.value?.dir;
  const row = s.row(id);
  openSimilar({
    files: [id],
    name: row?.name ?? "",
    dir: dir?.id ?? 0,
    dirName: dir?.name ?? "",
    rows: row ? [row] : [],
  });
}

/** Escape: out of full screen first, then back to the folder. */
function back(): void {
  if (fullScreen.value) setFullScreen(false);
  else close();
}

/** Puts the window in full screen with only the picture, or takes it out. */
export function setFullScreen(on: boolean): void {
  if (fullScreen.value === on) return;
  fullScreen.value = on;
  (on ? api.fullScreen() : api.leaveFullScreen()).catch(s.report);
}

// ---- the look: turn and flips ----

/** The quarter turns the file shown is drawn with, kept in the library. */
export function turn(): tf.Turn {
  const id = file();
  return tf.asTurn(id === undefined ? 0 : (s.row(id)?.turn ?? 0));
}

/** How the picture shown is drawn: its turn and the flips of the moment. */
export const look = (): tf.Look => ({ turn: turn(), flipX: flipX.value, flipY: flipY.value });

/** Keeps a turn for the file shown. The row changes at once; it goes back when the library refuses. */
function setTurn(next: tf.Turn): void {
  const id = file();
  const r = id === undefined ? undefined : s.row(id);
  if (!r || r.turn === next) return;
  s.rowChanged({ ...r, turn: next });
  vz.nextFile(); // the picture has a new shape: centred again
  api.setTurn(r.id, next).catch((err: unknown) => {
    s.rowChanged(r);
    s.complain(err);
  });
}

/** R and Shift+R: a quarter turn to the right or to the left. */
export const turnBy = (by: 1 | -1): void => setTurn(tf.turnBy(turn(), by));

/** Reset: the file shown as it is, not turned or flipped. */
export function resetLook(): void {
  batch(() => {
    flipX.value = false;
    flipY.value = false;
  });
  setTurn(0);
}

/** T: the cursor goes to the field that adds a tag. */
function fieldWanted(): void {
  tagging.fieldWanted.value++;
}

/** Puts a tag on the file shown, or a new one by its name, and reads its tags again. */
export async function tag(t: api.Tag | string): Promise<void> {
  const id = file();
  if (id !== undefined && (await tagging.add([id], t))) readDetail(id);
}

/** Takes a tag off the file shown. */
export async function untag(tagId: number): Promise<void> {
  const id = file();
  if (id !== undefined && (await tagging.takeOff([id], tagId))) readDetail(id);
}

/** Backspace in the empty field: the last tag comes off. */
export function untagLast(): void {
  const last = fileTags.value?.tags.at(-1);
  if (last) void untag(last.tagId);
}

export function run(command: ViewerCommand): void {
  commands[command]();
}
