// Duplicates (ADR 0043, design board 12): a tab of its own, like the tag
// manager. The groups are found afresh by Go on every read, the same file
// first; a page of 20 at a time. The owner keeps one copy of a group and
// moves the others to the recycle bin, keeps all, or says a copy is not the
// same picture. Only the pairs of the copy kept go: in a chain of near
// copies, A like B like C, C is no pair of A and stays. Nothing is stored
// until an answer; after each, the list is read again (ADR 0019: the UI
// reads after its own call).
//
// The sidebar shows how many groups there are. Counting finds them all,
// about a quarter of a second at 150,000 files, so it is not done on every
// event: at the start, a moment after the walks of the library folders end,
// at most once a minute while thumbnails (and the hashes read with them)
// are stored, and from the total of every read of the list.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { say } from "./notice";
import { allowDelete } from "./settings";
import * as s from "./state";

/** How many groups "Show 20 more" adds, and how many are read first. */
export const PAGE = 20;
/** The most groups one call returns. */
const CALL_MAX = 100;
/** A walk's end waits this long for the walks after it before the groups are counted. */
export const SCAN_WAIT_MS = 2000;
/** While thumbnails are stored, the groups are counted at most this often. */
export const THUMBS_EVERY_MS = 60_000;

/** How many groups there are, for the sidebar. */
export const count = signal(0);
/** The groups read, the same file first; null while they are looked for. */
export const groups = signal<readonly api.DuplicateGroup[] | null>(null);
/** How many groups there are in all. */
export const total = signal(0);
/** The group shown on the right, by its key; 0 for the first. */
export const chosen = signal(0);
/** The copy the owner chose to keep in the group shown; 0 keeps the one suggested. */
export const keepChoice = signal(0);
/** The question before the others go to the recycle bin is open. */
export const asking = signal(false);

/** What became of one copy the owner sent to the recycle bin. */
export interface Result extends api.DuplicateRemoval {
  name: string;
}

/** The results of the last removal, while one was not moved or kept its tags; null otherwise. */
export const results = signal<readonly Result[] | null>(null);

/** The key of a group: its first file. */
export const keyOf = (g: api.DuplicateGroup): number => g.copies[0]?.id ?? 0;

/** The group shown on the right. */
export function current(): api.DuplicateGroup | undefined {
  const list = groups.value ?? [];
  return list.find((g) => keyOf(g) === chosen.value) ?? list[0];
}

/** The copy kept in a group: the owner's choice, else the one suggested. */
export const keptOf = (g: api.DuplicateGroup): number =>
  g.copies.some((c) => c.id === keepChoice.value) ? keepChoice.value : g.keep;

/** The copy kept is the owner's choice, not the one suggested. */
export const yourChoice = (g: api.DuplicateGroup): boolean => keptOf(g) !== g.keep;

/** The copy kept in a group. */
export const keptCopy = (g: api.DuplicateGroup): api.DuplicateCopy | undefined =>
  g.copies.find((c) => c.id === keptOf(g));

/** The copies that go with "Move the others": the pairs of the one kept. */
export const goes = (g: api.DuplicateGroup, kept = keptOf(g)): api.DuplicateCopy[] =>
  g.copies.filter((c) => c.id !== kept && c.pairs.includes(kept));

/** Whether a copy goes with the others: it is a pair of the one kept. */
export const isPaired = (copy: api.DuplicateCopy, kept: number): boolean => copy.pairs.includes(kept);

/** What the copy kept gets from those that go: the tags it lacks, their notes, and their sites. */
export interface Gains {
  tags: readonly number[];
  notes: readonly string[];
  sites: readonly string[];
  /** The copy kept has a note of its own, which stays first. */
  ownNote: boolean;
}

/** What the copy kept gets from those that go. */
export function gains(g: api.DuplicateGroup, kept = keptOf(g)): Gains {
  const own = g.copies.find((c) => c.id === kept);
  const going = goes(g, kept);
  const has = new Set(own?.row.tags ?? []);
  const tags = [...new Set(going.flatMap((c) => c.row.tags ?? []))].filter((t) => !has.has(t));
  const notes = going.map((c) => c.note).filter((n) => n !== "");
  const sites = [...new Set(going.map((c) => c.siteName).filter((n) => n !== ""))];
  return { tags, notes, sites, ownNote: (own?.note ?? "") !== "" };
}

/** Whether the list shows one of these files, or `all` says too many changed to name them. */
export function shows(files: readonly number[], all: boolean): boolean {
  if (all) return true;
  const named = new Set(files);
  return (groups.value ?? []).some((g) => g.copies.some((c) => named.has(c.id)));
}

// ---- reading ----

const reads = latest();

/** Reads groups from offset until there are want of them or none is left. */
async function readGroups(offset: number, want: number): Promise<api.DuplicatePage> {
  const out: api.DuplicateGroup[] = [];
  let all = 0;
  for (;;) {
    const page = await api.duplicateGroups(offset + out.length, Math.min(CALL_MAX, want - out.length));
    out.push(...page.groups);
    all = page.total;
    if (page.groups.length === 0 || out.length >= want || offset + out.length >= all) break;
  }
  return { groups: out, total: all };
}

