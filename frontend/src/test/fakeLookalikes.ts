// Find similar and the look-alike groups of the fake API (boards 25 and
// 11), kept in memory as a test sets them. Tighter and Looser move τ by 3
// points; Not alike takes the group out and Take out one file, as the Go
// side does once the groups are made again; lookalikes.changed is sent
// after each, as Go sends it.

import { vi } from "vitest";
import type {
  FileRow,
  LayoutWhy,
  LookalikeGroup,
  LookalikeMember,
  LookalikeOrder,
  LookalikePage,
  Similar,
  SimilarFolder,
  SimilarQuery,
  SimilarReady,
} from "../api";
import type { Made } from "./fakeUndo";

/** What the fake's other parts lend it: a refusal set by a test, an error, and a step of undo made. */
export interface LookalikeHooks {
  act: () => Promise<void>;
  reject: (code: string, reason: string) => Error;
  made: (m: Made) => unknown;
}

/** One group as a test sets it: its ID (its medoid), how alike, and its files' rows, the medoid among them. */
export interface FakeGroup {
  id: number;
  alike: number;
  rows: FileRow[];
  /** Each file's likeness to the medoid and why it is there, by its ID; a file left out is close at the group's likeness. */
  why?: Record<number, Pick<LookalikeMember, "similarity" | "mutual" | "reason">>;
  /** The copies of one picture: the copy shown, by its ID, and the others under its tile. */
  copies?: Record<number, number[]>;
  /** The likeness it was joined at; the page's when left out. */
  tau?: number;
}

/** What the fake answers, set by a test. */
export interface LookalikeData {
  /** What find similar answers, by the query; undefined finds nothing. */
  similar: (q: SimilarQuery) => Similar | undefined;
  /** What find similar fails with; null answers. */
  similarFails: Error | null;
  /** What find similar by layout answers, by the query (board 221); undefined finds nothing. */
  byLayout: (q: SimilarQuery) => Similar | undefined;
  groups: FakeGroup[];
  /** What the groups fail with; null answers. */
  groupsFail: Error | null;
  tau: number;
  /** Whether an image similarity model is in use (board 71). */
  inUse: boolean;
  /** The files the model has not read; every other is read. */
  unread: Set<number>;
  /** The folder each file is in. */
  folder: (file: number) => SimilarFolder;
}

const empty = (): LookalikeData => ({
  inUse: true,
  unread: new Set(),
  folder: () => ({ dir: 4, name: "Pictures" }),
  similar: () => undefined,
  similarFails: null,
  byLayout: () => undefined,
  groups: [],
  groupsFail: null,
  tau: 0.85,
});

/** A group as the list shows it: its medoid's row and two more. */
function shown(g: FakeGroup): LookalikeGroup {
  const medoid = g.rows.find((r) => r.id === g.id) ?? g.rows[0];
  if (!medoid) throw new Error(`group ${g.id} has no files`);
  const others = g.rows.filter((r) => r.id !== medoid.id).slice(0, 2);
  return {
    id: g.id,
    size: g.rows.length,
    alike: g.alike,
    show: medoid,
    others,
    model: "m",
    modelName: "M",
    tau: g.tau ?? 0.85,
  };
}

/** A group's files as members: the medoid named, the others as the test set them or close at the group's likeness. */
function membersOf(g: FakeGroup): LookalikeMember[] {
  const shownFor = (id: number): number =>
    Number(Object.entries(g.copies ?? {}).find(([, others]) => others.includes(id))?.[0] ?? 0);
  return g.rows.map((file) => {
    const copies = { copies: g.copies?.[file.id] ?? [], copyOf: shownFor(file.id), layout: -1 };
    if (file.id === g.id) return { file, similarity: 1, mutual: true, reason: "named", ...copies };
    return { file, ...(g.why?.[file.id] ?? { similarity: g.alike, mutual: true, reason: "mutual" }), ...copies };
  });
}

