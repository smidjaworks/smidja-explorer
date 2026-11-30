// Look-alike groups (ADR 0047 §7, design board 11): a tab of its own, like
// the duplicates. The groups are made by Go in the background; the tab lists
// them largest or most alike first, 20 at a time, and shows the files of the
// group chosen. Tighter and Looser move the likeness two files need by 3
// points and the groups are made again. "Tag all" puts a tag on every file
// of the group by hand, "Not alike" hides the group and "Take out" one file:
// each one step of undo, whose toast the history announces. Nothing here is
// ever deleted. After lookalikes.changed the list is read again while the
// tab is shown, and the count for the sidebar always.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { latest } from "./latest";
import { say } from "./notice";
import type { Point } from "./popup";
import * as sel from "./selection";
import * as s from "./state";
import * as tagging from "./tagging";

/** How many groups "Show 20 more" adds, and how many are read first. */
export const PAGE = 20;
/** The most groups one call returns. */
const CALL_MAX = 100;

/** How many groups there are, for the sidebar; 0 without the model. */
export const count = signal(0);
/** The groups read, in the order chosen; null while they are read. */
export const groups = signal<readonly api.LookalikeGroup[] | null>(null);
/** How many groups there are in all. */
export const total = signal(0);
/** How many files the groups hold in all. */
export const filesInGroups = signal(0);
/** The likeness two files need to be joined, from 0 to 1. */
export const tau = signal(0);
/** The order of the groups. */
export const order = signal<api.LookalikeOrder>("largest");
/** The group shown at the right, by its ID; 0 for the first. */
export const chosen = signal(0);
/** The files of the group shown; null while they are read. */
export const files = signal<readonly api.FileRow[] | null>(null);
/** The files selected in the group shown. */
export const selection = signal<sel.Selection>(sel.none);
/** Why there are no groups to show: a reason code, such as no_embedder; empty otherwise. */
export const failed = signal("");
/** What is typed in "Tag all". */
export const tagText = signal("");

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

/** The tags already on some files of the group, the most common first, then by ID. */
export function tagsOnSome(rows: readonly api.FileRow[]): TagOnSome[] {
  const counts = new Map<number, number>();
  for (const r of rows) for (const tag of r.tags ?? []) counts.set(tag, (counts.get(tag) ?? 0) + 1);
  return [...counts].map(([tag, n]) => ({ tag, count: n })).sort((a, b) => b.count - a.count || a.tag - b.tag);
}

// ---- reading ----

const reads = latest();
const fileReads = latest();

/** Reads groups from offset until there are want of them or none is left. */
async function readGroups(offset: number, want: number): Promise<api.LookalikePage> {
  const out: api.LookalikeGroup[] = [];
  let page: api.LookalikePage = { groups: [], total: 0, files: 0, tau: 0 };
  for (;;) {
    page = await api.lookalikeGroups(offset + out.length, Math.min(CALL_MAX, want - out.length), order.value);
    out.push(...page.groups);
    if (page.groups.length === 0 || out.length >= want || offset + out.length >= page.total) break;
  }
  return { ...page, groups: out };
}

/** A failure: no model, or groups gone, is shown in place of the list; anything else is the window's problem. */
function fail(err: unknown): void {
  const reason = api.toApiError(err).reason ?? "";
  if (reason === api.REASON_NO_EMBEDDER) {
    batch(() => {
      groups.value = [];
      total.value = 0;
      count.value = 0;
      filesInGroups.value = 0;
      failed.value = reason;
    });
    return;
  }
  groups.value ??= [];
  s.complain(err);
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
    failed.value = "";
  });
  if (next === before?.id && files.value !== null) void readFiles(next);
  else void choose(next);
}

/** Reads the groups shown again, at least a page; the group shown stays while it is there. */
export function load(): Promise<void> {
  const want = Math.max(PAGE, groups.value?.length ?? 0);
  return reads.read(() => readGroups(0, want), took, fail);
}

