// The viewer (design boards 3 and 57): one file at full size, with its
// facts, its note and its tags. It walks a list of files in the list's
// order, so it holds only a position in it. Opened from the browser, the
// list is the open folder's files (`state.ids`) and the viewer is the full
// one. A screen of its own (Review, Duplicates, Look-alikes, Find similar,
// Batches, an import's result, Images for a tag, Descriptions) gives its own list and what happens on
// closing, and the viewer is look-only: nothing there changes the file.
// Views and the viewer's keys call the actions here.

import { folderPathOf } from "./filefolder";
import { baseName } from "./folderpath";
import { batch, effect, signal, untracked } from "@preact/signals";
import * as api from "./api";
import * as coll from "./collections";
import * as del from "./deleting";
import * as describing from "./describing";
import { enabled, handle, run as runCommand, type CommandId } from "./commands";
import { commandFor as keyCommandFor, type KeyPress } from "./keymap";
import * as faces from "./faces";
import * as fw from "./facewalk";
import * as models from "./filemodels";
import * as source from "./filesource";
import { latest } from "./latest";
import { menuState } from "./menus";
import * as meta from "./metadata";
import * as nsfw from "./nsfw";
import * as parts from "./panelparts";
import * as player from "./player";
import * as groups from "./filegroups";
import * as subtitles from "./subtitles";
import * as seq from "./sequences";
import * as s from "./state";
import * as problem from "./problem";
import * as rows from "./rows";
import * as filtering from "./filtering";
import * as sugg from "./suggestions";
import { findSimilarOf } from "./findsimilar";
import { likePaletteOf } from "./palettelike";
import * as tabs from "./tabs";
import * as undo from "./undo";
import * as tagging from "./tagging";
import * as tagpicture from "./tagpictureedit";
import * as tf from "./transform";
import type { Point } from "./ui";
import * as vz from "./viewzoom";
import type { Size } from "./zoom";
import { live } from "./live";

/** What a key or a button asks of the viewer (commands.ts). */
export type ViewerCommand = CommandId<"viewer">;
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

/** The full viewer of the library and its folders, or the look-only viewer of another screen's list (board 57). */
export type ViewerMode = "full" | "look";

/** The screens a look-only viewer opens from; each names the back button. */
export type ViewerFrom =
  | "review"
  | "duplicates"
  | "lookalikes"
  | "faces"
  | "similar"
  | "batches"
  | "import"
  | "tagmatch"
  | "descriptions"
  | "tagmanager"
  | "folder";

/** What the viewer walks and where it goes back to (board 57, rule 7). */
export interface ViewerList {
  /** The files in the screen's order. Read each time, so a list held in a signal is followed. */
  ids: () => readonly number[];
  mode: ViewerMode;
  /** The screen it was opened from; undefined for the browser. */
  from?: ViewerFrom;
  /** The list's own name for the counter, "12 of 38 in hatsune miku"; empty for none. */
  name?: string;
  /** The rows the screen already has. */
  rows?: readonly api.FileRow[];
  /** A file is shown at this position: the screen may follow it, as Review's cursor does. */
  shown?: (id: number, index: number) => void;
  /** The viewer closed on this file: the screen selects it and scrolls to it. */
  closed: (id: number, index: number) => void;
  /** Space ticks or unticks the file shown, where the screen ticks files (Review). */
  tick?: (id: number) => void;
}

/** The browser's list: the files of the open folder, and the file ended on selected in it. */
const browserList: ViewerList = {
  ids: () => s.ids.value,
  mode: "full",
  closed: s.selectFile,
};

