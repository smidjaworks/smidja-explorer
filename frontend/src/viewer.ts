// The viewer (design board 5): one file of the open folder at full size,
// with its facts, its note and its tags. It walks the files of the folder in the order
// the folder shows them, so it holds only a position among `state.ids`.
// Views and the viewer's keys call the actions here.

import { batch, effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import * as del from "./deleting";
import type { KeyPress } from "./keymap";
import { latest } from "./latest";
import * as meta from "./metadata";
import * as sel from "./selection";
import * as s from "./state";
import * as tagging from "./tagging";

/** Fit: the whole picture in the stage. Full: one pixel of it per pixel of the screen. */
export type Zoom = "fit" | "full";

export type ViewerCommand = "previous" | "next" | "fit" | "full" | "flip" | "grey" | "close" | "delete" | "tag";

/** The note of a file as the field shows it. */
export interface FileTags {
  file: number;
  tags: readonly api.TagOnFile[];
}

export interface Note {
  file: number;
  text: string;
}

/** The size of a picture in its own pixels. */
export interface Size {
  width: number;
  height: number;
}

/** A stretch of positions, both ends included. */
export interface Stretch {
  from: number;
  to: number;
}

/** The position of the file shown, among the files of the open folder; null while the viewer is closed. */
export const at = signal<number | null>(null);
export const zoom = signal<Zoom>("fit");
/** Mirrored left to right, to check a drawing. Stays on from one file to the next. */
export const flip = signal(false);
/** Without colour, to read the values. Stays on from one file to the next. */
export const grey = signal(false);
/** The note of the file shown; null until it has been read. */
export const note = signal<Note | null>(null);
/** The tags the owner put on the file shown; null until they have been read. */
export const fileTags = signal<FileTags | null>(null);
/** The size of the picture shown, known once it has loaded. */
export const natural = signal<Size | null>(null);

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
    if (note.value?.file !== id) note.value = { file: id, text: d.note };
  };
  const fail = (err: unknown): void => {
    if (file() === id) s.complain(err);
  };
  void details.read(() => api.detail(id), take, fail);
}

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
    zoom.value = "fit";
    note.value = null;
    fileTags.value = null;
    natural.value = null;
  });
  s.need(idsIn(stripAround(index, s.ids.value.length)));
  readDetail(id);
  meta.read(id);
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
  if (id !== undefined) del.ask([id]);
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

const keys: Readonly<Record<string, ViewerCommand>> = {
  ArrowLeft: "previous",
  ArrowRight: "next",
  f: "fit",
  "1": "full",
  h: "flip",
  g: "grey",
  Escape: "close",
  Delete: "delete",
  t: "tag",
};

/** The command a key asks of the viewer. A key held with Ctrl or Alt is not the viewer's. */
export function commandFor(press: KeyPress): ViewerCommand | undefined {
  if (press.ctrlKey || press.altKey) return undefined;
  // Shift+Delete deletes for good in Explorer. The app has no such thing (ADR 0033).
  if (press.key === "Delete" && press.shiftKey) return undefined;
  const key = press.key.length === 1 ? press.key.toLowerCase() : press.key;
  return Object.hasOwn(keys, key) ? keys[key] : undefined;
}

const commands: Readonly<Record<ViewerCommand, () => void>> = {
  previous: () => step(-1),
  next: () => step(1),
  fit: () => (zoom.value = "fit"),
  full: () => (zoom.value = "full"),
  flip: () => (flip.value = !flip.value),
  grey: () => (grey.value = !grey.value),
  close,
  delete: askDelete,
  tag: () => fieldWanted(),
};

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
