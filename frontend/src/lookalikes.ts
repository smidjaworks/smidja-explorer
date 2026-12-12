// Look-alike groups (ADR 0047 §7, design board 11): a tab of its own, like
// the duplicates. The groups are made by Go in the background; the tab lists
// them largest or most alike first, 20 at a time, and shows the files of the
// group chosen. Tighter and Looser move the likeness two files need by 3
// points and the groups are made again. Each file says how alike it is to
// the file the group is named by and why it is there (board 64), most or
// least alike first. "Tag all" puts every tag taken into its field on every
// file of the group by hand, "Not alike" hides the group and "Take out" one
// file: each one step of undo, whose toast the history announces. Copies
// of one picture (one duplicates group) show as one tile, the copy
// Duplicates suggests keeping, with "N copies" (round C); the counts, Tag
// all and Open in a new tab take every copy. Nothing here is ever deleted. After lookalikes.changed the list is read again
// while the tab is shown, and the count for the sidebar always.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { say } from "./notice";
import { menuState } from "./menus";
import { pagedGroups } from "./pagedgroups";
import type { Point } from "./ui";
import * as sel from "./selection";
import * as problem from "./problem";
import * as rows from "./rows";
import * as tagging from "./tagging";
import { screen } from "./tabs";
import { live } from "./live";

/** How many groups "Show 20 more" adds, and how many are read first. */
export const PAGE = 20;
/** The most groups one call returns. */
const CALL_MAX = 100;

/** How many groups there are, for the sidebar; 0 without the model. */
export const count = signal(0);
/** How many files the groups hold in all. */
export const filesInGroups = signal(0);
/** The likeness two files need to be joined, from 0 to 1. */
export const tau = signal(0);
/** The bounds Looser and Tighter stop at, from 0 to 1. */
export const bounds = signal({ min: 0, max: 1 });
/** Tighter or Looser is making the groups again: both wait. */
export const moving = signal(false);
/** The order of the groups. */
export const order = signal<api.LookalikeOrder>("largest");
/** The group shown at the right, by its ID; 0 for the first. */
export const chosen = signal(0);
/** The tiles of the group shown, in the order chosen: every file but the copies under another's tile; null while they are read. */
export const files = signal<readonly api.FileRow[] | null>(null);
/** Every file of the group shown, the copies under a tile too: what Tag all and Open in a new tab take; null while read. */
export const everyFile = signal<readonly api.FileRow[] | null>(null);
/** The tiles' files with their likeness to the named file, why each is there and their copies, in the same order; null while read. */
export const members = signal<readonly api.LookalikeMember[] | null>(null);
/** Every member, the copies under a tile too, by file ID. */
export const allMembers = signal<ReadonlyMap<number, api.LookalikeMember>>(new Map());
/** The order of the group's files: the most alike to the named file first, or the least (board 64). */
export type FileOrder = "most" | "least";
export const fileOrder = signal<FileOrder>("most");
/** The file whose "Why it is here" is open, and where; null while none is. */
export const why = signal<{ file: number; at: Point } | null>(null);
/** The files selected in the group shown. */
export const selection = signal<sel.Selection>(sel.none);
/** Why there are no groups to show: a reason code, such as no_embedder; empty otherwise. */
export const failed = signal("");
/** A tag taken into the field of "Tag all": one of the library's, or the name of a new one, which Tag all makes (Q5). */
export type Taken = api.Tag | string;
/** The tags taken into the field of "Tag all", as chips. */
export const taken = signal<readonly Taken[]>([]);

/** The tab is shown: the list follows lookalikes.changed. */
let shown = false;

/** The group shown at the right. */
export function current(): api.LookalikeGroup | undefined {
  const list = groups.value ?? [];
  return list.find((g) => g.id === chosen.value) ?? list[0];
}

/** A tag on some files of the group, and on how many. */
export interface TagOnSome {
  tag: number;
  count: number;
}

// ---- why a file is here (board 64) ----

/** A file's reason in words: it names the group, it is close to that file, it is joined through others, or it came from a split group. */
export type Why = "named" | "close" | "through" | "split";

/** The reason of a member as the tab says it: a mutual pair with the named file is close to it; without, it is joined through others. */
export function whyOf(m: api.LookalikeMember): Why {
  if (m.reason === "named" || m.reason === "split") return m.reason;
  return m.mutual ? "close" : "through";
}

/** The members in an order: most alike first, the named file leading; or least alike first, the named file last. Ties by ID. */
export function inOrder(list: readonly api.LookalikeMember[], by: FileOrder): api.LookalikeMember[] {
  const named = (m: api.LookalikeMember): number => (m.reason === "named" ? 1 : 0);
  const sign = by === "most" ? 1 : -1;
  return [...list].sort((a, b) => sign * (named(b) - named(a) || b.similarity - a.similarity) || a.file.id - b.file.id);
}

