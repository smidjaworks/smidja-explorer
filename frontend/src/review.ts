// The review screen (design board 4, ADR 0045 §7): what the merge proposed,
// in a tab of its own like the duplicates. The kinds are suggestions,
// unsure items, conflicts and new names; each lists its groups, the most
// files first, 100 at a time. The group chosen shows its files with ticks
// (reviewTicks.ts) and the file under the cursor everything waiting on it,
// with why. The answers are in reviewAnswers.ts.
//
// The sidebar shows how much waits while anything does: the counts are read
// at the start and come with counts.changed (ADR 0051). An answer lowers them
// at once, until Go's count is as of it (reviewcounts.ts).
//
// The lists hold still while the owner works. A background merge changes
// suggestions about once a second while it runs; the screen does not read
// its lists again for that. A tags.changed of a file shown only takes out of
// the group the files that left it, in place: nothing is added, nothing
// moves. What else changed is read at the next natural point: an answer,
// another group or kind, the find, a missed event, opening the tab. When the
// count of the kind shown has grown past what it was as the list was read,
// and has then held still for 5 seconds, a banner says how many arrived and
// offers to read the list again.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { isFoundFrom } from "./foundfrom";
import { formatChoices } from "./i18n";
import { latest } from "./latest";
import * as ticks from "./reviewTicks";
import { toggled } from "./sets";
import * as problem from "./problem";
import { shownTagName } from "./shipped";
import { tagById } from "./tagging";
import { isKind, kindRank } from "./kinds";
import { listState, type ListState } from "./listview";
import { pagedGroups } from "./pagedgroups";
import { ROWS_KEPT } from "./rows";
import * as own from "./reviewcounts";
import { closeReview, screen, type ReviewOn } from "./tabs";
import { live } from "./live";

/** How many groups are read first, and how many "Show more" adds. */
export const PAGE = 100;
/** On how many files a tagger's general name must be before it is a new name (ADR 0047 §8, the census). */
export const CENSUS_MIN = 20;
/** The most groups one call returns. */
const CALL_MAX = 500;

const none: api.ReviewCounts = {
  suggested: 0,
  unsure: 0,
  conflicts: 0,
  newNames: 0,
  newNamesFromSites: 0,
  recheck: 0,
  total: 0,
  files: 0,
  waiting: 0,
};

/** How much waits, for the sidebar and the kinds: Go's counts less the answers it has not counted yet. */
export const counts = signal<api.ReviewCounts>(none);
/** Go's counts, as of which write, and the answers since. */
let held: own.Held = { served: none, asOf: 0, own: [] };

/** Keeps the counts held and shows them. */
function hold(next: own.Held): void {
  held = next;
  counts.value = own.shown(next);
}
/** The kind shown. */
export const kind = signal<api.ReviewKind>("suggested");
/** New names are filtered to those that came with a site (the tag manager's "Names from sites", board 38). */
export const fromSites = signal(false);
/** The key of the group shown; "" for the first. */
export const chosen = signal("");
/** The files of the group shown, the most confident first; null while they are read. */
export const files = signal<readonly api.ReviewFile[] | null>(null);
/** The files of the group that Confirm and Reject act on. */
export const ticked = signal<ticks.Ticks<number>>(new Set());
/** The new names picked together, by key, for "Create as their kinds" and "Not tags". */
export const picked = signal<ticks.Ticks<string>>(new Set());

/** Escape: no new name picked; false when none was. The files' ticks stay (board 109, D4). */
export function unpickNames(): boolean {
  if (picked.value.size === 0) return false;
  picked.value = new Set();
  return true;
}
/** The place of the file under the cursor among the group's files. */
export const cursor = signal(0);
/** The file whose tick was set last by its box, Ctrl and a click or Space, where a run starts (board 109); 0 before one. A run does not move it. */
export const anchor = signal(0);
/** Everything waiting on the file under the cursor; null while it is read. */
export const fileReview = signal<api.FileReview | null>(null);
/** The rows of the files drawn, for their pictures and names, the least recently drawn first; past ROWS_KEPT the oldest go, and come again when drawn. */
const rowsHeld = new Map<number, api.FileRow>();
/** Goes up whenever rows arrive or go, so what draws them draws again. */
export const rowsVersion = signal(0);

