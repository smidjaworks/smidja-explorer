// The faces of the picture the viewer shows (ADR 0065, board 147): what the
// detector found, who each face is (the owner's answer, the picture's tag
// that takes it as its example, the match's suggestion, no one), whether the boxes are drawn on the picture, the face
// under the pointer, and the answers: this is a person, this is not, the
// answer taken back. Read when the file is shown and again after an answer
// or a change of its tags; an answer also tells People (faceview.ts), which
// reads its list again when the viewer lies over it; a picture that waits is read again as the face
// models move on.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import * as faceview from "./faceview";
import { fileRead, type OfFile } from "./fileread";
import { live } from "./live";
import * as meta from "./metadata";
import * as notice from "./notice";
import { attempt, complain } from "./problem";
import * as tagging from "./tagging";
import * as scoring from "./tagscoring";
import { readableSize } from "./faceplace";
import type { Point } from "./ui";
import { compareText } from "./i18n";

/** A file's faces as read, with why a picture could not be looked at when its state is "failed". */
export type FileFaces = api.FileFaces;
/** One face, with whether it will never be read. */
export type FileFace = api.FileFace;

/** The faces of one file, as they were read. */
export type Shown = OfFile<FileFaces>;

const reader = fileRead<FileFaces>(
  (id) => api.fileFaces(id),
  (err) => complain(err),
);

/** The faces of the file shown; null until read. */
export const shown = reader.shown;

/** Reads the faces of the file now shown; what was asked of the file before goes. */
export function read(id: number): void {
  batch(() => {
    pointed.value = null;
    menu.value = null;
    naming.value = null;
    notListed.value = false;
    drawing.value = null;
    drawNote.value = false;
    justDrawn.value = null;
  });
  void reader.read(id);
}

/** The viewer closed: nothing is wanted. */
export function forget(): void {
  reader.forget();
  batch(() => {
    pointed.value = null;
    over.value = false;
    menu.value = null;
    naming.value = null;
    opened.value = null;
    notListed.value = false;
    drawing.value = null;
    drawNote.value = false;
    justDrawn.value = null;
  });
}

/** Tags of these files changed (tags.changed): the faces of the file shown are read again when it is one. */
export function tagsChanged(files: readonly number[], all: boolean): void {
  const wanted = reader.wanted();
  if (wanted !== undefined && (all || files.includes(wanted))) void reader.again();
}

/** The face models moved on (describe.progress): a picture that waits its turn is asked again. */
export function workMoved(): void {
  if (shown.value?.data.state === "waiting") void reader.again();
}

/** Listens to the face models' work. Returns the function that stops it. */
export const listen = (): (() => void) => api.onDescribeProgress(workMoved);

/** The faces of a file as the part lists them: those read for this file, the detector's best first. */
export function facesOf(id: number): readonly FileFace[] {
  const now = shown.value;
  return now?.file === id && now.data.state === "ready" ? now.data.faces : [];
}

// ---- who a face is ----

/**
 * Who a face is: named by the owner; taken for a person confirmed on the picture, whose example it is without an
 * answer; suggested by the match; no one's; or not to be read (too small, or it failed).
 */
export type Who =
  | { look: "yours"; tag: number }
  | { look: "taken"; tag: number }
  | { look: "suggested"; tag: number; score: number }
  | { look: "none" }
  | { look: "unread" };

/** The owner's yes for a face, if any: the tag of the person it is. */
export const saidYes = (face: FileFace): api.FaceAnswer | undefined => face.answers.find((a) => a.answer === "yes");

/** Whether a face can be named and looked for: one that counts and did not fail. */
export const readable = (face: FileFace): boolean => face.counts && face.failed !== true;

/** Whether the owner said a face is not a tag's person. */
const saidNot = (face: FileFace, tag: number): boolean => face.answers.some((a) => a.answer === "no" && a.tag === tag);

/** Who a face is: the owner's answer, then the picture's tag that takes it, then the match's suggestion. */
export function whoIs(face: FileFace): Who {
  const yes = saidYes(face);
  if (yes) return { look: "yours", tag: yes.tag };
  if (!readable(face)) return { look: "unread" };
  if (face.taken > 0 && !saidNot(face, face.taken)) return { look: "taken", tag: face.taken };
  if (face.suggested > 0 && !saidNot(face, face.suggested))
    return { look: "suggested", tag: face.suggested, score: face.suggestedScore };
  return { look: "none" };
}

