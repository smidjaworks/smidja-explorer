// Sorting, finding and filtering a list (design board 50): one pattern for
// the tag manager's tags and possible duplicates, Review and Duplicates.
// A heading press sorts by its column, a second press turns the order; a
// first press sorts names A to Z and counts most first. Each list keeps its
// sort and filters in the settings under its name (not the find text) and
// reads them back when it opens. The find folds as search folds (NFKC, lower
// case). Up, Down, Home and End choose a row; the row chosen stays while it
// is still in the list, else the first is chosen.

import { batch, signal, type Signal } from "@preact/signals";
import { useEffect, useRef } from "preact/hooks";
import * as api from "./api";
import * as s from "./state";
import type { ListCell } from "./ui";

/** The way a column sorts. */
export type Dir = "ascending" | "descending";

/** The column a list is sorted by and its way; key "" is the list's own order. */
export interface Sort<K extends string> {
  readonly key: K | "";
  readonly dir: Dir;
}

/** The sort after a press on a heading: its column, its first way; the column in use turns. */
export function press<K extends string>(now: Sort<K>, key: K, first: Dir): Sort<K> {
  if (now.key !== key) return { key, dir: first };
  return { key, dir: now.dir === "ascending" ? "descending" : "ascending" };
}

/** A name as the find and the sort compare it: NFKC, lower case, one space between words. */
export const fold = (text: string): string => text.normalize("NFKC").toLowerCase().trim().replace(/\s+/g, " ");

/** Whether one of the names holds the find text; an empty find holds everything. */
export function holds(find: string, names: readonly string[]): boolean {
  const want = fold(find);
  return want === "" || names.some((n) => fold(n).includes(want));
}

/** Two values of a column: text folded, then as written; numbers as numbers. */
export function compareValues(a: string | number, b: string | number): number {
  if (typeof a === "number" && typeof b === "number") return a - b;
  const x = fold(String(a));
  const y = fold(String(b));
  return x < y ? -1 : x > y ? 1 : String(a).localeCompare(String(b));
}

/** What each column sorts by, by its key. */
export type Columns<T, K extends string> = Readonly<Record<K, (row: T) => string | number>>;

/** The rows in the sort's order, ties by name, then as they came; the rows as they came without a key. */
export function sortRows<T, K extends string>(
  rows: readonly T[],
  sort: Sort<K>,
  columns: Columns<T, K>,
  name: (row: T) => string,
): T[] {
  const key = sort.key;
  if (key === "") return [...rows];
  const by = columns[key];
  const way = sort.dir === "ascending" ? 1 : -1;
  return rows
    .map((row, at) => ({ row, at }))
    .sort((a, b) => way * compareValues(by(a.row), by(b.row)) || compareValues(name(a.row), name(b.row)) || a.at - b.at)
    .map((x) => x.row);
}

/** The place a key moves the choice to among `count` rows from `at`: Up, Down, Home, End; undefined for any other key. */
export function moveIn(key: string, at: number, count: number): number | undefined {
  if (count === 0) return undefined;
  const last = count - 1;
  if (key === "Home") return 0;
  if (key === "End") return last;
  if (key === "ArrowDown") return at < 0 ? 0 : Math.min(last, at + 1);
  if (key === "ArrowUp") return at < 0 ? 0 : Math.max(0, at - 1);
  return undefined;
}

/**
 * The arrow keys of a list: moves the choice among the rows and calls
 * `choose` with the row; Enter calls `open` with the row chosen. Says
 * whether it used the key.
 */
export function onListKey<T>(
  event: KeyboardEvent,
  rows: readonly T[],
  at: number,
  choose: (row: T) => void,
  open?: (row: T) => void,
): boolean {
  if (event.ctrlKey || event.altKey || event.metaKey) return false;
  const row = rows[at];
  if (event.key === "Enter" && open && row !== undefined) {
    event.preventDefault();
    open(row);
    return true;
  }
  const next = moveIn(event.key, at, rows.length);
  const target = next === undefined ? undefined : rows[next];
  if (target === undefined) return false;
  event.preventDefault();
  choose(target);
  return true;
}

/** Puts the focus on the row chosen in a list, once it is drawn: Tab and the arrow keys stay on it. */
export function focusChosen(list: HTMLElement | null): void {
  queueMicrotask(() => list?.querySelector<HTMLElement>("[data-chosen='true']")?.focus());
}

// ---- the state of one list ----

