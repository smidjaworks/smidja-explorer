// The faces of the fake API (ADR 0065, boards 146 and 147), kept in memory
// as a test sets them: a file's faces, the owner's answers, the faces a tag
// is recognised by, and the pictures with a face like one.

import { vi } from "vitest";
import type {
  FaceBox,
  FaceMatches,
  FacePerson,
  FaceQuery,
  FaceRef,
  FaceSaid,
  FaceSet,
  FacesOverview,
  FacesPage,
  FacesUsed,
  FileFace,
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
  /** The answers on many faces (board 163) as they were called: Confirm, Reject, Not <name>, Take back. */
  answered: { faces: FaceRef[]; tag: number; answer: "yes" | "no" | "back" }[];
  /** What Found answers: how many faces the sets hold now; undefined is the overview's count. */
  found: number | undefined;
  /** Hide these faces and Show again as they were called, by group. */
  hidden: FaceRef[];
  /** The faces marked not a face, by file, to be brought back by It is a face (board 156). */
  declined: Map<number, FileFace[]>;
  shown: FaceRef[];
  /** Not a face on many faces (board 212) as it was called. */
  notFaced: FaceRef[][];
  /** The persons whose faces are being matched (board 214). */
  matching: number[];
}

/** The key of a set of faces, for FacesData.sets. */
export const setKey = (set: FaceSet): string => `${set.kind}:${set.tag}:${set.group.file}:${set.group.face}`;

/** A view with no face found and no tag that asks. */
export const noFacesFound = (): FacesOverview => ({
  state: "off",
  asked: false,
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
  notFaces: 0,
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
  answered: [],
  found: undefined,
  hidden: [],
  shown: [],
  notFaced: [],
  matching: [],
  declined: new Map(),
});

const noFaces = (): FileFaces => ({
  state: "off",
  reason: "",
  detector: "",
  recogniser: "",
  width: 0,
  height: 0,
  faces: [],
  notFaces: [],
  notFacesMs: [],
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
  const listeners = new Set<(suggested: boolean) => void>();
  /** Tells the view its sets were made again, and whether new suggestions wait. */
  const changed = (suggested = false): void => listeners.forEach((fn) => fn(suggested));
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
  /** Not a face and It is a face, as Go does: the face leaves the faces for the boxes marked, or comes back. */
  const decline = (file: number, box: FaceBox, back: boolean): void => {
    const had = data.files.get(file);
    if (!had) return;
    const out = data.declined.get(file) ?? [];
    const moved = (back ? out : had.faces).filter((f) => sameFace(f.box, box));
    const faces = back ? [...had.faces, ...moved] : had.faces.filter((f) => !sameFace(f.box, box));
    data.declined.set(file, back ? out.filter((f) => !sameFace(f.box, box)) : [...out, ...moved]);
    const notFaces = (data.declined.get(file) ?? []).map((f) => f.box);
    data.files.set(file, { ...had, faces: [...faces].sort((a, b) => a.number - b.number), notFaces });
  };
  /** Draw a face, as Go keeps it: after the others, drawn, counting, not read yet. */
  const draw = (file: number, box: FaceBox): number => {
    const had = data.files.get(file);
    if (!had) return 0;
    const number =
      Math.max(0, ...had.faces.map((f) => f.number), ...(data.declined.get(file) ?? []).map((f) => f.number)) + 1;
    const face: FileFace = {
      number,
      box,
      score: 1,
      counts: true,
      read: false,
      failed: false,
      answers: [],
      taken: 0,
      suggested: 0,
      suggestedScore: 0,
      drawn: true,
      byBox: false,
    };
    data.files.set(file, { ...had, faces: [...had.faces, face] });
    return number;
  };
  const spies = {
    notFace: vi.fn(async (file: number, box: FaceBox): Promise<void> => {
      await act();
      decline(file, box, false);
    }),
    isFace: vi.fn(async (file: number, box: FaceBox): Promise<void> => {
      await act();
      decline(file, box, true);
    }),
    drawFace: vi.fn(async (file: number, box: FaceBox): Promise<number> => {
      await act();
      return draw(file, box);
    }),
    removeFace: vi.fn(async (file: number, box: FaceBox): Promise<void> => {
      await act();
      const had = data.files.get(file);
      if (had) data.files.set(file, { ...had, faces: had.faces.filter((f) => !(f.drawn && sameFace(f.box, box))) });
    }),
    facesOverview: vi.fn(async (): Promise<FacesOverview> => data.overview),
    facesPeople: vi.fn(async (tags: readonly number[]): Promise<FacePerson[]> =>
      data.overview.people.filter((p) => tags.includes(p.tag)),
    ),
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
    answerFaces: vi.fn(async (faces: readonly FaceRef[], tag: number, answer: "yes" | "no"): Promise<number> => {
      await act();
      data.answered.push({ faces: [...faces], tag, answer });
      return faces.length;
    }),
    takeBackFaces: vi.fn(async (faces: readonly FaceRef[], tag: number): Promise<number> => {
      await act();
      data.answered.push({ faces: [...faces], tag, answer: "back" });
      return faces.length;
    }),
    notFaces: vi.fn(async (faces: readonly FaceRef[]): Promise<number> => {
      await act();
      data.notFaced.push([...faces]);
      return faces.length;
    }),
    facesFound: vi.fn(async (): Promise<number> => data.found ?? data.overview.faces),
    facesMatching: vi.fn(async (): Promise<number[]> => [...data.matching]),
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
    onFacesChanged: vi.fn((fn: (suggested: boolean) => void): (() => void) => {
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