/** The row of a file drawn, once read. Reading it subscribes to the rows' arrival. */
export function rowOf(id: number): api.FileRow | undefined {
  void rowsVersion.value;
  return rowsHeld.get(id);
}

/** Every row held, for the viewer opened from the screen. */
export function heldRows(): api.FileRow[] {
  void rowsVersion.value;
  return [...rowsHeld.values()];
}

let shown = false; // the tab is on screen
/** Something changed behind the lists shown; they are read again at the next natural point. */
let stale = false;
/** The file the cursor goes to once the group asked for is read ("Review this file", board 39). */
let seekFile: number | undefined;
/** The tab was opened on one group from another screen (a tag's suggestions, Review this file): with nothing left of its kind, it goes back there. */
let aimedOne = false;

/** How many items of a kind wait. */
export function countOf(k: api.ReviewKind, c: api.ReviewCounts = counts.value): number {
  if (k === "suggested") return c.suggested;
  if (k === "unsure") return c.unsure;
  if (k === "conflict") return c.conflicts;
  if (k === "recheck") return c.recheck;
  return fromSites.value ? c.newNamesFromSites : c.newNames;
}

/** The group shown. */
export function current(): api.ReviewGroup | undefined {
  const list = groups.value ?? [];
  return list.find((g) => g.key === chosen.value) ?? list[0];
}

/** A tag's name as shown, or nothing for a tag not known. */
const shownName = (tag: { readonly name: string; readonly type: string } | undefined): string =>
  tag ? shownTagName(tag) : "";

/** What a group is called: its tag, its candidates ("alpha or beta"), or the new name as found. */
export function groupName(g: api.ReviewGroup): string {
  if (g.kind === "unresolved") return g.name;
  const names = g.tags.map((id) => shownName(tagById(id))).filter((n) => n !== "");
  if (names.length === 0) return g.name || g.key;
  return g.kind === "conflict" ? formatChoices(names) : (names[0] ?? "");
}

/** The IDs of the group's files, in order. */
export const fileIds = (): number[] => (files.value ?? []).map((f) => f.file);

/** How many of these files carry each tag: for an artist name, the characters its files show. */
export const tagCountsOf = (ids: readonly number[]): Promise<api.TagCount[]> => api.tagCounts(ids);

/** What the description model read a new name as, on the most of its files (board 92, Q4). */
export const nameReadOf = (key: string): Promise<api.NameRead> => api.nameRead(key);

/** Whether a group's files each have a tick: a tag's do, a conflict's and a new name's do not. */
export const ticksFiles = (g: api.ReviewGroup): boolean =>
  g.kind === "suggested" || g.kind === "unsure" || g.kind === "recheck" || g.kind === "conflict";

/** The file under the cursor. */
export const cursorFile = (): number | undefined => files.value?.[cursor.value]?.file;

/** The group's files that are ticked, in order. */
export const tickedFiles = (): number[] => ticks.tickedOf(ticked.value, fileIds());

/** The groups picked together; the group shown when none is. */
export function pickedGroups(): api.ReviewGroup[] {
  const list = (groups.value ?? []).filter((g) => picked.value.has(g.key));
  const g = current();
  return list.length > 0 ? list : g ? [g] : [];
}

/** Where a group's kind of tag comes: the kind order in force, an unknown kind last. */
const groupRank = (g: api.ReviewGroup): number => kindRank(g.type);

/** The groups as the list shows them and J and K step through them: by the kind of their tag, as board 4 orders them, the most files first within a kind. New names stay one table. */
export function inKindOrder(list: readonly api.ReviewGroup[]): api.ReviewGroup[] {
  if (list[0]?.kind === "unresolved") return [...list];
  return list
    .map((g, i) => ({ g, i }))
    .sort((a, b) => groupRank(a.g) - groupRank(b.g) || a.i - b.i)
    .map((x) => x.g);
}

// ---- reading ----

/** Set while the groups are read again for a change of the find, a filter or the sort: the group shown stays if it is still listed, else the first is shown (board 50). */
let relisting = false;
const fileReads = latest();
const reviewReads = latest();

/** The group to show after a read: the one shown before, else the one at its place. */
function follow(before: string, at: number, list: readonly api.ReviewGroup[]): string {
  if (list.some((g) => g.key === before)) return before;
  return list[Math.min(at, list.length - 1)]?.key ?? "";
}

