// The UI's calls to Go: duplicates (ADR 0043, design board 12).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  DuplicateCopy as DuplicateCopyDTO,
  DuplicateGroup as DuplicateGroupDTO,
  FileRow,
  RemoveDuplicatesResult,
} from "../../bindings/reflib/internal/api/models";
import * as LibraryService from "../../bindings/reflib/internal/app/libraryservice";
import type { Stoppable } from "./core";

/** Why the copy suggested to keep was chosen: the largest; as large, with tags or a note; as large and as owned, the oldest. */
export type KeepReason = "largest" | "tags_or_note" | "oldest";
const keepReasons: readonly KeepReason[] = ["largest", "tags_or_note", "oldest"];
const keepReasonOf = (code: string): KeepReason => keepReasons.find((r) => r === code) ?? "oldest";

/** One file of a group: its row, its folder inside its library folder, its note, its site and the files it is a pair of. */
export interface DuplicateCopy extends Omit<DuplicateCopyDTO, "pairs" | "allPairs"> {
  row: FileRow;
  /** The files of the group it is a pair of; only these go when it is the copy kept. With every other one, all of the group's. */
  pairs: readonly number[];
}
/** Files offered as copies of one picture: the same file (exact), or the same picture (near). */
export interface DuplicateGroup extends Omit<DuplicateGroupDTO, "files" | "copies" | "keepReason"> {
  copies: readonly DuplicateCopy[];
  keepReason: KeepReason;
}
/** Part of the groups, the same file first, with how many there are. */
export interface DuplicatePage {
  groups: DuplicateGroup[];
  total: number;
}
/** What became of one copy: in the recycle bin, and why not, or why its tags stayed with it. */
export interface DuplicateRemoval {
  id: number;
  recycled: boolean;
  /** A reason code; empty when all went well. */
  reason: string;
}

/** A group with each row beside what its card shows. */
function duplicateGroup(g: DuplicateGroupDTO): DuplicateGroup {
  const rows = new Map((g.files ?? []).map((r) => [r.id, r]));
  const copies: DuplicateCopy[] = [];
  const all = (g.files ?? []).map((r) => r.id); // one list for them all: a group may have thousands of copies
  for (const { allPairs, pairs, ...c } of g.copies ?? []) {
    const row = rows.get(c.id);
    if (row) copies.push({ ...c, row, pairs: allPairs ? all : (pairs ?? []) });
  }
  return { exact: g.exact, keep: g.keep, keepReason: keepReasonOf(g.keepReason), copies };
}

/** How the list of groups is narrowed and ordered (board 50): a copy's name, the kind, a library folder, the sort within each kind. */
export interface DuplicateQuery {
  find: string;
  /** "exact", "near", or "" for both. */
  kind: "" | "exact" | "near";
  /** The path of a library folder; "" for every one. */
  folder: string;
  /** "name" (the copy suggested to keep), "copies", "size" (the largest), or "" for the order found. */
  sort: "" | "name" | "copies" | "size";
  desc: boolean;
}

/** The groups not answered yet that the query keeps, the same file first, from offset, at most limit (100 at most). */
export const duplicateGroups = (q: DuplicateQuery, offset: number, limit: number): Stoppable<DuplicatePage> =>
  LibraryService.DuplicateGroups(q, offset, limit).then((page) => ({
    groups: (page.groups ?? []).map(duplicateGroup),
    total: page.total,
  }));
/** Keeps one copy beside the others of its group (board 51); one step of undo. */
export const keepCopy = (id: number): Promise<void> => LibraryService.KeepCopy(id);
/** Takes Keep on one copy back; one step of undo. */
export const unkeepCopy = (id: number): Promise<void> => LibraryService.UnkeepCopy(id);
/** Takes one copy out of its group for good: not a duplicate (not for the same file); one step of undo. */
export const notADuplicate = (id: number): Promise<void> => LibraryService.NotADuplicate(id);
/** Keeps several copies of one group beside the others (board 107); one step of undo. */
export const keepCopies = (ids: readonly number[]): Promise<void> => LibraryService.KeepCopies([...ids]);
/** Takes several copies of one group out of it for good (not for the same file, nor every copy); one step of undo. */
export const notDuplicateCopies = (ids: readonly number[]): Promise<void> => LibraryService.NotDuplicates([...ids]);
/** Keeps the copies picked and moves the other open pairs of `mark` to the recycle bin (board 107); one step of undo. */
export async function keepOnlyCopies(mark: number, keep: readonly number[]): Promise<DuplicateRemoval[]> {
  return removals(await LibraryService.KeepOnlyCopies(mark, [...keep]));
}
/** How many groups there are. It finds them all: a quarter of a second at 150,000 files. */
export const duplicateCount = (): Promise<number> => LibraryService.DuplicateCount();
/** Remembers that every one of the files is kept: they are not offered together again. */
export const keepAllDuplicates = (ids: readonly number[]): Promise<void> => LibraryService.KeepAllDuplicates([...ids]);

/** Keeps one file and moves each of the others to the recycle bin, one at a time; each gets its own result. */
export async function removeDuplicates(keep: number, remove: readonly number[]): Promise<DuplicateRemoval[]> {
  return removals(await LibraryService.RemoveDuplicates(keep, [...remove]));
}

/** What keeping the suggested copy in every exact group would do (board 173): the groups, the copies that go and their bytes, the copies marked Keep that stay. */
export interface DuplicateBulk {
  groups: number;
  copies: number;
  bytes: number;
  left: number;
}
/** What it did: the groups a copy went from, the copies in the recycle bin and their bytes, the copies that stayed. */
export interface DuplicateBulkResult {
  groups: number;
  recycled: number;
  bytes: number;
  left: number;
}
/** The totals the question of Keep the suggested copy in all exact groups names, for the groups the query shows. */
export const exactBulk = (q: DuplicateQuery): Promise<DuplicateBulk> => LibraryService.ExactBulk(q);
/** Keeps the suggested copy in every exact group the query shows and moves the others to the recycle bin; one step of undo. */
export const keepSuggestedInExact = (q: DuplicateQuery): Promise<DuplicateBulkResult> =>
  LibraryService.KeepSuggestedInExact(q);

/** What became of each copy of a removal. */
const removals = (res: RemoveDuplicatesResult): DuplicateRemoval[] =>
  (res.files ?? []).map((f) => ({ id: f.id, recycled: f.recycled, reason: f.reason ?? "" }));
