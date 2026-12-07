// How the rows inside the sidebar's sections and the kinds of tags are
// ordered (board 123): by a rule (by name, by count) or in the owner's
// order, set in Settings › Sidebar or Settings › Tags and by a drag of a
// row in the sidebar. Go stores and checks them (Settings.ItemOrders);
// this module reads them, puts rows in order and keeps a change. The pins,
// the collections and the saved views keep their own positions in Go and
// are not here.

import * as api from "./api";
import { arranged, movedAmongShown } from "./arranged";
import * as problem from "./problem";
import * as boot from "./boot";

/** How a list's rows are ordered. */
export type Sort = "name" | "count" | "own";

/** The lists whose order is kept here. */
export type List = "work" | "pictures" | "library" | "medium" | "sites" | "pc" | "tags" | "kinds";

/** The lists the sidebar's Back to the defaults puts back: all but the kinds, which Settings › Tags sets. */
export const SIDEBAR_LISTS: readonly List[] = ["work", "pictures", "library", "medium", "sites", "pc", "tags"];

/** The sorts each list offers, its default first, as Go checks them (api.ItemOrderLists). */
export const SORTS: Readonly<Record<List, readonly Sort[]>> = {
  work: ["own"],
  pictures: ["own"],
  library: ["name", "own"],
  medium: ["own"],
  sites: ["count", "name", "own"],
  pc: ["own"],
  tags: ["count", "name"],
  kinds: ["own"],
};

const ALL_SORTS: readonly Sort[] = ["name", "count", "own"];

/** A stored sort as one of the sorts; anything else is none. */
const asSort = (v: string): Sort | undefined => ALL_SORTS.find((x) => x === v);

// ---- pure ----

/** How to read a row: its key, its name and, for a list sorted by count, its count. */
export interface RowOf<T> {
  key: (row: T) => string;
  name: (row: T) => string;
  count?: (row: T) => number;
}

/** Names as the owner reads them: case and accents aside, numbers by their value. */
export const byName = (a: string, b: string): number =>
  a.localeCompare(b, undefined, { numeric: true, sensitivity: "base" });

/** The sort in force of a stored order among the sorts a list offers: the stored one, Your order only with keys; else the default. */
export function sortOf(stored: api.ItemOrder | undefined, offered: readonly Sort[]): Sort {
  const want = asSort(stored?.sort ?? "");
  const own = (stored?.keys ?? []).length > 0 || offered.length === 1;
  if (want !== undefined && offered.includes(want) && (want !== "own" || own)) return want;
  return offered[0] ?? "own";
}

/** The rows in a sort: by name, the most first (then by name), or the owner's keys with every other row at its place in `rows`. */
export function arrangeRows<T>(rows: readonly T[], sort: Sort, keys: readonly string[], of: RowOf<T>): T[] {
  if (sort === "name") return [...rows].sort((a, b) => byName(of.name(a), of.name(b)));
  if (sort === "count") {
    const count = of.count ?? (() => 0);
    return [...rows].sort((a, b) => count(b) - count(a) || byName(of.name(a), of.name(b)));
  }
  const byKey = new Map(rows.map((r) => [of.key(r), r]));
  return arranged(keys, rows.map(of.key)).flatMap((k) => byKey.get(k) ?? []);
}

/**
 * A new order of the rows there now, with the keys stored before that are
 * not there now (a drive not plugged in) kept after the key they followed,
 * so they come back to their places.
 */
export function keptAround(order: readonly string[], before: readonly string[]): string[] {
  const out = [...order];
  before.forEach((k, i) => {
    if (out.includes(k)) return;
    const prev = before
      .slice(0, i)
      .reverse()
      .find((p) => out.includes(p));
    out.splice(prev === undefined ? 0 : out.indexOf(prev) + 1, 0, k);
  });
  return out;
}

// ---- reading ----

/** A list's stored order, the default when none. */
export const stored = (list: List): api.ItemOrder =>
  boot.info.value?.settings?.itemOrders?.[list] ?? { sort: "", keys: [] };

/** The owner's keys of a list, kept while another sort is chosen. */
export const keysOf = (list: List): readonly string[] => stored(list).keys ?? [];

/** The sort in force of a list. */
export const sortIn = (list: List): Sort => sortOf(stored(list), SORTS[list]);

/** The rows of a list in the order in force. */
export const rowsOf = <T>(list: List, rows: readonly T[], of: RowOf<T>): T[] =>
  arrangeRows(rows, sortIn(list), keysOf(list), of);

/** The choices a list's control offers: its sorts, Your order once the owner has one; none while only one is offered. */
export function choices(list: List): Sort[] {
  const own = keysOf(list).length > 0;
  const out = SORTS[list].filter((x) => x !== "own" || own);
  return out.length > 1 ? out : [];
}

/** Whether a list is in its default order: its first sort and no keys of the owner's. */
export const isDefault = (list: List): boolean => sortIn(list) === SORTS[list][0] && keysOf(list).length === 0;

// ---- changing ----

/** The orders with one list's changed, or taken out when it is back to the default. */
function withOrder(list: List, next: api.ItemOrder): Record<string, api.ItemOrder> {
  const now = boot.info.value?.settings?.itemOrders ?? {};
  const others = Object.entries(now).filter((e): e is [string, api.ItemOrder] => e[0] !== list && e[1] !== undefined);
  const empty = next.sort === "" && (next.keys ?? []).length === 0;
  return Object.fromEntries(empty ? others : [...others, [list, next]]);
}

/** Shows a list's new order at once, then saves it; a refusal shows as the window's problem. */
async function keep(list: List, next: api.ItemOrder): Promise<void> {
  const held = boot.info.value;
  if (!held) return;
  boot.info.value = { ...held, settings: { ...held.settings, itemOrders: withOrder(list, next) } };
  await problem.attempt(() => api.saveItemOrder(list, next));
}

/**
 * A row moved to position `to` among the rows drawn, by a drag or the
 * keys: the list takes Your order, of every row it has now (`all`, in the
 * order shown), with the rows drawn (`drawn`) moved among themselves.
 */
export function moveTo(
  list: List,
  all: readonly string[],
  drawn: readonly string[],
  key: string,
  to: number,
): Promise<void> {
  const order = movedAmongShown(
    all,
    all.filter((k) => !drawn.includes(k)),
    key,
    to,
  );
  return keep(list, { sort: "own", keys: keptAround(order, keysOf(list)) });
}

/** Chooses a list's sort; Your order stays stored to come back to. */
export const setSort = (list: List, sort: Sort): Promise<void> =>
  keep(list, { sort: sort === SORTS[list][0] && keysOf(list).length === 0 ? "" : sort, keys: [...keysOf(list)] });

/** Default order: the list's first sort, the owner's keys forgotten. */
export const reset = (list: List): Promise<void> => keep(list, { sort: "", keys: [] });

/** Back to the defaults of Settings › Sidebar: every section's rows in their default order. */
export async function resetSidebar(): Promise<void> {
  for (const list of SIDEBAR_LISTS) if (!isDefault(list)) await reset(list);
}