/** Takes a read of the groups from their start; the group shown stays while it is there. */
function tookGroups(page: api.ReviewGroupPage): void {
  const before = current()?.key ?? chosen.value; // before the first read, the group asked for
  const at = relisting
    ? 0
    : Math.max(
        0,
        (groups.value ?? []).findIndex((g) => g.key === before),
      );
  relisting = false;
  stale = false;
  forgetArrivals(true);
  const list = inKindOrder(onceEach(page.groups));
  const next = follow(before, at, list);
  const keys = new Set(list.map((g) => g.key));
  batch(() => {
    if (next !== before) files.value = null;
    groups.value = list;
    total.value = page.total;
    chosen.value = next;
    picked.value = new Set([...picked.value].filter((k) => keys.has(k)));
  });
}

/** What the groups are read with: the kind, the find and filters, and the group sought, which a read goes on to. */
interface GroupQuery {
  k: api.ReviewKind;
  q: api.ReviewQuery;
  seek: string;
}

/** The groups of the kind, read a page at a time; a superseded read is stopped. "Show more" reads from the start, a page further. */
const paged = pagedGroups({
  query: (): GroupQuery => ({ k: kind.value, q: query(), seek: chosen.value }),
  read: (g: GroupQuery, offset: number, n: number) => api.reviewGroups(g.k, offset, n, g.q),
  page: PAGE,
  callMax: CALL_MAX,
  until: (g, got) => g.seek === "" || got.some((x) => x.key === g.seek),
  took: tookGroups,
  more: "again",
});
/** The groups of the kind read so far; null while they are read. */
export const groups = paged.groups;
/** How many groups of the kind there are. */
export const total = paged.total;
/** Why the last read of the groups failed; null once one succeeds. */
export const loadFailed = paged.failed;

/** Reads the groups shown again, at least a page, then the files of the group shown. */
export async function load(): Promise<void> {
  await paged.load();
  await loadFiles();
}

/**
 * After an answer: the groups and the counts are read again, and when the
 * kind shown has nothing left (and no find or filter hides what is left),
 * the tab goes back to the screen it was opened from on one group, else on
 * to the first kind that has something (#6).
 */
export async function afterAnswer(): Promise<void> {
  await Promise.all([load(), recount()]);
  if ((groups.value?.length ?? 0) > 0 || narrowed() || countOf(kind.value) > 0) return;
  if (aimedOne) {
    closeReview();
    return;
  }
  const next = kindToOpen(kind.value, counts.value);
  if (next !== kind.value) await setKind(next);
}

/** Shows PAGE more groups: the groups are read from their start, so a list that moved since is neither skipped nor read twice. */
export const more = (): Promise<void> => paged.more();

/** The groups once each, the first of a key kept. */
export function onceEach(list: readonly api.ReviewGroup[]): api.ReviewGroup[] {
  const seen = new Set<string>();
  return list.filter((g) => !seen.has(g.key) && seen.add(g.key) !== undefined);
}

/** Takes the files of the group shown: the ticks carried over, the cursor on the file it was on. */
function tookFiles(g: api.ReviewGroup, list: readonly api.ReviewFile[]): void {
  const fresh = files.value === null;
  const on = seekFile ?? cursorFile();
  seekFile = undefined;
  const ids = list.map((f) => f.file);
  const at = on === undefined ? -1 : ids.indexOf(on);
  batch(() => {
    ticked.value = fresh ? ticks.initial(g.kind, ids) : carriedTicks(g.kind, ids);
    files.value = list;
    cursor.value = at >= 0 ? at : Math.max(0, Math.min(cursor.value, ids.length - 1));
  });
}

/** The ticks of the group shown read again: after "Show them" a file new to it starts as in a fresh list of its kind, else unticked; a file seen before keeps its tick. */
function carriedTicks(k: api.ReviewKind, ids: readonly number[]): ticks.Ticks<number> {
  if (!showingArrived) return ticks.carried(ticked.value, ids);
  const seen = (files.value ?? []).map((f) => f.file);
  return ticks.withArrived(k, ticked.value, seen, ids);
}

