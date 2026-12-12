// The review screen of the fake API (board 4), kept in memory as a test sets
// it: groups by kind, the files of each group, and what waits on a file. An
// answer takes the files it answers out of their group, as the Go side
// does once it merged them again; the calls are spies, so a test sees that
// a bulk answer is one call. Each answer is a write of the library with the
// next sequence; counts.changed is sent only when a test sends it, as of the
// writes so far (ADR 0051).

import { vi } from "vitest";
import type {
  CountsChange,
  FileReview,
  HeldReviewCounts,
  IgnoredName,
  NewTag,
  ReviewCounts,
  ReviewFile,
  ReviewGroup,
  ReviewGroupPage,
  ReviewEntry,
  ReviewKind,
  ReviewQuery,
  ReviewSources,
  Tag,
  TagKind,
} from "../api";

/** Every group: the query of a read with none (api.ALL_REVIEW, which a fake of the API cannot import). */
const everyGroup: ReviewQuery = { fromSites: false, find: "", type: "", site: "", from: "", sort: "", desc: false };

/** What the fake answers, set by a test. */
export interface ReviewData {
  groups: Map<ReviewKind, ReviewGroup[]>;
  /** The files of a group, by its kind and key: `${kind}:${key}`. */
  files: Map<string, ReviewFile[]>;
  /** What waits on a file. */
  onFile: Map<number, FileReview>;
  /** The ignored names, as Ignored lists them. */
  ignored: IgnoredName[];
  /** The general names that wait for 20 files (phase 4). */
  waiting: number;
  /** The models Found from names (board 60). */
  sources: ReviewSources;
}

/** A group as Go sends it, with what a test does not give. */
export const reviewGroup = (kind: ReviewKind, key: string, more: Partial<ReviewGroup> = {}): ReviewGroup => ({
  kind,
  key,
  tags: [],
  name: "",
  type: "general",
  files: 0,
  score: 0.8,
  site: "",
  siteName: "",
  kindSource: "",
  kindReason: "",
  from: null,
  pair: "",
  ...more,
});

/** Files of a group, each as sure as given, in order. */
export const reviewFiles = (
  ids: readonly number[],
  score = 0.8,
  producers: readonly string[] = ["sidecar"],
): ReviewFile[] => ids.map((file) => ({ file, item: 0, score, producers }));

const empty = (): ReviewData => ({
  groups: new Map(),
  files: new Map(),
  onFile: new Map(),
  ignored: [],
  waiting: 0,
  sources: { taggers: [], embedder: "", describer: "", recogniser: "" },
});