/** The tags a face can be said to be: persons with Recognise by face on, by name. */
export const people = (tags: readonly api.Tag[] = tagging.vocabulary.value): api.Tag[] =>
  tags.filter((t) => t.type === "person" && t.byFace).sort((a, b) => compareText(a.name, b.name));

// ---- the boxes on the picture ----

/** Whether Show on the picture is on: kept with the panel's folds (Q2: remembered). */
export const boxesOn = (): boolean => meta.panel.value.faceBoxes;

/** Sets Show on the picture, and keeps it. */
export function setBoxes(on: boolean): void {
  if (boxesOn() !== on) meta.change({ faceBoxes: on });
}

/** The key P: shows or hides the faces on the picture. Turned on while no face is looked for on it, it also says why, each time (board 183); the setting changes all the same. */
export function toggleBoxes(): void {
  const on = !boxesOn();
  setBoxes(on);
  if (on) tellWhyNone();
}

/** The toast of a picture no face is looked for on: no person tag has Recognise by face on, or the picture is no photo. */
function tellWhyNone(): void {
  const state = shown.value?.data.state;
  if (state === "off") notice.say({ kind: "hint", hint: "facesOff" });
  else if (state === "not_photo") notice.say({ kind: "hint", hint: "facesNotPhoto" });
}

/** The pointer or the focus is on the part Faces. */
export const over = signal(false);
/** The face, by its number, whose row or box the pointer or the focus is on; null for none. */
export const pointed = signal<number | null>(null);

/** The face a screen opened the viewer on (the Faces view, board 151): its picture shows the boxes, this face drawn strong, whatever Show on the picture says; null for none. */
export const opened = signal<{ file: number; face: number } | null>(null);

/** The face the viewer was opened on in this file, by its number; null for none. */
export const openedIn = (file: number): number | null => (opened.value?.file === file ? opened.value.face : null);

/** Whether the boxes are drawn now: the switch is on, the pointer is on the part, a face's menu or field is open, or a face is being drawn. */
export const boxesDrawn = (): boolean =>
  boxesOn() ||
  over.value ||
  pointed.value !== null ||
  menu.value !== null ||
  naming.value !== null ||
  drawing.value !== null;

// ---- a face's menu, and This is… ----

/** The menu of a face that is open, at a point. */
export interface FaceMenu {
  face: number;
  at: Point;
}

/** The face whose menu is open; null while none is. */
export const menu = signal<FaceMenu | null>(null);
/** The face, by its number, being named in the tag field (This is…); null while none is. */
export const naming = signal<number | null>(null);

/** Opens a face's menu at a point: every face has one, ending with Not a face (board 156). */
export function openMenu(face: FileFace, at: Point): void {
  menu.value = { face: face.number, at };
}

export const closeMenu = (): void => {
  batch(() => {
    menu.value = null;
    justDrawn.value = null;
  });
};

/** This is…: shows the tag field for a face. */
export function startNaming(face: number): void {
  batch(() => {
    menu.value = null;
    naming.value = face;
  });
}

export const stopNaming = (): void => {
  naming.value = null;
};

// ---- the answers ----

/** After an answer: the faces of the file shown and how the tags stand are read again, and People under the viewer (board 213) reads its list and set again, as after its own answers. */
async function answered(call: () => Promise<unknown>): Promise<boolean> {
  if (!(await attempt(call))) return false;
  await Promise.all([reader.again(), scoring.load()]);
  faceview.answeredOutside();
  return true;
}

/** Says a face of the file is, or is not, a tag's person; one step of undo. */
export const say = (file: number, face: FileFace, tag: number, answer: api.FaceSaid): Promise<boolean> =>
  answered(() => api.setFace(file, tag, face.box, answer));

/** The face opened (board 213): the one the pointer or the focus is on, else the one a screen opened the viewer on; undefined for none. */
export function openedFace(file: number): FileFace | undefined {
  const number = pointed.value ?? openedIn(file);
  return number === null ? undefined : facesOf(file).find((f) => f.number === number);
}

/** The person suggested on the face opened (board 213), by name; "" when it is no suggestion. */
export function suggestedOnOpened(file: number): string {
  const face = openedFace(file);
  const who = face ? whoIs(face) : undefined;
  return who?.look === "suggested" ? (tagging.tagById(who.tag)?.name ?? "") : "";
}

/** Yes or Not {name} on a suggested face (board 213), for the person suggested; false for a face that is no suggestion. */
export function answerSuggested(file: number, face: FileFace, said: api.FaceSaid): Promise<boolean> {
  const who = whoIs(face);
  return who.look === "suggested" ? say(file, face, who.tag, said) : Promise.resolve(false);
}

