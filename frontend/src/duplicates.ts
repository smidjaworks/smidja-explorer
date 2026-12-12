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
import { listState, type ListState } from "./listview";
import { pagedGroups } from "./pagedgroups";
import { allowDelete } from "./settings";
import * as sel from "./selection";
import * as problem from "./problem";
import * as undo from "./undo";
import { duplicatesShown, screen } from "./tabs";
import { live } from "./live";
import { say } from "./notice";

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

/** A file whose group the next read shows: "Show the copies" of the look-alikes (board 64); 0 for none. */
let wanted = 0;

/** Shows the group of a file: the find is its name and the kind and folder are cleared, so the group is listed, and it is chosen once read. */
export function showGroupOf(file: number, name: string): Promise<void> {
  wanted = file;
  list.find.value = name;
  list.filter("kind", "");
  list.filter("folder", "");
  return relist();
}

/** The group to show after a read: the one of the file wanted, else the one shown before, by any of its copies, else the one at its place. */
function follow(before: api.DuplicateGroup | undefined, at: number, list: readonly api.DuplicateGroup[]): number {
  const ids = new Set(wanted !== 0 ? [wanted] : (before?.copies.map((c) => c.id) ?? []));
  const same = list.find((g) => g.copies.some((c) => ids.has(c.id)));
  const next = same ?? list[Math.min(at, list.length - 1)];
  return next ? keyOf(next) : 0;
}

/** Takes a read of the list from its start: the groups shown so far, read again. */
function took(page: api.DuplicatePage): void {
  const before = current();
  const at = before && !relisting ? (groups.value ?? []).indexOf(before) : 0;
  relisting = false;
  batch(() => {
    groups.value = page.groups;
    total.value = page.total;
    if (!narrowed()) count.value = page.total; // the sidebar counts every group, not those the find keeps
    chosen.value = follow(before, Math.max(at, 0), page.groups);
    wanted = 0;
    if (!sameGroup(before, current())) leftGroup();
    else if (!sameCopies(before, current())) picks.value = sel.none; // the positions point at other copies
    if (!current()?.copies.some((c) => c.id === keepChoice.value)) keepChoice.value = 0;
  });
}

/** The groups, the same file first, read a page at a time; a superseded read is stopped. */
const paged = pagedGroups({
  query: () => query(),
  read: api.duplicateGroups,
  page: PAGE,
  callMax: CALL_MAX,
  took,
  more: "after",
  added: (page: api.DuplicatePage) => {
    if (!narrowed()) count.value = page.total; // the sidebar counts every group, not those the find keeps
  },
});
/** The groups read, the same file first; null while they are looked for. */
export const groups = paged.groups;
/** How many groups there are in all. */
export const total = paged.total;
/** Why the last read of the groups failed; null once one succeeds. */
export const loadFailed = paged.failed;

/** Reads the groups shown again, at least a page; the group shown stays while it is there. */
export const load = (): Promise<void> => paged.load();

/** Whether a look again is under way: the list shown stays until the new one replaces it (board 110). */
export const looking = signal(false);

/** Looks for the groups afresh, on opening and on "Look again": the old list stays until the new one comes, so it never blinks. */
export async function lookAgain(): Promise<void> {
  looking.value = true;
  try {
    await load();
  } finally {
    looking.value = false;
  }
}

/** Shows 20 more groups. */
export const more = (): Promise<void> => paged.more();

/** The tab was closed: the groups shown past the first page go, but for those up to the group shown, which stays. */
export function closed(): void {
  const shown = current();
  paged.trim(shown ? (groups.value ?? []).indexOf(shown) : -1);
}

