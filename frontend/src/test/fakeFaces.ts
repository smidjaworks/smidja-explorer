// The faces of the fake API (ADR 0065, boards 146 and 147), kept in memory
// as a test sets them: a file's faces, the owner's answers, the faces a tag
// is recognised by, and the pictures with a face like one.

import { vi } from "vitest";
import type {
  FaceBox,
  FaceMatches,
  FaceQuery,
  FaceRef,
  FaceSaid,
  FaceSet,
  FacesOverview,
  FacesPage,
  FacesUsed,
  FileFaces,
  ShownFace,
} from "../api";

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
  /** The Faces view (board 151): its heading and list, and each set's faces by setKey. */
  overview: FacesOverview;
  sets: Map<string, ShownFace[]>;
  /** Name… and Not the same person as they were called. */
  named: { faces: FaceRef[]; tag: number; name: string }[];
  apart: { faces: FaceRef[]; from: FaceRef }[];
  /** Hide these faces and Show again as they were called, by group. */
  hidden: FaceRef[];
  shown: FaceRef[];
}

/** The key of a set of faces, for FacesData.sets. */
export const setKey = (set: FaceSet): string => `${set.kind}:${set.tag}:${set.group.file}:${set.group.face}`;

/** A view with no face found and no tag that asks. */
export const noFacesFound = (): FacesOverview => ({
  state: "off",
  faces: 0,
  photos: 0,
  looked: 0,
  due: 0,
  toRead: 0,
  people: [],
  groups: [],
  hidden: [],
  waiting: 0,
  loose: 0,
  small: 0,
  unread: 0,
  failed: 0,
});

const empty = (): FacesData => ({
  files: new Map(),
  used: new Map(),
  similar: () => undefined,
  similarFails: null,
  overview: noFacesFound(),
  sets: new Map(),
  named: [],
  apart: [],
  hidden: [],
  shown: [],
});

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
  const listeners = new Set<() => void>();
  /** Tells the view its sets were made again. */
  const changed = (): void => listeners.forEach((fn) => fn());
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
    facesOverview: vi.fn(async (): Promise<FacesOverview> => data.overview),
    facesPage: vi.fn(async (set: FaceSet, offset: number, limit: number): Promise<FacesPage> => {
      const all = data.sets.get(setKey(set)) ?? [];
      return { total: all.length, faces: all.slice(offset, offset + (limit > 0 ? limit : 200)) };
    }),
    nameFaces: vi.fn(async (faces: readonly FaceRef[], tag: number, name: string): Promise<number> => {
      await act();
      data.named.push({ faces: [...faces], tag, name });
      return tag === 0 ? 900 : tag;
    }),
    facesApart: vi.fn(async (faces: readonly FaceRef[], from: FaceRef): Promise<void> => {
      await act();
      data.apart.push({ faces: [...faces], from });
    }),
    hideFaces: vi.fn(async (group: FaceRef): Promise<number> => {
      await act();
      data.hidden.push(group);
      return data.overview.groups.find((g) => g.group.file === group.file && g.group.face === group.face)?.faces ?? 0;
    }),
    showFaces: vi.fn(async (group: FaceRef): Promise<number> => {
      await act();
      data.shown.push(group);
      return data.overview.hidden.find((g) => g.group.file === group.file && g.group.face === group.face)?.faces ?? 0;
    }),
    faceSetOf: vi.fn(async (face: FaceRef): Promise<FaceSet> => ({
      kind: "group",
      tag: 0,
      group: { file: face.file, face: face.face },
    })),
    onFacesChanged: vi.fn((fn: () => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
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
  return { spies, data, reset, changed };
}
