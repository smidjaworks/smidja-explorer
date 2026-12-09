// The descriptions' tab (board 96): every described picture, read and
// searched. Words search the descriptions' words, Meaning a sentence by
// its meaning (the text model over the descriptions only); Model, When,
// Folder and Show filter; the list is read a page of 200 at a time as it
// comes on screen; the chosen row's whole description is at the side.
// Ctrl and Shift pick several rows, as in Explorer. Edit puts your words
// in place of the model's; Describe again goes through board 97's ask,
// and over your words asks first. The search's choices are kept with the
// tab between runs, the text is not.

import { signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import * as ask from "./describeask";
import * as dt from "./descriptiontags";
import { latest } from "./latest";
import { say } from "./notice";
import * as problem from "./problem";
import type { GroupView } from "./similar";
import { descriptionsShown, openGroupView, screen } from "./tabs";
import { live } from "./live";

/** How many rows one read asks for. */
export const PAGE = 200;

/** Searched by its words, or a sentence by its meaning. */
export type By = "words" | "meaning";
/** When the description was made: any time, today, the last 7 or 30 days. */
export type When = "any" | "today" | "week" | "month";
export const WHENS: readonly When[] = ["any", "today", "week", "month"];

/** What the tab lists. */
export interface Query {
  text: string;
  by: By;
  sort: api.DescriptionSort;
  /** "" all models, a model's ID, or api.MODEL_BY_YOU. */
  model: string;
  when: When;
  /** The folder and below; 0 the whole library. */
  dir: number;
  /** The folder's path, for the menu's value. */
  dirPath: string;
  show: api.Show;
}

/** The list as it first opens: the described ones, the newest first. */
export const DEFAULT: Query = {
  text: "",
  by: "words",
  sort: "newest",
  model: "",
  when: "any",
  dir: 0,
  dirPath: "",
  show: "described",
};

export const query = signal<Query>(DEFAULT);
/** The heading's and the menus' counts; null until read. */
export const counts = signal<api.DescriptionCounts | null>(null);
/** How many rows the query finds; null until the first page is read. */
export const total = signal<number | null>(null);
/** The rows read, by their place in the list. */
export const rows = signal<ReadonlyMap<number, api.DescriptionRow>>(new Map());
/** The rows' pictures, by file, as they are read. */
export const pictures = signal<ReadonlyMap<number, api.FileRow>>(new Map());
/** The place of the chosen row. */
export const cursor = signal(0);
/** The files picked beside the chosen one, with Ctrl or Shift; the chosen one alone when none. */
export const picked = signal<ReadonlySet<number>>(new Set());
/** The chosen file's whole description, for the side; null while it is read. */
export const side = signal<{ file: number; description: api.Description } | null>(null);
/** The text being edited in the side; null while not editing. */
export const editing = signal<string | null>(null);
/** The question before Describe again over your words: the files; null while none is open. */
export const againOverYours = signal<readonly number[] | null>(null);
/** Goes up when the search field is to take the keys (Ctrl F). */
export const findFocus = signal(0);
/** Why the last read failed, in place of the list with Try again (board 75). */
export const loadFailed = failure();

const DAY = 86_400_000;

/** Since when a When keeps descriptions; 0 for any time. */
export function sinceOf(when: When, now = Date.now()): number {
  if (when === "any") return 0;
  if (when === "today") return new Date(new Date(now).setHours(0, 0, 0, 0)).getTime();
  return now - (when === "week" ? 7 : 30) * DAY;
}

/** The query as Go reads it. */
export function toApi(q: Query, now = Date.now()): api.DescriptionQuery {
  return {
    text: q.text,
    meaning: q.by === "meaning",
    model: q.model,
    sinceMs: sinceOf(q.when, now),
    dir: q.dir,
    state: q.show,
    sort: q.sort,
  };
}

/** The pages a span of places falls in, from `first` up to, not including, `last`. */
export function pagesOf(first: number, last: number): number[] {
  if (last <= first) return [];
  const out: number[] = [];
  for (let p = Math.floor(first / PAGE); p <= Math.floor((last - 1) / PAGE); p++) out.push(p);
  return out;
}

let generation = 0; // a new query starts a new one; older answers are dropped
let asked = new Set<number>();
const firstRead = latest();

/** Puts a page's rows at their places. */
function placed(
  into: ReadonlyMap<number, api.DescriptionRow>,
  from: number,
  list: readonly api.DescriptionRow[],
): Map<number, api.DescriptionRow> {
  const next = new Map(into);
  list.forEach((r, i) => next.set(from + i, r));
  return next;
}

/** The pictures of these rows, of those held: the rest go. */
function picturesOf(
  held: ReadonlyMap<number, api.FileRow>,
  list: readonly api.DescriptionRow[],
): ReadonlyMap<number, api.FileRow> {
  const wanted = new Set(list.map((r) => r.file));
  if ([...held.keys()].every((id) => wanted.has(id))) return held;
  return new Map([...held].filter(([id]) => wanted.has(id)));
}

/**
 * The tab was closed: the rows past the first page go, but for the chosen one, and the pictures of those
 * that went. Opened again, the tab shows the first page at once and reads it afresh as before.
 */
export function closed(): void {
  const kept = new Map([...rows.value].filter(([place]) => place < PAGE || place === cursor.value));
  if (kept.size === rows.value.size) return;
  asked = new Set([0]);
  rows.value = kept;
  pictures.value = picturesOf(pictures.value, [...kept.values()]);
  ordered = { of: new Map(), files: [], places: new Map() };
}

/** Reads the pictures of a page's rows. */
async function readPictures(list: readonly api.DescriptionRow[]): Promise<void> {
  const files = list.map((r) => r.file).filter((f) => !pictures.value.has(f));
  if (files.length === 0) return;
  try {
    const got = await api.rows(files);
    const next = new Map(pictures.value);
    for (const r of got) next.set(r.id, r);
    pictures.value = next;
  } catch {
    // a row without its picture keeps the flat tile
  }
}

/** Reads the counts again. */
export async function readCounts(): Promise<void> {
  try {
    counts.value = await api.descriptionCounts();
  } catch (err: unknown) {
    problem.complain(err);
  }
}

/** Reads the list again from its first page; the chosen file stays chosen when it is still on it. */
export async function load(): Promise<void> {
  const mine = ++generation;
  asked = new Set([0]);
  const chosenFile = chosenRow()?.file;
  void dt.readLike(query.value.text, query.value.by === "meaning");
  await firstRead.read(
    () => api.descriptionList(toApi(query.value), 0, PAGE),
    (got) => {
      if (mine !== generation) return;
      const page = api.descriptionPageOf(got);
      loadFailed.dismiss();
      total.value = page.total;
      pictures.value = picturesOf(pictures.value, [...rows.value.values(), ...page.rows]);
      rows.value = placed(new Map(), 0, page.rows);
      void readPictures(page.rows);
      const at = page.rows.findIndex((r) => r.file === chosenFile);
      choose(Math.max(0, at));
    },
    (err) => loadFailed.fail(err),
  );
}

/** Reads a page of rows not asked for yet. */
async function readPage(page: number): Promise<void> {
  const mine = generation;
  asked.add(page);
  try {
    const got = api.descriptionPageOf(await api.descriptionList(toApi(query.value), page * PAGE, PAGE));
    if (mine !== generation) return;
    rows.value = placed(rows.value, page * PAGE, got.rows);
    void readPictures(got.rows);
  } catch (err: unknown) {
    if (mine === generation) problem.complain(err);
  }
}

/** The rows from `first` up to `last` are on screen: their pages are read when they were not. */
export function want(first: number, last: number): void {
  for (const page of pagesOf(first, last)) if (!asked.has(page)) void readPage(page);
}

/** Opens the tab's content: the counts and the list. */
export async function open(): Promise<void> {
  await Promise.all([readCounts(), load()]);
}

/** Lists with another query; the picks go. */
function requery(next: Query): Promise<void> {
  query.value = next;
  picked.value = new Set();
  return load();
}

/** Typed in the field: the best match first while words or a sentence are searched, else the newest. */
export function setText(text: string): Promise<void> {
  const q = query.value;
  const searched = text.trim() !== "";
  const sort = searched && q.sort === "newest" && q.text.trim() === "" ? "best" : q.sort;
  return requery({ ...q, text, sort: !searched && sort === "best" ? "newest" : sort });
}
export const setBy = (by: By): Promise<void> => requery({ ...query.value, by });
export const setSort = (sort: api.DescriptionSort): Promise<void> => requery({ ...query.value, sort });
export const setModel = (model: string): Promise<void> => requery({ ...query.value, model });
export const setWhen = (when: When): Promise<void> => requery({ ...query.value, when });
export const setShow = (show: api.Show): Promise<void> => requery({ ...query.value, show });
export const setFolder = (dir: number, dirPath: string): Promise<void> => requery({ ...query.value, dir, dirPath });
/** Takes the search and the filters off, leaving the order. */
export const clearAll = (): Promise<void> =>
  requery({ ...DEFAULT, sort: query.value.sort === "best" ? "newest" : query.value.sort });

/** "Search in the descriptions" from the search field's menu, or "All descriptions" from the viewer: the tab with a search typed, or as it was. */
export function begin(text?: string): void {
  if (text !== undefined) query.value = { ...query.value, text, sort: text.trim() === "" ? query.value.sort : "best" };
  findFocus.value++;
}

// ---- choosing and picking ----

/** The rows read and the files of them in the list's order, worked out once per read. */
let ordered: {
  of: ReadonlyMap<number, api.DescriptionRow>;
  files: readonly number[];
  places: ReadonlyMap<number, number>;
} = {
  of: new Map(),
  files: [],
  places: new Map(),
};

/** The order of the rows read, for the rows as they are now. */
function order(): typeof ordered {
  const of = rows.value;
  if (ordered.of === of) return ordered;
  const sorted = [...of.entries()].sort(([a], [b]) => a - b);
  ordered = { of, files: sorted.map(([, r]) => r.file), places: new Map(sorted.map(([place, r]) => [r.file, place])) };
  return ordered;
}

/** The files of the rows read, in the list's order: what the viewer walks from this tab (board 57). */
export const fileOrder = (): readonly number[] => order().files;

/** The place of a file's row in the list; -1 when its row is not read. */
export const placeOf = (file: number): number => order().places.get(file) ?? -1;

/** The chosen row, once read. */
export const chosenRow = (): api.DescriptionRow | undefined => rows.value.get(cursor.value);

/** Chooses a row by its place, the picks gone; its whole description is read for the side. */
export function choose(place: number): void {
  const count = total.value ?? 0;
  cursor.value = Math.max(0, Math.min(place, count - 1));
  picked.value = new Set();
  editing.value = null;
  void readSide();
}

/** Ctrl and a click: the row picked beside the others, or let go. */
export function flip(place: number): void {
  const row = rows.value.get(place);
  if (!row) return;
  const next = new Set(picked.value.size === 0 ? pickedFiles() : picked.value);
  if (next.has(row.file)) next.delete(row.file);
  else next.add(row.file);
  picked.value = next;
}

/** Shift and a click: the rows from the chosen one to that one; every row (Ctrl+A) picks every picture the query finds. */
export function pickPlaces(places: readonly number[]): void {
  const count = total.value ?? 0;
  if (count > 0 && places.length >= count) {
    void pickEvery();
    return;
  }
  picked.value = new Set(places.flatMap((p) => rows.value.get(p)?.file ?? []));
}

const everyRead = latest();

/** Ctrl+A: every picture the query finds, read before or not; Go hands back their IDs alone (board 113, D6). */
export function pickEvery(): Promise<void> {
  const mine = generation;
  return everyRead.read(
    () => api.descriptionFiles(toApi(query.value)),
    (ids) => {
      if (mine === generation) picked.value = new Set(ids);
    },
    problem.complain,
  );
}

/** Escape: nothing picked, the chosen row staying; false when nothing was. */
export function unpick(): boolean {
  if (picked.value.size === 0) return false;
  picked.value = new Set();
  return true;
}

/** The files picked: those picked with Ctrl or Shift, else the chosen one. */
export function pickedFiles(): number[] {
  if (picked.value.size > 0) return [...picked.value];
  const row = chosenRow();
  return row ? [row.file] : [];
}

const sideRead = latest();

/** Reads the chosen file's whole description for the side. */
export async function readSide(): Promise<void> {
  const row = chosenRow();
  if (!row) {
    side.value = null;
    void dt.readSuggested(0);
    return;
  }
  const file = row.file;
  void dt.readSuggested(file);
  await sideRead.read(
    () => api.readDescription(file),
    (description) => (side.value = { file, description }),
    (err) => problem.complain(err),
  );
}

// ---- edit, describe again, copy, open ----

/** Edit: the side's text in a field, your words or the model's to start from. */
export function startEdit(): void {
  const now = side.value;
  if (now) editing.value = now.description.text;
}

export const cancelEdit = (): void => void (editing.value = null);

/** Save: your words in place of the model's, shown and searched. */
export async function saveEdit(): Promise<void> {
  const now = side.value;
  const text = editing.value;
  if (!now || text === null) return;
  if (await problem.attempt(() => api.editDescription(now.file, text))) {
    editing.value = null;
    await Promise.all([readSide(), load(), readCounts()]);
  }
}

/** Takes your words away: the model's description is shown again. */
export async function removeEdit(): Promise<void> {
  const now = side.value;
  if (now && (await problem.attempt(() => api.removeDescription(now.file))))
    await Promise.all([readSide(), load(), readCounts()]);
}

/** Whether any of the files has your words in place of the model's, as the rows read say. */
function anyEdited(files: readonly number[]): boolean {
  const set = new Set(files);
  return [...rows.value.values()].some((r) => r.edited && set.has(r.file));
}

/** Describe again: over your words it asks first; then board 97's ask, with the count. */
export function describeAgain(files: readonly number[] = pickedFiles()): void {
  if (files.length === 0) return;
  if (anyEdited(files)) againOverYours.value = files;
  else ask.askAgain(files);
}

/** Yes to Describe again over your words: board 97's ask. */
export function againAnyway(): void {
  const files = againOverYours.value;
  againOverYours.value = null;
  if (files) ask.askAgain(files);
}

export const keepYours = (): void => void (againOverYours.value = null);

/** Copy the descriptions: the picked rows' texts, one a line. */
export async function copyPicked(): Promise<void> {
  const files = new Set(pickedFiles());
  const texts = [...rows.value.values()].filter((r) => files.has(r.file) && r.text !== "").map((r) => r.text);
  if (texts.length > 0 && (await problem.attempt(() => api.copyText(texts.join("\n")))))
    say({ kind: "descriptionCopied" });
}

// ---- kept with the tab ----

const BYS: readonly By[] = ["words", "meaning"];
const isBy = (v: unknown): v is By => BYS.some((b) => b === v);
const isWhen = (v: unknown): v is When => WHENS.some((w) => w === v);
const isShow = (v: unknown): v is api.Show => api.SHOWS.some((x) => x === v);
const isSort = (v: unknown): v is api.DescriptionSort => api.DESCRIPTION_SORTS.some((x) => x === v);

/** What the tab keeps between runs: the choices, not the text nor the folder. */
export function kept(): string {
  const { by, sort, model, when, show } = query.value;
  return JSON.stringify({ by, sort, model, when, show });
}

/** Takes back what was kept; what does not read stays as it is by default. */
export function restore(text: string): void {
  let v: unknown;
  try {
    v = JSON.parse(text);
  } catch {
    return;
  }
  if (typeof v !== "object" || v === null) return;
  const get = (key: string): unknown => Reflect.get(v, key);
  const [by, sort, model, when, show] = [get("by"), get("sort"), get("model"), get("when"), get("show")];
  query.value = {
    ...DEFAULT,
    by: isBy(by) ? by : DEFAULT.by,
    sort: isSort(sort) ? sort : DEFAULT.sort,
    model: typeof model === "string" ? model : DEFAULT.model,
    when: isWhen(when) ? when : DEFAULT.when,
    show: isShow(show) ? show : DEFAULT.show,
  };
}

// ---- the count for the sidebar ----

/** While descriptions are written and the tab is not shown, the counts are read at most this often. */
export const COUNT_EVERY_MS = 3000;

let stops: (() => void)[] = [];
let held: ReturnType<typeof setTimeout> | undefined;

/** Reads the counts for the sidebar's row (board 96, D2). A failure leaves them as they were: the sidebar is no place for it. */
export async function recount(): Promise<void> {
  try {
    counts.value = await api.descriptionCounts();
  } catch {
    // read again after the next description
  }
}

/** Counts once COUNT_EVERY_MS after the first change, however many follow. */
function recountSoon(): void {
  if (held !== undefined) return;
  held = setTimeout(() => {
    held = undefined;
    void recount();
  }, COUNT_EVERY_MS);
}

/** Descriptions were written: the counts read again, at once with the list and the side while the tab is open, else a little later. */
function changed(isOpen: () => boolean): void {
  if (!isOpen()) {
    recountSoon();
    return;
  }
  void readCounts();
  if (editing.value === null) void Promise.all([load(), readSide()]);
}

/** Counts now for the sidebar, and listens to descriptions.changed. */
export function listen(isOpen: () => boolean): void {
  stops.forEach((stop) => stop());
  void recount();
  stops = [api.onDescriptionsChanged(() => changed(isOpen))];
}

/** Opens the picked pictures in a browser tab, as a search's results, under the title and the line the view gives. */
export async function openPicked(files: readonly number[], view: GroupView): Promise<void> {
  openGroupView(await api.rows([...files]), view);
}

// The Descriptions tab (board 96): it opens on a text to search for, reads when it comes on screen and again when
// it is opened on another text, and keeps its choices between runs.
screen("descriptions", { shown: () => void open(), again: () => void load(), aim: begin, kept, restore, closed });

// Kept up to date with Go (live.ts).
live("descriptionsview", { listen: () => listen(descriptionsShown), after: ["describing"] });