/** The group to show after a read: the one shown before, by any of its copies, else the one at its place. */
function follow(before: api.DuplicateGroup | undefined, at: number, list: readonly api.DuplicateGroup[]): number {
  const ids = new Set(before?.copies.map((c) => c.id) ?? []);
  const same = list.find((g) => g.copies.some((c) => ids.has(c.id)));
  const next = same ?? list[Math.min(at, list.length - 1)];
  return next ? keyOf(next) : 0;
}

/** Takes a read of the list from its start: the groups shown so far, read again. */
function took(page: api.DuplicatePage): void {
  const before = current();
  const at = before ? (groups.value ?? []).indexOf(before) : 0;
  batch(() => {
    groups.value = page.groups;
    total.value = page.total;
    count.value = page.total;
    chosen.value = follow(before, Math.max(at, 0), page.groups);
    if (!current()?.copies.some((c) => c.id === keepChoice.value)) keepChoice.value = 0;
  });
}

/** Reads the groups shown again, at least a page; the group shown stays while it is there. */
export function load(): Promise<void> {
  const want = Math.max(PAGE, groups.value?.length ?? 0);
  return reads.read(() => readGroups(0, want), took, s.complain);
}

/** Looks for the groups afresh, showing that it looks: on opening and on "Look again". */
export function lookAgain(): Promise<void> {
  groups.value = null;
  return load();
}

/** Shows 20 more groups. */
export function more(): Promise<void> {
  const shown = groups.value ?? [];
  return reads.read(
    () => readGroups(shown.length, PAGE),
    (page) => {
      groups.value = [...shown, ...page.groups];
      total.value = page.total;
      count.value = page.total;
    },
    s.complain,
  );
}

/** Shows a group on the right; what was chosen or asked about the one before is dropped. */
export function choose(key: number): void {
  batch(() => {
    chosen.value = key;
    keepChoice.value = 0;
    asking.value = false;
    results.value = null;
  });
}

/** Keeps this copy instead of the one suggested. Nothing is stored until an answer. */
export function keepInstead(id: number): void {
  keepChoice.value = id;
}

// ---- answers ----

/** Runs an answer, then reads the list again; a refusal shows as the problem. */
async function answer(call: () => Promise<unknown>): Promise<boolean> {
  results.value = null;
  let done = true;
  try {
    await call();
  } catch (err) {
    s.complain(err);
    done = false;
  }
  await load();
  return done;
}

/** Keeps every copy of the group shown: it is not offered again. */
export function keepAll(): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  return answer(() => api.keepAllDuplicates(g.copies.map((c) => c.id)));
}

/** Says a copy is not the same picture as the one kept: it leaves the group unless it looks like another copy. */
export function notSame(id: number): Promise<boolean> {
  const g = current();
  if (!g || g.exact) return Promise.resolve(false);
  return answer(() => api.notTheSamePicture(keptOf(g), id));
}

/** Asks whether the others may go to the recycle bin. Nothing happens while deleting is off. */
export function ask(): void {
  const g = current();
  if (!g || !allowDelete() || goes(g).length === 0) return;
  asking.value = true;
}

/** The answer was no. */
export function cancel(): void {
  asking.value = false;
}

/** What a removal did: a toast when every copy went with all it had, else the results of each. */
function tell(done: readonly api.DuplicateRemoval[], going: readonly api.DuplicateCopy[]): void {
  const named = done.map((r) => ({ ...r, name: going.find((c) => c.id === r.id)?.row.name ?? "" }));
  if (named.every((r) => r.recycled && r.reason === "")) say({ kind: "duplicates", count: named.length });
  else results.value = named;
}

/** The answer was yes: the pairs of the copy kept go to the recycle bin, one at a time, and the list is read again. */
export async function confirm(): Promise<void> {
  const g = current();
  asking.value = false;
  if (!g) return;
  const kept = keptOf(g);
  const going = goes(g, kept);
  try {
    tell(
      await api.removeDuplicates(
        kept,
        going.map((c) => c.id),
      ),
      going,
    );
  } catch (err) {
    s.complain(err);
  }
  await load();
}

// ---- the count for the sidebar ----

let waiting: ReturnType<typeof setTimeout> | undefined; // a count after walks
let held: ReturnType<typeof setTimeout> | undefined; // a count after thumbnails
let listening = false;

/** Counts the groups now. A failure leaves the count as it was: the sidebar is no place for it. */
export async function recount(): Promise<void> {
  try {
    count.value = await api.duplicateCount();
  } catch {
    // counted again after the next walk
  }
}

/** Counts the groups once no other call came for `wait`. */
export function recountSoon(wait = SCAN_WAIT_MS): void {
  clearTimeout(waiting);
  waiting = setTimeout(() => void recount(), wait);
}

/** Thumbnails were stored: the groups are counted once THUMBS_EVERY_MS after the first, however many follow. */
function thumbsStored(): void {
  if (held !== undefined) return;
  held = setTimeout(() => {
    held = undefined;
    void recount();
  }, THUMBS_EVERY_MS);
}

/** Counts the groups now, and again after walks and while thumbnails are stored. */
export function listen(): void {
  void recount();
  if (listening) return;
  listening = true;
  api.onLibraryScan((status) => {
    if (status.state !== "scanning" && status.state !== "waiting") recountSoon();
  });
  api.onThumbsReady(thumbsStored);
}
