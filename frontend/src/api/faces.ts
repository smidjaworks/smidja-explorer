// The UI's calls to Go: the faces of a picture and of a tag (ADR 0065, boards 146 and 147).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  FaceAnswer as FaceAnswerDTO,
  FaceBox,
  FacesUsed as FacesUsedDTO,
  FileFace as FileFaceDTO,
  FileFaces as FileFacesDTO,
  FileRow,
  UsedFace,
} from "../../bindings/reflib/internal/api/models";
import * as LookalikeService from "../../bindings/reflib/internal/app/feature/lookalikes/lookalikeservice";
import * as TagService from "../../bindings/reflib/internal/app/tagservice";
import type { Stoppable } from "./core";
import type { SimilarScope } from "./similar";

export type { FaceBox, UsedFace };

/** Why a file has, or has not, faces to show: no tag asks for faces, no detector is in use, it is no photo, it waits its turn, it was looked at, or the detector failed on it for good (reason has the code, as a failed job's: decode_failed, unsupported, not_found, no_preview). */
export type FacesState = "off" | "no_model" | "not_photo" | "waiting" | "ready" | "failed";
/** The owner's answer for a face: this is the tag's person, or it is not. */
export type FaceSaid = "yes" | "no";

/** The face models are not both in use. */
export const REASON_NO_FACE_MODELS = "no_face_models";
/** The face model has no vector of this face. */
export const REASON_FACE_NOT_READ = "face_not_read";
/** A box drawn is smaller than the least the face models read. */
export const REASON_FACE_TOO_SMALL = "face_too_small";

/** The owner's answer for a face and a tag, with the box it was stored with (what clearFace takes). */
export interface FaceAnswer extends Omit<FaceAnswerDTO, "answer"> {
  answer: FaceSaid;
}

/** One face of a file: its number, its box as fractions of the picture, the detector's score, whether it is read, or will not be (failed: the recogniser failed on the file for good), the owner's answers, the person confirmed on the picture that takes it as an example without an answer (taken, 0 for none) and the tag the match by face suggests (0 for none). */
export interface FileFace extends Omit<FileFaceDTO, "answers"> {
  answers: readonly FaceAnswer[];
}

/** The faces of a file (board 147): only "ready" has a size and faces. reason is the code a face model failed on the file for good with, "" for none: the detector's with "failed", the recogniser's with "ready". notFaces are the boxes the owner marked not a face (board 156), which faces leaves out; notFacesMs when each was marked, 0 when not known (board 212). */
export interface FileFaces extends Omit<FileFacesDTO, "state" | "faces" | "notFaces" | "notFacesMs"> {
  state: FacesState;
  faces: readonly FileFace[];
  notFaces: readonly FaceBox[];
  notFacesMs: readonly number[];
}

const said = (answer: string): FaceSaid => (answer === "yes" ? "yes" : "no");
const stateOf = (state: string): FacesState =>
  state === "no_model" || state === "not_photo" || state === "waiting" || state === "ready" || state === "failed"
    ? state
    : "off";

/** What the detector found in a file, each face with the owner's answers and the match's suggestion, in one call. */
export const fileFaces = (file: number): Promise<FileFaces> =>
  TagService.FileFaces(file).then((f) => ({
    ...f,
    state: stateOf(f.state),
    faces: (f.faces ?? []).map((x) => ({
      ...x,
      answers: (x.answers ?? []).map((a) => ({ ...a, answer: said(a.answer) })),
    })),
    notFaces: f.notFaces ?? [],
    notFacesMs: f.notFacesMs ?? [],
  }));

/** Not a face (board 156): a face found in a file is marked no face, as one step of undo. */
export const notFace = (file: number, box: FaceBox): Promise<void> => TagService.NotFace(file, box);
/** It is a face: the mark Not a face taken back, as one step of undo. */
export const isFace = (file: number, box: FaceBox): Promise<void> => TagService.IsFace(file, box);
/** Draw a face: a box the owner drew on a photo kept as a face, as one step of undo; its number among the file's faces. */
export const drawFace = (file: number, box: FaceBox): Promise<number> => TagService.DrawFace(file, box);
/** Remove this box: a face the owner drew taken away, as one step of undo. */
export const removeFace = (file: number, box: FaceBox): Promise<void> => TagService.RemoveFace(file, box);

/** Says a face of a file is, or is not, a tag's person, as one step of undo; yes also confirms the tag on the file. */
export const setFace = (file: number, tag: number, box: FaceBox, answer: FaceSaid): Promise<void> =>
  TagService.SetFace(file, tag, box, answer);
/** Takes the owner's answer for a face and a tag away, as one step of undo; the tag stays on the file as it is. */
export const clearFace = (file: number, tag: number, box: FaceBox): Promise<void> =>
  TagService.ClearFace(file, tag, box);

/** The faces a tag is recognised by (board 146): a page of its example faces of total, and the confirmed files that gave none, by why. */
export interface FacesUsed extends Omit<FacesUsedDTO, "faces" | "noFace" | "several" | "unclear" | "pending"> {
  faces: readonly UsedFace[];
  noFace: readonly number[];
  several: readonly number[];
  unclear: readonly number[];
  pending: readonly number[];
}

/** A page of the faces a tag is recognised by; limit 0 is 60. */
export const facesUsed = (tag: number, offset: number, limit: number): Promise<FacesUsed> =>
  TagService.FacesUsed(tag, offset, limit).then((u) => ({
    ...u,
    faces: u.faces ?? [],
    noFace: u.noFace ?? [],
    several: u.several ?? [],
    unclear: u.unclear ?? [],
    pending: u.pending ?? [],
  }));

/** What "Find pictures with this face" is asked: a face of a file by its number, in a scope as find similar's. */
export interface FaceQuery {
  file: number;
  face: number;
  scope: SimilarScope;
  dir: number;
}

/** The pictures found, most alike first, each with its similarity and the box of its face that matched; how many the scope holds and how many of them have a face read. */
export interface FaceMatches {
  files: FileRow[];
  similarity: number[];
  faces: FaceBox[];
  inScope: number;
  read: number;
}

/** The best 200 pictures with a face like the one asked about, most alike first; the file asked about is left out. */
export const findSimilarFace = (q: FaceQuery): Stoppable<FaceMatches> =>
  LookalikeService.FindSimilarFace({ file: q.file, face: q.face, scope: q.scope, dir: q.dir, limit: 0 }).then((r) => ({
    files: r.files ?? [],
    similarity: r.similarity ?? [],
    faces: r.faces ?? [],
    inScope: r.inScope,
    read: r.read,
  }));