/** Takes out of the group shown the files no longer in Go's list, in place: none is added, none moves, the cursor stays on its file or at its place. */
function tookLeft(list: readonly api.ReviewFile[]): void {
  const still = new Set(list.map((f) => f.file));
  const before = files.value ?? [];
  const kept = before.filter((f) => still.has(f.file));
  if (kept.length === before.length) return;
  const on = cursorFile();
  const at = on === undefined ? -1 : kept.findIndex((f) => f.file === on);
  batch(() => {
    files.value = kept;
    ticked.value = new Set([...ticked.value].filter((id) => still.has(id)));
    cursor.value = at >= 0 ? at : Math.max(0, Math.min(cursor.value, kept.length - 1));
  });
  if (cursorFile() !== on) void loadFileReview();
}

/** Reads the group shown and takes out the files that left it. */
async function prune(): Promise<void> {
  const g = current();
  if (!g || files.value === null) return;
  await fileReads.read(() => api.reviewGroupFiles(g.kind, g.key), tookLeft, problem.complain);
}

/** Reads the files of the group shown, then what waits on the file under the cursor. */
async function loadFiles(): Promise<void> {
  const g = current();
  if (!g) {
    batch(() => {
      files.value = [];
      fileReview.value = null;
    });
    return;
  }
  await fileReads.read(
    () => api.reviewGroupFiles(g.kind, g.key),
    (list) => tookFiles(g, list),
    problem.complain,
  );
  await loadFileReview();
}

/** Reads everything waiting on the file under the cursor. */
function loadFileReview(): Promise<void> {
  const id = cursorFile();
  if (id === undefined) {
    fileReview.value = null;
    return Promise.resolve();
  }
  return reviewReads.read(
    () => api.fileReview(id),
    (r) => (fileReview.value = r),
    problem.complain,
  );
}

/** The rows of these files, and of the file under the cursor, become the newest held. */
function drawnNow(ids: readonly number[]): void {
  const on = cursorFile();
  for (const id of on === undefined ? ids : [...ids, on]) {
    const r = rowsHeld.get(id);
    if (r === undefined) continue;
    rowsHeld.delete(id);
    rowsHeld.set(id, r);
  }
}

/** Past ROWS_KEPT, the rows least recently drawn go. */
function keepRecentRows(): void {
  for (const id of rowsHeld.keys()) {
    if (rowsHeld.size <= ROWS_KEPT) break;
    rowsHeld.delete(id);
  }
}

/** Reads the rows of files about to be drawn that are not read yet. A failure leaves the tiles loading. */
export async function needRows(ids: readonly number[]): Promise<void> {
  drawnNow(ids);
  const want = ids.filter((id) => !rowsHeld.has(id));
  if (want.length === 0) return;
  try {
    const got = await api.rows(want);
    got.forEach((r) => rowsHeld.set(r.id, r));
    keepRecentRows();
    rowsVersion.value++;
  } catch {
    // read again when they are drawn again
  }
}

/** The tab was closed: the groups past the first page go, but for those up to the group shown, and the rows but those of its files. */
export function closed(): void {
  const shown = current();
  paged.trim(shown ? (groups.value ?? []).indexOf(shown) : -1);
  const files = new Set(fileIds());
  const before = rowsHeld.size;
  for (const id of [...rowsHeld.keys()]) if (!files.has(id)) rowsHeld.delete(id);
  if (rowsHeld.size !== before) rowsVersion.value++;
}

// ---- moving ----

/** Drops what was shown of a group, ready for another. */
function forgetGroup(): void {
  files.value = null;
  fileReview.value = null;
  cursor.value = 0;
  ticked.value = new Set();
  anchor.value = 0;
}

/** The kind to open on: the one shown while anything of it waits, else the first that has something. */
export function kindToOpen(shownKind: api.ReviewKind, c: api.ReviewCounts): api.ReviewKind {
  if (countOf(shownKind, c) > 0) return shownKind;
  return api.REVIEW_KINDS.find((k) => countOf(k, c) > 0) ?? shownKind;
}

/** The tab was shown: the counts are read afresh, then the groups of the kind shown, or of the first kind with something when it has nothing. */
export async function open(): Promise<void> {
  shown = true;
  tagList.restore();
  nameList.restore();
  void readSites();
  void readSources();
  batch(() => {
    groups.value = null;
    forgetGroup();
  });
  await recount();
  const k = kindToOpen(kind.value, counts.value);
  if (k !== kind.value) {
    batch(() => {
      kind.value = k;
      chosen.value = "";
      picked.value = new Set();
    });
  }
  return load();
}

/** The tab was closed or left. */
export function hide(): void {
  shown = false;
  aimedOne = false;
  forgetArrivals(false);
}

