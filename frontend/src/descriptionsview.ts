// The list of the Descriptions tab (boards 96 and 239): the pictures the
// query finds, read a page of 200 at a time as they come on screen, the
// chosen one, and the ones picked beside it with Ctrl and Shift, as in
// Explorer. A new query starts the list again; a change in Go reads it
// again in place: what is picked, chosen and on screen stays. While
// Reading walks it (descriptionsreading.ts) the list is held: its order
// stays as it was, and rows are read by their files. The query itself is in
// descriptionsquery.ts, the view in descriptionslook.ts, the tab in
// descriptionstab.ts.

import { batch, signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import * as ask from "./describeask";
import { toTop } from "./descriptionslook";
import { DEFAULT, toApi, type By, type Query, type When } from "./descriptionsquery";
import * as dt from "./descriptiontags";
import { latest } from "./latest";
import { say } from "./notice";
import * as problem from "./problem";
import type { GroupView } from "./similar";
import { openGroupView } from "./tabs";

/** How many rows one read asks for. */
export const PAGE = 200;
/** How many rows one read asks for by their files, while the list is held. */
export const RUN = 50;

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
/** The question before Describe again over your words: the files; null while none is open. */
export const againOverYours = signal<readonly number[] | null>(null);
/** Goes up when the search field is to take the keys (Ctrl F). */
export const findFocus = signal(0);
/** Why the last read failed, in place of the list with Try again (board 75). */
export const loadFailed = failure();

/** The pages a span of places falls in, from `first` up to, not including, `last`. */
export function pagesOf(first: number, last: number): number[] {
  if (last <= first) return [];
  const out: number[] = [];
  for (let p = Math.floor(first / PAGE); p <= Math.floor((last - 1) / PAGE); p++) out.push(p);
  return out;
}

let generation = 0; // a new read of the list starts a new one; older answers are dropped
let asked = new Set<number>(); // the pages asked for
let listed: Query | null = null; // the query of the rows held
let onScreen: readonly [first: number, last: number] = [0, 0]; // the rows drawn last
const listRead = latest();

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
  have: ReadonlyMap<number, api.FileRow>,
  list: Iterable<api.DescriptionRow>,
): ReadonlyMap<number, api.FileRow> {
  const wanted = new Set([...list].map((r) => r.file));
  if ([...have.keys()].every((id) => wanted.has(id))) return have;
  return new Map([...have].filter(([id]) => wanted.has(id)));
}

