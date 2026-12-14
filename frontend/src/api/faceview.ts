// The UI's calls to Go for the Faces view (ADR 0070, boards 151 and 163):
// the heading and the list, a page of a set's faces, Name…, Not the same
// person, the answers on many faces in one step, how many faces there are
// now, and hiding a group of strangers and showing it again, and Not a face on many faces. Only the files of this folder talk to Go (ADR 0019).

import { FacesChanged as FacesChangedEvent } from "../../bindings/events";
import type {
  FaceGroupRow,
  FacePerson,
  FaceRef,
  FacesOverview as FacesOverviewDTO,
  ShownFace,
} from "../../bindings/reflib/internal/api/models";
import * as FacesService from "../../bindings/reflib/internal/app/facesservice";
import { on } from "./internal";

export type { FaceGroupRow, FacePerson, FaceRef, ShownFace };

/** What the view can say: no tag asks and nothing was found, a face model is missing, looking and nothing found yet, faces found, or faces found before and none looked for now. */
export type FacesViewState = "off" | "no_model" | "looking" | "ready" | "stopped";

/** The kinds of a set: a person's faces, faces waiting for an answer, a group, a group the owner hid, read and in no group, too small or unclear, not read yet, of a picture the model failed on, or marked not a face (board 212). */
export type FaceSetKind =
  "person" | "waiting" | "group" | "hidden" | "loose" | "small" | "unread" | "failed" | "notface";

/** One set of faces: a person's confirmed faces by tag, those suggested for a person (tag 0 for every person's), a group by its first face, or the others. */
export interface FaceSet {
  kind: FaceSetKind;
  tag: number;
  group: FaceRef;
}

/** The face that names no group. */
export const NO_FACE: FaceRef = { file: 0, face: 0 };

/** The view's heading and its list: the groups shown and those hidden, each largest first. */
export interface FacesOverview extends Omit<FacesOverviewDTO, "state" | "people" | "groups" | "hidden"> {
  state: FacesViewState;
  people: readonly FacePerson[];
  groups: readonly FaceGroupRow[];
  hidden: readonly FaceGroupRow[];
}

/** A page of a set's faces, of total. */
export interface FacesPage {
  total: number;
  faces: readonly ShownFace[];
}

/** A face found is no longer among those found. */
export const REASON_FACE_GONE = "face_gone";

const states: readonly FacesViewState[] = ["off", "no_model", "looking", "ready", "stopped"];
const stateOf = (s: string): FacesViewState => states.find((x) => x === s) ?? "off";

/** The view's heading and its list, in one call. */
export const facesOverview = (): Promise<FacesOverview> =>
  FacesService.Overview().then((o) => ({
    ...o,
    state: stateOf(o.state),
    people: o.people ?? [],
    groups: o.groups ?? [],
    hidden: o.hidden ?? [],
  }));

/** The rows of the persons of the tags, as the list has them, and nothing else: what an answer changed. A tag that is no person of the list is left out. */
export const facesPeople = (tags: readonly number[]): Promise<FacePerson[]> =>
  FacesService.People([...tags]).then((rows) => rows ?? []);

/** A page of a set's faces; limit 0 is 200. */
export const facesPage = (set: FaceSet, offset: number, limit: number): Promise<FacesPage> =>
  FacesService.Faces(set, offset, limit).then((p) => ({ total: p.total, faces: p.faces ?? [] }));

/** Name… and This is…: the faces are the person tag's, or a new person's of the name with tag 0; one step of undo. Returns the tag. */
export const nameFaces = (faces: readonly FaceRef[], tag: number, name: string): Promise<number> =>
  FacesService.Name([...faces], tag, name);

/** Not the same person: each face is not the same person as `from`; one step of undo. */
export const facesApart = (faces: readonly FaceRef[], from: FaceRef): Promise<void> =>
  FacesService.Apart([...faces], from);

/** Hide these faces: a group leaves the list and the count of faces to name (People's badge), new faces like it hidden too; one step of undo. Returns how many faces. */
export const hideFaces = (group: FaceRef): Promise<number> => FacesService.Hide(group);

/** Show again: a hidden group comes back to the list; one step of undo. Returns how many faces. */
export const showFaces = (group: FaceRef): Promise<number> => FacesService.Show(group);

/** Confirm, Reject or Not <name>: yes or no for the faces and a person, in one step of undo. Returns how many faces. */
export const answerFaces = (faces: readonly FaceRef[], tag: number, answer: "yes" | "no"): Promise<number> =>
  FacesService.Answer([...faces], tag, answer);

/** Take back your answer: the owner's answers for the faces and a person go, in one step of undo. Returns how many. */
export const takeBackFaces = (faces: readonly FaceRef[], tag: number): Promise<number> =>
  FacesService.TakeBack([...faces], tag);

/** Not a face: the faces are no longer shown, grouped or matched, a confirmed face's Yes taken back with it; one step of undo. Returns how many faces. */
export const notFaces = (faces: readonly FaceRef[]): Promise<number> => FacesService.NotFace([...faces]);

/** The persons whose faces are being matched: their fit by face runs in the classifier's next pass (board 214). */
export const facesMatching = (): Promise<number[]> => FacesService.Matching().then((tags) => tags ?? []);

/** How many faces the view's sets hold now: what came since the list was read is this less its count. */
export const facesFound = (): Promise<number> => FacesService.Found();

/** Calls back when the faces' sets were made again, saying whether faces now wait under a person that did not (new suggestions). Returns the function that stops it. */
export const onFacesChanged = (fn: (suggested: boolean) => void): (() => void) =>
  on(FacesChangedEvent, (d) => fn(d.suggested));

/** The set a face is in: what All faces in the viewer opens the Faces tab on. */
export const faceSetOf = (face: FaceRef): Promise<FaceSet> =>
  FacesService.SetOf(face).then((s) => ({ kind: kindOf(s.kind), tag: s.tag, group: s.group }));

const kinds: readonly FaceSetKind[] = [
  "person",
  "waiting",
  "group",
  "hidden",
  "loose",
  "small",
  "unread",
  "failed",
  "notface",
];
const kindOf = (k: string): FaceSetKind => kinds.find((x) => x === k) ?? "loose";