/** Shows another kind, from its first group. */
export function setKind(k: api.ReviewKind): Promise<void> {
  aim(k, "", false);
  return load();
}

/** The key of a tag's group of suggestions, as Go writes it (contracts.ReviewKey). */
export const tagKey = (tag: number): string => `,${tag},`;

/** Puts the screen on a kind and a group, with or without the filter "From sites", before it is read. */
function aim(k: api.ReviewKind, key: string, sites: boolean): void {
  forgetArrivals(false);
  batch(() => {
    kind.value = k;
    fromSites.value = sites && k === "unresolved";
    groups.value = null;
    chosen.value = key;
    picked.value = new Set();
    forgetGroup();
  });
}

/** Where the tab opens next: a tag's suggestions, or New names from sites (board 38); a group with a file under the cursor (board 39). The tab's opening reads it. */
export function openOn(k: api.ReviewKind, key = "", sites = false, file?: number): void {
  aim(k, key, sites);
  seekFile = file;
}

/** Takes the filter "From sites" off New names, or puts it on (the chip). */
export function setFromSites(on: boolean): Promise<void> {
  aim(kind.value, "", on);
  return load();
}

/** Shows a group. With `adding`, a new name is picked with the others, or unpicked. */
export function choose(key: string, adding = false): Promise<void> {
  if (adding && kind.value === "unresolved") {
    const shownKey = current()?.key; // the name shown counts as picked until another is added
    const from = picked.value.size === 0 && shownKey !== undefined ? new Set([shownKey]) : picked.value;
    picked.value = toggled(from, key);
  } else picked.value = new Set();
  if (key === current()?.key) return Promise.resolve();
  batch(() => {
    chosen.value = key;
    forgetGroup();
  });
  return stale ? load() : loadFiles();
}

/** Picks these new names in place of those picked: Shift and a click or the keys, Ctrl+A (board 76). The name shown stays shown; a run of one is that name alone. Only new names are picked together. */
export function pickRun(keys: readonly string[]): void {
  if (kind.value !== "unresolved") return;
  picked.value = new Set(keys.length > 1 ? keys : []);
}

/** Shows the next group (1) or the one before (-1); the ends stop it. */
export function step(by: -1 | 1): Promise<void> {
  const list = groups.value ?? [];
  const at = list.findIndex((g) => g.key === current()?.key);
  const next = list[at + by];
  return next ? choose(next.key) : Promise.resolve();
}

/** Puts the cursor on a file of the group and reads what waits on it. */
export function moveTo(index: number): Promise<void> {
  const list = files.value ?? [];
  if (index < 0 || index >= list.length || index === cursor.value) return Promise.resolve();
  cursor.value = index;
  fileReview.value = null;
  return loadFileReview();
}

/** Puts the cursor on a file of the group by its ID; nothing when it has left the group. */
export function moveToFile(id: number): Promise<void> {
  const at = fileIds().indexOf(id);
  return at < 0 ? Promise.resolve() : moveTo(at);
}

/** Ticks a file of the group, or unticks it; the next run starts there. */
export function toggleTick(file: number): void {
  batch(() => {
    ticked.value = toggled(ticked.value, file);
    anchor.value = file;
  });
}

/** Where a run starts: the place of the anchor, else of the file under the cursor. */
function anchorPlace(ids: readonly number[]): number {
  const at = ids.indexOf(anchor.value);
  return at >= 0 ? at : cursor.value;
}

/** Shift and a click on the file at `to`: every file from the anchor to it takes the anchor's state, the rest keep theirs; the cursor goes there. */
export function tickRun(to: number): Promise<void> {
  const ids = fileIds();
  ticked.value = ticks.run(ticked.value, ids, anchorPlace(ids), to);
  return moveTo(to);
}

/** Shift and a movement key to `to`: the cursor goes there, and every file it passes takes the anchor's state. */
export function tickPassing(to: number): Promise<void> {
  const ids = fileIds();
  const from = ids[anchorPlace(ids)];
  if (from !== undefined) ticked.value = ticks.given(ticked.value, ids, cursor.value, to, ticked.value.has(from));
  return moveTo(to);
}

/** Ticks or unticks the file under the cursor (Space). */
export function tickCursor(): void {
  const id = cursorFile();
  if (id !== undefined) toggleTick(id);
}