export function fakeReview(act: () => Promise<void>) {
  const data = empty();
  const counts = new Set<(c: CountsChange) => void>();
  let seq = 0;
  /** One write of the library: its sequence. */
  const write = (): number => ++seq;
  const countOf = (kind: ReviewKind): number => (data.groups.get(kind) ?? []).reduce((n, g) => n + g.files, 0);
  const tally = (): ReviewCounts => {
    const c = {
      suggested: countOf("suggested"),
      unsure: countOf("unsure"),
      conflicts: countOf("conflict"),
      newNames: (data.groups.get("unresolved") ?? []).length,
      newNamesFromSites: (data.groups.get("unresolved") ?? []).filter((g) => g.site !== "").length,
      recheck: countOf("recheck"),
    };
    const files = new Set([...data.files.values()].flat().map((f) => f.file)).size;
    const total = c.suggested + c.unsure + c.conflicts + c.newNames + c.recheck;
    return { ...c, total, files, waiting: data.waiting };
  };
  /** Takes answered files out of every group of a kind with that key; a group left empty goes. */
  const answered = (kinds: readonly ReviewKind[], key: string, files: readonly number[]): void => {
    for (const kind of kinds) {
      const left = (data.files.get(`${kind}:${key}`) ?? []).filter((f) => !files.includes(f.file));
      data.files.set(`${kind}:${key}`, left);
      const groups = (data.groups.get(kind) ?? []).map((g) => (g.key === key ? { ...g, files: left.length } : g));
      data.groups.set(
        kind,
        groups.filter((g) => g.files > 0),
      );
    }
  };
  /** Takes what an answer settled off the files' items, as the merge does when it reads them again. */
  const settled = (files: readonly number[], gone: (e: ReviewEntry) => boolean): void => {
    for (const file of files) {
      const on = data.onFile.get(file);
      if (on) data.onFile.set(file, { ...on, entries: on.entries.filter((e) => !gone(e)) });
    }
  };
  const tagOf = (e: ReviewEntry): number => e.candidates[0]?.tag ?? 0;
  const dropNames = (keys: readonly string[]): void => {
    for (const file of data.onFile.keys()) settled([file], (e) => e.kind === "unresolved" && keys.includes(e.key));
    data.groups.set(
      "unresolved",
      (data.groups.get("unresolved") ?? []).filter((g) => !keys.includes(g.key)),
    );
  };
  const spies = {
    reviewCounts: vi.fn(async (): Promise<HeldReviewCounts> => ({ counts: tally(), asOf: seq })),
    reviewSeq: vi.fn(async (): Promise<number> => seq),
    reviewSources: vi.fn(async (): Promise<ReviewSources> => ({ ...data.sources })),
    reviewGroups: vi.fn(
      async (
        kind: ReviewKind,
        offset: number,
        limit: number,
        q: ReviewQuery = everyGroup,
      ): Promise<ReviewGroupPage> => {
        const find = q.find.toLowerCase();
        const all = (data.groups.get(kind) ?? []).filter(
          (g) =>
            (!q.fromSites || g.site !== "") &&
            (q.type === "" || g.type === q.type) &&
            (q.site === "" || g.site === q.site) &&
            (find === "" || g.name.toLowerCase().includes(find)),
        );
        return { groups: all.slice(offset, offset + limit), total: all.length };
      },
    ),
    reviewGroupFiles: vi.fn(async (kind: ReviewKind, key: string): Promise<ReviewFile[]> => [
      ...(data.files.get(`${kind}:${key}`) ?? []),
    ]),
    fileReview: vi.fn(
      async (file: number): Promise<FileReview> => data.onFile.get(file) ?? { file, entries: [], due: false },
    ),
    confirmTag: vi.fn(async (files: readonly number[], tag: number): Promise<number> => {
      await act();
      answered(["suggested", "unsure"], String(tag), files);
      settled(files, (e) => (e.kind === "suggested" || e.kind === "unsure") && tagOf(e) === tag);
      return write();
    }),
    confirmFile: vi.fn(async (file: number, tags: readonly number[]): Promise<number> => {
      await act();
      for (const tag of tags) answered(["suggested", "unsure"], String(tag), [file]);
      settled([file], (e) => e.kind === "suggested" && tags.includes(tagOf(e)));
      return write();
    }),
    rejectTag: vi.fn(async (files: readonly number[], tag: number): Promise<number> => {
      await act();
      answered(["suggested", "unsure"], String(tag), files);
      settled(files, (e) => (e.kind === "suggested" || e.kind === "unsure") && tagOf(e) === tag);
      return write();
    }),
    pickTag: vi.fn(async (files: readonly number[], key: string, _chosen: number): Promise<number> => {
      await act();
      answered(["conflict"], key, files);
      settled(files, (e) => e.kind === "conflict" && e.key === key);
      return write();
    }),
    mapName: vi.fn(async (key: string, _tag: number): Promise<number> => {
      await act();
      dropNames([key]);
      return write();
    }),
    createTags: vi.fn(async (names: readonly NewTag[]): Promise<Tag[]> => {
      await act();
      write();
      dropNames(names.map((n) => n.key));
      return names.map((n, i) => ({
        id: 900 + i,
        name: n.name,
        type: n.kind,
        series: [],
        characters: 0,
        otherNames: [],
        count: 0,
        suggested: 0,
        aliases: [],
        description: "",
        media: "any",
        byFace: false,
        foundByFace: 0,
        builtin: "",
        links: [],
      }));
    }),
    mapToNewTag: vi.fn(async (key: string, kind: TagKind, name: string): Promise<Tag> => {
      await act();
      write();
      dropNames([key]);
      return {
        id: 950,
        name,
        type: kind,
        series: [],
        characters: 0,
        otherNames: [],
        count: 0,
        suggested: 0,
        aliases: [key],
        description: "",
        media: "any",
        byFace: false,
        foundByFace: 0,
        builtin: "",
        links: [],
      };
    }),
    recheck: vi.fn(async (files: readonly number[], tag: number, _keep: boolean): Promise<number> => {
      await act();
      answered(["recheck"], `,${tag},`, files);
      return write();
    }),
    notATag: vi.fn(async (keys: readonly string[]): Promise<number> => {
      await act();
      dropNames(keys);
      const fresh = keys.filter((k) => !data.ignored.some((n) => n.key === k));
      data.ignored = [...fresh.map((key) => ({ key, builtIn: false })), ...data.ignored];
      return write();
    }),
    stopIgnoring: vi.fn(async (key: string): Promise<void> => {
      await act();
      data.ignored = data.ignored.filter((n) => n.key !== key);
    }),
    ignoredNames: vi.fn(async (): Promise<IgnoredName[]> => [...data.ignored]),
    onCountsChanged: vi.fn((fn: (c: CountsChange) => void): (() => void) => {
      counts.add(fn);
      return () => counts.delete(fn);
    }),
  };
  /** Sends counts.changed with the review counts of what the fake holds now, as of the writes so far, or as of an older one. */
  const send = (asOf = seq): void => {
    const c: CountsChange = {
      asOf,
      review: { counts: tally(), asOf },
      sites: null,
      tagUses: false,
      suggested: false,
      inView: false,
    };
    counts.forEach((fn) => fn(c));
  };
  /** Sends counts.changed with what a test gives; the rest unchanged. */
  const emit = (change: Partial<CountsChange>): void => {
    const c: CountsChange = {
      asOf: seq,
      review: null,
      sites: null,
      tagUses: false,
      suggested: false,
      inView: false,
      ...change,
    };
    counts.forEach((fn) => fn(c));
  };
  const reset = (): void => {
    Object.assign(data, empty());
    counts.clear();
    seq = 0;
  };
  return { spies, data, send, emit, reset };
}