/** The position of the file shown, in the list walked; null while the viewer is closed. */
export const at = signal<number | null>(null);
/** What assistants were sent of the file shown, newest first (board 106); null until the detail has been read. */
export const sentTo = signal<{ file: number; lines: api.SentLine[] } | null>(null);
/** The list the viewer walks: the browser's unless a screen gave its own. */
export const list = signal<ViewerList>(browserList);
/** The rows a screen gave with its list, by file. */
const given = signal<ReadonlyMap<number, api.FileRow>>(new Map());
/** Mirrored left to right, to check a drawing. Stays on from one file to the next. */
export const flipX = signal(false);
/** Mirrored top to bottom. Stays on from one file to the next. */
export const flipY = signal(false);
/** Without colour, to read the values. Stays on from one file to the next. */
export const grey = signal(false);
/** The note of the file shown; null until it has been read. */
export const note = signal<Note | null>(null);
/** The file whose note was last saved with nothing typed since: the field says Saved. */
export const noteSaved = signal<number | null>(null);
/** The file whose note the owner folded although it has one; null when none. A file with a note is shown with it open. */
export const noteFolded = signal<number | null>(null);
/** The path of the file shown, from its detail: a batch or a site lists files of other folders than the open one. */
export const filePath = signal<{ file: number; path: string } | null>(null);
/** The marked folder the file shown is NSFW by; null when it is in none (board 232). */
export const nsfwBy = signal<api.NsfwFolder | null>(null);
/** The picture shown in place of the file shown, for a format the worker does not decode (board 81); its source is empty for any other file. Null until the detail has been read. */
export const standIn = signal<{ file: number; shown: api.FileDetail["standIn"] } | null>(null);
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
let savesUnderWay = 0; // the notes sent and not answered
let noteEdits = 0; // goes up with each change typed in a note and each save answered
/** The file in the stage. When the list changes, the position follows it. */
let shown: number | undefined;

export const isOpen = (): boolean => at.value !== null;

/** The files of the list walked. */
export const ids = (): readonly number[] => list.value.ids();

/** The viewer is open in the look-only mode (board 57). */
export const looking = (): boolean => isOpen() && list.value.mode === "look";

/** A file's row: the library's, else the one its screen gave. */
export const row = (id: number): api.FileRow | undefined => rows.row(id) ?? given.value.get(id);

/** The file shown. */
export function file(): number | undefined {
  const index = at.value;
  return index === null ? undefined : ids()[index];
}

/** The positions the strip shows around `index` in a list of `count`. */
export function stripAround(index: number, count: number, side: number = STRIP_SIDE): Stretch {
  return { from: Math.max(0, index - side), to: Math.min(count - 1, index + side) };
}

function idsIn({ from, to }: Stretch): number[] {
  return ids().slice(from, to + 1);
}

/** Reads the rows of these files that the screen did not give. */
function needRows(wanted: readonly number[]): void {
  rows.need(wanted.filter((id) => !given.value.has(id)));
}

const details = latest();

/**
 * Takes the note read: the first of the file, or one changed elsewhere (undone). What was typed since the read began
 * (`edits`), is unsaved or on its way wins: the read may hold the text before it.
 */
function takeNote(id: number, text: string, edits: number): void {
  if (note.value?.file === id) {
    if (unsaved || savesUnderWay > 0 || edits !== noteEdits || note.value.text === text) return;
    noteSaved.value = null; // what was saved here is not what is stored
  }
  note.value = { file: id, text };
}

/**
 * Reads the note and the tags of the file now shown. What the user has
 * typed in the note meanwhile wins, and only the newest read is taken: a
 * read on an event and one after a tag can answer out of order.
 */
function readDetail(id: number): void {
  const edits = noteEdits;
  const take = (d: api.FileDetail): void => {
    if (file() !== id) return;
    fileTags.value = { file: id, tags: d.tags ?? [] };
    filePath.value = { file: id, path: d.path };
    nsfwBy.value = d.nsfwBy;
    standIn.value = { file: id, shown: d.standIn };
    sentTo.value = { file: id, lines: d.sent ?? [] };
    describing.take(id, d.description);
    takeNote(id, d.note, edits);
  };
  const fail = (err: unknown): void => {
    if (file() === id) problem.complain(err);
  };
  void details.read(() => api.detail(id), take, fail);
  if (list.value.mode === "full") void coll.readMembership(id);
}

