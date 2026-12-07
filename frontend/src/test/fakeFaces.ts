// The faces of the fake API (ADR 0065, boards 146 and 147), kept in memory
// as a test sets them: a file's faces, the owner's answers, the faces a tag
// is recognised by, and the pictures with a face like one.

import { vi } from "vitest";
import type { FaceBox, FaceMatches, FaceQuery, FaceSaid, FacesUsed, FileFaces } from "../api";

/** What the fake answers, set by a test. */
export interface FacesData {
  /** Each file's faces, by its ID; a file left out has state "off". */
  files: Map<number, FileFaces>;
  /** The faces each tag is recognised by, by its ID; a tag left out has none. */
  used: Map<number, FacesUsed>;
  /** What find pictures with this face answers; undefined finds nothing. */
  similar: (q: FaceQuery) => FaceMatches | undefined;
  /** What find pictures with this face fails with; null answers. */
  similarFails: Error | null;
}

const empty = (): FacesData => ({ files: new Map(), used: new Map(), similar: () => undefined, similarFails: null });

const noFaces = (): FileFaces => ({
  state: "off",
  reason: "",
  detector: "",
  recogniser: "",
  width: 0,
  height: 0,
  faces: [],
});
const noneUsed = (): FacesUsed => ({
  pictures: 0,
  total: 0,
  faces: [],
  noFace: [],
  several: [],
  unclear: [],
  pending: [],
});

/** Whether two boxes are one face: they overlap by half or more, as Go's SameFace. */
function sameFace(a: FaceBox, b: FaceBox): boolean {
  const w = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x);
  const h = Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y);
  if (w <= 0 || h <= 0) return false;
  return (w * h) / (a.w * a.h + b.w * b.h - w * h) >= 0.5;
}

export function fakeFaces(act: () => Promise<void>) {
  const data = empty();
  /** Stores or takes away the answer for the face of the box, as Go does: one answer per face and tag. */
  const answer = (file: number, tag: number, box: FaceBox, said: FaceSaid | null): void => {
    const had = data.files.get(file);
    if (!had) return;
    const faces = had.faces.map((f) => {
      if (!sameFace(f.box, box)) return f;
      const answers = f.answers.filter((a) => a.tag !== tag);
      return { ...f, answers: said ? [...answers, { tag, answer: said, box }] : answers };
    });
    data.files.set(file, { ...had, faces });
  };
  const spies = {
    fileFaces: vi.fn(async (file: number): Promise<FileFaces> => data.files.get(file) ?? noFaces()),
    setFace: vi.fn(async (file: number, tag: number, box: FaceBox, said: FaceSaid): Promise<void> => {
      await act();
      answer(file, tag, box, said);
    }),
    clearFace: vi.fn(async (file: number, tag: number, box: FaceBox): Promise<void> => {
      await act();
      answer(file, tag, box, null);
    }),
    facesUsed: vi.fn(async (tag: number, offset: number, limit: number): Promise<FacesUsed> => {
      const all = data.used.get(tag) ?? noneUsed();
      return { ...all, faces: all.faces.slice(offset, offset + (limit > 0 ? limit : 60)) };
    }),
    findSimilarFace: vi.fn(async (q: FaceQuery): Promise<FaceMatches> => {
      await act();
      if (data.similarFails) throw data.similarFails;
      return data.similar(q) ?? { files: [], similarity: [], faces: [], inScope: 0, read: 0 };
    }),
  };
  const reset = (): void => {
    Object.assign(data, empty());
  };
  return { spies, data, reset };
}
