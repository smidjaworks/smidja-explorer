// The File log tab (board 62, ADR 0050 §11): the entries of the log read
// back from Go a page at a time, newest first, for a day or a range of
// days, with the filters What, Result, By and a part of a path, and the
// summary of the days. A step of History narrows it to that step's
// entries. It reads when it opens and when the day or a filter changes;
// it does not follow the log live.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { addDays, midnight } from "./days";
import { latest } from "./latest";
import * as problem from "./problem";
import { WAIT_SLOW_MS } from "./ui/wait";
import { fileLogShown, screen } from "./tabs";

/** A kind of change made outside the app that the app saw (board 155, ADR 0050 §12). */
export type OutsideOp =
  "outside.appeared" | "outside.changed" | "outside.gone" | "outside.back" | "outside.moved" | "outside.forgotten";
/** What was done: every change, one kind of change, every change outside the app or one kind of them, the reads, or everything. */
export type What =
  | "changes"
  | "copy"
  | "move"
  | "rename"
  | "mkdir"
  | "trash"
  | "restore"
  | "rmdir"
  | "written"
  | "outside"
  | OutsideOp
  | "reads"
  | "all";
/** The changes the What menu names one by one, in its order. */
export const CHANGES: readonly What[] = ["copy", "move", "rename", "mkdir", "trash", "restore", "rmdir", "written"];
/** The changes outside the app the What menu names one by one, in its order. */
export const OUTSIDE: readonly OutsideOp[] = [
  "outside.appeared",
  "outside.changed",
  "outside.gone",
  "outside.back",
  "outside.moved",
  "outside.forgotten",
];
/** Whether What picks the changes outside the app, all or one kind. */
export const isOutside = (what: What): boolean => what === "outside" || (OUTSIDE as readonly What[]).includes(what);

/** How an entry ended, as the log writes it. */
export type Result = "ok" | "refused" | "failed" | "stopped" | "unfinished";
/** The results in the order the menu and the summary name them. */
export const RESULTS: readonly Result[] = ["ok", "failed", "refused", "stopped", "unfinished"];
/** The Result filter: any, one result, or anything but done. */
export type ResultChoice = "any" | Result | "notOk";

/** The By filter: anyone, or one caller; "scans" is the folder scans and the watching together. */
export type Caller =
  | "any"
  | "ui.rename"
  | "ui.new-folder"
  | "ui.delete"
  | "ui.undo"
  | "ui.drop"
  | "ui.export"
  | "ui.metadata-files"
  | "ui.save-list"
  | "job.transfer"
  | "job.import"
  | "scans"
  | "job.thumbnail"
  | "job.sources"
  | "app.start"
  | "outside";
/** The callers the By menu offers after Anyone, in its order; Outside the app comes apart, last. */
export const CALLERS: readonly Caller[] = [
  "ui.rename",
  "ui.new-folder",
  "ui.delete",
  "ui.undo",
  "ui.drop",
  "ui.export",
  "ui.metadata-files",
  "ui.save-list",
  "job.transfer",
  "job.import",
  "scans",
  "job.thumbnail",
  "job.sources",
  "app.start",
];

/** The filters, the day aside. */
export interface Filters {
  what: What;
  result: ResultChoice;
  by: Caller;
  /** A part of a path, in any case. */
  path: string;
}

export const NO_FILTERS: Filters = { what: "changes", result: "any", by: "any", path: "" };

/** How the days were chosen: one day, a range from the menu, all the log keeps, or chosen in the popover. */
export type Preset = "day" | "last7" | "last30" | "all" | "chosen";

/** The days shown: the local midnights of the first and the last, both included; 0 and 0 for all the log keeps. */
export interface Days {
  first: number;
  last: number;
  preset: Preset;
}

/** How many entries a page reads (ADR 0050 §11). */
export const PAGE = 200;
/** The bar of a read shows only after this long (board 62): the wait-slow token, as every read (board 110). */
export const SLOW_MS = WAIT_SLOW_MS;

// ---- days ----

/** How many days a range holds, both ends included. */
const lengthOf = (d: Days): number => Math.round((d.last - d.first) / 86_400_000) + 1;

/** One day. */
export const dayOf = (ms: number): Days => ({ first: midnight(ms), last: midnight(ms), preset: "day" });

/** The days of a preset, ending today. */
export function presetDays(preset: "last7" | "last30" | "all", now: number): Days {
  if (preset === "all") return { first: 0, last: 0, preset };
  const today = midnight(now);
  return { first: addDays(today, preset === "last7" ? -6 : -29), last: today, preset };
}

/** The days the arrows step to: as many days before (-1) or after (1), never past today. */
export function stepDays(d: Days, by: -1 | 1, now: number): Days {
  if (d.preset === "all") return d;
  const n = lengthOf(d) * by;
  const last = Math.min(addDays(d.last, n), midnight(now));
  const first = d.preset === "day" ? last : addDays(last, 1 - lengthOf(d));
  return { first, last, preset: d.preset === "day" ? "day" : "chosen" };
}

