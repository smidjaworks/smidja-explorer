// The answers of the Faces view (ADR 0070 §4, board 163), as Review's: each
// acts on the faces ticked in its part, in one call, one step of undo and
// one toast, which the history announces. Suggested: Confirm (A) and
// Reject (R). Confirmed: Not <name> (R), This is someone else… (T) and Take
// back your answer. A group or the faces in no group: Name N ticked… (T),
// and of a group Not the same person (R), which never takes out the
// group's first face; two groups picked in the list are kept apart. A Yes,
// a No and a name show at once (faceoptimistic.ts): the faces answered
// leave their part, the ticks of the others stay, and only the rows of the
// people touched are read again; after the other answers the list and the
// set are read again. Not a face (X, board 212) acts
// on the faces ticked in the part under the cursor, else on the face under
// it, never on a face drawn by hand; a face's own menu acts on that face.
// It is a face brings one of the row Marked not a face back. Turn it on
// switches Recognise by face on for a person with it off (board 214).

import { signal } from "@preact/signals";
import * as api from "./api";
import * as parts from "./faceparts";
import * as fv from "./faceview";
import { answerShown } from "./faceoptimistic";
import { attempt } from "./problem";
import * as tagging from "./tagging";
import { openGroupView } from "./tabs";
import type { Point } from "./ui";

/** The part whose ticked faces the field of Name… or This is someone else… names; null while it is shut. */
export const naming = signal<parts.PartKey | null>(null);

/** A part of the set shown, by key. */
const partOf = (key: parts.PartKey): parts.Part | undefined => parts.parts.value?.find((p) => p.key === key);

/** The refs of the faces ticked in a part. */
const tickedRefs = (key: parts.PartKey): api.FaceRef[] => parts.tickedIn(partOf(key)).map(parts.refOf);

/** The person shown, by tag; 0 for none. */
const personShown = (): number => (parts.chosen.value?.kind === "person" ? parts.chosen.value.tag : 0);

/** After an answer: the list and the set are read again; Go made the groups again already. */
async function answered(call: () => Promise<unknown>): Promise<boolean> {
  const done = await attempt(call);
  if (done) {
    naming.value = null;
    await fv.load();
  }
  return done;
}

/** Yes or no for the faces ticked in a part, for the person shown: shown at once. */
function say(key: parts.PartKey, answer: "yes" | "no"): Promise<boolean> {
  const part = partOf(key);
  const faces = parts.tickedIn(part);
  const tag = personShown();
  if (faces.length === 0 || tag === 0) return Promise.resolve(false);
  const call = (): Promise<number> => api.answerFaces(faces.map(parts.refOf), tag, answer).then(() => tag);
  return answerShown({ faces, said: answer, tag }, part, call);
}

/** Confirm N ticked, of the suggested faces. */
export const confirm = (): Promise<boolean> => say("suggested", "yes");
/** Reject N ticked, of the suggested faces. */
export const reject = (): Promise<boolean> => say("suggested", "no");
/** Not <name>: N ticked, of the confirmed faces. */
export const notPerson = (): Promise<boolean> => say("confirmed", "no");

/** The confirmed faces ticked that the owner said are the person: those taken from a photo have no answer to take back. */
const saidTicked = (): api.ShownFace[] => parts.tickedIn(partOf("confirmed")).filter((f) => f.said);

/** Whether Take back your answer has a face to act on. */
export const canTakeBack = (): boolean => saidTicked().length > 0;

/** Take back your answer, of the confirmed faces ticked that the owner said; those taken from a photo stay. */
export function takeBack(): Promise<boolean> {
  const refs = saidTicked().map(parts.refOf);
  const tag = personShown();
  if (refs.length === 0 || tag === 0) return Promise.resolve(false);
  return answered(() => api.takeBackFaces(refs, tag));
}

/** Whether a part's ticked faces can be named: the suggested and the confirmed (someone else), a group's, those in no group. */
export function nameable(part: parts.Part | undefined): boolean {
  if (!part) return false;
  return part.key !== "faces" || part.set.kind === "group" || part.set.kind === "loose";
}

/** T: the field of Name… opens for the part under the cursor, while faces are ticked in it. */
export function startNaming(): void {
  const part = parts.cursorPart();
  if (nameable(part) && part && parts.tickedIn(part).length > 0) naming.value = part.key;
}

/** Name N ticked… or This is someone else…, answered in the field: a person chosen, or a new person of the name typed; shown at once. */
export function name(who: api.Tag | string): Promise<boolean> {
  const key = naming.value;
  const part = key ? partOf(key) : undefined;
  const faces = parts.tickedIn(part);
  if (faces.length === 0) return Promise.resolve(false);
  naming.value = null;
  const tag = typeof who === "string" ? 0 : who.id;
  const call = async (): Promise<number> => {
    const named = await api.nameFaces(faces.map(parts.refOf), tag, typeof who === "string" ? who : "");
    await tagging.readVocabulary();
    return named;
  };
  return answerShown({ faces, said: "name", tag }, part, call);
}

/** The faces of the group shown a Not the same person takes out: those ticked, never the group's first face. */
export function apartFaces(): api.FaceRef[] {
  const set = parts.chosen.value;
  if (set?.kind !== "group") return [];
  return tickedRefs("faces").filter((f) => !fv.sameFace(f, set.group));
}

/** Whether Not the same person would take out every face: greyed, the owner unticks the faces that are the person. */
export function apartAll(): boolean {
  const part = partOf("faces");
  return !!part && part.faces.length > 0 && parts.tickedIn(part).length === part.faces.length;
}

