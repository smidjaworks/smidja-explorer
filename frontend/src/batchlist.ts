// The Batches tab (design board 52): every batch of the library folders,
// found, filtered and sorted in Go. The tab reads what the list counts once
// per query, then the rows a page of 200 at a time as they come on screen;
// a row not read yet keeps its place, empty. Sorted by date the rows are
// grouped by month; sorted by anything else the list is flat. The sort and
// the filters are kept with the tab between runs, the find is not.

import { computed, signal } from "@preact/signals";
import * as api from "./api";
import { failure } from "./apiError";
import { menuState } from "./menus";
import { firstPageAnd, pageAsks, picturesOf, placed, readPictures } from "./placedrows";
import * as problem from "./problem";
import { batchesShown, screen } from "./tabs";
import { live } from "./live";

/** How many batches one read asks for. */
export const PAGE = 200;

/** The list as it first opens: every batch, the newest first. */
export const DEFAULT: api.BatchListQuery = { find: "", site: "", when: "all", sort: "date", ascending: false };

/** The When filter's choices, in the order of the board. */
export const WHENS: readonly api.BatchWhen[] = ["today", "week", "month", "year", "all"];

/** What the tab lists. */
export const query = signal<api.BatchListQuery>(DEFAULT);
/** What the list counts; null until the first answer. */
export const summary = signal<api.BatchSummary | null>(null);
/** The rows read, by their place in the list. */
export const rows = signal<ReadonlyMap<number, api.Batch>>(new Map());
/** The place of the chosen row. */
export const cursor = signal(0);
/** The rows of the rows' small pictures (board 57), by file, as they are read. */
export const pictures = signal<ReadonlyMap<number, api.FileRow>>(new Map());
/** The open menu of a row, at the pointer; null while none is open. */
export const { menu, open: openMenu, close: closeMenu } = menuState<{ batch: api.Batch }>();
/** Goes up when the find field is to take the keys (Ctrl K). */
export const findFocus = signal(0);

/** A run of rows under one heading: a month, or the whole flat list. */
export interface Run {
  key: string;
  /** The month's first moment; undefined for the flat list. */
  startMs: number | undefined;
  /** The places of its rows in the list. */
  places: readonly number[];
}

/** The runs of a list: a month each while sorted by date, else one run of every row. */
export function runsOf(sum: api.BatchSummary): Run[] {
  const places = (from: number, count: number): number[] => Array.from({ length: count }, (_, i) => from + i);
  if (sum.months.length === 0) return [{ key: "all", startMs: undefined, places: places(0, sum.total) }];
  let from = 0;
  return sum.months.map((m) => {
    const run: Run = { key: `month-${m.startMs}`, startMs: m.startMs, places: places(from, m.batches) };
    from += m.batches;
    return run;
  });
}

/** The runs of the list shown. */
export const runs = computed<readonly Run[]>(() => (summary.value ? runsOf(summary.value) : []));

/** The order a heading's first press sorts in: names A to Z, dates and counts most first (board 50, Q3). */
export const firstWay = (sort: api.BatchSort): boolean => sort === "site" || sort === "name";

/** The query after a heading is pressed: the same column turns the order, another sorts by it its first way. */
export function sortedBy(q: api.BatchListQuery, sort: api.BatchSort): api.BatchListQuery {
  if (q.sort === sort) return { ...q, ascending: !q.ascending };
  return { ...q, sort, ascending: firstWay(sort) };
}

let generation = 0; // a new query or a change starts a new one; older answers are dropped
const pages = pageAsks(PAGE);

/** The small pictures of these batches, by file. */
const filesOf = (list: readonly api.Batch[]): number[] => list.flatMap((b) => b.pictures ?? []);

/** The place for the chosen row after a new list: where the batch chosen before is, else the first. */
function chosenAfter(id: number | undefined, first: readonly api.Batch[]): number {
  const at = id === undefined ? -1 : first.findIndex((b) => b.id === id);
  return Math.max(0, at);
}

/** Why the last read of the list failed, drawn in place of it with Try again (board 75); null once one works. */
export const loadFailed = failure();

