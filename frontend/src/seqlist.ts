// The Sequences tab (ADR 0061 §4, design board 125): every suggested
// sequence of the library, the surest first, laid out as the duplicates:
// the list at the left, 20 at a time, with the find, the Folder picker and
// the sort (board 50); the sequence chosen at the right with its steps.
// The answers are the film's calls (Confirm, Not a sequence, Not a step of
// this), each one step of undo; after each, the list is read again and the
// sequence at the same place is chosen. The sidebar's "This might be a
// sequence" shows how many there are; the count and the list are read
// again a moment after sequences.changed, so suggestions found while the
// tab is open join it.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { listState, type ListState } from "./listview";
import { pagedGroups } from "./pagedgroups";
import * as queuelines from "./queuelines";
import * as undo from "./undo";
import { sequencesShown, screen } from "./tabs";
import { live } from "./live";

/** How many suggestions are read first, and how many "Show 20 more" adds. */
export const PAGE = 20;
/** The most suggestions one call reads. */
const CALL_MAX = 100;
/** How long after sequences.changed the count and the list are read again: the finding sends one per folder. */
export const CHANGED_WAIT_MS = 500;

/** How many suggestions there are in all: the sidebar's count. */
export const count = signal(0);
/** The sequence shown at the right, by ID; 0 for the first. */
export const chosen = signal(0);
/** The step the keys act on in the sequence shown, by its file; 0 for the first. */
export const cursor = signal(0);
/** Every folder with a suggestion, by path, for the Folder picker. */
export const folders = signal<readonly api.SequenceFolder[]>([]);

/** The columns the list sorts by. */
export type SeqSort = "name" | "folder" | "steps" | "sure";

/** The list's sort, its folder and the find, kept as the sequences list in the settings. */
export const list: ListState<SeqSort, "folder"> = listState(
  "sequences",
  ["name", "folder", "steps", "sure"],
  { key: "", dir: "ascending" },
  { folder: "" },
);

/** What the suggestions are read with. */
export function query(): api.SequenceQuery {
  const sort = list.sort.value;
  return {
    find: list.find.value.trim(),
    folder: list.filters.value.folder,
    sort: sort.key,
    desc: sort.key !== "" && sort.dir === "descending",
  };
}

/** Whether the find or the folder narrows the list. */
export const narrowed = (): boolean => list.find.value.trim() !== "" || list.filters.value.folder !== "";

/** A suggestion's key in the list: its sequence's ID. */
export const keyOf = (g: api.SuggestedSequence): number => g.sequence.id;

/** The suggestion shown at the right: the one chosen, else the first. */
export function current(): api.SuggestedSequence | undefined {
  const all = groups.value ?? [];
  return all.find((g) => keyOf(g) === chosen.value) ?? all[0];
}

/** Set while the list is read again for a change of the find, the folder or the sort: the one shown stays if listed, else the first. */
let relisting = false;

/** The suggestion to show after a read: the one shown before, else the one at its place, so an answer moves on to the next. */
function follow(before: api.SuggestedSequence | undefined, at: number, read: readonly api.SuggestedSequence[]): number {
  const same = before ? read.find((g) => keyOf(g) === keyOf(before)) : undefined;
  const next = same ?? read[Math.min(at, read.length - 1)];
  return next ? keyOf(next) : 0;
}

/** Takes a read of the list from its start. */
function took(page: api.SuggestedPage): void {
  const before = current();
  const at = before && !relisting ? (groups.value ?? []).indexOf(before) : 0;
  relisting = false;
  batch(() => {
    groups.value = page.groups;
    total.value = page.total;
    count.value = page.all;
    folders.value = page.folders;
    const next = follow(before, Math.max(at, 0), page.groups);
    if (next !== chosen.value) cursor.value = 0;
    chosen.value = next;
  });
}

/** The suggestions, read a page at a time; a superseded read is stopped. */
const paged = pagedGroups({
  query,
  read: api.suggestedSequences,
  page: PAGE,
  callMax: CALL_MAX,
  took,
  more: "after",
  added: (page: api.SuggestedPage) => {
    count.value = page.all;
    folders.value = page.folders;
  },
});
/** The suggestions read, in the list's order; null while they are read. */
export const groups = paged.groups;
/** How many suggestions the find and the folder keep. */
export const total = paged.total;
/** Why the last read failed; null once one succeeds. */
export const loadFailed = paged.failed;

/** Reads the suggestions shown again, at least a page; the one shown stays while it is there. */
export const load = (): Promise<void> => paged.load();
/** The tab is shown: the sort and the folder as kept, and the list read. */
export function open(): Promise<void> {
  list.restore();
  return load();
}

/** Shows 20 more. */
export const more = (): Promise<void> => paged.more();