/** Shows a group on the right; what was chosen or asked about the one before is dropped. */
export function choose(key: number): void {
  batch(() => {
    if (key !== chosen.value) leftGroup();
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

/** Runs an answer, then reads the list again; a refusal shows as the problem. Nothing stays picked (board 107, D10). */
function answer(call: () => Promise<unknown>): Promise<boolean> {
  results.value = null;
  picks.value = sel.none;
  return paged.answer(call);
}

/** Keeps every copy of the group shown: it is not offered again. */
export function keepAll(): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  return answer(() => api.keepAllDuplicates(g.copies.map((c) => c.id)));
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

/** What a removal did: nothing more when every copy went with all it had (the step's toast says it), else the results of each. */
function tell(done: readonly api.DuplicateRemoval[], going: readonly api.DuplicateCopy[]): void {
  const named = done.map((r) => ({ ...r, name: going.find((c) => c.id === r.id)?.row.name ?? "" }));
  if (named.some((r) => !r.recycled || r.reason !== "")) results.value = named; // all well: the step's toast says so, with Undo
}

/** The answer was yes: the pairs of the copy kept go to the recycle bin, one at a time, and the list is read again. */
export async function confirm(): Promise<void> {
  const g = current();
  asking.value = false;
  if (!g) return;
  const kept = keptOf(g);
  const going = goes(g, kept);
  picks.value = sel.none;
  try {
    tell(
      await api.removeDuplicates(
        kept,
        going.map((c) => c.id),
      ),
      going,
    );
  } catch (err) {
    problem.complain(err);
  }
  await load();
}

// ---- the find, the kind, the folder and the sort (board 50) ----

/** The columns the groups sort by: the copy suggested to keep, how many copies, the largest. */
export type DupSort = "name" | "copies" | "size";
/** The kinds the switch shows: both, the same file, the same picture. */
export type DupKind = "" | "exact" | "near";
/** The kinds in the switch's order. */
export const DUP_KINDS: readonly DupKind[] = ["", "exact", "near"];

/** The list's sort, its kind and folder, and the find, kept as the duplicates list in the settings. */
export const list: ListState<DupSort, "kind" | "folder"> = listState(
  "duplicates",
  ["name", "copies", "size"],
  { key: "", dir: "ascending" },
  { kind: "", folder: "" },
);

/** The kind the switch shows. */
export const kindShown = (): DupKind => DUP_KINDS.find((k) => k === list.filters.value.kind) ?? "";

/** What the groups are read with. */
export function query(): api.DuplicateQuery {
  const sort = list.sort.value;
  return {
    find: list.find.value.trim(),
    kind: kindShown(),
    folder: list.filters.value.folder,
    sort: sort.key,
    desc: sort.key !== "" && sort.dir === "descending",
  };
}

/** Whether the find, the kind or the folder narrows the groups. */
export const narrowed = (): boolean =>
  list.find.value.trim() !== "" || kindShown() !== "" || list.filters.value.folder !== "";

/** Set while the groups are read again for a change of the find, a filter or the sort: the group shown stays if listed, else the first is shown. */
let relisting = false;
/** How long the find waits for more typing before the groups are read. */
const FIND_WAIT_MS = 200;
let finding: ReturnType<typeof setTimeout> | undefined;

/** Reads the groups again from the first, after a change of the sort or a filter. */
export function relist(): Promise<void> {
  clearTimeout(finding);
  relisting = true;
  return load();
}

/** The find text changed: the groups are read again once the typing pauses. */
export function findText(text: string): void {
  list.find.value = text;
  clearTimeout(finding);
  finding = setTimeout(() => void relist(), FIND_WAIT_MS);
}

/** Sets the kind or the folder and reads the groups again. */
export function setFilter(which: "kind" | "folder", value: string): Promise<void> {
  list.filter(which, value);
  return relist();
}

// ---- one copy at a time (board 51) ----

/** The copy the keys act on in the group shown; 0 for the first. */
export const cursor = signal(0);
/** Copies of the group shown moved to the recycle bin one at a time: they stay, greyed, until the group is left. */
export const binned = signal<readonly api.DuplicateCopy[]>([]);
/** The copy asked about before it goes to the recycle bin; 0 while none is asked. */
export const binning = signal(0);

/** Whether two reads of a group are the same group: they share a copy. */
function sameGroup(a: api.DuplicateGroup | undefined, b: api.DuplicateGroup | undefined): boolean {
  const ids = new Set(a?.copies.map((c) => c.id) ?? []);
  return b !== undefined && b.copies.some((c) => ids.has(c.id));
}

/** The group shown changed: the copies binned, the cursor and the picks are dropped (board 107, D10). */
function leftGroup(): void {
  binned.value = [];
  cursor.value = 0;
  binning.value = 0;
  picks.value = sel.none;
  askingPicked.value = "";
}

/** Whether two reads of a group hold the same copies in the same order. */
function sameCopies(a: api.DuplicateGroup | undefined, b: api.DuplicateGroup | undefined): boolean {
  const ids = (g: api.DuplicateGroup | undefined): string => (g?.copies ?? []).map((c) => c.id).join(",");
  return ids(a) === ids(b);
}

/** The cards of a group: its copies, then those binned from it while it is shown. */
export function cards(g: api.DuplicateGroup): readonly api.DuplicateCopy[] {
  const ids = new Set(g.copies.map((c) => c.id));
  return [...g.copies, ...binned.value.filter((c) => !ids.has(c.id))];
}

/** Whether a card is of a copy binned. */
export const isBinned = (id: number): boolean => binned.value.some((c) => c.id === id);

/** The copy under the cursor: the one chosen, else the first. */
export function cursorCopy(g: api.DuplicateGroup): number {
  return g.copies.some((c) => c.id === cursor.value) ? cursor.value : (g.copies[0]?.id ?? 0);
}

/** Moves the cursor to the copy before (-1) or after (1); the ends stop it. Copies binned are skipped. */
export function moveCursor(by: -1 | 1): void {
  const g = current();
  if (!g) return;
  const at = g.copies.findIndex((c) => c.id === cursorCopy(g));
  const next = g.copies[at + by];
  if (next) cursor.value = next.id;
}

/** Shows the group before (-1) or after (1) in the list; the ends stop it. */
export function stepGroup(by: -1 | 1): void {
  const list = groups.value ?? [];
  const g = current();
  const next = g ? list[list.indexOf(g) + by] : undefined;
  if (next) choose(keyOf(next));
}

/** Keeps a copy beside the others, or takes Keep back when it is kept; not the copy marked to keep. One step of undo. */
export function keep(id: number): Promise<boolean> {
  const g = current();
  const copy = g?.copies.find((c) => c.id === id);
  if (!g || !copy || id === keptOf(g)) return Promise.resolve(false);
  return answer(() => (copy.kept ? api.unkeepCopy(id) : api.keepCopy(id)));
}

/** Takes a copy out of its group for good; not for the same file, nor the copy marked to keep. One step of undo. */
export function notDuplicate(id: number): Promise<boolean> {
  const g = current();
  if (!g || g.exact || id === keptOf(g) || !g.copies.some((c) => c.id === id)) return Promise.resolve(false);
  return answer(() => api.notADuplicate(id));
}

/** Asks whether one copy may go to the recycle bin; not the copy marked to keep, and nothing while deleting is off. */
export function askBin(id: number): void {
  const g = current();
  if (!g || !allowDelete() || id === keptOf(g) || !g.copies.some((c) => c.id === id)) return;
  binning.value = id;
}

/** The answer about one copy was no. */
export function cancelBin(): void {
  binning.value = 0;
}

/** The answer was yes: the copy goes to the recycle bin, its tags to the copy marked to keep, and it stays greyed in its place. */
export async function confirmBin(): Promise<void> {
  const g = current();
  const copy = g?.copies.find((c) => c.id === binning.value);
  binning.value = 0;
  if (!g || !copy) return;
  results.value = null;
  picks.value = sel.none;
  try {
    const done = await api.removeDuplicates(keptOf(g), [copy.id]);
    if (done.some((r) => r.id === copy.id && r.recycled)) binned.value = [...binned.value, copy];
    tell(done, [copy]);
  } catch (err) {
    problem.complain(err);
  }
  await load();
}

// ---- several copies picked (board 107) ----

/** The copies picked in the group shown, as positions in its copies, in the order of the cards (selection.ts). */
export const picks = signal<sel.Selection>(sel.none);
/** The question asked about the copies picked: to the bin, keep only these, or none. */
export const askingPicked = signal<"" | "bin" | "only">("");

/** A copy's position in its group; -1 when it is not there (a copy binned). */
const placeOf = (g: api.DuplicateGroup, id: number): number => g.copies.findIndex((c) => c.id === id);

/** The copies picked, in the group's order. */
export const pickedCopies = (g: api.DuplicateGroup): api.DuplicateCopy[] =>
  g.copies.filter((_, i) => sel.has(picks.value, i));

/** Whether a copy is picked. */
export const isPicked = (g: api.DuplicateGroup, id: number): boolean => sel.has(picks.value, placeOf(g, id));

/** The copies the keys and the menu act on: those picked, else the one under the keys. */
export function acting(g: api.DuplicateGroup): api.DuplicateCopy[] {
  const picked = pickedCopies(g);
  if (picked.length > 0) return picked;
  const under = g.copies.find((c) => c.id === cursorCopy(g));
  return under ? [under] : [];
}

/** The picks with their anchor on the copy under the keys when nothing was picked yet. */
function anchored(g: api.DuplicateGroup): sel.Selection {
  const now = picks.value;
  return now.anchor < 0 ? { ...now, anchor: placeOf(g, cursorCopy(g)) } : now;
}

/** What a click on a copy held: Ctrl, Shift, or neither. */
export interface Held {
  readonly ctrlKey: boolean;
  readonly shiftKey: boolean;
}

/** A click on a copy: it alone; with Ctrl it joins or leaves the picked; with Shift the run from the last one clicked. The keys go to it. */
export function clickCopy(id: number, held: Held): void {
  const g = current();
  const at = g ? placeOf(g, id) : -1;
  if (!g || at < 0) return;
  const now = anchored(g);
  picks.value = held.shiftKey ? sel.extendTo(now, at) : held.ctrlKey ? sel.toggle(now, at) : sel.only(at);
  cursor.value = id;
}

/** How a movement key acts: picks the copy alone, stretches the run, or moves the keys only (with Ctrl). */
export type CopyMove = "pick" | "stretch" | "keys";

/** Moves the keys `by` copies (a row of cards is `by` of the columns); the ends stop it. */
export function stepCopy(by: number, how: CopyMove): void {
  const g = current();
  if (!g || by === 0) return;
  const to = placeOf(g, cursorCopy(g)) + by;
  const next = g.copies[to];
  if (!next) return;
  if (how === "pick") picks.value = sel.only(to);
  else if (how === "stretch") picks.value = sel.extendTo(anchored(g), to);
  else picks.value = { ...picks.value, cursor: to };
  cursor.value = next.id;
}

/** Ctrl+Space: the copy under the keys joins or leaves the picked. */
export function toggleUnder(): void {
  const g = current();
  if (g) picks.value = sel.toggle(picks.value, placeOf(g, cursorCopy(g)));
}

/** Ctrl+A: every copy of the group shown. */
export function pickAll(): void {
  const g = current();
  if (g) picks.value = sel.all(anchored(g), g.copies.length);
}

/** Escape: nothing picked, the keys where they are; false when nothing was. */
export function clearPicks(): boolean {
  if (sel.size(picks.value) === 0) return false;
  picks.value = sel.clear(picks.value);
  return true;
}

/** Why an answer on the copies picked cannot act: "" when it can. */
export type PickedWhy = "" | "kept" | "off" | "marked" | "every" | "noneGo";

/** Why each answer of the bar is greyed, "" when it acts; notDuplicates null for the same file, where it is left out. */
export interface PickedAnswers {
  keep: PickedWhy;
  only: PickedWhy;
  bin: PickedWhy;
  notDuplicates: PickedWhy | null;
}

/** The copy that keeps the tags with "Keep only these": the one marked when picked, else the first picked. */
export function onlyMark(g: api.DuplicateGroup, picked: readonly api.DuplicateCopy[] = pickedCopies(g)): number {
  const kept = keptOf(g);
  return picked.some((c) => c.id === kept) ? kept : (picked[0]?.id ?? kept);
}

/** The copies "Keep only these" moves: not picked, not kept before, a pair of the copy that keeps the tags. */
export function onlyGoes(
  g: api.DuplicateGroup,
  picked: readonly api.DuplicateCopy[] = pickedCopies(g),
): api.DuplicateCopy[] {
  const mark = onlyMark(g, picked);
  const ids = new Set(picked.map((c) => c.id));
  return g.copies.filter((c) => !ids.has(c.id) && !c.kept && c.pairs.includes(mark));
}

/** Which answers act on the copies picked (board 107, rules 2 to 5, D6). */
export function pickedAnswers(
  g: api.DuplicateGroup,
  picked: readonly api.DuplicateCopy[] = pickedCopies(g),
): PickedAnswers {
  const every = picked.length >= g.copies.length;
  const marked = picked.some((c) => c.id === keptOf(g));
  const off = !allowDelete();
  const keeps = picked.some((c) => c.id !== keptOf(g) && !c.kept);
  return {
    keep: every || keeps ? "" : "kept",
    only: off ? "off" : every ? "every" : onlyGoes(g, picked).length === 0 ? "noneGo" : "",
    bin: off ? "off" : every ? "every" : marked ? "marked" : "",
    notDuplicates: g.exact ? null : marked ? "marked" : "",
  };
}

/** K, or Keep these: each copy kept beside the others; every copy picked is Keep all; one copy alone as its Keep. One step of undo. */
export function keepPicked(): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  const list = acting(g);
  if (list.length >= g.copies.length) return keepAll();
  const one = list.length === 1 ? list[0] : undefined;
  if (one) return keep(one.id);
  const ids = list.filter((c) => c.id !== keptOf(g) && !c.kept).map((c) => c.id);
  return ids.length === 0 ? Promise.resolve(false) : answer(() => api.keepCopies(ids));
}

/** N, or Not duplicates: each copy taken out of the group; one copy alone as its Not a duplicate. One step of undo. */
export function notDuplicatesPicked(): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  const list = acting(g);
  const one = list.length === 1 ? list[0] : undefined;
  if (one) return notDuplicate(one.id);
  if (pickedAnswers(g, list).notDuplicates !== "") return Promise.resolve(false);
  return answer(() => api.notDuplicateCopies(list.map((c) => c.id)));
}

/** Delete, or These to the bin: asks first; one copy alone as its To the bin. */
export function binPicked(): void {
  const g = current();
  if (!g) return;
  const list = acting(g);
  const one = list.length === 1 ? list[0] : undefined;
  if (one) return askBin(one.id);
  if (pickedAnswers(g, list).bin === "") askingPicked.value = "bin";
}

/** Keep only these: asks first. */
export function keepOnlyPicked(): void {
  const g = current();
  if (g && pickedAnswers(g).only === "") askingPicked.value = "only";
}

/** The question about the copies picked was answered no. */
export function cancelPicked(): void {
  askingPicked.value = "";
}

/** The question was answered yes: the copies go, one at a time, and the list is read again. One step of undo. */
export async function confirmPicked(): Promise<void> {
  const g = current();
  const which = askingPicked.value;
  askingPicked.value = "";
  if (!g || which === "") return;
  const picked = pickedCopies(g);
  const going = which === "bin" ? picked : onlyGoes(g, picked);
  results.value = null;
  picks.value = sel.none;
  try {
    const ids = picked.map((c) => c.id);
    const done =
      which === "bin" ? await api.removeDuplicates(keptOf(g), ids) : await api.keepOnlyCopies(onlyMark(g, picked), ids);
    tell(done, going);
  } catch (err) {
    problem.complain(err);
  }
  await load();
}

// ---- every exact group at once (board 173) ----

/** The totals of the question of Keep the suggested copy in all exact groups while it is asked; null while it is not. */
export const bulk = signal<api.DuplicateBulk | null>(null);

/** Whether the bulk action is offered: the exact groups shown, one at least. */
export const bulkOffered = (): boolean => kindShown() === "exact" && total.value > 0;

/** Reads what the bulk action would do for the groups shown and asks. Nothing happens while deleting is off. */
export async function askBulk(): Promise<void> {
  if (!allowDelete() || !bulkOffered()) return;
  try {
    const plan = await api.exactBulk(query());
    bulk.value = plan.copies > 0 ? plan : null;
  } catch (err) {
    problem.complain(err);
  }
}

/** The question was answered no. */
export function cancelBulk(): void {
  bulk.value = null;
}

/** The answer was yes: the suggested copy stays in every exact group shown, the others go; one step of undo. The toast says how many moved, and how many stayed (refused by the recycle bin, changed on disk). */
export async function confirmBulk(): Promise<void> {
  if (bulk.value === null) return;
  bulk.value = null;
  results.value = null;
  picks.value = sel.none;
  try {
    const done = await api.keepSuggestedInExact(query());
    if (done.recycled + done.left > 0)
      say({ kind: "bulkKept", recycled: done.recycled, groups: done.groups, left: done.left });
  } catch (err) {
    problem.complain(err);
  }
  await load();
  void recount();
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

/**
 * Counts the groups now, and again after walks and while thumbnails are
 * stored; reads the groups again after an undo or a redo while `shown` says
 * the screen is open, wherever it ran (board 51): an answer undone or done
 * again changes them, and only they show it. Not on undo.changed: an answer
 * reads the groups after its own call, and a second read costs as much.
 */
export function listen(shown: () => boolean): void {
  void recount();
  if (listening) return;
  listening = true;
  undo.onWalked(() => {
    if (shown()) void load();
  });
  api.onLibraryScan((status) => {
    if (status.state !== "scanning" && status.state !== "waiting") recountSoon();
  });
}

// The duplicates' tab (board 12): it looks again when it comes on screen.
screen("duplicates", { shown: () => void lookAgain(), closed });

// Kept up to date with Go (live.ts).
live("duplicates", {
  onHiding: (_gone, all) => {
    if (all) paged.forget();
  },
  listen: () => listen(duplicatesShown),
  readAgain: () => {
    if (duplicatesShown()) void load();
    recountSoon();
  },
  onThumbs: () => {
    if (listening) thumbsStored();
  },
  onTags: (files, all) => {
    if (duplicatesShown() && shows(files, all)) void load();
  },
  after: ["tagging"], // the tags changed are read after tagging has read them
});