// A description of the file shown was written: its detail is read again (board 83).
describing.onWritten((id) => {
  if (file() === id) readDetail(id);
});

// An undo or a redo may have changed the note of the file shown, which no other event says.
undo.onWalked(() => {
  const id = file();
  if (id !== undefined) readDetail(id);
});

// An answer to a suggestion in the panel changes the file's tags: they are read again.
sugg.whenAnswered((id) => {
  if (file() === id) readDetail(id);
});

/** Tags of these files changed elsewhere (tags.changed): the panel reads the shown file's tags again when it is one. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  const id = file();
  if (id !== undefined && (all || files.includes(id))) readDetail(id);
  faces.tagsChanged(files, all);
}

/** The suggestions and the taggers' answers of the file, which only the full viewer shows. */
function readSuggestions(id: number): void {
  const full = list.value.mode === "full";
  if (full) sugg.read(id, s.listsLibraryFiles());
  if (full && s.listsLibraryFiles()) void models.read(id);
  else models.forget();
  if (full || list.value.from === "faces")
    faces.read(id); // over the Faces view the boxes are drawn (board 151)
  else faces.forget();
}

function show(index: number): void {
  const id = ids()[index];
  if (id === undefined) return;
  saveNote();
  shown = id;
  batch(() => {
    at.value = index;
    vz.nextFile();
    note.value = null;
    noteFolded.value = null;
    parts.revealed.value = null;
    fileTags.value = null;
    nsfwBy.value = null;
    standIn.value = null;
    describing.forget();
    natural.value = null;
  });
  needRows(idsIn(stripAround(index, ids().length)));
  readDetail(id);
  seq.read(id);
  groups.read(id);
  meta.read(id);
  source.read(id);
  readSuggestions(id);
  list.value.shown?.(id, index);
}

/** Opens the viewer on a file of the open folder. */
export function open(id: number): void {
  openOver(browserList, id);
}

/**
 * Opens the viewer on a file whose folder was just opened for it (the Queue,
 * a tool): on the folder's files when the folder shows it, else on the file
 * alone, look only, as a kind filter or the hidden mark leaves it out.
 */
export function openInItsFolder(id: number): void {
  if (s.ids.value.includes(id)) open(id);
  else openOver({ ids: () => [id], mode: "look", from: "folder", closed: () => undefined }, id);
}

/** Opens the viewer on a file of a screen's list, with the rows the screen has (board 57). Nothing opens for a file not in it. */
export function openOver(over: ViewerList, id: number): void {
  const index = over.ids().indexOf(id);
  if (index < 0) return;
  if (isOpen()) close();
  batch(() => {
    list.value = over;
    given.value = new Map((over.rows ?? []).map((r) => [r.id, r]));
  });
  show(index);
}

/** Shows the file at a position, when there is one there. */
export function goTo(index: number): void {
  if (isOpen() && index !== at.value) show(index);
}

/** Shows a step of the sequence a click or Up and Down chose: in the list when it is there, else in the film of its sequence (board 124, D8). */
export function showFileOf(id: number): void {
  const index = ids().indexOf(id);
  if (index >= 0) return goTo(index);
  const sequence = seq.shown.value;
  if (sequence?.steps.some((st) => st.row.id === id)) void openFilm(sequence.id, id);
}

/** The film's list (board 124): the sequence's steps alone, its name in the counter; closed, the step ended on is selected in the folder when it shows it. */
function filmList(name: string): ViewerList {
  return {
    ids: seq.filmIds,
    mode: "full",
    name,
    closed: (id) => {
      seq.film.value = null;
      s.selectFile(id);
    },
  };
}

