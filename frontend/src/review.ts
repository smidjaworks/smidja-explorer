// The review screen (design board 4, ADR 0045 §7): what the merge proposed,
// in a tab of its own like the duplicates. The kinds are suggestions,
// unsure items, conflicts and new names; each lists its groups, the most
// files first, 100 at a time. The group chosen shows its files with ticks
// (reviewTicks.ts) and the file under the cursor everything waiting on it,
// with why. The answers are in reviewAnswers.ts.
//
// The sidebar shows how much waits while anything does: the counts are read
// at the start and come with every review.count. While the tab is shown, a
// review.count reads the groups and the group's files again, and so does a
// tags.changed of a file shown (ADR 0019: a read after every change).

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { formatChoices } from "./i18n";
import { latest } from "./latest";
import * as ticks from "./reviewTicks";
import * as s from "./state";
import { tagById } from "./tagging";
import { KINDS } from "./tagmanager";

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

/** How much waits, for the sidebar and the kinds. */
export const counts = signal<api.ReviewCounts>(none);
/** The kind shown. */
export const kind = signal<api.ReviewKind>("suggested");
/** New names are filtered to those that came with a site (the tag manager's "Names from sites", board 38). */
export const fromSites = signal(false);
/** The groups of the kind read so far; null while they are read. */
export const groups = signal<readonly api.ReviewGroup[] | null>(null);
/** How many groups of the kind there are. */
export const total = signal(0);
/** The key of the group shown; "" for the first. */
export const chosen = signal("");
/** The files of the group shown, the most confident first; null while they are read. */
export const files = signal<readonly api.ReviewFile[] | null>(null);
/** The files of the group that Confirm and Reject act on. */
export const ticked = signal<ticks.Ticks<number>>(new Set());
/** The new names picked together, by key, for "Create as their kinds" and "Not tags". */
export const picked = signal<ticks.Ticks<string>>(new Set());
/** The place of the file under the cursor among the group's files. */
export const cursor = signal(0);
/** Everything waiting on the file under the cursor; null while it is read. */
export const fileReview = signal<api.FileReview | null>(null);
/** The rows of the files drawn, for their pictures and names. */
export const rows = signal<ReadonlyMap<number, api.FileRow>>(new Map());

let shown = false; // the tab is on screen
/** The file the cursor goes to once the group asked for is read ("Review this file", board 39). */
let seekFile: number | undefined;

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

/** What a group is called: its tag, its candidates ("alpha or beta"), or the new name as found. */
export function groupName(g: api.ReviewGroup): string {
  if (g.kind === "unresolved") return g.name;
  const names = g.tags.map((id) => tagById(id)?.name ?? "").filter((n) => n !== "");
  if (names.length === 0) return g.name || g.key;
  return g.kind === "conflict" ? formatChoices(names) : (names[0] ?? "");
}

/** The IDs of the group's files, in order. */
export const fileIds = (): number[] => (files.value ?? []).map((f) => f.file);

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

/** Where a group's kind of tag comes: the vocabulary's order, an unknown kind last. */
function kindRank(g: api.ReviewGroup): number {
  const at = KINDS.findIndex((k) => k === g.type);
  return at < 0 ? KINDS.length : at;
}

/** The groups as the list shows them and J and K step through them: by the kind of their tag, as board 4 orders them, the most files first within a kind. New names stay one table. */
export function inKindOrder(list: readonly api.ReviewGroup[]): api.ReviewGroup[] {
  if (list[0]?.kind === "unresolved") return [...list];
  return list
    .map((g, i) => ({ g, i }))
    .sort((a, b) => kindRank(a.g) - kindRank(b.g) || a.i - b.i)
    .map((x) => x.g);
}

// ---- reading ----

const groupReads = latest();
const fileReads = latest();
const reviewReads = latest();

/** Reads groups from offset until there are want of them, and the group of `seek` among them when it is given, or none is left. */
async function readGroups(
  k: api.ReviewKind,
  offset: number,
  want: number,
  sites: boolean,
  seek = "",
): Promise<api.ReviewGroupPage> {
  const out: api.ReviewGroup[] = [];
  let all = 0;
  const found = (): boolean => seek === "" || out.some((g) => g.key === seek);
  for (;;) {
    const page = await api.reviewGroups(
      k,
      offset + out.length,
      Math.max(1, Math.min(CALL_MAX, want - out.length)),
      sites,
    );
    out.push(...page.groups);
    all = page.total;
    if (page.groups.length === 0 || offset + out.length >= all) break;
    if (out.length >= want && found()) break;
    if (out.length >= want) want = out.length + CALL_MAX; // the group sought is further on
  }
  return { groups: out, total: all };
}