/** Reads the list again: what it counts and its first page; the chosen batch stays chosen when it is still near the top. */
export async function load(): Promise<void> {
  const mine = ++generation;
  pages.reset([0]);
  const q = query.value;
  const chosen = rows.value.get(cursor.value)?.id;
  try {
    const [sum, first] = await Promise.all([api.batchSummary(q), api.batchList(q, 0, PAGE)]);
    if (mine !== generation) return;
    loadFailed.dismiss();
    summary.value = sum;
    pictures.value = picturesOf(pictures.value, filesOf([...rows.value.values(), ...first]));
    rows.value = placed(new Map(), 0, first);
    cursor.value = chosenAfter(chosen, first);
    void readPictures(pictures, filesOf(first));
  } catch (err) {
    if (mine === generation) loadFailed.fail(err);
  }
}

/** Reads a page of rows. */
async function readPage(page: number): Promise<void> {
  const mine = generation;
  try {
    const list = await api.batchList(query.value, page * PAGE, PAGE);
    if (mine !== generation) return;
    rows.value = placed(rows.value, page * PAGE, list);
    void readPictures(pictures, filesOf(list));
  } catch (err) {
    if (mine !== generation) return;
    pages.failed(page);
    problem.complain(err);
  }
}

/**
 * The tab was closed: the rows past the first page go, but for the chosen one, and the pictures of those
 * that went. Opened again, the tab shows the first page at once and reads it afresh as before.
 */
export function closed(): void {
  const kept = firstPageAnd(rows.value, PAGE, cursor.value);
  if (kept === rows.value) return;
  pages.reset([0]);
  rows.value = kept;
  pictures.value = picturesOf(pictures.value, filesOf([...kept.values()]));
}

/** The rows from `first` up to `last` are on screen: their pages are read when they were not. */
export function want(first: number, last: number): void {
  for (const page of pages.want(first, last)) void readPage(page);
}

/** Lists with another query. */
function requery(next: api.BatchListQuery): Promise<void> {
  query.value = next;
  return load();
}

export const setFind = (find: string): Promise<void> => requery({ ...query.value, find });
export const setSite = (site: string): Promise<void> => requery({ ...query.value, site });
export const setWhen = (when: api.BatchWhen): Promise<void> => requery({ ...query.value, when });
/** Takes the site and When off, leaving the find and the sort. */
export const clearFilters = (): Promise<void> => requery({ ...query.value, site: DEFAULT.site, when: DEFAULT.when });
/** A heading was pressed. */
export const sortBy = (sort: api.BatchSort): Promise<void> => requery(sortedBy(query.value, sort));

/** Chooses a row by its place. */
export function choose(place: number): void {
  const total = summary.value?.total ?? 0;
  cursor.value = Math.max(0, Math.min(place, total - 1));
}

/** The chosen row's batch, once read. */
export const chosen = (): api.Batch | undefined => rows.value.get(cursor.value);

// ---- kept with the tab ----

const isWhen = (v: unknown): v is api.BatchWhen => WHENS.some((w) => w === v);
const SORTS: readonly api.BatchSort[] = ["date", "site", "files", "name"];
const isSort = (v: unknown): v is api.BatchSort => SORTS.some((x) => x === v);

/** What the tab keeps between runs: the sort and the filters, not the find (board 50, Q2). */
export function kept(): string {
  const { site, when, sort, ascending } = query.value;
  return JSON.stringify({ site, when, sort, ascending });
}

/** Takes back what was kept; anything that does not read stays as it is by default. */
export function restore(text: string): void {
  let v: unknown;
  try {
    v = JSON.parse(text);
  } catch {
    return;
  }
  if (typeof v !== "object" || v === null) return;
  const site: unknown = Reflect.get(v, "site");
  const when: unknown = Reflect.get(v, "when");
  const sort: unknown = Reflect.get(v, "sort");
  const ascending: unknown = Reflect.get(v, "ascending");
  query.value = {
    find: "",
    site: typeof site === "string" ? site : DEFAULT.site,
    when: isWhen(when) ? when : DEFAULT.when,
    sort: isSort(sort) ? sort : DEFAULT.sort,
    ascending: typeof ascending === "boolean" ? ascending : DEFAULT.ascending,
  };
}

// The Batches tab (board 52): it reads when it comes on screen, and keeps its sort and filters between runs.
screen("batches", { shown: () => void load(), kept, restore, closed });

// Kept up to date with Go (live.ts).
const loadShown = (): void => {
  if (batchesShown()) void load();
};

live("batchlist", {
  readAgain: loadShown,
  onSources: loadShown,
  onHiding: (gone) => void (pictures.value = new Map([...pictures.value].filter(([, r]) => !gone(r)))),
});