/** Opens a sequence alone in the viewer, on the step given or its first (board 124); nothing when it went. */
export async function openFilm(id: number, at?: number): Promise<void> {
  const shown = await seq.filmOf(id);
  const first = at ?? shown?.steps[0]?.row.id;
  if (!shown || first === undefined) return;
  openOver({ ...filmList(shown.name), rows: shown.steps.map((st) => st.row) }, first);
}

/** The viewer walks a sequence alone (board 124). */
export const filming = (): boolean => isOpen() && seq.film.value !== null && list.value.ids === seq.filmIds;

/** The viewer lies over a screen: look-only, or a film (opened from the Sequences tab or the browser). The screen under it hears no keys, so Escape closes the viewer and not the tab. */
export const covering = (): boolean => looking() || filming();

/** Up and Down (board 117, D7): the step before or after in the sequence of the file shown; its ends stop it. */
export function stepSequence(by: -1 | 1): void {
  const id = file();
  const next = id === undefined ? undefined : seq.stepFrom(id, by);
  if (next !== undefined) showFileOf(next);
}

/** One file back or on. The ends of the list stop it. */
export function step(by: -1 | 1): void {
  if (at.value !== null) goTo(at.value + by);
}

/** Lets go of the file shown and of the list; the viewer is closed after. */
function letGo(): void {
  saveNote();
  shown = undefined;
  meta.forget();
  seq.read(undefined);
  groups.forget();
  source.forget();
  sugg.forget();
  models.forget();
  faces.forget();
  setFullScreen(false);
}

/** The state of a closed viewer. */
function cleared(): void {
  at.value = null;
  note.value = null;
  natural.value = null;
  list.value = browserList;
  given.value = new Map();
}

/** Back to the folder, or to the screen the list came from, with the file that was shown selected there. */
export function close(): void {
  const index = at.value;
  const id = file();
  if (index === null) return;
  const from = list.value;
  letGo();
  batch(() => {
    if (id !== undefined) from.closed(id, index);
    cleared();
  });
}

/** Open in its folder (board 57): from the look-only viewer to the full one, in a browser tab of the file's folder. */
export function openInFolder(): void {
  const id = file();
  if (id === undefined) return;
  close();
  void showFile(id);
}

/** Space in the look-only viewer of Review ticks or unticks the file shown in its group. Whether the list ticks files. */
export function tickShown(): boolean {
  const id = file();
  const tick = list.value.tick;
  if (id === undefined || tick === undefined || !looking()) return false;
  tick(id);
  return true;
}

/** Asks whether the file shown may go to the recycle bin. */
export function askDelete(): void {
  const id = file();
  const from = filtering.filter.value.collection;
  if (id !== undefined && from !== 0) void coll.removeFrom(from, [id]);
  else if (id !== undefined) del.ask([id]);
}

/** S and the heart in the bar: the file shown goes into favourites, or out (board 41). */
export function toggleFavourite(): void {
  const id = file();
  if (id !== undefined) void coll.toggleFavourite([id]);
}

/**
 * The list changed under the viewer, as after a delete: the file now at its
 * position is shown, the last one when it was at the end, and with no file
 * left the viewer closes.
 */
export function refill(): void {
  const index = at.value;
  if (index === null || ids()[index] === shown) return;
  const last = ids().length - 1;
  if (last >= 0) return show(Math.min(index, last));
  letGo();
  batch(cleared);
}

/**
 * The list changed under the viewer, as when a file arrives: the position
 * follows the file shown. When that file left the list, the file now at
 * its place is shown, as after a delete.
 */
function follow(now: readonly number[]): void {
  const index = at.value;
  if (index === null || shown === undefined || now[index] === shown) return;
  const moved = now.indexOf(shown);
  if (moved < 0) return refill();
  at.value = moved;
  needRows(idsIn(stripAround(moved, now.length)));
}