/** Ticks every file of the group, or none ("All N"). */
export function tickAll(on: boolean): void {
  ticked.value = ticks.every(fileIds(), on);
}

// ---- the counts and the events ----

/** Reads the counts Go holds now, which costs nothing. A failure leaves them as they were: the sidebar is no place for it. */
export async function recount(): Promise<void> {
  try {
    const got = await api.reviewCounts();
    hold(own.took(held, got.counts, got.asOf));
  } catch {
    // read again with the next counts.changed
  }
}

/** Go's counts changed (counts.changed): the review counts that came are taken; the lists shown are read again at the next natural point, not now. */
export function countsChanged(change: api.CountsChange): void {
  if (!change.review) return;
  hold(own.took(held, change.review.counts, change.review.asOf));
  if (!shown) return;
  stale = true;
  noteArrivals();
}

// ---- what arrived while the list holds still (board 4, round C) ----

/** How long the count of the kind shown must hold still before the banner says what arrived. */
export const ARRIVED_WAIT_MS = 5000;
/** How many of the kind shown arrived since its list was read, once the count held still; 0 while none shows. */
export const arrived = signal(0);
/** The count of the kind shown as its list was read. */
let countAtRead = 0;
let arriving: ReturnType<typeof setTimeout> | undefined;

/** How many of the kind shown its count holds beyond what it held as the list was read. */
const newSinceRead = (): number => Math.max(0, countOf(kind.value) - countAtRead);

/** The counts changed: the banner's count follows at once while it shows; otherwise it shows once the count has held still for ARRIVED_WAIT_MS. */
function noteArrivals(): void {
  clearTimeout(arriving);
  if (groups.value === null || newSinceRead() === 0) {
    arrived.value = 0;
    return;
  }
  if (arrived.value > 0) {
    arrived.value = newSinceRead();
    return;
  }
  arriving = setTimeout(() => {
    arrived.value = shown && groups.value !== null ? newSinceRead() : 0;
  }, ARRIVED_WAIT_MS);
}

/** The list was read, or is about to be: nothing has arrived since. With `counted`, the count of its kind now is what it holds. */
function forgetArrivals(counted: boolean): void {
  clearTimeout(arriving);
  arrived.value = 0;
  if (counted) countAtRead = countOf(kind.value);
}

/** Whether the read under way is "Show them"'s. */
let showingArrived = false;

/** "Show them": the list is read again, as at any natural point; the group shown stays while it is listed, the files new to it ticked as in a fresh list. */
export async function showArrived(): Promise<void> {
  showingArrived = true;
  try {
    await load();
  } finally {
    showingArrived = false;
  }
}

/** An answer of the screen was stored as write seq: its kind and the total are lowered at once by what it answered (ADR 0051 §4). */
export function answered(seq: number, kind: api.ReviewKind, by: number, fromSites = 0): void {
  hold(own.answered(held, { seq, kind, by, fromSites }));
}

/** Tags of files changed (tags.changed): when the group shown has one of them, the files that left it are taken out in place. */
export function tagsChanged(changed: readonly number[], all: boolean): void {
  if (!shown) return;
  stale = true;
  const ids = new Set(fileIds());
  if (all || changed.some((f) => ids.has(f))) void prune();
}

/** An event was missed: the counts are read again, and the tab shown reads everything again. */
export function missed(): void {
  void recount();
  if (shown) void load();
}

let listening = false;

/** Reads the counts and listens to counts.changed. */
export function listen(): void {
  void recount();
  if (listening) return;
  listening = true;
}

// ---- the find, the filters and the sort (board 50) ----

/** The columns the groups of tags sort by. */
export type GroupSort = "name" | "score" | "files";
/** The columns the new names sort by. */
export type NameSort = "name" | "type" | "site" | "files";
/** The filters of both lists: a kind of tag, a site, where it was found. */
export type ReviewFilterName = "type" | "site" | "from";
const noFilters: Readonly<Record<ReviewFilterName, string>> = { type: "", site: "", from: "" };
/** The most files first: Go's own order, which needs no sort. */
const MOST_FILES = { key: "files", dir: "descending" } as const;

/** The groups of tags (suggested, not sure, conflicts, check again): sort, filters, find. */
export const tagList: ListState<GroupSort, ReviewFilterName> = listState(
  "review",
  ["name", "score", "files"],
  MOST_FILES,
  noFilters,
);
/** The new names: sort, filters, find. */
export const nameList: ListState<NameSort, ReviewFilterName> = listState(
  "reviewNames",
  ["name", "type", "site", "files"],
  MOST_FILES,
  noFilters,
);

