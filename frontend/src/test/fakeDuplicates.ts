// The duplicate groups of the fake API (board 12), kept in memory as a test
// sets them. An answer takes the pairs it answers out, as the Go side does;
// a removal takes the copies that went out of their group, and a test can
// set what the recycle bin says of each.

import { vi } from "vitest";
import type { DuplicateCopy, DuplicateGroup, DuplicatePage, DuplicateRemoval, FileRow } from "../api";

/** What the fake answers, set by a test. */
export interface DuplicateData {
  groups: DuplicateGroup[];
  /** Why the bin refused a copy, by its ID; a copy not in it goes. */
  refusals: Map<number, string>;
}

/** A row as the Go side sends it, with what a test does not give. */
export const dupRow = (id: number, name: string, size = 1000): FileRow => ({
  lastSeen: 0,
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
  thumbFailed: "",
  tags: [],
  turn: 0,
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
    duplicateGroups: vi.fn(async (offset: number, limit: number): Promise<DuplicatePage> => ({
      groups: data.groups.slice(offset, offset + Math.min(limit, 100)),
      total: data.groups.length,
    })),
    duplicateCount: vi.fn(async (): Promise<number> => data.groups.length),
    keepAllDuplicates: vi.fn(async (ids: readonly number[]): Promise<void> => {
      await act();
      data.groups = data.groups.filter((g) => !g.copies.some((c) => ids.includes(c.id)));
    }),
    notTheSamePicture: vi.fn(async (a: number, b: number): Promise<void> => {
      await act();
      const kept = data.groups.find((g) => g.copies.some((c) => c.id === a))?.keep;
      data.groups = without(data.groups, new Set([a === kept ? b : a])); // the copy answered leaves
    }),
    removeDuplicates: vi.fn(async (_keep: number, remove: readonly number[]): Promise<DuplicateRemoval[]> => {
      await act();
      const out = remove.map((id) => {
        const reason = data.refusals.get(id) ?? "";
        return { id, recycled: reason === "" || reason === "fold_failed", reason };
      });
      data.groups = without(data.groups, new Set(out.filter((r) => r.recycled).map((r) => r.id)));
      return out;
    }),
  };
  const reset = (): void => {
    Object.assign(data, empty());
  };
  return { spies, data, reset };
}