/** The lowest and highest likeness of the group's files to the named file, that file aside; null with no other. */
export function spread(list: readonly api.LookalikeMember[]): { low: number; high: number } | null {
  const others = list.filter((m) => m.reason !== "named").map((m) => m.similarity);
  if (others.length === 0) return null;
  return { low: Math.min(...others), high: Math.max(...others) };
}

/** A group split from a larger one: joined at a higher bar than the page's (half a point either way is the same bar). */
export const isSplit = (g: api.LookalikeGroup, pageTau: number): boolean => g.tau > pageTau + 0.005;

/** The member of the group shown for a file, if it is one. */
export const memberOf = (file: number): api.LookalikeMember | undefined => allMembers.value.get(file);

/** The copies of one picture a tile stands for, itself first; just itself for a file with none. */
export function copiesOf(m: api.LookalikeMember): api.FileRow[] {
  const others = m.copies.flatMap((id) => {
    const copy = allMembers.value.get(id);
    return copy ? [copy.file] : [];
  });
  return [m.file, ...others];
}

/** Shows the group's files in another order; the selection goes, as for a new list. */
export function setFileOrder(next: FileOrder): void {
  if (next === fileOrder.value) return;
  batch(() => {
    fileOrder.value = next;
    if (members.value) put(members.value);
    selection.value = sel.none;
  });
}

/** Opens "Why it is here" for a file of the group shown, at a point. */
export function openWhy(file: number, at: Point): void {
  if (memberOf(file)) why.value = { file, at };
}

/** Closes "Why it is here". */
export function closeWhy(): void {
  why.value = null;
}

/** The tags already on some files of the group, the most common first, then by ID. */
export function tagsOnSome(rows: readonly api.FileRow[]): TagOnSome[] {
  const counts = new Map<number, number>();
  for (const r of rows) for (const tag of r.tags ?? []) counts.set(tag, (counts.get(tag) ?? 0) + 1);
  return [...counts].map(([tag, n]) => ({ tag, count: n })).sort((a, b) => b.count - a.count || a.tag - b.tag);
}

// ---- reading ----

const fileReads = latest();

/** No model is shown in place of the list, as nothing to read; true when it was that. */
function fail(err: unknown): boolean {
  const reason = api.toApiError(err).reason ?? "";
  if (reason === api.REASON_NO_EMBEDDER) {
    batch(() => {
      groups.value = [];
      total.value = 0;
      count.value = 0;
      filesInGroups.value = 0;
      failed.value = reason;
    });
    return true;
  }
  return false;
}

/** The group to show after a read: the one shown before while it is there, else the one at its place. */
function follow(before: number, at: number, list: readonly api.LookalikeGroup[]): number {
  const next = list.find((g) => g.id === before) ?? list[Math.min(at, list.length - 1)];
  return next?.id ?? 0;
}

/** Takes a read of the list from its start. */
function took(page: api.LookalikePage): void {
  const before = current();
  const at = before ? (groups.value ?? []).indexOf(before) : 0;
  const next = follow(before?.id ?? 0, Math.max(at, 0), page.groups);
  batch(() => {
    groups.value = page.groups;
    total.value = page.total;
    count.value = page.total;
    filesInGroups.value = page.files;
    tau.value = page.tau;
    bounds.value = { min: page.minTau, max: page.maxTau };
    failed.value = "";
  });
  if (next === before?.id && files.value !== null) void readFiles(next);
  else void choose(next);
}

/** The groups in the order chosen, read a page at a time; a superseded read is stopped. */
const paged = pagedGroups({
  query: () => order.value,
  read: (by: api.LookalikeOrder, offset: number, n: number) => api.lookalikeGroups(by, offset, n),
  page: PAGE,
  callMax: CALL_MAX,
  took,
  more: "after",
  added: (page: api.LookalikePage) => (count.value = page.total),
  fail,
});
/** The groups read, in the order chosen; null while they are read. */
export const groups = paged.groups;
/** How many groups there are in all. */
export const total = paged.total;
/** Why the last read of the groups failed; null once one succeeds. */
export const loadFailed = paged.failed;

/** Reads the groups shown again, at least a page; the group shown stays while it is there. */
export const load = (): Promise<void> => paged.load();

/** Shows 20 more groups. */
export const more = (): Promise<void> => paged.more();

/** The tab was closed: the groups shown past the first page go, but for those up to the group shown, whose files stay. */
export function closed(): void {
  const shown = current();
  paged.trim(shown ? (groups.value ?? []).indexOf(shown) : -1);
}