/** The groups in an order: the most files first, or the most alike; ties by size, then ID. */
function ordered(groups: readonly FakeGroup[], order: LookalikeOrder): FakeGroup[] {
  const bySize = (a: FakeGroup, b: FakeGroup): number => b.rows.length - a.rows.length || a.id - b.id;
  return [...groups].sort((a, b) => (order === "alike" ? b.alike - a.alike || bySize(a, b) : bySize(a, b)));
}

export function fakeLookalikes({ act, reject, made }: LookalikeHooks) {
  const data = empty();
  const listeners = new Set<() => void>();
  const changed = (): void => listeners.forEach((fn) => fn());
  const find = (id: number): FakeGroup => {
    const g = data.groups.find((x) => x.id === id);
    if (!g) throw reject("not_found", "lookalike_group");
    return g;
  };
  const move = async (by: number): Promise<number> => {
    await act();
    data.tau = Math.min(0.99, Math.max(0.4, Math.round((data.tau + by) * 100) / 100));
    changed();
    return data.tau;
  };
  const spies = {
    findSimilar: vi.fn(async (q: SimilarQuery): Promise<Similar> => {
      await act();
      if (data.similarFails) throw data.similarFails;
      return data.similar(q) ?? { files: [], similarity: [], inScope: 0, read: 0 };
    }),
    findSimilarByLayout: vi.fn(async (q: SimilarQuery): Promise<Similar> => {
      await act();
      return data.byLayout(q) ?? { files: [], similarity: [], inScope: 0, read: 0 };
    }),
    layoutWhy: vi.fn(async (_asked: readonly number[], file: number): Promise<LayoutWhy> => ({
      score: 0.91,
      asked: new Array<number>(256).fill(0.5),
      file: new Array<number>(256).fill(file % 2),
      marked: [3, 1, 4, 15, 9],
    })),
    similarReady: vi.fn(async (files: readonly number[]): Promise<SimilarReady> =>
      data.inUse ? { inUse: true, read: files.filter((f) => !data.unread.has(f)) } : { inUse: false, read: [] },
    ),
    similarFolder: vi.fn(async (file: number): Promise<SimilarFolder> => data.folder(file)),
    lookalikeGroups: vi.fn(async (order: LookalikeOrder, offset: number, limit: number): Promise<LookalikePage> => {
      if (data.groupsFail) throw data.groupsFail;
      const all = ordered(data.groups, order);
      return {
        groups: all.slice(offset, offset + Math.min(limit, 100)).map(shown),
        total: all.length,
        files: all.reduce((n, g) => n + g.rows.length, 0),
        tau: data.tau,
        minTau: 0.4,
        maxTau: 0.99,
      };
    }),
    lookalikeGroupFiles: vi.fn(async (id: number): Promise<FileRow[]> => [...find(id).rows]),
    lookalikeGroupMembers: vi.fn(async (id: number): Promise<LookalikeMember[]> => membersOf(find(id))),
    lookalikesTighter: vi.fn(() => move(0.03)),
    lookalikesLooser: vi.fn(() => move(-0.03)),
    notAlike: vi.fn(async (id: number): Promise<void> => {
      await act();
      const files = find(id).rows.length;
      data.groups = data.groups.filter((g) => g.id !== id);
      made({ action: "lookalike.not_alike", files });
      changed();
    }),
    takeOutOfGroup: vi.fn(async (id: number, files: readonly number[]): Promise<void> => {
      await act();
      const g = find(id);
      const out = (file: number): boolean => file !== id && g.rows.some((r) => r.id === file);
      if (files.length === 0 || !files.every(out)) throw reject("not_found", "lookalike_group");
      g.rows = g.rows.filter((r) => !files.includes(r.id));
      data.groups = data.groups.filter((x) => x.rows.length >= 3);
      made({ action: "lookalike.take_out", files: files.length });
      changed();
    }),
    onLookalikesChanged: vi.fn((fn: () => void): (() => void) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    }),
  };
  const reset = (): void => {
    Object.assign(data, empty());
  };
  return { spies, data, changed, reset };
}
