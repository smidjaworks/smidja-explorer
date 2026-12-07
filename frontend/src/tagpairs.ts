// The tag manager's possible duplicates (board 38, ADR 0045 §9): pairs of
// tags Go finds alike, grouped by why, with the pair chosen. The app only
// points them out: the owner merges either way, each asked first, or
// answers "Not the same", which Go keeps until either tag is deleted or
// merged. The list is read with the tags (tagmanager.ts load).

import { signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { holds, listState, sortRows, type Columns, type ListState } from "./listview";
import * as problem from "./problem";
import { tagById } from "./tagging";

/** The pairs, by reason, as Go lists them. */
export const pairs = signal<readonly api.TagPair[]>([]);
/** The pair chosen, by its key; "" for the first. */
export const chosen = signal("");

/** A pair's key. */
export const pairKey = (p: api.TagPair): string => `${p.a}:${p.b}`;

/** The pairs of one reason. */
export interface PairGroup {
  reason: api.PairReason;
  pairs: readonly api.TagPair[];
}

/** The columns the pairs sort by: the first tag, the one it is like, and their files together. */
export type PairSort = "tag" | "like" | "files";

/** The pairs' sort, their Kind filter and the find, kept as the pair list in the settings (board 50). */
export const list: ListState<PairSort, "kind"> = listState(
  "pairs",
  ["tag", "like", "files"],
  { key: "tag", dir: "ascending" },
  { kind: "" },
);

/** A pair's two tags as the list knows them, in the order shown. */
const tagsOf = (p: api.TagPair): Shown | undefined => shown(p, tagById);

/** What each column sorts by. */
const sortBy: Columns<api.TagPair, PairSort> = {
  tag: (p) => tagsOf(p)?.first.name ?? "",
  like: (p) => tagsOf(p)?.second.name ?? "",
  files: (p) => {
    const both = tagsOf(p);
    return both ? both.first.count + both.second.count : 0;
  },
};

/** Whether the find matches either tag of a pair, by name or other name, and either is of the kind kept. */
function kept(p: api.TagPair): boolean {
  const both = tagsOf(p);
  const kind = list.filters.value.kind;
  const find = list.find.value;
  if (!both) return find.trim() === "" && kind === "";
  const names = [both.first.name, ...(both.first.aliases ?? []), both.second.name, ...(both.second.aliases ?? [])];
  return holds(find, names) && (kind === "" || both.first.type === kind || both.second.type === kind);
}

/** The pairs grouped by reason, in the order the screen lists them, each group in the sort's order; only the pairs the find and the filter keep; a reason with none is left out. */
export function grouped(pairs: readonly api.TagPair[]): PairGroup[] {
  return api.PAIR_REASONS.map((reason) => ({
    reason,
    pairs: sortRows(
      pairs.filter((p) => p.reason === reason && kept(p)),
      list.sort.value,
      sortBy,
      (p) => sortBy.tag(p).toString(),
    ),
  })).filter((g) => g.pairs.length > 0);
}

/** The pairs in the order the screen lists them. */
export const ordered = (list: readonly api.TagPair[]): api.TagPair[] => grouped(list).flatMap((g) => [...g.pairs]);

/** The pair chosen, or the first. */
export function current(list: readonly api.TagPair[] = pairs.value): api.TagPair | undefined {
  const all = ordered(list);
  return all.find((p) => pairKey(p) === chosen.value) ?? all[0];
}

/** A pair's two tags as the row shows them, or undefined when either is gone. */
export interface Shown {
  first: api.Tag;
  second: api.Tag;
}

/** How many files a tag is on, confirmed then suggested, for choosing which to keep. */
const weight = (t: api.Tag): number => t.count * 1e6 + t.suggested;

/**
 * The two tags of a pair, in the order shown: for another name, the tag
 * whose name it is first; else the one on fewer files first.
 */
export function shown(p: api.TagPair, byId: (id: number) => api.Tag | undefined): Shown | undefined {
  const a = byId(p.a);
  const b = byId(p.b);
  if (!a || !b) return undefined;
  if (p.reason === "alias" || weight(a) <= weight(b)) return { first: a, second: b };
  return { first: b, second: a };
}

/** The tag to keep first: a medium beside a tag of another kind, which folds into it (plan 4c: an older ai-generated into the medium AI-generated); else the one on more files; on a tie, the second shown. */
export function keeper(pair: Shown): { keep: api.Tag; other: api.Tag } {
  const { first, second } = pair;
  const medium = (t: api.Tag): boolean => t.type === "medium";
  if (medium(first) !== medium(second))
    return medium(first) ? { keep: first, other: second } : { keep: second, other: first };
  return weight(first) > weight(second) ? { keep: first, other: second } : { keep: second, other: first };
}

/** Chooses a pair. */
export function choose(p: api.TagPair): void {
  chosen.value = pairKey(p);
}

/** Chooses the pair above (-1) or below (1); the ends stop it. */
export function step(by: -1 | 1): void {
  const all = ordered(pairs.value);
  const at = all.findIndex((p) => pairKey(p) === pairKey(current() ?? { a: 0, b: 0, reason: "alike" }));
  const next = all[Math.max(0, Math.min(all.length - 1, at + by))];
  if (next) choose(next);
}

const reads = latest();

/** Reads the pairs again; an older read that answers late is dropped. */
export function load(): Promise<void> {
  return reads.read(api.tagDuplicates, (list) => (pairs.value = list), problem.complain);
}

/** "Not the same" for the pair chosen: kept by Go, and the pair goes from the list. */
export async function notTheSame(): Promise<boolean> {
  const p = current();
  if (!p) return false;
  try {
    await api.notDuplicates(p.a, p.b);
  } catch (err) {
    problem.problem.value = api.toApiError(err);
    return false;
  }
  await load();
  return true;
}