/** The list of the kind shown. */
const listShown = (): ListState<GroupSort, ReviewFilterName> | ListState<NameSort, ReviewFilterName> =>
  kind.value === "unresolved" ? nameList : tagList;

/** What the groups are read with: the kind shown's find, filters and sort, and "From sites". */
export function query(): api.ReviewQuery {
  const list = listShown();
  const f = list.filters.value;
  const sort = list.sort.value;
  const plain = sort.key === "" || (sort.key === MOST_FILES.key && sort.dir === MOST_FILES.dir);
  return {
    fromSites: fromSites.value,
    find: list.find.value.trim(),
    type: isKind(f.type) ? f.type : "",
    site: f.site,
    from: isFoundFrom(f.from) ? f.from : "",
    sort: plain ? "" : sort.key,
    desc: !plain && sort.dir === "descending",
  };
}

/** How long the find waits for more typing before the groups are read. */
const FIND_WAIT_MS = 200;
let finding: ReturnType<typeof setTimeout> | undefined;

/** The groups are read again from the first, after a change of the sort or a filter. */
export function relist(): Promise<void> {
  clearTimeout(finding);
  relisting = true;
  return load();
}

/** The find text changed: the groups are read again once the typing pauses. */
export function findText(text: string): void {
  listShown().find.value = text;
  clearTimeout(finding);
  finding = setTimeout(() => void relist(), FIND_WAIT_MS);
}

/** Sets a filter of the kind shown's list and reads the groups again. */
export function setFilter(which: ReviewFilterName, value: string): Promise<void> {
  listShown().filter(which, value);
  return relist();
}

/** Sets Found from, Kind and Site of the kind shown's list back to any, and reads the groups again ("Clear the filters"). */
export function clearFilters(): Promise<void> {
  const list = listShown();
  for (const which of ["type", "site", "from"] as const) list.filter(which, "");
  return relist();
}

/** The find of the kind shown. */
export const findShown = (): string => listShown().find.value;
/** The filters of the kind shown. */
export const filtersShown = (): Readonly<Record<ReviewFilterName, string>> => listShown().filters.value;

/** Whether the find or a filter narrows the groups of the kind shown. */
export function narrowed(): boolean {
  const f = listShown().filters.value;
  return listShown().find.value.trim() !== "" || f.type !== "" || f.site !== "" || f.from !== "";
}

/** The models Found from names (board 60); read when the screen opens. */
export const sources = signal<api.ReviewSources>({ taggers: [], embedder: "", describer: "", recogniser: "" });

/** Reads the models for Found from; a failure leaves the lines it had. */
async function readSources(): Promise<void> {
  try {
    sources.value = await api.reviewSources();
  } catch {
    // the filter keeps what it had
  }
}

/** The sites files came from, for the Site filter; read when the screen opens. */
export const sites = signal<readonly api.SiteCount[]>([]);

/** Reads the sites for the Site filter; a failure leaves the filter with the sites it had. */
async function readSites(): Promise<void> {
  try {
    sites.value = await api.sites();
  } catch {
    // the filter keeps what it had
  }
}

/** Points the review at what its tab is opened on: a tag's suggestions, one group, or the new names that came with a site. */
function pointAt(on: ReviewOn): void {
  aimedOne = "tag" in on || ("key" in on && on.key !== "");
  if ("tag" in on) openOn("suggested", tagKey(on.tag));
  else if ("siteNames" in on) openOn("unresolved", "", true);
  else openOn(on.kind, on.key, false, on.file);
}

// The review's tab (board 4): it reads when it comes on screen and lets go when another does.
screen("review", { shown: () => void open(), hidden: hide, aim: pointAt, closed });

/** Files are hidden this moment: the groups and the files of the one shown go until they are read again. */
function forgetGroups(): void {
  batch(() => {
    paged.forget();
    forgetGroup();
  });
}

// Kept up to date with Go (live.ts).
live("review", {
  onHiding: (_gone, all) => {
    if (all) forgetGroups();
  },
  listen,
  readAgain: missed,
  onTags: tagsChanged,
  onCounts: (change) => {
    if (listening) countsChanged(change);
  },
});