/** Shows 20 more groups. */
export function more(): Promise<void> {
  const before = groups.value ?? [];
  return reads.read(
    () => readGroups(before.length, PAGE),
    (page) => {
      groups.value = [...before, ...page.groups];
      total.value = page.total;
      count.value = page.total;
    },
    fail,
  );
}

/** Reads the files of a group. */
function readFiles(id: number): Promise<void> {
  if (id === 0) {
    files.value = [];
    return Promise.resolve();
  }
  return fileReads.read(
    () => api.lookalikeGroupFiles(id),
    (rows) => {
      files.value = rows;
      selection.value = sel.clear(selection.value);
    },
    (err) => {
      files.value = [];
      if (api.toApiError(err).reason !== api.REASON_LOOKALIKE_GROUP) s.complain(err);
    },
  );
}

/** Shows a group at the right; what was selected or typed for the one before is dropped. */
export function choose(id: number): Promise<void> {
  batch(() => {
    chosen.value = id;
    files.value = null;
    selection.value = sel.none;
    tagText.value = "";
  });
  return readFiles(id);
}

/** The tab is shown: the groups are read from their start. */
export function open(): Promise<void> {
  shown = true;
  groups.value = null;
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

/** Moves the likeness a step, then says what came of it once the groups are read. */
async function move(call: () => Promise<number>, tighter: boolean): Promise<void> {
  try {
    tau.value = await call();
  } catch (err) {
    s.complain(err);
    return;
  }
  await load();
  say({ kind: "lookalikes", tighter, tau: tau.value, groups: total.value, files: filesInGroups.value });
}

/** Tighter: files must be more alike to be joined. */
export const tighter = (): Promise<void> => move(api.lookalikesTighter, true);

/** Looser: files less alike are joined too. */
export const looser = (): Promise<void> => move(api.lookalikesLooser, false);

// ---- answers ----

/** Runs an answer, then reads the list again; a refusal shows as the problem. */
async function answer(call: () => Promise<unknown>): Promise<boolean> {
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

/** "Not alike": the group shown goes; one step of undo. */
export function notAlike(): Promise<boolean> {
  const g = current();
  if (!g) return Promise.resolve(false);
  return answer(() => api.notAlike(g.id));
}

/** Whether a file can be taken out of the group shown: one of its files that is not the file the group is named by. */
export function canTakeOut(file: number): boolean {
  const g = current();
  return g !== undefined && file !== g.id && (files.value ?? []).some((f) => f.id === file);
}

/** "Take out of this group": one file leaves the group shown; one step of undo. */
export function takeOut(file: number): Promise<boolean> {
  const g = current();
  if (!g || !canTakeOut(file)) return Promise.resolve(false);
  return answer(() => api.takeOutOfGroup(g.id, file));
}

/** "Tag all": the tag typed, an existing one by its name or alias or else a new one, on every file of the group by hand; one step of undo. */
export async function tagAll(): Promise<boolean> {
  const text = tagText.value.trim();
  const ids = (files.value ?? []).map((f) => f.id);
  if (text === "" || ids.length === 0) return false;
  const done = await tagging.add(ids, tagging.named(text, tagging.vocabulary.value) ?? text);
  if (!done) return false;
  tagText.value = "";
  await readFiles(chosen.value);
  return true;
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

/** The menu of the group's files that is open, at the pointer; null while none is. */
export const menu = signal<Point | null>(null);

/** A right click on a file of the group: it is selected unless it is already, and the menu opens. */
export function openMenu(index: number, at: Point): void {
  if (!sel.has(selection.value, index)) click(index, { ctrlKey: false, shiftKey: false });
  menu.value = at;
}

/** "Select all": every file of the group. */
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
    count.value = (await api.lookalikeGroups(0, 1, order.value)).total;
  } catch {
    count.value = 0;
  }
}

/** The groups were made again: the list is read again while it is shown, and counted always. */
function changed(): void {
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