/** Whether the arrow after can go further: the days end before today. */
export const canStepAfter = (d: Days, now: number): boolean => d.preset !== "all" && d.last < midnight(now);

/** The days from one day to another, in either order. */
export function chosenDays(a: number, b: number): Days {
  const [first, last] = a <= b ? [midnight(a), midnight(b)] : [midnight(b), midnight(a)];
  return first === last ? dayOf(first) : { first, last, preset: "chosen" };
}

/** A day typed in the popover: 2026-11-24, or as the language writes it ("24 November 2026"); null when it is none. */
export function parseDay(text: string): number | null {
  const iso = /^\s*(\d{4})-(\d{1,2})-(\d{1,2})\s*$/.exec(text);
  if (iso) {
    const [y, m, d] = [Number(iso[1]), Number(iso[2]), Number(iso[3])];
    const at = new Date(y, m - 1, d);
    return at.getMonth() === m - 1 && at.getDate() === d ? at.getTime() : null;
  }
  const ms = Date.parse(text);
  return Number.isNaN(ms) ? null : midnight(ms);
}

// ---- the query ----

/** What the What filter asks of Go: a kind, and the ops. */
function whatQuery(what: What): Pick<api.FileLogQuery, "kind" | "op"> {
  if (what === "all") return { kind: "", op: null };
  if (what === "changes") return { kind: api.FILE_LOG_CHANGE, op: null };
  if (what === "reads") return { kind: api.FILE_LOG_READ, op: null };
  if (what === "outside") return { kind: api.FILE_LOG_OUTSIDE, op: null };
  if (isOutside(what)) return { kind: api.FILE_LOG_OUTSIDE, op: [what] };
  return { kind: api.FILE_LOG_CHANGE, op: what === "written" ? ["create", "commit"] : [what] };
}

/** The results the Result filter asks for; null for any. */
const resultQuery = (r: ResultChoice): string[] | null =>
  r === "any" ? null : r === "notOk" ? RESULTS.filter((x) => x !== "ok") : [r];

/** The callers the By filter asks for; null for anyone. */
const byQuery = (by: Caller): string[] | null =>
  by === "any" ? null : by === "scans" ? ["job.scan", "job.watch"] : [by];

/** The query of a page: the filters, the days, the step, and where the page starts. */
export function queryOf(f: Filters, d: Days, step: number, before: number): api.FileLogQuery {
  return {
    before,
    limit: PAGE,
    ...whatQuery(f.what),
    result: resultQuery(f.result),
    by: byQuery(f.by),
    job: "",
    step,
    from: d.first,
    to: d.preset === "all" ? 0 : addDays(d.last, 1),
    path: f.path.trim(),
  };
}

/** Whether a filter is set, the day and the step aside. */
export const filtered = (f: Filters): boolean =>
  f.what !== NO_FILTERS.what || f.result !== "any" || f.by !== "any" || f.path.trim() !== "";

// ---- the state ----

/** The days shown. */
export const days = signal<Days>(dayOf(Date.now()));
/** The filters. */
export const filters = signal<Filters>(NO_FILTERS);
/** The undo step the entries are narrowed to; 0 for none. */
export const step = signal(0);
/** The entries read so far, newest first. */
export const entries = signal<readonly api.FileLogEntry[]>([]);
/** The Before of the next page; 0 when every entry was read. */
export const next = signal(0);
/** The counts of the days; null until read. */
export const summary = signal<api.FileLogSummary | null>(null);
/** The seq of the chosen entry; 0 for none. */
export const chosen = signal(0);
/** A read is under way. */
export const reading = signal(false);
/** A read has taken longer than SLOW_MS: its bar shows. */
export const slow = signal(false);
/** How far the read has gone, as Go tells it; null before it tells. */
export const progress = signal<api.FileLogReading | null>(null);
/** The tab has read at least once since it opened. */
export const read = signal(false);

/** The place of the chosen entry in the list; -1 for none. */
export const cursor = computed(() => entries.value.findIndex((e) => e.seq === chosen.value));

/** The chosen entry, if it is read. */
export const chosenEntry = computed(() => entries.value.find((e) => e.seq === chosen.value));

/** The sum of a summary's counts. */
const sumOf = (counts: Readonly<Record<string, number | undefined>> | null | undefined): number =>
  Object.values(counts ?? {}).reduce((a: number, b) => a + (b ?? 0), 0);

/** How many entries the days hold, the counted reads aside: every result counted, and the changes seen outside the app. */
export function totalOf(sum: api.FileLogSummary | null): number {
  if (!sum) return 0;
  return sumOf(sum.results) + sumOf(sum.outside);
}