/** Not the same person: two groups picked in the list kept apart, else the ticked faces out of the group shown. */
export function apart(): Promise<boolean> {
  const two = fv.picked.value;
  const [a, b] = two;
  if (two.length === 2 && a && b) {
    return answered(() => api.facesApart([b], a)).then((done) => {
      if (done) fv.picked.value = [];
      return done;
    });
  }
  const set = parts.chosen.value;
  const out = apartFaces();
  if (set?.kind !== "group" || out.length === 0 || apartAll()) return Promise.resolve(false);
  return answered(() => api.facesApart(out, set.group));
}

/** A: yes for what the part under the cursor answers: Confirm of the suggested. */
export const yesKey = (): Promise<boolean> =>
  parts.cursorPart()?.key === "suggested" ? confirm() : Promise.resolve(false);

/** R: no for what the part under the cursor answers: Reject, Not <name>, or Not the same person. */
export function noKey(): Promise<boolean> {
  const part = parts.cursorPart();
  if (fv.picked.value.length === 2) return apart();
  if (part?.key === "suggested") return reject();
  if (part?.key === "confirmed") return notPerson();
  return part?.set.kind === "group" ? apart() : Promise.resolve(false);
}

/** Open the photos: those of the faces read of the set shown, each once, in a tab of their own. */
export function openPhotos(): void {
  const seen = new Map<number, api.FileRow>();
  for (const f of parts.allOf(parts.parts.value ?? [])) seen.set(f.file.id, f.file);
  openGroupView([...seen.values()]);
}

/** Whether the set shown is a group, shown or hidden: what Open the photos acts on. */
export const groupChosen = (): boolean => parts.chosen.value?.kind === "group" || parts.chosen.value?.kind === "hidden";

/** Hide these faces: the group shown leaves the list and the count; the next set is shown. */
export function hideGroup(): Promise<boolean> {
  const set = parts.chosen.value;
  if (set?.kind !== "group") return Promise.resolve(false);
  return answered(() => api.hideFaces(set.group));
}

/** Show again: a hidden group, the one shown, comes back. */
export function showGroup(): Promise<boolean> {
  const set = parts.chosen.value;
  if (set?.kind !== "hidden") return Promise.resolve(false);
  return answered(() => api.showFaces(set.group));
}

/** Yes or Not {name} on a suggested face of the photo in the face's pane (board 213): the owner's answer for it, as in the viewer; shown at once. */
export async function sayInPhoto(file: number, face: api.FileFace, said: "yes" | "no"): Promise<boolean> {
  const tag = face.suggested;
  if (tag === 0) return false;
  const part = parts.parts.value?.find((p) => p.faces.some((f) => f.file.id === file && f.number === face.number));
  const faces = part?.faces.filter((f) => f.file.id === file && f.number === face.number) ?? [];
  const call = (): Promise<number> => api.setFace(file, tag, face.box, said).then(() => tag);
  return answerShown({ faces, said, tag }, part, call);
}

// ---- Not a face (board 212) ----

/** The faces Not a face acts on in a part: those ticked, never one drawn by hand. */
export const notFaceTicked = (key: parts.PartKey): api.ShownFace[] =>
  parts.tickedIn(partOf(key)).filter((f) => !f.drawn);

/** Whether Not a face can act in the part under the cursor: a part of faces found, not the row of those marked. */
const marks = (part: parts.Part | undefined): part is parts.Part => !!part && part.set.kind !== "notface";

/** The faces X acts on: the ticked of the part under the cursor, else the face under the cursor; none drawn by hand. */
export function notFaceTargets(): api.ShownFace[] {
  const part = parts.cursorPart();
  if (!marks(part)) return [];
  const ticked = notFaceTicked(part.key);
  if (ticked.length > 0) return ticked;
  const face = parts.faceAt(parts.cursor.value);
  return face && !face.drawn ? [face] : [];
}

/** Marks the faces not a face, in one step of undo whose toast says how many; the list is read again. */
function markNotFaces(faces: readonly api.ShownFace[]): Promise<boolean> {
  if (faces.length === 0) return Promise.resolve(false);
  return answered(() => api.notFaces(faces.map(parts.refOf)));
}

/** X: Not a face on the ticked of the part under the cursor, else on the face under it. */
export const notFaceKey = (): Promise<boolean> => markNotFaces(notFaceTargets());

/** Not a face: N ticked, of a part's More. */
export const notFaceIn = (key: parts.PartKey): Promise<boolean> => markNotFaces(notFaceTicked(key));

/** Not a face of a face's own menu: that face alone, ticked or not. */
export const notFaceOne = (face: api.ShownFace): Promise<boolean> => markNotFaces(face.drawn ? [] : [face]);

/** It is a face: a face of the row Marked not a face comes back as it was; one step of undo. */
export const isFace = (face: api.ShownFace): Promise<boolean> => isFaceBox(face.file.id, face.box);

/** It is a face on a box of a photo marked not a face, as the face's pane lists them (board 212). */
export const isFaceBox = (file: number, box: api.FaceBox): Promise<boolean> => answered(() => api.isFace(file, box));

/** Turn it on: Recognise by face on for a person with it off, one step of undo; the list is read again. */
export function turnOnByFace(tag: number): Promise<boolean> {
  return answered(async () => {
    await api.setTagByFace(tag, true);
    await tagging.readVocabulary();
  });
}

// ---- a face's own menu (board 212) ----

/** The face whose menu is open, by its place through every part, and where; null while none is. */
export const faceMenu = signal<{ index: number; at: Point } | null>(null);

/** Opens a face's menu at a point: the cursor goes to the face first. */
export function openFaceMenu(index: number, at: Point): void {
  parts.moveTo(index);
  faceMenu.value = { index, at };
}