effect(() => {
  const now = ids();
  untracked(() => follow(now));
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
  if (!noteRead(id)) return; // typed before the stored note came, it would be saved over it
  note.value = { file: id, text };
  noteSaved.value = null;
  unsaved = true;
  noteEdits++;
  clearTimeout(saving);
  saving = setTimeout(saveNote, NOTE_MS);
}

/** Whether the stored note of a file has been read: until then the field takes no typing. */
export function noteRead(id: number): boolean {
  return note.value?.file === id;
}

/** Whether a file has a note, as read or typed. */
export function hasNote(id: number): boolean {
  const now = note.value;
  return now?.file === id && now.text.trim() !== "";
}

/** Whether the note's fold is open: always for a file with a note, until the owner folds it; else as the owner left it (board 20). */
export function noteOpen(id: number): boolean {
  return hasNote(id) ? noteFolded.value !== id : meta.panel.value.note;
}

/** Opens or folds the note: for a file with a note, only while it is shown; for one without, kept with the panel's folds. */
export function setNoteOpen(id: number, open: boolean): void {
  if (hasNote(id)) noteFolded.value = open ? null : id;
  else meta.setOpen("note", open);
}

/** Saves the note now if it has changed: before another file is shown, and on the way out. */
export function saveNote(): void {
  clearTimeout(saving);
  const now = note.value;
  if (!unsaved || !now) return;
  unsaved = false;
  savesUnderWay++;
  void problem
    .attempt(() => api.setNote(now.file, now.text))
    .then((saved) => {
      savesUnderWay--;
      noteEdits++;
      if (note.value !== now) return;
      if (saved) noteSaved.value = now.file;
      else unsaved = true; // still only here: saved with the next change, or on the way out
    });
}

// ---- keys and commands ----

/** The command a key asks of the viewer now (keymap.ts): Up and Down scroll the panel for a picture in no sequence. */
export function commandFor(press: KeyPress): ViewerCommand | undefined {
  const command = keyCommandFor("viewer", press);
  return command !== undefined && enabled("viewer", command) ? command : undefined;
}

/** Runs a command of the viewer, through the registry; in the look-only viewer, one that changes the file does nothing. */
export function run(command: ViewerCommand): void {
  runCommand("viewer", command);
}

/** The file shown is a step of the sequence read for it. */
function inSequence(): boolean {
  const id = file();
  return id !== undefined && (seq.shown.value?.steps.some((st) => st.row.id === id) ?? false);
}

/** The picture's size as drawn, turned; null until it has loaded. */
export const picture = (): Size | null => (natural.value ? tf.turnedSize(natural.value, turn()) : null);

/** Runs a zoom action on the picture shown, once its size is known. */
function onPicture(action: (picture: Size) => void): () => void {
  return () => {
    const size = picture();
    if (size) action(size);
  };
}

/** A command that changes the file or leaves for another screen: the look-only viewer does nothing on it (board 57). */
/** Yes or Not {name} on a suggested face (board 213); opened from People, the viewer then goes on to the person's next suggested face (P1). */
export async function answerFace(face: faces.FileFace, said: "yes" | "no"): Promise<void> {
  const id = file();
  if (id === undefined || !(await faces.answerSuggested(id, face, said))) return;
  if (walksFaces()) walkOn(true);
}

/** The viewer opened from People walks its faces (board 213). */
export const walksFaces = (): boolean => list.value.from === "faces" && fw.walking();

/** The next face of the walk, of the same part after an answer, any with Tab; its photo is shown when it is on another. */
function walkOn(samePart: boolean): void {
  const stop = fw.moveOn(samePart);
  if (stop && stop.file !== file()) goTo(ids().indexOf(stop.file));
}

/** Y and R: Yes or Not on the face opened, when it is a suggestion. */
function answerOpened(said: "yes" | "no"): void {
  const id = file();
  const face = id === undefined ? undefined : faces.openedFace(id);
  if (face) void answerFace(face, said);
}

const changing = (act: () => void) => (): void => {
  if (list.value.mode !== "look") act();
};

handle("viewer", {
  previous: () => step(-1),
  next: () => step(1),
  first: () => goTo(0),
  last: () => goTo(ids().length - 1),
  stepUp: { run: () => stepSequence(-1), enabled: inSequence },
  stepDown: { run: () => stepSequence(1), enabled: inSequence },
  fit: () => vz.setMode("fit"),
  fill: () => vz.setMode("fill"),
  full: () => vz.setMode("full"),
  zoomIn: onPicture(vz.zoomIn),
  zoomOut: onPicture(vz.zoomOut),
  turnRight: () => turnBy(1),
  turnLeft: () => turnBy(-1),
  flipX: () => void (flipX.value = !flipX.value),
  flipY: () => void (flipY.value = !flipY.value),
  grey: () => void (grey.value = !grey.value),
  navigator: () => meta.setNavigator(!meta.panel.value.navigator),
  faces: faces.toggleBoxes,
  faceYes: () => answerOpened("yes"),
  faceNot: () => answerOpened("no"),
  nextFace: { run: () => walkOn(false), enabled: walksFaces },
  drawFace: { run: faces.toggleDrawing, enabled: () => faces.drawing.value !== null || faces.canDraw() },
  fullScreen: () => setFullScreen(!fullScreen.value),
  back,
  delete: changing(askDelete),
  tag: changing(() => fieldWanted()),
  confirmAll: changing(() => void sugg.confirmAll()),
  favourite: changing(toggleFavourite),
  nsfw: changing(toggleNsfw),
  similar: changing(findSimilar),
  palette: changing(likePalette),
  play: { run: player.toggle, enabled: player.ready },
  seekBack: { run: () => player.seekBy(-1), enabled: player.ready },
  seekOn: { run: () => player.seekBy(1), enabled: player.ready },
  mute: { run: player.toggleMute, enabled: player.ready },
  subtitles: { run: subtitles.toggle, enabled: () => player.ready() && subtitles.list.value.length > 0 },
  tagPicture: changing(useAsTagPicture),
});

/** Shift N and the menu's NSFW (board 232). While such files are hidden the picture marked is left and the next one shows; a list of another screen that holds it yet lets it go too. */
function toggleNsfw(): void {
  const id = file();
  if (id !== undefined) void nsfw.toggleFiles([id]);
}

/** The menu of the picture shown: where, or null while closed. */
const pictureMenu = menuState<{ file: number }>();
export const { menu, close: closeMenu } = pictureMenu;
let menuAt: Point = { x: 0, y: 0 };

/** A right click on the picture of the full viewer: its menu (board 231); a list that is only looked at has none. */
export function openMenu(id: number, at: Point): void {
  if (list.value.mode === "look" || !row(id)) return;
  menuAt = at;
  pictureMenu.open({ file: id }, at);
}

/** "Use as the picture of a tag…" on the file shown (board 231): asks which tag, where the menu was. */
export function useAsTagPicture(): void {
  const id = file();
  const shownRow = id === undefined ? undefined : row(id);
  if (shownRow) tagpicture.ask(shownRow, menuAt);
}

/** The folder a search from the viewer looks in: the one open; from another screen none, so the file's own is taken (board 71). */
function scopeFolder(): api.SimilarFolder | undefined {
  const dir = list.value.from === undefined ? s.location.value?.dir : undefined;
  return dir && { dir: dir.id, name: dir.name };
}

/** Shift+S and the bar's button (board 25): find similar for the file shown, in a new tab; the viewer closes. */
export function findSimilar(): void {
  const id = file();
  if (id === undefined) return;
  const found = row(id);
  if (found) void findSimilarOf([found], scopeFolder());
}

/** Shift+C and the Colours' button (board 80): Like this palette for the file shown, in a new tab, as Find similar opens its own. */
export function likePalette(): void {
  const id = file();
  if (id === undefined) return;
  const found = row(id);
  if (found) void likePaletteOf([found], scopeFolder());
}

/** Escape: a face being drawn stops first (board 156), then out of full screen, then back to the folder or the screen. */

function back(): void {
  if (faces.drawing.value !== null) faces.stopDrawing();
  else if (fullScreen.value) setFullScreen(false);
  else close();
}

/** Puts the window in full screen with only the picture, or takes it out. */
export function setFullScreen(on: boolean): void {
  if (fullScreen.value === on) return;
  fullScreen.value = on;
  (on ? api.fullScreen() : api.leaveFullScreen()).catch(problem.complain);
}

// ---- the look: turn and flips ----

/** The quarter turns the file shown is drawn with, kept in the library. */
export function turn(): tf.Turn {
  const id = file();
  return tf.asTurn(id === undefined ? 0 : (row(id)?.turn ?? 0));
}

/** How the picture shown is drawn: its turn and the flips of the moment. */
export const look = (): tf.Look => ({ turn: turn(), flipX: flipX.value, flipY: flipY.value });

/** Keeps a turn for the file shown. The row changes at once; it goes back when the library refuses. */
function setTurn(next: tf.Turn): void {
  const id = file();
  const r = id === undefined ? undefined : row(id);
  if (!r || r.kind === "video" || r.turn === next) return; // a video is not turned (board 254)
  rows.rowChanged({ ...r, turn: next });
  vz.nextFile(); // the picture has a new shape: centred again
  api.setTurn(r.id, next).catch((err: unknown) => {
    rows.rowChanged(r);
    problem.complain(err);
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

/** T: the cursor goes to the field that adds a tag; a folded Tags part opens first, a hidden one shows for this file (board 102), and the field takes it once drawn. */
function fieldWanted(): void {
  const drawnNow = parts.reveal("tags");
  if (meta.isOpen("tags") && !drawnNow) {
    tagging.fieldWanted.value++;
    return;
  }
  if (!meta.isOpen("tags")) meta.setOpen("tags", true);
  setTimeout(() => tagging.fieldWanted.value++, 0);
}

/** Puts a tag on the file shown, or a new one by its name, and reads its tags again. */
export async function tag(t: api.Tag | string): Promise<void> {
  const id = file();
  if (id !== undefined && (await tagging.add([id], t))) readDetail(id);
}

/** Makes a tag a rule put on the file shown the owner's own (board 262), and reads its tags again. */
export async function confirmTag(tagId: number): Promise<void> {
  const known = tagging.tagById(tagId);
  if (known) await tag(known);
}

/** Takes a tag off the file shown. */
export async function untag(tagId: number): Promise<void> {
  const id = file();
  if (id !== undefined && (await tagging.takeOff([id], tagId))) readDetail(id);
}

/** Opens a file in the viewer from a tool: a new tab on its folder, then the viewer on it; look only when the folder does not show it. */
export async function showFile(id: number): Promise<void> {
  const dir = await folderPathOf(id);
  if (dir === "") return;
  if (await tabs.openFolder(dir, baseName(dir))) openInItsFolder(id);
}

// The viewer belongs to the tab it was opened in: it closes before another
// tab is shown, and opens again on the same file when the tab comes back.
tabs.over({
  close: () => {
    if (isOpen()) close();
  },
  kept: () => (isOpen() && list.value === browserList ? file() : undefined),
  restore: (id) => {
    if (s.ids.value.includes(id)) open(id);
  },
});

// Kept up to date with Go (live.ts).
live("viewer", {
  readAgain: () => tagsChanged([], true),
  onTags: tagsChanged,
  onThumbs: (files, all) => {
    const id = file();
    if (id === undefined || !(all || files.includes(id)) || !row(id)?.drawnBy) return;
    readDetail(id); // its extension made the picture while it was open: the File part says so
  },
  onHiding: (gone) => {
    const id = file();
    if (id === undefined || !gone({ id, nsfw: row(id)?.nsfw ?? "" })) return;
    queueMicrotask(() => {
      if (file() === id) close(); // the list it walks does not let the file go
    });
  },
});