/** How many changes outside the app the days hold. */
export const outsideOf = (sum: api.FileLogSummary | null): number => (sum ? sumOf(sum.outside) : 0);

const pages = latest();
const sums = latest();
let slowTimer: ReturnType<typeof setTimeout> | undefined;
/** The reads started, so that only the newest one ends the bar. */
let started = 0;

/** A read starts: the bar shows if it is slow. Returns the read's number, for end. */
function begin(): number {
  reading.value = true;
  progress.value = null;
  clearTimeout(slowTimer);
  slowTimer = setTimeout(() => (slow.value = reading.value), SLOW_MS);
  return ++started;
}

/** A read ended, taken or not; the bar goes only when it was the newest, as a newer one still runs otherwise. */
function end(mine: number): void {
  if (mine !== started) return;
  clearTimeout(slowTimer);
  reading.value = false;
  slow.value = false;
  progress.value = null;
}

/** Why the last read of the first page failed, drawn over the entries with Try again (board 75); null once one works. */
export const loadFailed = failure();

/** Takes the first page: the entries so far are replaced, the chosen one kept if it is still there. */
function tookFirst(page: api.FileLogPage): void {
  loadFailed.dismiss();
  const list = page.entries ?? [];
  entries.value = list;
  next.value = page.next;
  read.value = true;
  if (!list.some((e) => e.seq === chosen.value)) chosen.value = list[0]?.seq ?? 0;
}

/** Reads the first page and the summary again, for the days and the filters as they are. */
export async function load(): Promise<void> {
  listen();
  const mine = begin();
  const d = days.value;
  const q = queryOf(filters.value, d, step.value, 0);
  const sum = sums.read(
    () => api.fileLogSummary(d.first, d.last),
    (now) => (summary.value = now),
    problem.complain,
  );
  await pages.read(() => api.fileLogEntries(q), tookFirst, loadFailed.fail);
  await sum;
  end(mine);
}

/** Reads the next older page and puts it under the entries read. */
export async function more(): Promise<void> {
  if (next.value === 0 || reading.value) return;
  const mine = begin();
  const q = queryOf(filters.value, days.value, step.value, next.value);
  await pages.read(
    () => api.fileLogEntries(q),
    (page) => {
      entries.value = [...entries.value, ...(page.entries ?? [])];
      next.value = page.next;
    },
    problem.complain,
  );
  end(mine);
}

/** Shows other days and reads them. */
export function showDays(d: Days): Promise<void> {
  days.value = d;
  return load();
}

/** Sets a filter and reads again. */
export function setFilter<K extends keyof Filters>(key: K, value: Filters[K]): Promise<void> {
  filters.value = { ...filters.value, [key]: value };
  return load();
}

/** How long the path field waits after a key before it reads again. */
export const TYPE_MS = 300;
let typing: ReturnType<typeof setTimeout> | undefined;

/** The path field's text: kept at once, read a moment after the last key. */
export function typePath(text: string): void {
  filters.value = { ...filters.value, path: text };
  clearTimeout(typing);
  typing = setTimeout(() => void load(), TYPE_MS);
}

/** Clears the filters, not the day (board 62, rule 4), and the step. */
export function clearFilters(): Promise<void> {
  clearTimeout(typing);
  filters.value = NO_FILTERS;
  step.value = 0;
  return load();
}

/** Narrows the entries to one undo step, over all the log keeps, or widens them again with 0. */
export function onlyStep(id: number): Promise<void> {
  step.value = id;
  if (id !== 0) days.value = presetDays("all", Date.now());
  return load();
}

/** Chooses the entry at a place in the list. */
export function choose(index: number): void {
  const e = entries.value[Math.max(0, Math.min(entries.value.length - 1, index))];
  if (e) chosen.value = e.seq;
}

/** Shows the file of an entry in Explorer. */
export function reveal(e: api.FileLogEntry): void {
  void api.revealFileLogEntry(e.seq).catch(problem.complain);
}

let listening = false;

/** Listens to how far a read has gone, and to the names it may say changing as files marked NSFW are hidden or shown. */
export function listen(): void {
  if (listening) return;
  listening = true;
  api.onFileLogReading((now) => {
    if (reading.value) progress.value = now;
  });
  api.onNsfwChanged(() => {
    if (fileLogShown()) void load();
  });
}

/** Opens the tab on today with no filter, or on a step over all the log keeps. */
export function openOn(stepId = 0): void {
  listen();
  filters.value = NO_FILTERS;
  step.value = stepId;
  days.value = stepId === 0 ? dayOf(Date.now()) : presetDays("all", Date.now());
  chosen.value = 0;
}

// The file log's tab (board 62): it reads when it comes on screen, and again when it is opened on another step.
screen("filelog", { shown: () => void load(), again: () => void load(), aim: (step) => openOn(step) });
