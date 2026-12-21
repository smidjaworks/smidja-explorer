// The duplicate groups of the fake API (board 12), kept in memory as a test
// sets them. An answer takes the pairs it answers out, as the Go side does;
// a removal takes the copies that went out of their group, and a test can
// set what the recycle bin says of each.

import { vi } from "vitest";
import type {
  DuplicateBulk,
  DuplicateBulkResult,
  DuplicateCopy,
  DuplicateGroup,
  DuplicatePage,
  DuplicateQuery,
  DuplicateRemoval,
  FileRow,
} from "../api";

/** What the fake answers, set by a test. */
export interface DuplicateData {
  groups: DuplicateGroup[];
  /** Why the bin refused a copy, by its ID; a copy not in it goes. */
  refusals: Map<number, string>;
}

/** A row as the Go side sends it, with what a test does not give. */
export const dupRow = (id: number, name: string, size = 1000): FileRow => ({
  lastSeenMs: 0,
  sequence: null,
  dir: 1,
  group: null,
  id,
  name,
  kind: "image",
  width: 800,
  height: 600,
  size,
  createdMs: new Date(2026, 8, id % 28).getTime(),
  modifiedMs: 0,
  thumbV: "",
  missing: false,
  hasSource: false,
  review: 0,
  previewed: false,
  standIn: "",
  drawnBy: "",
  undrawn: "",
  animMs: 0,
  videoMs: 0,
  thumbFailed: "",
  tags: [],
  suggested: [],
  turn: 0,
  nsfw: "",
});

/** A copy of a group: its row, every other file of the group as its pair unless `pairs` says otherwise. */
export const dupCopy = (row: FileRow, more: Partial<DuplicateCopy> = {}): DuplicateCopy => ({
  id: row.id,
  row,
  place: "Refs",
  note: "",
  site: "",
  siteName: "",
  pairs: [],
  kept: false,
  ...more,
});

/** A group of these copies, each the pair of every other unless it says its own pairs; the first is kept. */
export function dupGroup(exact: boolean, copies: readonly DuplicateCopy[], keep = copies[0]?.id ?? 0): DuplicateGroup {
  const ids = copies.map((c) => c.id);
  return {
    exact,
    keep,
    keepReason: exact ? "oldest" : "largest",
    copies: copies.map((c) => (c.pairs.length > 0 ? c : { ...c, pairs: ids.filter((id) => id !== c.id) })),
  };
}

const empty = (): DuplicateData => ({ groups: [], refusals: new Map() });

/** The groups without the files gone, and without the groups left with one file. */
function without(groups: readonly DuplicateGroup[], gone: ReadonlySet<number>): DuplicateGroup[] {
  return groups
    .map((g) => ({ ...g, copies: g.copies.filter((c) => !gone.has(c.id)) }))
    .filter((g) => g.copies.length > 1);
}

export function fakeDuplicates(act: () => Promise<void>) {
  const data = empty();
  const spies = {
    duplicateGroups: vi.fn(async (q: DuplicateQuery, offset: number, limit: number): Promise<DuplicatePage> => {
      const kept = data.groups.filter((g) => q.kind === "" || g.exact === (q.kind === "exact"));
      return { groups: kept.slice(offset, offset + Math.min(limit, 100)), total: kept.length };
    }),
    duplicateCount: vi.fn(async (): Promise<number> => data.groups.length),
    keepAllDuplicates: vi.fn(async (ids: readonly number[]): Promise<void> => {
      await act();
      data.groups = data.groups.filter((g) => !g.copies.some((c) => ids.includes(c.id)));
    }),
    notADuplicate: vi.fn(async (id: number): Promise<void> => {
      await act();
      data.groups = without(data.groups, new Set([id])); // the copy answered leaves
    }),
    keepCopy: vi.fn(async (id: number): Promise<void> => {
      await act();
      data.groups = data.groups.map((g) => ({
        ...g,
        copies: g.copies.map((c) => (c.id === id ? { ...c, kept: true } : c)),
      }));
    }),
    unkeepCopy: vi.fn(async (id: number): Promise<void> => {
      await act();
      data.groups = data.groups.map((g) => ({
        ...g,
        copies: g.copies.map((c) => (c.id === id ? { ...c, kept: false } : c)),
      }));
    }),
    keepCopies: vi.fn(async (ids: readonly number[]): Promise<void> => {
      await act();
      data.groups = data.groups.map((g) => ({
        ...g,
        copies: g.copies.map((c) => (ids.includes(c.id) ? { ...c, kept: true } : c)),
      }));
    }),
    notDuplicateCopies: vi.fn(async (ids: readonly number[]): Promise<void> => {
      await act();
      data.groups = without(data.groups, new Set(ids)); // the copies answered leave
    }),
    removeDuplicates: vi.fn(async (_keep: number, remove: readonly number[]): Promise<DuplicateRemoval[]> => {
      await act();
      return removeAll(remove);
    }),
    keepOnlyCopies: vi.fn(async (mark: number, keep: readonly number[]): Promise<DuplicateRemoval[]> => {
      await act();
      const g = data.groups.find((x) => x.copies.some((c) => c.id === mark));
      const going = (g?.copies ?? []).filter((c) => !keep.includes(c.id) && !c.kept && c.pairs.includes(mark));
      return removeAll(going.map((c) => c.id));
    }),
    exactBulk: vi.fn(async (q: DuplicateQuery): Promise<DuplicateBulk> => planOf(q)),
    keepSuggestedInExact: vi.fn(async (q: DuplicateQuery): Promise<DuplicateBulkResult> => {
      await act();
      const plan = planOf(q);
      const going = exactGroups(q).flatMap((g) => goingOf(g));
      removeAll(going.map((c) => c.id));
      return { groups: plan.groups, recycled: plan.copies, bytes: plan.bytes, left: 0 };
    }),
  };
  /** The exact groups the query shows. */
  const exactGroups = (q: DuplicateQuery): DuplicateGroup[] =>
    data.groups.filter((g) => g.exact && (q.find === "" || g.copies.some((c) => c.row.name.includes(q.find))));
  /** The copies of a group that go with its suggested copy kept: its open pairs not marked to keep. */
  const goingOf = (g: DuplicateGroup): DuplicateCopy[] =>
    g.copies.filter((c) => c.id !== g.keep && !c.kept && c.pairs.includes(g.keep));
  /** What the bulk action would do for the query. */
  function planOf(q: DuplicateQuery): DuplicateBulk {
    const groups = exactGroups(q).filter((g) => goingOf(g).length > 0);
    const going = groups.flatMap(goingOf);
    const left = groups.flatMap((g) => g.copies.filter((c) => c.kept)).length;
    return { groups: groups.length, copies: going.length, bytes: going.reduce((s, c) => s + c.row.size, 0), left };
  }
  /** Moves the copies, as the bin answers for each, and takes those that went out of their group. */
  function removeAll(remove: readonly number[]): DuplicateRemoval[] {
    const out = remove.map((id) => {
      const reason = data.refusals.get(id) ?? "";
      return { id, recycled: reason === "" || reason === "fold_failed", reason };
    });
    data.groups = without(data.groups, new Set(out.filter((r) => r.recycled).map((r) => r.id)));
    return out;
  }
  const reset = (): void => {
    Object.assign(data, empty());
  };
  return { spies, data, reset };
}