/** The group to show after a read: the one shown before, else the one at its place. */
function follow(before: string, at: number, list: readonly api.ReviewGroup[]): string {
  if (list.some((g) => g.key === before)) return before;
  return list[Math.min(at, list.length - 1)]?.key ?? "";
}

/** Takes a read of the groups from their start; the group shown stays while it is there. */
function tookGroups(page: api.ReviewGroupPage): void {
  const before = current()?.key ?? chosen.value; // before the first read, the group asked for
  const at = Math.max(
    0,
    (groups.value ?? []).findIndex((g) => g.key === before),
  );
  const list = inKindOrder(page.groups);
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

/** Reads the groups shown again, at least a page, then the files of the group shown. */
export async function load(): Promise<void> {
  const k = kind.value;
  const want = Math.max(PAGE, groups.value?.length ?? 0);
  const sites = fromSites.value;
  const seek = chosen.value;
  await groupReads.read(() => readGroups(k, 0, want, sites, seek), tookGroups, s.complain);
  await loadFiles();
}

/** Shows PAGE more groups. */
export function more(): Promise<void> {
  const shownGroups = groups.value ?? [];
  const k = kind.value;
  return groupReads.read(
    () => readGroups(k, shownGroups.length, PAGE, fromSites.value),
    (page) => {
      groups.value = inKindOrder([...shownGroups, ...page.groups]);
      total.value = page.total;
    },
    s.complain,
  );
}

/** Takes the files of the group shown: the ticks carried over, the cursor on the file it was on. */
function tookFiles(g: api.ReviewGroup, list: readonly api.ReviewFile[]): void {
  const fresh = files.value === null;
  const before = fileIds();
  const on = seekFile ?? cursorFile();
  seekFile = undefined;
  const ids = list.map((f) => f.file);
  const at = on === undefined ? -1 : ids.indexOf(on);
  batch(() => {
    ticked.value = fresh ? ticks.initial(g.kind, ids) : ticks.carried(g.kind, ticked.value, before, ids);
    files.value = list;
    cursor.value = at >= 0 ? at : Math.max(0, Math.min(cursor.value, ids.length - 1));
  });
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
    s.complain,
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
    s.complain,
  );
}

/** Reads the rows of files about to be drawn that are not read yet. A failure leaves the tiles loading. */
export async function needRows(ids: readonly number[]): Promise<void> {
  const want = ids.filter((id) => !rows.value.has(id));
  if (want.length === 0) return;
  try {
    const got = await api.rows(want);
    const next = new Map(rows.value);
    got.forEach((r) => next.set(r.id, r));
    rows.value = next;
  } catch {
    // read again when they are drawn again
  }
}

// ---- moving ----

/** Drops what was shown of a group, ready for another. */
function forgetGroup(): void {
  files.value = null;
  fileReview.value = null;
  cursor.value = 0;
  ticked.value = new Set();
}

/** The kind to open on: the one shown while anything of it waits, else the first that has something. */
export function kindToOpen(shownKind: api.ReviewKind, c: api.ReviewCounts): api.ReviewKind {
  if (countOf(shownKind, c) > 0) return shownKind;
  return api.REVIEW_KINDS.find((k) => countOf(k, c) > 0) ?? shownKind;
}

/** The tab was shown: the counts are read afresh, then the groups of the kind shown, or of the first kind with something when it has nothing. */
export async function open(): Promise<void> {
  shown = true;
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
    picked.value = ticks.toggle(from, key);
  } else picked.value = new Set();
  if (key === current()?.key) return Promise.resolve();
  batch(() => {
    chosen.value = key;
    forgetGroup();
  });
  return loadFiles();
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

/** Ticks a file of the group, or unticks it. */
export function toggleTick(file: number): void {
  ticked.value = ticks.toggle(ticked.value, file);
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

/** Reads the counts now. A failure leaves them as they were: the sidebar is no place for it. */
export async function recount(): Promise<void> {
  try {
    counts.value = await api.reviewCounts();
  } catch {
    // read again with the next review.count
  }
}

/** The counts changed (review.count): they are taken, and the tab shown reads its groups again. */
export function countsChanged(next: api.ReviewCounts): void {
  counts.value = next;
  if (shown) void load();
}

/** Tags of files changed (tags.changed): the tab shown reads its group again when it shows one of them. */
export function tagsChanged(changed: readonly number[], all: boolean): void {
  if (!shown) return;
  const ids = new Set(fileIds());
  if (all || changed.some((f) => ids.has(f))) void load();
}

/** An event was missed: the counts are read again, and the tab shown reads everything again. */
export function missed(): void {
  void recount();
  if (shown) void load();
}

let listening = false;

/** Reads the counts and listens to review.count. */
export function listen(): void {
  void recount();
  if (listening) return;
  listening = true;
  api.onReviewCount(countsChanged);
}