/** Reads the pictures of a page's rows. */
async function readPictures(list: Iterable<api.DescriptionRow>): Promise<void> {
  const files = [...list].map((r) => r.file).filter((f) => !pictures.value.has(f));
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

/** Reads these pages of the list together and shows them in place of the rows held; `then` says where the chosen row went. */
function readList(
  pages: readonly number[],
  then: (rows: ReadonlyMap<number, api.DescriptionRow>) => void,
): Promise<void> {
  const mine = ++generation;
  const q = query.value;
  void dt.readLike(q.text, q.by === "meaning");
  return listRead.read(
    () => Promise.all(pages.map((page) => api.descriptionList(toApi(q), page * PAGE, PAGE))),
    (got) => {
      if (mine !== generation) return;
      const read = got.map(api.descriptionPageOf);
      let next: ReadonlyMap<number, api.DescriptionRow> = new Map();
      read.forEach((page, i) => (next = placed(next, (pages[i] ?? 0) * PAGE, page.rows)));
      loadFailed.dismiss();
      asked = new Set(pages);
      listed = q;
      batch(() => {
        total.value = read[0]?.total ?? 0;
        then(next);
        rows.value = next;
      });
      pictures.value = picturesOf(pictures.value, next.values());
      void readPictures(next.values());
    },
    (err) => {
      if (q.group !== 0 && api.toApiError(err).reason === api.REASON_LOOKALIKE_GROUP)
        void setGroup(0); // the groups were made again
      else loadFailed.fail(err);
    },
  );
}

/** The place of a file among these rows; undefined when it is not among them. */
const placeIn = (list: ReadonlyMap<number, api.DescriptionRow>, file: number | undefined): number | undefined =>
  [...list].find(([, r]) => r.file === file)?.[0];

/** A place kept within the list as long as it is now. */
const within = (place: number): number => Math.max(0, Math.min(place, (total.value ?? 0) - 1));

/** Reads the list of a new query from its top, nothing picked; the chosen file stays chosen when it is still on the first page. */
export function load(): Promise<void> {
  const file = chosenRow()?.file;
  onScreen = [0, 0];
  return readList([0], (next) => {
    toTop();
    cursor.value = placeIn(next, file) ?? 0;
    picked.value = new Set();
  });
}

/** Reads the list again where it stands: the first page, the chosen row's and those on screen. The picks stay, and the chosen file, or its place when the file went. */
export async function reload(): Promise<void> {
  const file = chosenRow()?.file;
  const pages = new Set([0, ...pagesOf(cursor.value, cursor.value + 1), ...pagesOf(...onScreen)]);
  await readList([...pages], (next) => (cursor.value = within(placeIn(next, file) ?? cursor.value)));
  want(...onScreen); // scrolled on meanwhile
}

/** Reads the list as the tab comes on screen: in place when it is the query shown already, else from its top. */
export const openList = (): Promise<void> => (listed === query.value ? reload() : load());

/** Reads a page of rows not asked for yet. */
async function readPage(page: number): Promise<void> {
  const mine = generation;
  asked.add(page);
  try {
    const got = api.descriptionPageOf(await api.descriptionList(toApi(query.value), page * PAGE, PAGE));
    if (mine !== generation || held) return;
    rows.value = placed(rows.value, page * PAGE, got.rows);
    void readPictures(got.rows);
  } catch (err: unknown) {
    if (mine === generation) problem.complain(err);
  }
}

/** The rows from `first` up to `last` are on screen: they are read when they were not. */
export function want(first: number, last: number): void {
  if (held) {
    void readRun(held, first, last);
    return;
  }
  onScreen = [first, last];
  for (const page of pagesOf(first, Math.min(last, total.value ?? last))) if (!asked.has(page)) void readPage(page);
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
/** Lists only a description group's pictures (board 241), or every description with 0; the search and the filters stay. */
export const setGroup = (group: number, groupText = ""): Promise<void> =>
  group === query.value.group ? Promise.resolve() : requery({ ...query.value, group, groupText });
/** Takes the search and the filters off, leaving the order. */
export const clearAll = (): Promise<void> =>
  requery({ ...DEFAULT, sort: query.value.sort === "best" ? "newest" : query.value.sort });

// ---- the order, and holding it while Reading walks the list ----

/** The files of the list in its order, and the place of each. */
interface Order {
  files: readonly number[];
  places: ReadonlyMap<number, number>;
}

const orderOf = (files: readonly number[]): Order => ({ files, places: new Map(files.map((f, i) => [f, i])) });

let held: Order | null = null; // the whole list's order while Reading walks it
let heldAsked = new Set<number>(); // the files whose rows were asked for while it was held
let stale = false; // the list changed while it was held
const holdRead = latest();

/** The rows read and the files of them in the list's order, worked out once per read. */
let read: Order & { of: ReadonlyMap<number, api.DescriptionRow> } = { of: new Map(), files: [], places: new Map() };

/** The order of the list while it is held, else that of the rows read. */
function order(): Order {
  const of = rows.value;
  if (held) return held;
  if (read.of === of) return read;
  const sorted = [...of.entries()].sort(([a], [b]) => a - b);
  read = { of, files: sorted.map(([, r]) => r.file), places: new Map(sorted.map(([place, r]) => [r.file, place])) };
  return read;
}

/** The files of the list in its order, every one once it is held, else those of the rows read: what the viewer walks from this tab (board 57). */
export const fileOrder = (): readonly number[] => order().files;

/** The place of a file in the list; -1 when its row is not read. */
export const placeOf = (file: number): number => order().places.get(file) ?? -1;

/** The file at a place of the list; undefined when its row is not read. */
export const fileAt = (place: number): number | undefined => (held ? held.files[place] : rows.value.get(place)?.file);

/** Holds the order as it is now, the rows not read yet too: a description corrected meanwhile keeps its place (board 239). */
export function hold(): Promise<void> {
  if (held) return Promise.resolve();
  const mine = generation;
  heldAsked = new Set();
  if (rows.value.size >= (total.value ?? 0)) {
    held = orderOf(fileOrder());
    return Promise.resolve();
  }
  return holdRead.read(
    () => api.descriptionFiles(toApi(query.value)),
    (files) => {
      if (mine === generation) take(files);
    },
    problem.complain,
  );
}

/** Holds these files, the rows read put at their places; the chosen one stays in its place when it went from the list meanwhile. */
function take(files: readonly number[]): void {
  const chosen = chosenRow()?.file;
  const at = cursor.value;
  const all =
    chosen === undefined || files.includes(chosen) ? files : [...files.slice(0, at), chosen, ...files.slice(at)];
  const next = orderOf(all);
  const moved = new Map<number, api.DescriptionRow>();
  for (const [place, r] of rows.value) {
    const to = next.places.get(r.file);
    if (to !== place) stale = true;
    if (to !== undefined) moved.set(to, r);
  }
  held = next;
  batch(() => {
    total.value = all.length;
    rows.value = moved;
    if (chosen !== undefined) cursor.value = next.places.get(chosen) ?? at;
  });
}

/** Reads the rows of these files into their places, while the list is as it was. */
async function readFiles(files: readonly number[]): Promise<void> {
  const mine = generation;
  const got = await api.descriptionRowsOf(toApi(query.value), files);
  if (mine !== generation) return;
  const next = new Map(rows.value);
  for (const r of got) {
    const place = placeOf(r.file);
    if (place >= 0) next.set(place, r);
  }
  rows.value = next;
  stale = true; // read without its score, and maybe no longer found
  await readPictures(got);
}

/** Reads the rows of a held list around these places, a run at a time, each once. */
async function readRun({ files }: Order, first: number, last: number): Promise<void> {
  const from = Math.floor(first / RUN) * RUN;
  const missing = files
    .slice(from, Math.ceil(last / RUN) * RUN)
    .filter((f, i) => !rows.value.has(from + i) && !heldAsked.has(f));
  if (missing.length === 0) return;
  for (const f of missing) heldAsked.add(f);
  try {
    await readFiles(missing);
  } catch (err: unknown) {
    for (const f of missing) heldAsked.delete(f); // asked again the next time they are near
    problem.complain(err);
  }
}

/** Reads a file's row again in its place; the list itself is read again once it is let go. */
export async function refresh(file: number): Promise<void> {
  stale = true;
  await problem.attempt(() => readFiles([file]));
}

/** Files leave the list this moment, held or not, as they are hidden: the rows after them move up, and the chosen one's place is taken by the next. */
export function without(gone: (file: number) => boolean): void {
  const out = fileOrder().filter(gone);
  if (out.length === 0) return;
  const places = out.map(placeOf);
  const moved = (place: number): number => place - places.filter((p) => p < place).length;
  const next = new Map([...rows.value].filter(([, r]) => !gone(r.file)).map(([place, r]) => [moved(place), r]));
  const at = moved(cursor.value);
  if (held) held = orderOf(held.files.filter((f) => !gone(f)));
  stale = true;
  batch(() => {
    total.value = Math.max(0, (total.value ?? 0) - out.length);
    rows.value = next;
    cursor.value = within(at);
    picked.value = new Set([...picked.value].filter((f) => !gone(f)));
  });
}

/** Files are hidden this moment, as their pictures' rows say: which of the list they are. */
export const goneBy =
  (gone: (row: Pick<api.FileRow, "id" | "nsfw">) => boolean) =>
  (file: number): boolean =>
    gone({ id: file, nsfw: pictures.value.get(file)?.nsfw ?? "" });

/** The list changed while it is held: read again once it is let go. */
export const touch = (): void => void (stale = true);

/** Lets the order go, reading the list again in place when it changed meanwhile. */
export function letGo(): Promise<void> {
  const changed = stale;
  drop();
  return changed ? reload() : Promise.resolve();
}

/** Lets the order go without reading the list: another list is read, or the tab closes. */
export function drop(): void {
  holdRead.drop();
  held = null;
  stale = false;
}

/**
 * The tab was closed: the rows past the first page go, but for the chosen one, and the pictures of those
 * that went. Opened again, the tab shows the first page at once and reads it afresh as before.
 */
export function trim(): void {
  drop();
  const kept = new Map([...rows.value].filter(([place]) => place < PAGE || place === cursor.value));
  if (kept.size === rows.value.size) return;
  asked = new Set([0]);
  rows.value = kept;
  pictures.value = picturesOf(pictures.value, kept.values());
}

// ---- choosing and picking ----

/** The chosen row, once read. */
export const chosenRow = (): api.DescriptionRow | undefined => rows.value.get(cursor.value);

/** Moves to a row by its place, the picks staying: as Reading and the viewer walk. */
export const moveTo = (place: number): void => void (cursor.value = within(place));

/** Chooses a row by its place, the picks gone. */
export function choose(place: number): void {
  moveTo(place);
  picked.value = new Set();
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
  const q = query.value;
  return everyRead.read(
    () => api.descriptionFiles(toApi(q)),
    (ids) => {
      if (q === query.value) picked.value = new Set(ids);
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

// ---- describe again, copy, open ----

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

/** The files picked in the list's order; those whose rows are not read come after the others. */
function pickedInOrder(): number[] {
  const files = pickedFiles();
  if (files.length === total.value) return files; // every one, as Go listed them
  const at = (file: number): number => order().places.get(file) ?? Number.MAX_SAFE_INTEGER;
  return files.sort((a, b) => at(a) - at(b));
}

/** Copy the descriptions: the picked pictures' whole texts, one a line, read again since a row searched holds a part of its text. */
export async function copyPicked(): Promise<void> {
  const files = pickedInOrder();
  const whole = { ...toApi(query.value), text: "" };
  const copied = await problem.attempt(async () => {
    const texts = (await api.descriptionRowsOf(whole, files)).map((r) => r.text).filter((text) => text !== "");
    if (texts.length > 0) await api.copyText(texts.join("\n"));
  });
  if (copied) say({ kind: "descriptionCopied" });
}

/** Opens the picked pictures in a browser tab, as a search's results, under the title and the line the view gives. */
export async function openPicked(files: readonly number[], view: GroupView): Promise<void> {
  openGroupView(await api.rows([...files]), view);
}