/** Keeps the members in the order chosen, a copy under another's tile left out of the tiles, and their rows as the files. */
function put(list: readonly api.LookalikeMember[]): void {
  const sorted = inOrder(list, fileOrder.value);
  const tiles = sorted.filter((m) => m.copyOf === 0);
  batch(() => {
    allMembers.value = new Map(list.map((m) => [m.file.id, m]));
    members.value = tiles;
    files.value = tiles.map((m) => m.file);
    everyFile.value = sorted.map((m) => m.file);
  });
}

/** Reads the files of a group, each with its likeness and why it is there. */
function readFiles(id: number): Promise<void> {
  if (id === 0) {
    put([]);
    return Promise.resolve();
  }
  return fileReads.read(
    () => api.lookalikeGroupMembers(id),
    (list) => {
      put(list);
      selection.value = sel.clear(selection.value);
    },
    (err) => {
      put([]);
      if (api.toApiError(err).reason !== api.REASON_LOOKALIKE_GROUP) problem.complain(err);
    },
  );
}

/** Shows a group at the right; what was selected or taken for the one before is dropped. */
export function choose(id: number): Promise<void> {
  batch(() => {
    chosen.value = id;
    files.value = null;
    everyFile.value = null;
    members.value = null;
    selection.value = sel.none;
    taken.value = [];
    why.value = null;
  });
  return readFiles(id);
}

/** The tab is shown: the groups are read from their start; the list shown stays until the new one replaces it (board 110). */
export function open(): Promise<void> {
  shown = true;
  return load();
}

/** The tab is hidden: the list no longer follows the changes. */
export function hide(): void {
  shown = false;
}

/** Lists the groups in another order, from the first. */
export function setOrder(next: api.LookalikeOrder): Promise<void> {
  if (next === order.value) return Promise.resolve();
  batch(() => {
    order.value = next;
    groups.value = null;
    chosen.value = 0;
  });
  return load();
}

// ---- tighter and looser ----

/** Half a point: a likeness this near a bound is at it. */
const NEAR = 0.005;

/** Whether Tighter can move the likeness up, and Looser down. */
export const atTightest = (): boolean => tau.value >= bounds.value.max - NEAR;
export const atLoosest = (): boolean => tau.value <= bounds.value.min + NEAR;

/** Moves the likeness a step, then says what came of it once the groups are read; a press while one moves, or at the bound, does nothing. */
async function move(call: () => Promise<number>, tighter: boolean): Promise<void> {
  if (moving.value || (tighter ? atTightest() : atLoosest())) return;
  moving.value = true;
  try {
    if (!(await problem.attempt(async () => (tau.value = await call())))) return;
    await load();
    say({ kind: "lookalikes", tighter, tau: tau.value, groups: total.value, files: filesInGroups.value });
  } finally {
    moving.value = false;
  }
}

/** Tighter: files must be more alike to be joined. */
export const tighter = (): Promise<void> => move(api.lookalikesTighter, true);

/** Looser: files less alike are joined too. */
export const looser = (): Promise<void> => move(api.lookalikesLooser, false);

// ---- answers ----

/** "Not alike": the group shown goes; one step of undo. */
export function notAlike(): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  return paged.answer(() => api.notAlike(g.id));
}

/** Whether a file can be taken out of the group shown: one of its files that is not the file the group is named by. */
export function canTakeOut(file: number): boolean {
  const g = current();
  return g !== undefined && file !== g.id && (files.value ?? []).some((f) => f.id === file);
}

/** The files a tile stands for leave with it: the file shown, and the copies of one picture under it (round C). */
const withCopies = (rows: readonly api.FileRow[]): number[] =>
  rows.flatMap((r) => {
    const m = memberOf(r.id);
    return m ? copiesOf(m).map((f) => f.id) : [r.id];
  });

/** "Take out of this group", or the bar's "Take these N out of the group" (board 112, D4): the files leave the group shown together, each tile's copies with it, one step of undo. Nothing when one of them names the group. */
export function takeOut(rows: readonly api.FileRow[]): Promise<boolean> {
  const g = current();
  if (!g || rows.length === 0 || !rows.every((r) => canTakeOut(r.id))) return Promise.resolve(false);
  return paged.answer(() => api.takeOutOfGroup(g.id, withCopies(rows)));
}

// ---- tag all (board 64) ----

/** The name of a tag taken, as its chip says it. */
export const takenName = (tag: Taken): string => (typeof tag === "string" ? tag : tag.name);

/** What tells two tags taken apart: a tag by its ID, a new name by its words. */
const takenKey = (tag: Taken): string => (typeof tag === "string" ? `new:${tagging.normal(tag)}` : `tag:${tag.id}`);

/** Takes a tag into the field: one of the library's, or a name; a name a tag has is that tag, and none is taken twice. */
export function take(tag: Taken): void {
  const known = typeof tag === "string" ? (tagging.named(tag, tagging.vocabulary.value) ?? tag.trim()) : tag;
  if (known === "" || taken.value.some((x) => takenKey(x) === takenKey(known))) return;
  taken.value = [...taken.value, known];
}

