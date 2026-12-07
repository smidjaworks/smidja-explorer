// The answers of the Faces view (ADR 0070 §4, board 163), as Review's: each
// acts on the faces ticked in its part, in one call, one step of undo and
// one toast, which the history announces. Suggested: Confirm (A) and
// Reject (R). Confirmed: Not <name> (R), This is someone else… (T) and Take
// back your answer. A group or the faces in no group: Name N ticked… (T),
// and of a group Not the same person (R), which never takes out the
// group's first face; two groups picked in the list are kept apart. After
// an answer the list and the set are read again: the faces answered leave
// their part, the ticks of the others stay.

import { signal } from "@preact/signals";
import * as api from "./api";
import * as parts from "./faceparts";
import * as fv from "./faceview";
import { attempt } from "./problem";
import * as tagging from "./tagging";
import { openGroupView } from "./tabs";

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

/** Yes or no for the faces ticked in a part, for the person shown. */
function say(key: parts.PartKey, answer: "yes" | "no"): Promise<boolean> {
  const refs = tickedRefs(key);
  const tag = personShown();
  if (refs.length === 0 || tag === 0) return Promise.resolve(false);
  return answered(() => api.answerFaces(refs, tag, answer));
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

/** Whether a part's ticked faces can be named: the confirmed (someone else), a group's, those in no group. */
export function nameable(part: parts.Part | undefined): boolean {
  if (!part) return false;
  return part.key === "confirmed" || part.set.kind === "group" || part.set.kind === "loose";
}

/** T: the field of Name… opens for the part under the cursor, while faces are ticked in it. */
export function startNaming(): void {
  const part = parts.cursorPart();
  if (nameable(part) && part && parts.tickedIn(part).length > 0) naming.value = part.key;
}

/** Name N ticked… or This is someone else…, answered in the field: a person chosen, or a new person of the name typed. */
export function name(who: api.Tag | string): Promise<boolean> {
  const key = naming.value;
  const refs = key ? tickedRefs(key) : [];
  if (refs.length === 0) return Promise.resolve(false);
  return answered(async () => {
    await (typeof who === "string" ? api.nameFaces(refs, 0, who) : api.nameFaces(refs, who.id, ""));
    await tagging.readVocabulary();
  });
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

/** Confirm on a suggested face of the photo in the face's pane: the owner's yes for it, as in the viewer; the list is read again. */
export async function confirmInPhoto(file: number, face: api.FileFace): Promise<boolean> {
  if (face.suggested === 0) return false;
  return answered(() => api.setFace(file, face.suggested, face.box, "yes"));
}