/** The state of one list: its sort, its filters by name, its find text. */
export interface ListState<K extends string, F extends string> {
  readonly name: string;
  readonly sort: Signal<Sort<K>>;
  readonly filters: Signal<Readonly<Record<F, string>>>;
  readonly find: Signal<string>;
  /** Reads what the settings keep of the list, once they have arrived; keys and values it does not know are left out. */
  restore(): void;
  /** A press on a heading; the list is kept. */
  press(key: K, first: Dir): void;
  /** Sets one filter, "" for off; the list is kept. */
  filter(name: F, value: string): void;
}

/** The state of one list, by its name in the settings, its sort keys and its filters with their starting values. */
export function listState<K extends string, F extends string>(
  name: string,
  keys: readonly K[],
  start: Sort<K>,
  none: Readonly<Record<F, string>>,
): ListState<K, F> {
  const sort = signal<Sort<K>>(start);
  const filters = signal<Readonly<Record<F, string>>>(none);
  const find = signal("");
  const keep = (): void =>
    saveList(name, { sort: sort.value.key, desc: sort.value.dir === "descending", filters: { ...filters.value } });
  return {
    name,
    sort,
    filters,
    find,
    restore() {
      const kept = s.info.value?.settings?.lists?.[name];
      if (!kept) return;
      batch(() => {
        sort.value = keyIn(keys, kept.sort) ? { key: kept.sort, dir: kept.desc ? "descending" : "ascending" } : start;
        filters.value = filtersIn(none, kept.filters ?? {});
      });
    },
    press(key, first) {
      sort.value = press(sort.value, key, first);
      keep();
    },
    filter(which, value) {
      filters.value = { ...filters.value, [which]: value };
      keep();
    },
  };
}

/** Whether a stored key is one of the list's. */
const keyIn = <K extends string>(keys: readonly K[], key: string): key is K => keys.some((k) => k === key);

/** The filters kept, over their starting values: only the names the list has. */
function filtersIn<F extends string>(
  none: Readonly<Record<F, string>>,
  kept: Readonly<Record<string, string | undefined>>,
): Record<F, string> {
  const known: Record<string, string> = {};
  for (const which of Object.keys(none)) {
    const value = kept[which];
    if (value !== undefined) known[which] = value;
  }
  return { ...none, ...known };
}

let saves: Promise<unknown> = Promise.resolve(); // one save after another: each writes every list

/** Stores how a list is shown, and keeps it in the settings shown; a failure is only logged: the list works without it. */
function saveList(name: string, view: api.ListView): void {
  saves = saves.then(() =>
    api.saveList(name, view).then(
      () => {
        const boot = s.info.value;
        if (boot)
          s.info.value = { ...boot, settings: { ...boot.settings, lists: { ...boot.settings.lists, [name]: view } } };
      },
      (err: unknown) => console.warn("the list's sort was not kept", err),
    ),
  );
}

// ---- the headings ----

/** One heading: its text, and the column it sorts by with its first way; none for a column that does not sort. */
export interface Heading<K extends string> {
  label: string;
  key?: K;
  first?: Dir;
  mono?: boolean;
}

/** The header cells of a list: each heading with a key is a button that sorts, the arrow on the column in use. */
export function headCells<K extends string, F extends string>(
  heads: readonly Heading<K>[],
  list: ListState<K, F>,
  after?: () => void,
): ListCell[] {
  const now = list.sort.value;
  return heads.map((h): ListCell => {
    const key = h.key;
    const cell: ListCell = { text: h.label, ...(h.mono ? { mono: true } : {}) };
    if (key === undefined) return cell;
    return {
      ...cell,
      onClick: () => {
        list.press(key, h.first ?? "ascending");
        after?.();
      },
      ...(now.key === key ? { sort: now.dir } : {}),
    };
  });
}

// ---- the row chosen ----

/**
 * After a change of the find, a filter or the sort (`deps`), keeps the row
 * chosen while it is listed, else chooses the first (board 50). The first
 * drawing changes nothing.
 */
export function useKeepChosen<T>(
  rows: readonly T[],
  isChosen: (row: T) => boolean,
  choose: (row: T) => void,
  deps: readonly unknown[],
): void {
  const drawn = useRef(false);
  useEffect(() => {
    if (!drawn.current) {
      drawn.current = true;
      return;
    }
    const first = rows[0];
    if (first !== undefined && !rows.some(isChosen)) choose(first);
  }, deps);
}