/** Takes a tag out of the field: by its place, or the last one, as Backspace in the empty field does. */
export function untake(index = taken.value.length - 1): void {
  taken.value = taken.value.filter((_, i) => i !== index);
}

/** The IDs of the tags taken: a new name is made a tag first, of the kind its prefix names, else General. */
async function tagIds(list: readonly Taken[]): Promise<number[]> {
  const ids: number[] = [];
  for (const tag of list) ids.push(typeof tag === "string" ? (await api.createTag("general", tag)).id : tag.id);
  return ids;
}

/** "Tag all": every tag in the field on every file of the group, each copy under a tile too, by hand, as one step of undo (AddMany); the field empties. */
export async function tagAll(): Promise<boolean> {
  const list = taken.value;
  const ids = (everyFile.value ?? []).map((f) => f.id);
  if (list.length === 0 || ids.length === 0) return false;
  const done = await problem.attempt(async () => {
    await api.addTags(ids, await tagIds(list));
    taken.value = [];
    rows.reread(ids);
  });
  // A new name made before a refusal is a tag now: the vocabulary is read either way.
  await tagging.readVocabulary();
  tagging.changes.value++;
  if (done) await readFiles(chosen.value);
  return done;
}

// ---- the selection in the group shown ----

/** What a click reads of its event. */
export interface Held {
  ctrlKey: boolean;
  shiftKey: boolean;
}

/** A click on a file of the group: alone, with Ctrl to add or take out, with Shift to stretch. */
export function click(index: number, held: Held): void {
  const was = selection.value;
  selection.value = held.shiftKey ? sel.extendTo(was, index) : held.ctrlKey ? sel.toggle(was, index) : sel.only(index);
}

/** The arrow keys took the cursor to a file; with Shift the selection stretches to it. */
export function moveTo(index: number, extend = false): void {
  selection.value = extend ? sel.extendTo(selection.value, index) : sel.moveTo(selection.value, index);
}

/** Space and Ctrl+Space (board 113, D2): the file under the cursor joins the selection or leaves it. */
export function toggleCursor(): void {
  const at = selection.value.cursor;
  if (at >= 0 && at < (files.value?.length ?? 0)) selection.value = sel.toggle(selection.value, at);
}

/** Escape and the bar's Clear: nothing selected, the cursor staying; whether anything was. */
export function clearSelection(): boolean {
  if (sel.size(selection.value) === 0) return false;
  selection.value = sel.clear(selection.value);
  return true;
}

const fileMenu = menuState<object>();
/** The menu of the group's files that is open, at the pointer; null while none is. */
export const { menu, close: closeMenu } = fileMenu;

/** What the commands of the menu act on (commands.ts): the files selected, and where the menu was opened, where "Why it is here" floats. */
export interface FileMenuTarget {
  files: readonly api.FileRow[];
  at: Point;
}

/** A right click on a file of the group: it is selected unless it is already, and the menu opens. */
export function openMenu(index: number, at: Point): void {
  if (!sel.has(selection.value, index)) click(index, { ctrlKey: false, shiftKey: false });
  fileMenu.open({}, at);
}

/** Ctrl+A: every file of the group. */
export function selectAll(): void {
  selection.value = sel.all(selection.value, files.value?.length ?? 0);
}

/** The files selected, in the group's order. */
export function selectedFiles(): api.FileRow[] {
  return (files.value ?? []).filter((_, i) => sel.has(selection.value, i));
}

// ---- the count for the sidebar ----

let listening = false;

/** Counts the groups now. A failure, such as no model, counts none. */
export async function recount(): Promise<void> {
  try {
    count.value = (await api.lookalikeGroups(order.value, 0, 1)).total;
  } catch {
    count.value = 0;
  }
}

/** The groups were made again, or that news was missed: the list is read again while it is shown, and counted always. */
export function changed(): void {
  if (shown) void load();
  else void recount();
}

/** Counts the groups now, and again whenever they are made again. */
export function listen(): void {
  void recount();
  if (listening) return;
  listening = true;
  api.onLookalikesChanged(changed);
}

// The look-alike groups' tab (board 11): it reads when it comes on screen and lets go when another does.
screen("lookalikes", { shown: () => void open(), hidden: hide, closed });

/** Files are hidden this moment: the groups and the files of the one shown go until they are read again. */
function forgetGroups(): void {
  batch(() => {
    paged.forget();
    files.value = null;
    everyFile.value = null;
    members.value = null;
    allMembers.value = new Map();
  });
}

// Kept up to date with Go (live.ts).
live("lookalikes", {
  onMarked: () => {
    if (shown) void load();
  },
  onHiding: (_gone, all) => {
    if (all) forgetGroups();
  },
  listen,
  readAgain: changed,
});