/** The tab was closed: the suggestions shown past the first page go, but for those up to the one shown. */
export function closed(): void {
  const shown = current();
  paged.trim(shown ? (groups.value ?? []).indexOf(shown) : -1);
}

/** Shows a suggestion at the right, its first step under the keys. */
export function choose(id: number): void {
  if (id !== chosen.value) cursor.value = 0;
  chosen.value = id;
}

/** Shows the suggestion before (-1) or after (1) in the list; the ends stop it. */
export function stepSequence(by: -1 | 1): void {
  const all = groups.value ?? [];
  const g = current();
  const next = g ? all[all.indexOf(g) + by] : undefined;
  if (next) choose(keyOf(next));
}

/** The steps' files of a suggestion, in order. */
const stepIds = (g: api.SuggestedSequence): number[] => g.sequence.steps.map((st) => st.row.id);

/** The step under the keys: the one chosen, else the first. */
export function cursorStep(g: api.SuggestedSequence): number {
  const ids = stepIds(g);
  return ids.includes(cursor.value) ? cursor.value : (ids[0] ?? 0);
}

/** Moves the keys to the step before (-1) or after (1); the ends stop them. */
export function moveCursor(by: -1 | 1): void {
  const g = current();
  if (!g) return;
  const ids = stepIds(g);
  const next = ids[ids.indexOf(cursorStep(g)) + by];
  if (next !== undefined) cursor.value = next;
}

// ---- the find, the folder and the sort (board 50) ----

/** How long the find waits for more typing before the list is read. */
const FIND_WAIT_MS = 200;
let finding: ReturnType<typeof setTimeout> | undefined;

/** Reads the list again from the first, after a change of the sort or the folder. */
export function relist(): Promise<void> {
  clearTimeout(finding);
  relisting = true;
  return load();
}

/** The find text changed: the list is read again once the typing pauses. */
export function findText(text: string): void {
  list.find.value = text;
  clearTimeout(finding);
  finding = setTimeout(() => void relist(), FIND_WAIT_MS);
}

/** Keeps one folder, "" for any, and reads the list again. */
export function setFolder(path: string): Promise<void> {
  list.filter("folder", path);
  return relist();
}

// ---- answers, each one step of undo (the film's calls) ----

/** Confirm: the suggestion shown is a sequence; the next is shown. */
export function confirm(): Promise<boolean> {
  const g = current();
  return g ? paged.answer(() => api.confirmSequence(keyOf(g))) : Promise.resolve(false);
}

/** "Not a sequence": its pictures are not suggested together again; the next is shown. */
export function reject(): Promise<boolean> {
  const g = current();
  return g ? paged.answer(() => api.notSequence(keyOf(g))) : Promise.resolve(false);
}

/** "Not a step of this" for a step of the suggestion shown, the one under the keys by default; the keys move to the step after it, else before. */
export function notStep(file?: number): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  const ids = stepIds(g);
  const id = file ?? cursorStep(g);
  const at = ids.indexOf(id);
  if (at < 0) return Promise.resolve(false);
  cursor.value = ids[at + 1] ?? ids[at - 1] ?? 0;
  return paged.answer(() => api.notStep(keyOf(g), id));
}

// ---- still looking, and the count ----

/** The Sequences line of the Queue while it works: the tab says it is still looking; null when it does not. */
export function looking(): api.JobStatus | null {
  return queuelines.lines.value.find((l) => l.kind === "sequences" && l.state === "working") ?? null;
}

/** Counts the suggestions now. A failure leaves the count as it was: the sidebar is no place for it. */
export async function recount(): Promise<void> {
  try {
    count.value = await api.suggestedCount();
  } catch {
    // counted again at the next change
  }
}

let changing: ReturnType<typeof setTimeout> | undefined;
let listening = false;

/** Sequences changed: the count, and the list while `shown` says the tab is open, are read again once the changes pause. */
function changedSoon(shown: () => boolean): void {
  clearTimeout(changing);
  changing = setTimeout(() => {
    void recount();
    if (shown()) void load();
  }, CHANGED_WAIT_MS);
}

/** Counts the suggestions now, and again after sequences.changed and after an undo or a redo, reading the list too while the tab is open. */
export function listen(shown: () => boolean): void {
  void recount();
  if (listening) return;
  listening = true;
  api.onSequencesChanged(() => changedSoon(shown));
  undo.onWalked(() => changedSoon(shown));
}

// The Sequences tab (board 125): it reads when it comes on screen.
screen("sequences", { shown: () => void open(), closed });

// Kept up to date with Go (live.ts).
live("seqlist", {
  onHiding: (_gone, all) => {
    if (all) paged.forget();
  },
  listen: () => listen(sequencesShown),
  readAgain: () => {
    void recount();
    if (sequencesShown()) void load();
  },
  after: ["sequences"],
});