/** Takes an answer back, by the box it was stored with; one step of undo. */
export const takeBack = (file: number, answer: api.FaceAnswer): Promise<boolean> =>
  answered(() => api.clearFace(file, answer.tag, answer.box));

/**
 * This is…, answered in the field: a person tag with the switch on is said
 * at once; a new name makes a person tag, switches Recognise by face on for
 * it, then says it. The field closes either way.
 */
export async function name(file: number, face: FileFace, who: api.Tag | string): Promise<boolean> {
  stopNaming();
  return answered(async () => {
    const tag = typeof who === "string" ? await api.createTag("person", who) : who;
    if (!tag.byFace) await api.setTagByFace(tag.id, true);
    await api.setFace(file, tag.id, face.box, "yes");
  });
}

// ---- not a face (board 156) ----

/** Whether the boxes marked not a face are listed, and drawn dotted on the picture: Show; it goes with the file. */
export const notListed = signal(false);

/** Show and Hide of the line "1 marked not a face". */
export const toggleNotListed = (): void => {
  notListed.value = !notListed.value;
};

/** The boxes of a file the owner marked not a face, as read. */
export function notFacesOf(id: number): readonly api.FaceBox[] {
  const now = shown.value;
  return now?.file === id && now.data.state === "ready" ? now.data.notFaces : [];
}

/** Not a face: the face leaves the part, the picture and every match at once; one step of undo, whose toast says so. */
export const markNotFace = (file: number, face: FileFace): Promise<boolean> =>
  answered(() => api.notFace(file, face.box));

/** It is a face: the mark taken back; one step of undo. */
export const markIsFace = (file: number, box: api.FaceBox): Promise<boolean> => answered(() => api.isFace(file, box));

// ---- drawing a face (board 156) ----

/** Drawing a face: the picture takes a crosshair ("on"), then a box is dragged from the press to the pointer, as fractions of the picture as drawn; null while not drawing. */
export type Drawing = "on" | { from: Point; to: Point };

/** The drawing of a face, null while none is drawn. */
export const drawing = signal<Drawing | null>(null);
/** The last box drawn was too small to be read: the part says so, and the drawing goes on. */
export const drawNote = signal(false);
/** The face just drawn, by its number, whose menu is open: Escape there removes it. */
export const justDrawn = signal<number | null>(null);

/** Whether a face can be drawn on the file shown: a photo the detector looked at (the part is "ready"). */
export function canDraw(): boolean {
  return shown.value?.data.state === "ready";
}

/** Draw a face (Shift P): the drawing starts, or stops when it is on. */
export function toggleDrawing(): void {
  if (drawing.value !== null) stopDrawing();
  else if (canDraw())
    batch(() => {
      drawing.value = "on";
      drawNote.value = false;
      menu.value = null;
      naming.value = null;
    });
}

/** Stop, or Escape while drawing: no box is kept. */
export function stopDrawing(): void {
  batch(() => {
    drawing.value = null;
    drawNote.value = false;
  });
}

/** The press: a box starts at a point of the picture as drawn. */
export function pressAt(at: Point): void {
  if (drawing.value !== null) drawing.value = { from: at, to: at };
}

/** The drag: the box reaches the pointer. */
export function dragTo(at: Point): void {
  const now = drawing.value;
  if (now !== null && now !== "on") drawing.value = { from: now.from, to: at };
}

/**
 * Letting go: the box, turned back into the picture's own frame by the
 * caller, is kept as a face when large enough to be read, and its menu
 * opens at the pointer; one box per Draw a face. A box too small is not
 * taken: the part says so, and the drawing goes on.
 */
export async function letGo(file: number, box: api.FaceBox, menuAt: Point): Promise<boolean> {
  const read = shown.value?.file === file ? shown.value.data : null;
  if (drawing.value === null || !read) return false;
  if (!readableSize(box, read.width, read.height)) {
    batch(() => {
      drawing.value = "on";
      drawNote.value = true;
    });
    return false;
  }
  stopDrawing();
  let number = 0;
  const done = await answered(async () => {
    number = await api.drawFace(file, box);
  });
  if (done && number > 0)
    batch(() => {
      menu.value = { face: number, at: menuAt };
      justDrawn.value = number;
    });
  return done;
}

/** Remove this box, or Escape at the menu of a face just drawn: the face drawn goes; one step of undo. */
export function removeDrawn(file: number, face: FileFace): Promise<boolean> {
  justDrawn.value = null;
  return answered(() => api.removeFace(file, face.box));
}

// Kept up to date with Go (live.ts).
live("faces", { listen });
